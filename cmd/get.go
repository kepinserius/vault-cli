package cmd

import (
    "fmt"
    "strings"
    "time"

    "github.com/kepinserius/vault-cli/internal/audit"
    "github.com/kepinserius/vault-cli/internal/crypto"
    "github.com/kepinserius/vault-cli/internal/keyring"
    "github.com/kepinserius/vault-cli/internal/storage"
    "github.com/kepinserius/vault-cli/pkg/ui"
    "github.com/spf13/cobra"
)

var (
	showValue   bool
	exportShell bool
)

// getCmd represents the get command
var getCmd = &cobra.Command{
	Use:   "get <name>",
	Short: "Get a secret from the vault",
	Long: `Retrieve a secret from the vault by its name.

By default, the secret value is not displayed. Use the --show flag to display the value.
Use the --export-shell flag to output the secret as a shell export command.`,
	Args: cobra.ExactArgs(1),
    RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]

        // Get store path
        storePath, err := storage.GetDefaultStorePath()
        if err != nil {
            return fmt.Errorf("failed to get store path: %w", err)
        }

		// Load store
		store, err := storage.LoadStore(storePath)
		if err != nil {
			return fmt.Errorf("failed to load store: %w", err)
		}

		// Get master password
		kr := keyring.NewKeyringManager()
		password, err := kr.GetPassword()
		if err != nil {
			// If not in keyring, prompt for password
            password, err = ui.ReadPassword("Enter master password: ")
			if err != nil {
				return fmt.Errorf("failed to get password: %w", err)
			}
		}

        // Get secret
		secret, exists := store.GetSecret(name)
		if !exists {
			return fmt.Errorf("secret '%s' not found", name)
		}

        // Decrypt secret value
        encryptor := crypto.NewEncryptor()
        decryptedBytes, err := encryptor.DecryptWithPassword(secret.Value, password, store.Salt)
        if err != nil {
            return fmt.Errorf("failed to decrypt secret: %w", err)
        }
        decryptedValue := string(decryptedBytes)

        // Print secret details
        ui.PrintSection("Secret Detail")
        fmt.Printf("%s: %s\n", ui.Highlight("Name"), name)
        if exportShell {
            escaped := strings.ReplaceAll(decryptedValue, "\"", "\\\"")
            fmt.Printf("export %s=\"%s\"\n", name, escaped)
            return nil
        }
        if showValue {
            fmt.Printf("%s: %s\n", ui.Highlight("Value"), decryptedValue)
        } else {
            fmt.Printf("%s: %s\n", ui.Highlight("Value"), ui.MaskValue())
        }
        if secret.Description != "" {
            fmt.Printf("%s: %s\n", ui.Highlight("Description"), secret.Description)
        }
        if len(secret.Tags) > 0 {
            fmt.Printf("%s: %s\n", ui.Highlight("Tags"), ui.FormatTags(secret.Tags))
        }
        fmt.Printf("%s: %s\n", ui.Highlight("Created"), secret.Created.Format(time.RFC3339))
        fmt.Printf("%s: %s\n", ui.Highlight("Updated"), secret.Updated.Format(time.RFC3339))
        // Audit
        logAudit(audit.EventGet, name, "show="+fmt.Sprint(showValue)+",exportShell="+fmt.Sprint(exportShell))

		return nil
	},
}

func init() {
    RootCmd.AddCommand(getCmd)
    getCmd.Flags().BoolVar(&showValue, "show", false, "Display the secret value")
    getCmd.Flags().BoolVar(&exportShell, "export-shell", false, "Output as a shell export command")
}
