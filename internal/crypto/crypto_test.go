package crypto

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEncryptionDecryption(t *testing.T) {
	// Create encryptor
	encryptor := NewEncryptor()

	// Generate salt
	salt, err := encryptor.GenerateSalt()
	assert.NoError(t, err)
	assert.Len(t, salt, SaltSize)

	// Test data
	password := "test-password"
	plaintext := []byte("This is a secret message")

	// Encrypt
	ciphertext, err := encryptor.EncryptWithPassword(plaintext, password, salt)
	assert.NoError(t, err)
	assert.NotEmpty(t, ciphertext)

	// Decrypt
	decrypted, err := encryptor.DecryptWithPassword(ciphertext, password, salt)
	assert.NoError(t, err)
	assert.Equal(t, plaintext, decrypted)

	// Test wrong password
	_, err = encryptor.DecryptWithPassword(ciphertext, "wrong-password", salt)
	assert.Error(t, err)
}

func TestDeriveKey(t *testing.T) {
	// Create encryptor
	encryptor := NewEncryptor()

	// Generate salt
	salt, err := encryptor.GenerateSalt()
	assert.NoError(t, err)

	// Derive key
	key := encryptor.DeriveKey("test-password", salt)
	assert.Len(t, key, int(encryptor.ArgonParams.KeyLen))

	// Same password and salt should produce the same key
	key2 := encryptor.DeriveKey("test-password", salt)
	assert.Equal(t, key, key2)

	// Different password should produce different key
	key3 := encryptor.DeriveKey("different-password", salt)
	assert.NotEqual(t, key, key3)

	// Different salt should produce different key
	salt2, _ := encryptor.GenerateSalt()
	key4 := encryptor.DeriveKey("test-password", salt2)
	assert.NotEqual(t, key, key4)
}