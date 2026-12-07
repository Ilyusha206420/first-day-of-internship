package security

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
)

type EmailCipher struct {
	aead      cipher.AEAD
	lookupKey []byte
}

func NewEmailCipher(secret string) (*EmailCipher, error) {
	if len(secret) < 32 {
		return nil, errors.New("email encryption key must be at least 32 bytes")
	}

	encryptionKey := deriveKey(secret, "email-encryption")
	block, err := aes.NewCipher(encryptionKey)
	if err != nil {
		return nil, fmt.Errorf("create email encryption cipher: %w", err)
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("create email encryption mode: %w", err)
	}

	return &EmailCipher{
		aead:      aead,
		lookupKey: deriveKey(secret, "email-lookup"),
	}, nil
}

func (c *EmailCipher) Encrypt(email string) (string, error) {
	nonce := make([]byte, c.aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("generate email encryption nonce: %w", err)
	}

	ciphertext := c.aead.Seal(nonce, nonce, []byte(email), nil)
	return base64.RawStdEncoding.EncodeToString(ciphertext), nil
}

func (c *EmailCipher) Decrypt(encoded string) (string, error) {
	ciphertext, err := base64.RawStdEncoding.DecodeString(encoded)
	if err != nil {
		return "", fmt.Errorf("decode encrypted email: %w", err)
	}
	if len(ciphertext) < c.aead.NonceSize() {
		return "", errors.New("encrypted email is too short")
	}

	nonce, ciphertext := ciphertext[:c.aead.NonceSize()], ciphertext[c.aead.NonceSize():]
	plaintext, err := c.aead.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", fmt.Errorf("decrypt email: %w", err)
	}
	return string(plaintext), nil
}

func (c *EmailCipher) LookupHash(normalizedEmail string) string {
	mac := hmac.New(sha256.New, c.lookupKey)
	_, _ = mac.Write([]byte(normalizedEmail))
	return base64.RawStdEncoding.EncodeToString(mac.Sum(nil))
}

func deriveKey(secret, purpose string) []byte {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(purpose))
	return mac.Sum(nil)
}
