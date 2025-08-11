package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/kepinserius/vault-cli/internal/crypto"
	"github.com/kepinserius/vault-cli/internal/storage"
	"github.com/stretchr/testify/assert"
)

func TestIntegration(t *testing.T) {
	// Create temporary directory for testing
	tmpDir, err := os.MkdirTemp("", "vault-integration-test")
	assert.NoError(t, err)
	defer os.RemoveAll(tmpDir)

	// Set up test store
	testFile := filepath.Join(tmpDir, "vault-test.json")
	encryptor := crypto.NewEncryptor()
	salt, err := encryptor.GenerateSalt()
	assert.NoError(t, err)

	store := storage.NewStore(salt, testFile)

	// Test password
	testPassword := "test-password"

	// Test adding a secret
	testSecret := "test-secret-value"
	encryptedValue, err := encryptor.EncryptWithPassword([]byte(testSecret), testPassword, salt)
	assert.NoError(t, err)

	store.AddSecret("test-key", encryptedValue, "Test description", []string{"test", "example"})

	// Save store
	err = store.Save()
	assert.NoError(t, err)

	// Load store
	loadedStore, err := storage.LoadStore(testFile)
	assert.NoError(t, err)

	// Get secret
	secret, exists := loadedStore.GetSecret("test-key")
	assert.True(t, exists)

	// Decrypt secret
	decryptedBytes, err := encryptor.DecryptWithPassword(secret.Value, testPassword, loadedStore.Salt)
	assert.NoError(t, err)
	assert.Equal(t, testSecret, string(decryptedBytes))

	// Test wrong password
	_, err = encryptor.DecryptWithPassword(secret.Value, "wrong-password", loadedStore.Salt)
	assert.Error(t, err)
}