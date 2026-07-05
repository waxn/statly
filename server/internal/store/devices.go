package store

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// CreateDevice registers a device and returns it.
func (s *Store) CreateDevice(ctx context.Context, name, kind string, config json.RawMessage) (Device, error) {
	if len(config) == 0 {
		config = json.RawMessage(`{}`)
	}
	var d Device
	d.Name, d.Kind = name, kind
	err := s.pool.QueryRow(ctx,
		`INSERT INTO devices (name, kind, config) VALUES ($1, $2, $3)
		 RETURNING id, config, created_at`,
		name, kind, config,
	).Scan(&d.ID, &d.Config, &d.CreatedAt)
	return d, err
}

// ListDevices returns all devices, newest first.
func (s *Store) ListDevices(ctx context.Context) ([]Device, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id, name, kind, config, api_key_hash IS NOT NULL, created_at, last_seen_at
		   FROM devices ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Device
	for rows.Next() {
		var d Device
		if err := rows.Scan(&d.ID, &d.Name, &d.Kind, &d.Config, &d.HasAPIKey, &d.CreatedAt, &d.LastSeenAt); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// GetDeviceConfig returns a device's JSON config of metric toggles.
func (s *Store) GetDeviceConfig(ctx context.Context, id uuid.UUID) (json.RawMessage, error) {
	var cfg json.RawMessage
	err := s.pool.QueryRow(ctx, `SELECT config FROM devices WHERE id = $1`, id).Scan(&cfg)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return cfg, err
}

// SetDeviceConfig replaces a device's config.
func (s *Store) SetDeviceConfig(ctx context.Context, id uuid.UUID, config json.RawMessage) error {
	tag, err := s.pool.Exec(ctx, `UPDATE devices SET config = $2 WHERE id = $1`, id, config)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// SetDeviceAPIKeyHash sets (or clears, with "") a device's API key hash.
func (s *Store) SetDeviceAPIKeyHash(ctx context.Context, id uuid.UUID, hash string) error {
	var val any
	if hash != "" {
		val = hash
	}
	tag, err := s.pool.Exec(ctx, `UPDATE devices SET api_key_hash = $2 WHERE id = $1`, id, val)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// DeviceByAPIKeyHash resolves an API key hash to its device and touches
// last_seen_at.
func (s *Store) DeviceByAPIKeyHash(ctx context.Context, hash string) (Device, error) {
	var d Device
	err := s.pool.QueryRow(ctx,
		`UPDATE devices SET last_seen_at = now() WHERE api_key_hash = $1
		 RETURNING id, name, kind, config, created_at, last_seen_at`,
		hash,
	).Scan(&d.ID, &d.Name, &d.Kind, &d.Config, &d.CreatedAt, &d.LastSeenAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Device{}, ErrNotFound
	}
	d.HasAPIKey = true
	return d, err
}

// DeleteDevice removes a device and (via cascade) all its data.
func (s *Store) DeleteDevice(ctx context.Context, id uuid.UUID) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM devices WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
