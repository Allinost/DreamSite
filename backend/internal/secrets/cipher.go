package secrets

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
)

// Cipher encrypts short secrets (AI API keys, OAuth refresh tokens) with
// AES-256-GCM. Stored values are versionless base64url(nonce || ciphertext).
type Cipher struct {
	aead cipher.AEAD
}

func NewCipher(base64Key string) (*Cipher, error) {
	key, err := base64.StdEncoding.DecodeString(base64Key)

	if err != nil {
		return nil, fmt.Errorf("decode secret key: %w", err)
	}

	return NewCipherFromBytes(key)
}

func NewEphemeralCipher() (*Cipher, error) {
	key := make([]byte, 32)

	if _, err := rand.Read(key); err != nil {
		return nil, fmt.Errorf("generate ephemeral key: %w", err)
	}

	return NewCipherFromBytes(key)
}

func NewCipherFromBytes(key []byte) (*Cipher, error) {
	if len(key) != 32 {
		return nil, fmt.Errorf("secret key must be 32 bytes, got %d", len(key))
	}

	block, err := aes.NewCipher(key)

	if err != nil {
		return nil, fmt.Errorf("create cipher: %w", err)
	}

	aead, err := cipher.NewGCM(block)

	if err != nil {
		return nil, fmt.Errorf("create GCM: %w", err)
	}

	return &Cipher{aead: aead}, nil
}

func (c *Cipher) Encrypt(plaintext string) (string, error) {
	nonce := make([]byte, c.aead.NonceSize())

	if _, err := rand.Read(nonce); err != nil {
		return "", fmt.Errorf("generate nonce: %w", err)
	}

	sealed := c.aead.Seal(nonce, nonce, []byte(plaintext), nil)

	return base64.RawURLEncoding.EncodeToString(sealed), nil
}

func (c *Cipher) Decrypt(encoded string) (string, error) {
	data, err := base64.RawURLEncoding.DecodeString(encoded)

	if err != nil {
		return "", fmt.Errorf("decode ciphertext: %w", err)
	}

	nonceSize := c.aead.NonceSize()

	if len(data) < nonceSize {
		return "", fmt.Errorf("ciphertext is too short")
	}

	plaintext, err := c.aead.Open(nil, data[:nonceSize], data[nonceSize:], nil)

	if err != nil {
		return "", fmt.Errorf("decrypt ciphertext: %w", err)
	}

	return string(plaintext), nil
}

func Last4(secret string) string {
	runes := []rune(secret)

	if len(runes) <= 4 {
		return string(runes)
	}

	return string(runes[len(runes)-4:])
}

func Fingerprint(secret string) string {
	sum := sha256.Sum256([]byte(secret))

	return hex.EncodeToString(sum[:])
}
