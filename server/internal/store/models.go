package store

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// Admin is a dashboard account.
type Admin struct {
	ID    uuid.UUID `json:"id"`
	Email string    `json:"email"`
}

// Device is a registered client install.
type Device struct {
	ID         uuid.UUID       `json:"id"`
	Name       string          `json:"name"`
	Kind       string          `json:"kind"`
	Config     json.RawMessage `json:"config"`
	HasAPIKey  bool            `json:"has_api_key"`
	CreatedAt  time.Time       `json:"created_at"`
	LastSeenAt *time.Time      `json:"last_seen_at,omitempty"`
}
