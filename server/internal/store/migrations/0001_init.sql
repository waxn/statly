-- Statly core schema. Applied in order by the embedded migration runner.
-- Metric tables are plain tables here; 0002 upgrades them to Timescale
-- hypertables when the extension is available (otherwise they stay plain).

-- Admin accounts for the dashboard (single-user today, table allows more).
CREATE TABLE IF NOT EXISTS admins (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    email         text NOT NULL UNIQUE,
    password_hash text NOT NULL,
    created_at    timestamptz NOT NULL DEFAULT now()
);

-- Server-side sessions. The cookie holds a random token; we store its hash.
CREATE TABLE IF NOT EXISTS sessions (
    token_hash text PRIMARY KEY,
    admin_id   uuid NOT NULL REFERENCES admins(id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL
);

-- Devices (a Linux install, a browser profile, ...). Each holds at most one
-- active API key (its SHA-256 hash) and a JSON config of metric toggles.
CREATE TABLE IF NOT EXISTS devices (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name         text NOT NULL,
    kind         text NOT NULL,
    api_key_hash text UNIQUE,
    config       jsonb NOT NULL DEFAULT '{}'::jsonb,
    created_at   timestamptz NOT NULL DEFAULT now(),
    last_seen_at timestamptz
);

-- Idempotency ledger: a batch_id is recorded once; re-uploads are ignored.
CREATE TABLE IF NOT EXISTS ingest_batches (
    batch_id    text PRIMARY KEY,
    device_id   uuid NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
    received_at timestamptz NOT NULL DEFAULT now()
);

-- ---- Metric tables (time-series). No PK: hypertables partition on time. ----

CREATE TABLE IF NOT EXISTS input_metrics (
    device_id     uuid NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
    bucket_start  timestamptz NOT NULL,
    bucket_seconds int NOT NULL,
    context       text NOT NULL DEFAULT '',
    key_count     int NOT NULL,
    click_count   int NOT NULL,
    scroll_count  int NOT NULL,
    move_distance int
);

CREATE TABLE IF NOT EXISTS app_usage (
    device_id      uuid NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
    bucket_start   timestamptz NOT NULL,
    bucket_seconds int NOT NULL,
    app            text NOT NULL,
    title          text,
    active_seconds int NOT NULL,
    focus_count    int NOT NULL
);

CREATE TABLE IF NOT EXISTS site_usage (
    device_id      uuid NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
    bucket_start   timestamptz NOT NULL,
    bucket_seconds int NOT NULL,
    domain         text NOT NULL,
    active_seconds int NOT NULL,
    focus_count    int NOT NULL,
    nav_count      int NOT NULL
);

CREATE TABLE IF NOT EXISTS system_metrics (
    device_id      uuid NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
    bucket_start   timestamptz NOT NULL,
    bucket_seconds int NOT NULL,
    cpu_pct        double precision NOT NULL,
    mem_pct        double precision NOT NULL,
    load1          double precision
);

CREATE TABLE IF NOT EXISTS power_metrics (
    device_id      uuid NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
    bucket_start   timestamptz NOT NULL,
    bucket_seconds int NOT NULL,
    battery_pct    double precision NOT NULL,
    charging       boolean NOT NULL,
    power_now_w    double precision
);

CREATE TABLE IF NOT EXISTS network_metrics (
    device_id      uuid NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
    bucket_start   timestamptz NOT NULL,
    bucket_seconds int NOT NULL,
    interface      text NOT NULL,
    rx_bytes       bigint NOT NULL,
    tx_bytes       bigint NOT NULL
);

CREATE TABLE IF NOT EXISTS session_events (
    device_id uuid NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
    at        timestamptz NOT NULL,
    type      text NOT NULL
);

CREATE TABLE IF NOT EXISTS bluetooth_events (
    device_id uuid NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
    at        timestamptz NOT NULL,
    type      text NOT NULL,
    device    text,
    address   text
);

CREATE TABLE IF NOT EXISTS media_events (
    device_id uuid NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
    at        timestamptz NOT NULL,
    type      text NOT NULL,
    player    text NOT NULL,
    title     text,
    artist    text
);

-- Query indexes (device + time) used by the stats API.
CREATE INDEX IF NOT EXISTS idx_input_dev_time    ON input_metrics   (device_id, bucket_start DESC);
CREATE INDEX IF NOT EXISTS idx_app_dev_time      ON app_usage       (device_id, bucket_start DESC);
CREATE INDEX IF NOT EXISTS idx_site_dev_time     ON site_usage      (device_id, bucket_start DESC);
CREATE INDEX IF NOT EXISTS idx_system_dev_time   ON system_metrics  (device_id, bucket_start DESC);
CREATE INDEX IF NOT EXISTS idx_power_dev_time    ON power_metrics   (device_id, bucket_start DESC);
CREATE INDEX IF NOT EXISTS idx_network_dev_time  ON network_metrics (device_id, bucket_start DESC);
CREATE INDEX IF NOT EXISTS idx_sessev_dev_time   ON session_events  (device_id, at DESC);
CREATE INDEX IF NOT EXISTS idx_btev_dev_time     ON bluetooth_events(device_id, at DESC);
CREATE INDEX IF NOT EXISTS idx_mediaev_dev_time  ON media_events    (device_id, at DESC);
