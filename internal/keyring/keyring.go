package keyring

import (
	"errors"
	"fmt"

	"github.com/zalando/go-keyring"
)

const (
	ServiceName = "vault-cli"
	UserName    = "master-password"
)

// KeyringManager handles interactions with the OS keyring
type KeyringManager struct {
	ServiceName string
	UserName    string
}

// NewKeyringManager creates a new KeyringManager
func NewKeyringManager() *KeyringManager {
	return &KeyringManager{
		ServiceName: ServiceName,
		UserName:    UserName,
	}
}

// StorePassword stores the master password in the OS keyring
func (k *KeyringManager) StorePassword(password string) error {
	err := keyring.Set(k.ServiceName, k.UserName, password)
	if err != nil {
		return fmt.Errorf("failed to store password in keyring: %w", err)
	}
	return nil
}

// GetPassword retrieves the master password from the OS keyring
func (k *KeyringManager) GetPassword() (string, error) {
	password, err := keyring.Get(k.ServiceName, k.UserName)
	if err != nil {
		return "", fmt.Errorf("failed to get password from keyring: %w", err)
	}
	return password, nil
}

// DeletePassword removes the master password from the OS keyring
func (k *KeyringManager) DeletePassword() error {
	err := keyring.Delete(k.ServiceName, k.UserName)
	if err != nil {
		return fmt.Errorf("failed to delete password from keyring: %w", err)
	}
	return nil
}

// IsAvailable checks if the OS keyring is available
func (k *KeyringManager) IsAvailable() bool {
	// Try to set and get a test value
	testKey := "test-key"
	testValue := "test-value"

	err := keyring.Set(k.ServiceName, testKey, testValue)
	if err != nil {
		return false
	}

	value, err := keyring.Get(k.ServiceName, testKey)
	if err != nil || value != testValue {
		return false
	}

	// Clean up
	keyring.Delete(k.ServiceName, testKey)

	return true
}

// HasStoredPassword checks if a password is already stored
func (k *KeyringManager) HasStoredPassword() bool {
	_, err := keyring.Get(k.ServiceName, k.UserName)
	return err == nil
}

// ErrKeyringUnavailable is returned when the OS keyring is not available
var ErrKeyringUnavailable = errors.New("system keyring is not available")