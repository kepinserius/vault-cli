package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

    "github.com/kepinserius/vault-cli/internal/audit"
	"github.com/kepinserius/vault-cli/internal/crypto"
	"github.com/kepinserius/vault-cli/internal/storage"
	"github.com/kepinserius/vault-cli/pkg/ui"
	"github.com/spf13/cobra"
)

var (
	outputFile string
	format     string
	exportTag  string
)

// exportCmd represents the export command
var exportCmd = &cobra.Command{
	Use:   "export",
	Short: "Export secrets to a file",
	Long: `Export secrets to a file in .env or JSON format.

Example:
  vault-cli export --output=.env --format=env
  vault-cli export --output=secrets.json --format=json
  vault-cli export --output=api-keys.env --format=env --tag=api`,
	Run: func(cmd *cobra.Command, args []string) {
		// Validate format
		if format != "env" && format != "json" {
			ui.ExitWithError("Invalid format: %s. Must be 'env' or 'json'", format)
		}

		// Get store path
		storePath, err := storage.GetDefaultStorePath()
		if err != nil {
			ui.ExitWithError("Failed to get store path: %v", err)
		}

		// Load store
		store, err := storage.LoadStore(storePath)
		if err != nil {
			ui.ExitWithError("Failed to load store: %v", err)
		}

		// Get master password
		password, err := getMasterPassword()
		if err != nil {
			ui.ExitWithError("Failed to get master password: %v", err)
		}

		// Get secret names
		var names []string
		if exportTag != "" {
			names = store.ListSecretsByTag(exportTag)
			if len(names) == 0 {
				ui.ExitWithError("No secrets found with tag '%s'", exportTag)
			}
		} else {
			names = store.ListSecrets()
			if len(names) == 0 {
				ui.ExitWithError("No secrets found in vault")
			}
		}

		// Sort names alphabetically
		sort.Strings(names)

		// Create encryptor
		encryptor := crypto.NewEncryptor()

		// Decrypt secrets
		decryptedSecrets := make(map[string]string)
		for _, name := range names {
			secret, _ := store.GetSecret(name)
			decryptedBytes, err := encryptor.DecryptWithPassword(secret.Value, password, store.Salt)
			if err != nil {
				ui.ExitWithError("Failed to decrypt secret '%s': %v", name, err)
			}
			decryptedSecrets[name] = string(decryptedBytes)
		}

		// Export to file
		if err := exportToFile(decryptedSecrets, outputFile, format); err != nil {
			ui.ExitWithError("Failed to export secrets: %v", err)
		}

        ui.PrintSuccess("%s Exported %d secrets to %s", ui.SuccessColor.Sprintf("%s", "✔"), len(names), outputFile)

        // Audit
        logAudit(audit.EventExport, outputFile, fmt.Sprintf("format=%s,tag=%s,count=%d", format, exportTag, len(names)))
	},
}

// exportToFile exports secrets to a file in the specified format
func exportToFile(secrets map[string]string, outputFile, format string) error {
	// Create directory if it doesn't exist
	dir := filepath.Dir(outputFile)
	if dir != "." {
		if err := os.MkdirAll(dir, 0700); err != nil {
			return fmt.Errorf("failed to create directory: %w", err)
		}
	}

	// Create file
	file, err := os.Create(outputFile)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	// Export in specified format
	switch format {
	case "env":
		// Write .env format
		for name, value := range secrets {
			// Escape special characters
			escapedValue := strings.ReplaceAll(value, "\"", "\\\"")
			// Write line
			_, err := fmt.Fprintf(file, "%s=\"%s\"\n", name, escapedValue)
			if err != nil {
				return fmt.Errorf("failed to write to file: %w", err)
			}
		}

	case "json":
		// Write JSON format
		encoder := json.NewEncoder(file)
		encoder.SetIndent("", "  ")
		if err := encoder.Encode(secrets); err != nil {
			return fmt.Errorf("failed to encode JSON: %w", err)
		}

	default:
		return fmt.Errorf("unsupported format: %s", format)
	}

	return nil
}

func init() {
	RootCmd.AddCommand(exportCmd)
	exportCmd.Flags().StringVar(&outputFile, "output", ".env", "Output file path")
	exportCmd.Flags().StringVar(&format, "format", "env", "Output format (env or json)")
	exportCmd.Flags().StringVar(&exportTag, "tag", "", "Export only secrets with this tag")
}