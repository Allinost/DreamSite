package secrets

import (
	"bytes"
	"encoding/base64"
	"strings"
	"testing"
)

func testCipher(t *testing.T) *Cipher {
	t.Helper()

	cipher, err := NewCipherFromBytes(bytes.Repeat([]byte("k"), 32))

	if err != nil {
		t.Fatalf("new cipher: %v", err)
	}

	return cipher
}

func TestCipherRoundTrip(t *testing.T) {
	cipher := testCipher(t)
	secret := "sk-newapi-test-key-123456"

	encrypted, err := cipher.Encrypt(secret)

	if err != nil {
		t.Fatalf("encrypt: %v", err)
	}

	if encrypted == secret {
		t.Fatal("ciphertext must not equal plaintext")
	}

	decrypted, err := cipher.Decrypt(encrypted)

	if err != nil {
		t.Fatalf("decrypt: %v", err)
	}

	if decrypted != secret {
		t.Fatalf("unexpected plaintext: %q", decrypted)
	}
}

func TestCipherRejectsTampering(t *testing.T) {
	cipher := testCipher(t)

	encrypted, err := cipher.Encrypt("secret")

	if err != nil {
		t.Fatalf("encrypt: %v", err)
	}

	raw, err := base64.RawURLEncoding.DecodeString(encrypted)

	if err != nil {
		t.Fatalf("decode: %v", err)
	}

	raw[len(raw)-1] ^= 0xff

	_, err = cipher.Decrypt(base64.RawURLEncoding.EncodeToString(raw))

	if err == nil || !strings.Contains(err.Error(), "decrypt") {
		t.Fatalf("expected decrypt error, got %v", err)
	}
}

func TestCipherRejectsWrongKey(t *testing.T) {
	cipher := testCipher(t)
	encrypted, err := cipher.Encrypt("secret")

	if err != nil {
		t.Fatalf("encrypt: %v", err)
	}

	other, err := NewCipherFromBytes(bytes.Repeat([]byte("x"), 32))

	if err != nil {
		t.Fatalf("new cipher: %v", err)
	}

	if _, err := other.Decrypt(encrypted); err == nil {
		t.Fatal("expected wrong key error")
	}
}

func TestNewCipherRejectsBadKey(t *testing.T) {
	if _, err := NewCipherFromBytes([]byte("short")); err == nil {
		t.Fatal("expected invalid key error")
	}
}

func TestLast4AndFingerprint(t *testing.T) {
	if got := Last4("sk-newapi-test-key-123456"); got != "3456" {
		t.Fatalf("unexpected last4: %q", got)
	}

	if got := Last4("abc"); got != "abc" {
		t.Fatalf("unexpected short last4: %q", got)
	}

	first := Fingerprint("secret")
	second := Fingerprint("secret")

	if first != second || len(first) != 64 {
		t.Fatalf("unexpected fingerprint: %q %q", first, second)
	}

	if Fingerprint("other") == first {
		t.Fatal("different secrets must have different fingerprints")
	}
}
