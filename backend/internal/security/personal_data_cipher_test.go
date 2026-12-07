package security

import "testing"

func TestPersonalDataCipherBindsCiphertextToField(t *testing.T) {
	cipher, err := NewPersonalDataCipher("0123456789abcdef0123456789abcdef")
	if err != nil {
		t.Fatal(err)
	}
	encrypted, err := cipher.Encrypt("full_name", "Person Example")
	if err != nil {
		t.Fatal(err)
	}
	decrypted, err := cipher.Decrypt("full_name", encrypted)
	if err != nil {
		t.Fatal(err)
	}
	if decrypted != "Person Example" {
		t.Fatalf("decrypted value = %q", decrypted)
	}
	if _, err := cipher.Decrypt("course", encrypted); err == nil {
		t.Fatal("ciphertext must not decrypt under a different field")
	}
}
