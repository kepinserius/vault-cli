package storage

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestStore(t *testing.T) {
	// Create temporary file for testing
	tmpDir, err := os.MkdirTemp("", "vault-test")
	assert.NoError(t, err)
	defer os.RemoveAll(tmpDir)

	testFile := filepath.Join(tmpDir, "vault-test.json")

	// Create salt
	salt := []byte("0123456789abcdef")

	// Create new store
	store := NewStore(salt, testFile)
	assert.NotNil(t, store)
	assert.Equal(t, salt, store.Salt)
	assert.Empty(t, store.Secrets)

	// Add a secret
	store.AddSecret("test-key", "encrypted-value", "Test description", []string{"test", "example"})
	assert.Len(t, store.Secrets, 1)

	// Save store
	err = store.Save()
	assert.NoError(t, err)

	// Load store
	loadedStore, err := LoadStore(testFile)
	assert.NoError(t, err)
	assert.Equal(t, store.Salt, loadedStore.Salt)
	assert.Equal(t, store.Secrets, loadedStore.Secrets)

	// Get secret
	secret, exists := loadedStore.GetSecret("test-key")
	assert.True(t, exists)
	assert.Equal(t, "encrypted-value", secret.Value)
	assert.Equal(t, "Test description", secret.Description)
	assert.Equal(t, []string{"test", "example"}, secret.Tags)

	// List secrets
	names := loadedStore.ListSecrets()
	assert.Len(t, names, 1)
	assert.Equal(t, "test-key", names[0])

	// List by tag
	namesByTag := loadedStore.ListSecretsByTag("test")
	assert.Len(t, namesByTag, 1)
	assert.Equal(t, "test-key", namesByTag[0])

	// Remove secret
	removed := loadedStore.RemoveSecret("test-key")
	assert.True(t, removed)
	assert.Empty(t, loadedStore.Secrets)

	// Save empty store
	err = loadedStore.Save()
	assert.NoError(t, err)
}

func TestNonExistentStore(t *testing.T) {
	// Try to load non-existent store
	_, err := LoadStore("non-existent-file.json")
	assert.Error(t, err)
}