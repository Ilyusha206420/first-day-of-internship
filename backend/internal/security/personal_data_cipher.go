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

type PersonalDataCipher struct {
	aead      cipher.AEAD
	lookupKey []byte
}

func NewPersonalDataCipher(secret string) (*PersonalDataCipher, error) {
	if len(secret) < 32 {
		return nil, errors.New("personal data encryption key must be at least 32 bytes")
	}

	encryptionKey := deriveKey(secret, "personal-data-encryption")
	block, err := aes.NewCipher(encryptionKey)
	if err != nil {
		return nil, fmt.Errorf("create personal data cipher: %w", err)
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("create personal data encryption mode: %w", err)
	}

	return &PersonalDataCipher{
		aead:      aead,
		lookupKey: deriveKey(secret, "university-name-lookup"),
	}, nil
}

func (c *PersonalDataCipher) Encrypt(field, value string) (string, error) {
	nonce := make([]byte, c.aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("generate encryption nonce: %w", err)
	}

	ciphertext := c.aead.Seal(nonce, nonce, []byte(value), []byte(field))
	return base64.RawStdEncoding.EncodeToString(ciphertext), nil
}

func (c *PersonalDataCipher) Decrypt(field, encoded string) (string, error) {
	ciphertext, err := base64.RawStdEncoding.DecodeString(encoded)
	if err != nil {
		return "", fmt.Errorf("decode encrypted personal data: %w", err)
	}
	if len(ciphertext) < c.aead.NonceSize() {
		return "", errors.New("encrypted personal data is too short")
	}

	nonce, ciphertext := ciphertext[:c.aead.NonceSize()], ciphertext[c.aead.NonceSize():]
	plaintext, err := c.aead.Open(nil, nonce, ciphertext, []byte(field))
	if err != nil {
		return "", fmt.Errorf("decrypt personal data: %w", err)
	}
	return string(plaintext), nil
}

func (c *PersonalDataCipher) UniversityLookupHash(normalizedName string) string {
	mac := hmac.New(sha256.New, c.lookupKey)
	_, _ = mac.Write([]byte(normalizedName))
	return base64.RawStdEncoding.EncodeToString(mac.Sum(nil))
}
