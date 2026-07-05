// Statly ingest contract — TypeScript mirror of shared/schema/ingest.schema.json
// and shared/statlyschema/types.go. Used by the Chromium extension and the web
// dashboard. Keep in sync with the JSON Schema (the source of truth).

export const SCHEMA_VERSION = 1 as const;

export type ClientKind = "linux" | "extension" | "macos" | "windows";

export interface Batch {
  schema_version: typeof SCHEMA_VERSION;
  /** Client-generated UUID; server dedupes re-uploads by this key. */
  batch_id: string;
  client: Client;
  metrics: Metrics;
}

export interface Client {
  kind: ClientKind;
  version: string;
}

export interface Metrics {
  input?: InputBucket[];
  app_usage?: AppUsageBucket[];
  site_usage?: SiteUsageBucket[];
  system?: SystemBucket[];
  power?: PowerBucket[];
  network?: NetworkBucket[];
  sessions?: SessionEvent[];
  bluetooth?: BluetoothEvent[];
  media?: MediaEvent[];
}

/** Fields common to every time-bucketed aggregate. */
export interface Bucket {
  /** RFC3339 UTC window start. */
  bucket_start: string;
  /** Window width in seconds (e.g. 60 or 300). */
  bucket_seconds: number;
}

/** Input activity over a window. Counts only — never which keys. */
export interface InputBucket extends Bucket {
  /** Optional attribution, e.g. "app:firefox" or "site:example.com". */
  context?: string;
  key_count: number;
  click_count: number;
  scroll_count: number;
  /** Optional pointer travel in pixels (Linux). */
  move_distance?: number;
}

export interface AppUsageBucket extends Bucket {
  app: string;
  /** Opt-in, off by default. */
  title?: string;
  active_seconds: number;
  focus_count: number;
}

export interface SiteUsageBucket extends Bucket {
  domain: string;
  active_seconds: number;
  focus_count: number;
  nav_count: number;
}

export interface SystemBucket extends Bucket {
  cpu_pct: number;
  mem_pct: number;
  load1?: number;
}

export interface PowerBucket extends Bucket {
  battery_pct: number;
  charging: boolean;
  power_now_w?: number;
}

export interface NetworkBucket extends Bucket {
  interface: string;
  rx_bytes: number;
  tx_bytes: number;
}

export type SessionEventType =
  | "lock"
  | "unlock"
  | "idle"
  | "active"
  | "boot"
  | "shutdown"
  | "screen_on"
  | "screen_off";

export interface SessionEvent {
  /** RFC3339 UTC timestamp. */
  at: string;
  type: SessionEventType;
}

export type BluetoothEventType = "connect" | "disconnect";

export interface BluetoothEvent {
  at: string;
  type: BluetoothEventType;
  device?: string;
  address?: string;
}

export type MediaEventType = "play" | "pause" | "stop" | "track_change";

export interface MediaEvent {
  at: string;
  type: MediaEventType;
  player: string;
  title?: string;
  artist?: string;
}
