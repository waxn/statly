package agent

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"time"
)

// uploadResult classifies how the caller should treat a failed upload.
type uploadResult int

const (
	uploadOK    uploadResult = iota // 2xx — delete from queue
	uploadDrop                      // 4xx (bad payload) — delete, will never succeed
	uploadRetry                     // 401/5xx/network — keep and retry later
)

type uploader struct {
	client    *http.Client
	ingestURL string
	configURL string
	apiKey    string
}

func newUploader(serverURL, apiKey string) *uploader {
	return &uploader{
		client:    &http.Client{Timeout: 30 * time.Second},
		ingestURL: serverURL + "/api/v1/ingest",
		configURL: serverURL + "/api/v1/client/config",
		apiKey:    apiKey,
	}
}

// upload POSTs one batch payload and classifies the outcome.
func (u *uploader) upload(ctx context.Context, payload []byte) (uploadResult, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u.ingestURL, bytes.NewReader(payload))
	if err != nil {
		return uploadRetry, err
	}
	req.Header.Set("Authorization", "Bearer "+u.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := u.client.Do(req)
	if err != nil {
		return uploadRetry, err // network error
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)

	switch {
	case resp.StatusCode >= 200 && resp.StatusCode < 300:
		return uploadOK, nil
	case resp.StatusCode == http.StatusUnauthorized:
		return uploadRetry, fmt.Errorf("unauthorized (check api key)")
	case resp.StatusCode >= 400 && resp.StatusCode < 500:
		return uploadDrop, fmt.Errorf("server rejected batch: %d", resp.StatusCode)
	default:
		return uploadRetry, fmt.Errorf("server error: %d", resp.StatusCode)
	}
}

// fetchConfig retrieves this device's metric-toggle config.
func (u *uploader) fetchConfig(ctx context.Context) (RemoteConfig, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.configURL, nil)
	if err != nil {
		return RemoteConfig{}, err
	}
	req.Header.Set("Authorization", "Bearer "+u.apiKey)
	resp, err := u.client.Do(req)
	if err != nil {
		return RemoteConfig{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return RemoteConfig{}, fmt.Errorf("config fetch: %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	if err != nil {
		return RemoteConfig{}, err
	}
	return ParseRemoteConfig(body), nil
}
