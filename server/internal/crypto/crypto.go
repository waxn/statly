// Package crypto provides application-layer envelope encryption for the small
// set of sensitive free-text fields Statly may store (window/media titles,
// bluetooth device names). Time-series counts stay plaintext so aggregation is
// cheap; only opt-in text is encrypted at the application layer, on top of
// TLS-in-transit and an encrypted database volume at rest.
package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"io"
	"strings"

	"crypto/sha256"
	"golang.org/x/crypto/hkdf"
)

// prefix tags ciphertext so DecryptString can distinguish it from legacy
// plaintext and so the scheme is versioned.
const prefix = "enc:v1:"

// Cipher encrypts/decrypts short strings with AES-256-GCM.
type Cipher struct {
	aead cipher.AEAD
}

// New derives an AES-256 key from the server secret via HKDF and returns a
// Cipher. An empty secret disables encryption (returns nil, nil) so a
// misconfigured dev server still runs — callers treat a nil Cipher as pass-through.
func New(secret string) (*Cipher, error) {
	if secret == "" {
		return nil, nil
	}
	key := make([]byte, 32)
	kdf := hkdf.New(sha256.New, []byte(secret), []byte("statly-field-encryption"), nil)
	if _, err := io.ReadFull(kdf, key); err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return &Cipher{aead: aead}, nil
}

// EncryptString returns a tagged, base64 ciphertext. A nil Cipher or empty
// input passes through unchanged.
func (c *Cipher) EncryptString(plain string) (string, error) {
	if c == nil || plain == "" {
		return plain, nil
	}
	nonce := make([]byte, c.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	ct := c.aead.Seal(nonce, nonce, []byte(plain), nil)
	return prefix + base64.RawStdEncoding.EncodeToString(ct), nil
}

// DecryptString reverses EncryptString. Untagged input (legacy plaintext) is
// returned as-is so old rows still read.
func (c *Cipher) DecryptString(stored string) (string, error) {
	if !strings.HasPrefix(stored, prefix) {
		return stored, nil // plaintext or empty
	}
	if c == nil {
		return "", errors.New("crypto: ciphertext present but encryption is not configured")
	}
	raw, err := base64.RawStdEncoding.DecodeString(strings.TrimPrefix(stored, prefix))
	if err != nil {
		return "", err
	}
	ns := c.aead.NonceSize()
	if len(raw) < ns {
		return "", errors.New("crypto: ciphertext too short")
	}
	plain, err := c.aead.Open(nil, raw[:ns], raw[ns:], nil)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}

// EncryptPtr encrypts an optional string field in place (no-op for nil).
func (c *Cipher) EncryptPtr(p *string) error {
	if p == nil {
		return nil
	}
	enc, err := c.EncryptString(*p)
	if err != nil {
		return err
	}
	*p = enc
	return nil
}
