package agent

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

// Config is the agent's local configuration file (server URL, credentials,
// intervals). Metric toggles are NOT here — those live server-side and are
// polled, so devices are configured centrally from the dashboard.
type Config struct {
	ServerURL       string `json:"server_url"`
	APIKey          string `json:"api_key"`
	BucketSeconds   int    `json:"bucket_seconds"`
	UploadSeconds   int    `json:"upload_interval_seconds"`
	ConfigPollSecs  int    `json:"config_poll_seconds"`
	QueuePath       string `json:"queue_path"`
	QueueRetainDays int    `json:"queue_retain_days"`
	// SaveRaw retains raw batch history locally in addition to buffering for
	// upload. Off by default (privacy / disk).
	SaveRaw bool `json:"save_raw"`
}

// DefaultConfigPath returns the standard config location, honoring
// STATLY_CONFIG and XDG_CONFIG_HOME.
func DefaultConfigPath() string {
	if p := os.Getenv("STATLY_CONFIG"); p != "" {
		return p
	}
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return filepath.Join(xdg, "statly", "agent.json")
	}
	if home, err := os.UserHomeDir(); err == nil {
		return filepath.Join(home, ".config", "statly", "agent.json")
	}
	return "/etc/statly/agent.json"
}

// LoadConfig reads and validates the config file, applying defaults.
func LoadConfig(path string) (Config, error) {
	var c Config
	b, err := os.ReadFile(path)
	if err != nil {
		return c, err
	}
	if err := json.Unmarshal(b, &c); err != nil {
		return c, err
	}
	c.applyDefaults()
	if c.ServerURL == "" || c.APIKey == "" {
		return c, errors.New("config: server_url and api_key are required")
	}
	return c, nil
}

func (c *Config) applyDefaults() {
	if c.BucketSeconds <= 0 {
		c.BucketSeconds = 60
	}
	if c.UploadSeconds <= 0 {
		c.UploadSeconds = 60
	}
	if c.ConfigPollSecs <= 0 {
		c.ConfigPollSecs = 300
	}
	if c.QueueRetainDays <= 0 {
		c.QueueRetainDays = 14
	}
	if c.QueuePath == "" {
		c.QueuePath = defaultQueuePath()
	}
}

func defaultQueuePath() string {
	if xdg := os.Getenv("XDG_DATA_HOME"); xdg != "" {
		return filepath.Join(xdg, "statly", "queue.db")
	}
	if home, err := os.UserHomeDir(); err == nil {
		return filepath.Join(home, ".local", "share", "statly", "queue.db")
	}
	return "/var/lib/statly/queue.db"
}

// RemoteConfig is the metric-toggle config fetched from the server. A metric is
// enabled unless explicitly set to false, so a fresh device collects by default
// and the dashboard opts individual metrics out.
type RemoteConfig struct {
	toggles map[string]bool
}

// ParseRemoteConfig decodes the server's device config JSON.
func ParseRemoteConfig(raw []byte) RemoteConfig {
	rc := RemoteConfig{toggles: map[string]bool{}}
	if len(raw) == 0 {
		return rc
	}
	var m map[string]bool
	if err := json.Unmarshal(raw, &m); err == nil {
		rc.toggles = m
	}
	return rc
}

// Enabled reports whether a metric is enabled (default true).
func (rc RemoteConfig) Enabled(name string) bool {
	if v, ok := rc.toggles[name]; ok {
		return v
	}
	return true
}
