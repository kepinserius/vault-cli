package audit

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// EventType represents the type of audit event
type EventType string

const (
	// EventInit represents vault initialization
	EventInit EventType = "init"
	// EventAdd represents adding a secret
	EventAdd EventType = "add"
	// EventGet represents retrieving a secret
	EventGet EventType = "get"
	// EventList represents listing secrets
	EventList EventType = "list"
	// EventRemove represents removing a secret
	EventRemove EventType = "remove"
	// EventExport represents exporting secrets
	EventExport EventType = "export"
	// EventBackup represents backing up the vault
	EventBackup EventType = "backup"
	// EventRestore represents restoring the vault
	EventRestore EventType = "restore"
)

// Event represents an audit event
type Event struct {
	Timestamp time.Time `json:"timestamp"`
	Type      EventType `json:"type"`
	User      string    `json:"user"`
	Resource  string    `json:"resource,omitempty"`
	Details   string    `json:"details,omitempty"`
}

// Logger handles audit logging
type Logger struct {
	FilePath string
	Enabled  bool
}

// NewLogger creates a new audit logger
func NewLogger(filePath string, enabled bool) (*Logger, error) {
	// Create directory if it doesn't exist
	if enabled {
		dir := filepath.Dir(filePath)
		if err := os.MkdirAll(dir, 0700); err != nil {
			return nil, fmt.Errorf("failed to create directory: %w", err)
		}

		// Check if file exists, create if not
		if _, err := os.Stat(filePath); os.IsNotExist(err) {
			file, err := os.Create(filePath)
			if err != nil {
				return nil, fmt.Errorf("failed to create audit log file: %w", err)
			}
			file.Close()
		}
	}

	return &Logger{
		FilePath: filePath,
		Enabled:  enabled,
	}, nil
}

// Log logs an audit event
func (l *Logger) Log(eventType EventType, resource, details string) error {
	if !l.Enabled {
		return nil
	}

	// Create event
	event := Event{
		Timestamp: time.Now().UTC(),
		Type:      eventType,
		User:      getCurrentUser(),
		Resource:  resource,
		Details:   details,
	}

	// Marshal to JSON
	data, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal event: %w", err)
	}

	// Append to file
	file, err := os.OpenFile(l.FilePath, os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return fmt.Errorf("failed to open audit log file: %w", err)
	}
	defer file.Close()

	if _, err := file.Write(append(data, '\n')); err != nil {
		return fmt.Errorf("failed to write to audit log file: %w", err)
	}

	return nil
}

// getCurrentUser gets the current user
func getCurrentUser() string {
	// In a real implementation, we would get the current OS user
	// For now, just return a placeholder
	return "current-user"
}

// GetDefaultAuditLogPath returns the default path for the audit log file
func GetDefaultAuditLogPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get home directory: %w", err)
	}

	return filepath.Join(home, ".config", "vault-cli", "audit.log"), nil
}