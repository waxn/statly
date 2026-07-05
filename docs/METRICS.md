# Metric reference

Every metric is individually toggleable per device (dashboard → Devices, or the
extension's options). Toggle keys are the config keys the server stores and the
client polls.

## Linux agent

| Toggle key | Collects | Source | Notes |
|------------|----------|--------|-------|
| `input` | key / click / scroll **counts** + pointer travel | `/dev/input/event*` (evdev) | Counts only — never which keys. Works on X11 and Wayland. Needs the `input` group. |
| `app_usage` | foreground seconds + focus count per app | sway IPC or X11 (`_NET_ACTIVE_WINDOW`) | Window titles **not** collected. GNOME/KDE backends TODO. |
| `system` | CPU % and memory % | `/proc/stat`, `/proc/meminfo` | Averaged per bucket. |
| `power` | battery % and charging state | `/sys/class/power_supply` | Skipped on desktops without a battery. |
| `network` | rx/tx byte deltas per interface | `/proc/net/dev` | Skips loopback/virtual interfaces. |
| `session` | lock / unlock events | logind (system DBus) | Timestamped events. |
| `media` | play / pause / stop | MPRIS (session DBus) | Track title/artist **not** collected. |
| `bluetooth` | connect / disconnect | BlueZ (system DBus) | Device names **not** collected. |

Any collector whose source is unavailable (no permission, no battery, no session
bus, unsupported compositor) is skipped — the agent keeps running with the rest.

## Browser extension

| Toggle key | Collects | Notes |
|------------|----------|-------|
| `site_usage` | active seconds, focus count, navigations per domain | Only the hostname is stored, never full URLs or page content. |
| `input` | key / click / scroll **counts** per domain | Counts only; stored with `context: "site:<domain>"`. |

## Data shape

Time-series metrics (`input`, `app_usage`, `site_usage`, `system`, `power`,
`network`) are uploaded as **per-minute bucket aggregates**. Point-in-time
metrics (`session`, `media`, `bluetooth`) are uploaded as **timestamped events**.
The full contract is defined in
[`shared/schema/ingest.schema.json`](../shared/schema/ingest.schema.json).

## Privacy guarantees

- Input is **counts only**. Statly is not a keylogger and cannot record
  passwords or typed text.
- All free-text fields (window/media titles, bluetooth names) are **opt-in, off
  by default**, and — when enabled — **encrypted at rest** (AES-256-GCM). See
  [SECURITY.md](SECURITY.md).
