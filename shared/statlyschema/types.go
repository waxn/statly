// Package statlyschema is the single source of truth for the Statly ingest
// contract shared between the server and all clients. The canonical machine
// definition lives in shared/schema/ingest.schema.json (used by the server to
// validate incoming payloads); these Go types and shared/ts/types.ts mirror it.
//
// Design notes:
//   - Device identity is derived server-side from the API key, so clients do
//     not send a device_id. The Client block carries kind/version metadata.
//   - Time-series metrics are uploaded as bucketed aggregates (per-minute or
//     per-5-minute), never as raw per-event rows. Point-in-time occurrences
//     (locks, media changes, bluetooth) are uploaded as timestamped events.
//   - All timestamps are RFC3339 in UTC.
//   - Optional fields are pointers; capture is counts & metadata only — free
//     text such as window/media titles is opt-in and off by default.
package statlyschema

import "time"

// SchemaVersion is the contract version. Bump on breaking payload changes.
const SchemaVersion = 1

// ClientKind identifies the type of client that produced a batch.
type ClientKind string

const (
	ClientLinux     ClientKind = "linux"
	ClientExtension ClientKind = "extension"
	// Reserved for future clients; the server accepts them without changes.
	ClientMacOS   ClientKind = "macos"
	ClientWindows ClientKind = "windows"
)

// Batch is the top-level ingest payload POSTed to /api/v1/ingest.
type Batch struct {
	// SchemaVersion must equal the constant above.
	SchemaVersion int `json:"schema_version"`
	// BatchID is a client-generated UUID used for idempotent ingest; the
	// server deduplicates re-uploads by this key.
	BatchID string `json:"batch_id"`
	// Client carries producing-client metadata.
	Client Client `json:"client"`
	// Metrics holds the aggregated buckets and events in this batch.
	Metrics Metrics `json:"metrics"`
}

// Client describes the software that produced a batch.
type Client struct {
	Kind    ClientKind `json:"kind"`
	Version string     `json:"version"`
}

// Metrics groups every metric family. All slices are optional; a client only
// sends the families it collects and has enabled.
type Metrics struct {
	Input     []InputBucket     `json:"input,omitempty"`
	AppUsage  []AppUsageBucket  `json:"app_usage,omitempty"`
	SiteUsage []SiteUsageBucket `json:"site_usage,omitempty"`
	System    []SystemBucket    `json:"system,omitempty"`
	Power     []PowerBucket     `json:"power,omitempty"`
	Network   []NetworkBucket   `json:"network,omitempty"`
	Sessions  []SessionEvent    `json:"sessions,omitempty"`
	Bluetooth []BluetoothEvent  `json:"bluetooth,omitempty"`
	Media     []MediaEvent      `json:"media,omitempty"`
}

// Bucket is embedded by every time-bucketed aggregate: the window start and
// its width in seconds (e.g. 60 or 300).
type Bucket struct {
	BucketStart   time.Time `json:"bucket_start"`
	BucketSeconds int       `json:"bucket_seconds"`
}

// InputBucket aggregates input activity over a window. Counts only — Statly
// never records which keys were pressed. Context optionally attributes the
// activity to the active app ("app:firefox") or site ("site:example.com").
type InputBucket struct {
	Bucket
	Context     string `json:"context,omitempty"`
	KeyCount    int    `json:"key_count"`
	ClickCount  int    `json:"click_count"`
	ScrollCount int    `json:"scroll_count"`
	// MoveDistance is optional accumulated pointer travel in pixels (Linux).
	MoveDistance *int `json:"move_distance,omitempty"`
}

// AppUsageBucket aggregates foreground time per application (Linux client).
type AppUsageBucket struct {
	Bucket
	App           string  `json:"app"`
	Title         *string `json:"title,omitempty"` // opt-in, off by default
	ActiveSeconds int     `json:"active_seconds"`
	FocusCount    int     `json:"focus_count"`
}

// SiteUsageBucket aggregates foreground time per domain (extension).
type SiteUsageBucket struct {
	Bucket
	Domain        string `json:"domain"`
	ActiveSeconds int    `json:"active_seconds"`
	FocusCount    int    `json:"focus_count"`
	NavCount      int    `json:"nav_count"`
}

// SystemBucket holds CPU/memory averages over a window.
type SystemBucket struct {
	Bucket
	CPUPct float64  `json:"cpu_pct"`
	MemPct float64  `json:"mem_pct"`
	Load1  *float64 `json:"load1,omitempty"`
}

// PowerBucket holds battery state sampled over a window.
type PowerBucket struct {
	Bucket
	BatteryPct float64  `json:"battery_pct"`
	Charging   bool     `json:"charging"`
	PowerNowW  *float64 `json:"power_now_w,omitempty"`
}

// NetworkBucket holds per-interface byte deltas over a window.
type NetworkBucket struct {
	Bucket
	Interface string `json:"interface"`
	RxBytes   int64  `json:"rx_bytes"`
	TxBytes   int64  `json:"tx_bytes"`
}

// SessionEventType enumerates point-in-time session occurrences.
type SessionEventType string

const (
	SessionLock      SessionEventType = "lock"
	SessionUnlock    SessionEventType = "unlock"
	SessionIdle      SessionEventType = "idle"
	SessionActive    SessionEventType = "active"
	SessionBoot      SessionEventType = "boot"
	SessionShutdown  SessionEventType = "shutdown"
	SessionScreenOn  SessionEventType = "screen_on"
	SessionScreenOff SessionEventType = "screen_off"
)

// SessionEvent is a timestamped session occurrence.
type SessionEvent struct {
	At   time.Time        `json:"at"`
	Type SessionEventType `json:"type"`
}

// BluetoothEventType enumerates bluetooth occurrences.
type BluetoothEventType string

const (
	BluetoothConnect    BluetoothEventType = "connect"
	BluetoothDisconnect BluetoothEventType = "disconnect"
)

// BluetoothEvent is a timestamped bluetooth occurrence. Device name/address
// are optional and off by default.
type BluetoothEvent struct {
	At      time.Time          `json:"at"`
	Type    BluetoothEventType `json:"type"`
	Device  *string            `json:"device,omitempty"`
	Address *string            `json:"address,omitempty"`
}

// MediaEventType enumerates MPRIS media occurrences.
type MediaEventType string

const (
	MediaPlay        MediaEventType = "play"
	MediaPause       MediaEventType = "pause"
	MediaStop        MediaEventType = "stop"
	MediaTrackChange MediaEventType = "track_change"
)

// MediaEvent is a timestamped media occurrence. Track title/artist are
// optional and off by default.
type MediaEvent struct {
	At     time.Time      `json:"at"`
	Type   MediaEventType `json:"type"`
	Player string         `json:"player"`
	Title  *string        `json:"title,omitempty"`
	Artist *string        `json:"artist,omitempty"`
}
