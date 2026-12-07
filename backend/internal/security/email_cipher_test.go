package security

import "testing"

func TestEmailCipherEncryptsAndDecrypts(t *testing.T) {
	cipher, err := NewEmailCipher("0123456789abcdef0123456789abcdef")
	if err != nil {
		t.Fatal(err)
	}

	first, err := cipher.Encrypt("person@example.com")
	if err != nil {
		t.Fatal(err)
	}
	second, err := cipher.Encrypt("person@example.com")
	if err != nil {
		t.Fatal(err)
	}
	if first == second {
		t.Fatal("encrypting the same email should use a fresh nonce")
	}
	if first == "person@example.com" {
		t.Fatal("encrypted email must not contain plaintext")
	}

	decrypted, err := cipher.Decrypt(first)
	if err != nil {
		t.Fatal(err)
	}
	if decrypted != "person@example.com" {
		t.Fatalf("decrypted email = %q, want %q", decrypted, "person@example.com")
	}
}

func TestEmailCipherLookupHashIsKeyedAndStable(t *testing.T) {
	first, err := NewEmailCipher("0123456789abcdef0123456789abcdef")
	if err != nil {
		t.Fatal(err)
	}
	second, err := NewEmailCipher("abcdef0123456789abcdef0123456789")
	if err != nil {
		t.Fatal(err)
	}

	if first.LookupHash("person@example.com") != first.LookupHash("person@example.com") {
		t.Fatal("lookup hash must be stable for indexed lookup")
	}
	if first.LookupHash("person@example.com") == second.LookupHash("person@example.com") {
		t.Fatal("lookup hash must depend on the secret key")
	}
}

func TestNewEmailCipherRequiresStrongKey(t *testing.T) {
	if _, err := NewEmailCipher("too-short"); err == nil {
		t.Fatal("expected short encryption key to be rejected")
	}
}
