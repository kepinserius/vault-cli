package cmd

import (
	"fmt"
	"strings"

    "github.com/kepinserius/vault-cli/internal/audit"
	"github.com/kepinserius/vault-cli/internal/crypto"
	"github.com/kepinserius/vault-cli/internal/keyring"
	"github.com/kepinserius/vault-cli/internal/storage"
	"github.com/kepinserius/vault-cli/pkg/ui"
	"github.com/spf13/cobra"
)

var (
	description string
	tags        string
	value       string
)

// addCmd represents the add command
var addCmd = &cobra.Command{
	Use:   "add <name>",
	Short: "Add a secret to the vault",
	Long: `Add a secret to the vault. The secret will be encrypted with the master password.

Example:
  vault-cli add api-key --value="my-secret-key" --description="API key for service X" --tags="api,service-x"
  vault-cli add db-password --description="Database password" --tags="database,prod"`,
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		name := args[0]

		// Validate secret name
		if err := ui.ValidateSecretName(name); err != nil {
			ui.ExitWithError("Invalid secret name: %v", err)
		}

		// Get store path
		storePath, err := storage.GetDefaultStorePath()
		if err != nil {
			ui.ExitWithError("Failed to get store path: %v", err)
		}

		// Load store
		store, err := storage.LoadStore(storePath)
		if err != nil {
			ui.ExitWithError("Failed to load store: %v\nHave you initialized the vault with 'vault-cli init'?", err)
		}

		// Get master password
		password, err := getMasterPassword()
		if err != nil {
			ui.ExitWithError("Failed to get master password: %v", err)
		}

		// If value not provided, prompt for it
		if value == "" {
			var err error
			value, err = ui.ReadPassword("Enter secret value: ")
			if err != nil {
				ui.ExitWithError("Failed to read secret value: %v", err)
			}
		}

		// If description not provided, prompt for it
		if description == "" {
			description = ui.Input("Enter description (optional): ", "")
		}

		// Parse tags
		tagList := []string{}
		if tags != "" {
			tagList = strings.Split(tags, ",")
			// Trim whitespace from tags
			for i, tag := range tagList {
				tagList[i] = strings.TrimSpace(tag)
			}
		}

		// Create encryptor
		encryptor := crypto.NewEncryptor()

		// Encrypt secret
		encryptedValue, err := encryptor.EncryptWithPassword([]byte(value), password, store.Salt)
		if err != nil {
			ui.ExitWithError("Failed to encrypt secret: %v", err)
		}

		// Add secret to store
		store.AddSecret(name, encryptedValue, description, tagList)

		// Save store
		if err := store.Save(); err != nil {
			ui.ExitWithError("Failed to save store: %v", err)
		}

        ui.PrintSuccess("%s Secret '%s' added successfully", ui.SuccessColor.Sprintf("%s", "✔"), name)

        // Audit
        logAudit(audit.EventAdd, name, fmt.Sprintf("tags=%v", tagList))
	},
}

// getMasterPassword gets the master password from keyring or prompts the user
func getMasterPassword() (string, error) {
	// Try to get password from keyring
	kr := keyring.NewKeyringManager()
	if kr.IsAvailable() && kr.HasStoredPassword() {
		password, err := kr.GetPassword()
		if err == nil {
			return password, nil
		}
		// If keyring fails, fall back to prompt
		ui.PrintWarning("Failed to get password from keyring: %v", err)
	}

	// Prompt for password
	password, err := ui.ReadPassword("Enter master password: ")
	if err != nil {
		return "", fmt.Errorf("failed to read password: %w", err)
	}

	return password, nil
}

func init() {
	RootCmd.AddCommand(addCmd)
	addCmd.Flags().StringVar(&description, "description", "", "Description of the secret")
	addCmd.Flags().StringVar(&tags, "tags", "", "Comma-separated list of tags")
	addCmd.Flags().StringVar(&value, "value", "", "Secret value (if not provided, will prompt)")
}