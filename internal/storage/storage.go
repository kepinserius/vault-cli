package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// Secret represents a stored secret with metadata
type Secret struct {
	Name        string    `json:"name"`        // Name of the secret
	Value       string    `json:"value"`       // Encrypted secret value
	Description string    `json:"description"` // Optional description
	Tags        []string  `json:"tags"`        // Optional tags for filtering
	Created     time.Time `json:"created_at"`  // Creation timestamp
	Updated     time.Time `json:"updated_at"`  // Last update timestamp
}

// Store represents the encrypted storage for secrets
type Store struct {
	Salt     []byte            `json:"salt"`    // Salt for key derivation
	Secrets  map[string]Secret `json:"secrets"` // Map of secret name to Secret
	FilePath string            `json:"-"`       // Path to the storage file (not stored)
}

// NewStore creates a new empty store with the given salt
func NewStore(salt []byte, filePath string) *Store {
	return &Store{
		Salt:     salt,
		Secrets:  make(map[string]Secret),
		FilePath: filePath,
	}
}

// LoadStore loads an existing store from the file system
func LoadStore(filePath string) (*Store, error) {
	// Check if file exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return nil, fmt.Errorf("store file does not exist: %s", filePath)
	}

	// Read file
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read store file: %w", err)
	}

	// Unmarshal JSON
	var store Store
	if err := json.Unmarshal(data, &store); err != nil {
		return nil, fmt.Errorf("failed to parse store file: %w", err)
	}

	// Set file path (not stored in JSON)
	store.FilePath = filePath

	return &store, nil
}

// Save persists the store to the file system
func (s *Store) Save() error {
	// Create directory if it doesn't exist
	dir := filepath.Dir(s.FilePath)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	// Marshal to JSON
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal store: %w", err)
	}

	// Write to file with secure permissions
	if err := os.WriteFile(s.FilePath, data, 0600); err != nil {
		return fmt.Errorf("failed to write store file: %w", err)
	}

	return nil
}

// AddSecret adds or updates a secret in the store
func (s *Store) AddSecret(name string, value string, description string, tags []string) {
	now := time.Now().UTC()

	// Check if secret already exists to preserve created time
	created := now
	if existing, exists := s.Secrets[name]; exists {
		created = existing.Created
	}

	s.Secrets[name] = Secret{
		Name:        name,
		Value:       value,
		Description: description,
		Tags:        tags,
		Created:     created,
		Updated:     now,
	}
}

// GetSecret retrieves a secret by name
func (s *Store) GetSecret(name string) (Secret, bool) {
	secret, exists := s.Secrets[name]
	return secret, exists
}

// RemoveSecret removes a secret from the store
func (s *Store) RemoveSecret(name string) bool {
	_, exists := s.Secrets[name]
	if exists {
		delete(s.Secrets, name)
	}
	return exists
}

// ListSecrets returns all secret names
func (s *Store) ListSecrets() []string {
	names := make([]string, 0, len(s.Secrets))
	for name := range s.Secrets {
		names = append(names, name)
	}
	return names
}

// ListSecretsByTag returns secret names filtered by tag
func (s *Store) ListSecretsByTag(tag string) []string {
	names := make([]string, 0)
	for name, secret := range s.Secrets {
		for _, t := range secret.Tags {
			if t == tag {
				names = append(names, name)
				break
			}
		}
	}
	return names
}

// GetDefaultStorePath returns the default path for the store file
func GetDefaultStorePath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get home directory: %w", err)
	}

	return filepath.Join(home, ".config", "vault-cli", "vault.json"), nil
}
