package cmd

import (
	"fmt"

	"github.com/kepinserius/vault-cli/internal/crypto"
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
	Run: func(cmd *cobra.Command, args []string) {
		name := args[0]

		// Get store path
		storePath, err := storage.GetStorePath(configFile)
		if err != nil {
			ui.ExitWithError("Failed to get store path", err)
		}

		// Load store
		store, err := storage.LoadStore(storePath)
		if err != nil {
			ui.ExitWithError("Failed to load store", err)
		}

		// Check if secret exists
		secret, exists := store.GetSecret(name)
		if !exists {
			ui.ExitWithError("Secret not found", fmt.Errorf("no secret with name '%s' exists", name))
		}

		// Get master password
		var password string
		kr := keyring.NewKeyring("vault-cli")

		// Try to get password from keyring
		if kr.IsAvailable() {
			hasPassword, err := kr.HasPassword()
			if err == nil && hasPassword {
				password, err = kr.GetPassword()
				if err != nil {
					ui.PrintWarning("Failed to get password from keyring, falling back to prompt")
					password, err = ui.PromptPassword("Enter master password: ")
					if err != nil {
						ui.ExitWithError("Failed to get password", err)
					}
				}
			} else {
				password, err = ui.PromptPassword("Enter master password: ")
				if err != nil {
					ui.ExitWithError("Failed to get password", err)
				}
			}
		} else {
			password, err = ui.PromptPassword("Enter master password: ")
			if err != nil {
				ui.ExitWithError("Failed to get password", err)
			}
		}

		// Create encryptor
		encryptor := crypto.NewEncryptor()

		// Decrypt secret
		decrypted, err := encryptor.DecryptWithPassword(secret.Value, password, store.Salt)
		if err != nil {
			ui.ExitWithError("Failed to decrypt secret", err)
		}

		// Display secret metadata
		ui.PrintInfo(fmt.Sprintf("Name: %s", secret.Name))
		ui.PrintInfo(fmt.Sprintf("Description: %s", secret.Description))
		ui.PrintInfo(fmt.Sprintf("Tags: %s", secret.Tags))
		ui.PrintInfo(fmt.Sprintf("Created: %s", secret.Created))
		ui.PrintInfo(fmt.Sprintf("Updated: %s", secret.Updated))

		// Display secret value if requested
		if showValue {
			ui.PrintSuccess(fmt.Sprintf("Value: %s", string(decrypted)))
		}

		// Output as shell export command if requested
		if exportShell {
			fmt.Printf("export %s='%s'\n", name, string(decrypted))
		}

		// TODO: Add clipboard functionality
	},
}

func init() {
	rootCmd.AddCommand(getCmd)
	getCmd.Flags().BoolVarP(&showValue, "show", "s", false, "Show the secret value")
	getCmd.Flags().BoolVarP(&exportShell, "export-shell", "e", false, "Output as shell export command")
}