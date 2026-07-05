package crypto

import (
	"strings"
	"testing"
)

func TestEncryptRoundTrip(t *testing.T) {
	c, err := New("a-sufficiently-long-secret-value")
	if err != nil || c == nil {
		t.Fatalf("New: %v", err)
	}
	enc, err := c.EncryptString("Editing README.md")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(enc, prefix) {
		t.Fatalf("ciphertext not tagged: %q", enc)
	}
	dec, err := c.DecryptString(enc)
	if err != nil {
		t.Fatal(err)
	}
	if dec != "Editing README.md" {
		t.Fatalf("round-trip mismatch: %q", dec)
	}
}

func TestPassThroughAndPlaintext(t *testing.T) {
	c, _ := New("secret-secret-secret")
	// Empty stays empty.
	if v, _ := c.EncryptString(""); v != "" {
		t.Fatalf("empty should pass through, got %q", v)
	}
	// Legacy/plaintext decrypts to itself.
	if v, _ := c.DecryptString("just plaintext"); v != "just plaintext" {
		t.Fatalf("plaintext passthrough failed: %q", v)
	}
}

func TestNilCipherIsPassThrough(t *testing.T) {
	c, err := New("") // disabled
	if err != nil || c != nil {
		t.Fatalf("empty secret should yield nil cipher, got %v %v", c, err)
	}
	if v, _ := c.EncryptString("x"); v != "x" {
		t.Fatalf("nil cipher should pass through, got %q", v)
	}
	if _, err := c.DecryptString(prefix + "AAAA"); err == nil {
		t.Fatal("nil cipher should error on real ciphertext")
	}
}

func TestWrongKeyFails(t *testing.T) {
	a, _ := New("key-one-key-one-key")
	b, _ := New("key-two-key-two-key")
	enc, _ := a.EncryptString("secret note")
	if _, err := b.DecryptString(enc); err == nil {
		t.Fatal("decrypt with wrong key should fail")
	}
}

func TestEncryptPtr(t *testing.T) {
	c, _ := New("some-secret-here-please")
	var nilp *string
	if err := c.EncryptPtr(nilp); err != nil {
		t.Fatalf("nil ptr: %v", err)
	}
	s := "window title"
	if err := c.EncryptPtr(&s); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(s, prefix) {
		t.Fatalf("EncryptPtr didn't encrypt: %q", s)
	}
}
