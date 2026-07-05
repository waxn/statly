-- Upgrade metric tables to TimescaleDB hypertables when the extension is
-- available. On plain Postgres this is a no-op and the tables stay as-is, so
-- the server runs on either.

DO $$
BEGIN
    BEGIN
        CREATE EXTENSION IF NOT EXISTS timescaledb;
    EXCEPTION WHEN OTHERS THEN
        RAISE NOTICE 'timescaledb extension unavailable; using plain tables';
        RETURN;
    END;

    IF EXISTS (SELECT 1 FROM pg_extension WHERE extname = 'timescaledb') THEN
        PERFORM create_hypertable('input_metrics',   'bucket_start', if_not_exists => TRUE, migrate_data => TRUE);
        PERFORM create_hypertable('app_usage',       'bucket_start', if_not_exists => TRUE, migrate_data => TRUE);
        PERFORM create_hypertable('site_usage',      'bucket_start', if_not_exists => TRUE, migrate_data => TRUE);
        PERFORM create_hypertable('system_metrics',  'bucket_start', if_not_exists => TRUE, migrate_data => TRUE);
        PERFORM create_hypertable('power_metrics',   'bucket_start', if_not_exists => TRUE, migrate_data => TRUE);
        PERFORM create_hypertable('network_metrics', 'bucket_start', if_not_exists => TRUE, migrate_data => TRUE);
        PERFORM create_hypertable('session_events',  'at',           if_not_exists => TRUE, migrate_data => TRUE);
        PERFORM create_hypertable('bluetooth_events','at',           if_not_exists => TRUE, migrate_data => TRUE);
        PERFORM create_hypertable('media_events',    'at',           if_not_exists => TRUE, migrate_data => TRUE);
    END IF;
END$$;
