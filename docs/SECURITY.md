# Statly security model

Statly stores sensitive personal telemetry, so it's built to be self-hosted and
defensive by default.

## Data minimization (the first line of defense)

- **Counts, not content.** Input tracking records *how many* keypresses/clicks —
  never which keys. Statly is not a keylogger and cannot capture passwords or
  typed text.
- **Free-text is opt-in and off by default.** Window titles, media track
  titles/artists, and bluetooth device names are not collected unless explicitly
  enabled per device.

## Encryption

| Layer | Mechanism |
|-------|-----------|
| **In transit** | HTTPS everywhere. Caddy terminates TLS (automatic Let's Encrypt) and proxies to the server. Clients refuse to send over plain HTTP in production. |
| **At rest — secrets** | Admin passwords hashed with **argon2id**; API keys are high-entropy and stored only as **SHA-256** hashes. Raw API keys are shown once. |
| **At rest — sensitive text** | The opt-in free-text fields are encrypted with **AES-256-GCM** (key derived from `STATLY_SECRET_KEY` via HKDF) before they hit the database. Counts/timestamps stay plaintext so aggregation is cheap. |
| **At rest — everything else** | Put the Postgres volume on an **encrypted disk** (see below). This protects the time-series data and backups against physical/disk theft. |

### Encrypting the database volume

The compose stack keeps Postgres data in the `pg_data` volume. For at-rest
protection of the full dataset, place Docker's storage (or a bind mount for that
volume) on a **LUKS-encrypted** filesystem:

```bash
# Example: dedicate a LUKS-encrypted disk/partition to Docker volumes.
sudo cryptsetup luksFormat /dev/sdX
sudo cryptsetup open /dev/sdX statly-crypt
sudo mkfs.ext4 /dev/mapper/statly-crypt
sudo mount /dev/mapper/statly-crypt /var/lib/docker/volumes   # or a bind target
```

Then the encryption key is required at boot to unlock the data — a stolen disk
is useless without it.

## Secrets & configuration

- `STATLY_SECRET_KEY` — required in production. Seeds field encryption and
  session signing. Generate with `openssl rand -base64 48`. **Losing it makes
  already-encrypted text fields unrecoverable** (counts/times are unaffected).
- Never commit `.env`. It is git-ignored; only `.env.example` is tracked.
- The first admin is bootstrapped from `STATLY_ADMIN_EMAIL` /
  `STATLY_ADMIN_PASSWORD` on first run; remove them afterward.

## HTTP hardening

- Session cookies are `HttpOnly`, `Secure`, `SameSite=Lax`.
- Every response sets `X-Content-Type-Options: nosniff`, `X-Frame-Options:
  DENY`, `Referrer-Policy: same-origin`, and a strict self-only
  `Content-Security-Policy` (no external origins — Statly ships no CDN assets).
- Login does constant-time password comparison and equalizes timing on unknown
  accounts to blunt user enumeration.

## Data retention

`STATLY_RETENTION` (e.g. `90d`, `12w`, `0` to disable) bounds how long
time-series data is kept; a daily job purges older rows and expired sessions.

## Threat model summary

Protected: network eavesdropping (TLS), disk/backup theft (volume encryption +
field encryption + hashed secrets), credential leaks (hashing), clickjacking/XSS
surface (headers/CSP). **Not** protected against a fully compromised server host
while running (the server can decrypt to render graphs by design — this is not
end-to-end encryption). For a single-user box you control, that trade buys
server-side aggregation and a much simpler system.
