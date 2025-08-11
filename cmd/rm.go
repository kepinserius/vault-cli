package cmd

import (
	"fmt"

    "github.com/kepinserius/vault-cli/internal/audit"
	"github.com/kepinserius/vault-cli/internal/storage"
	"github.com/kepinserius/vault-cli/pkg/ui"
	"github.com/spf13/cobra"
)

var (
	yes bool
)

// rmCmd represents the rm command
var rmCmd = &cobra.Command{
	Use:   "rm <name>",
	Short: "Remove a secret from the vault",
	Long: `Remove a secret from the vault. This will permanently delete the secret.

Example:
  vault-cli rm api-key
  vault-cli rm db-password --yes`,
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		name := args[0]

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

		// Check if secret exists
		_, exists := store.GetSecret(name)
		if !exists {
			ui.ExitWithError("Secret '%s' not found", name)
		}

		// Confirm deletion
		if !yes {
			if !ui.Confirm(fmt.Sprintf("Are you sure you want to delete secret '%s'?", name), false) {
				ui.PrintInfo("Deletion cancelled")
				return
			}
		}

		// Remove secret
		store.RemoveSecret(name)

		// Save store
		if err := store.Save(); err != nil {
			ui.ExitWithError("Failed to save store: %v", err)
		}

        ui.PrintSuccess("%s Secret '%s' removed successfully", ui.SuccessColor.Sprintf("%s", "✔"), name)

        // Audit
        logAudit(audit.EventRemove, name, "")
	},
}

func init() {
	RootCmd.AddCommand(rmCmd)
	rmCmd.Flags().BoolVar(&yes, "yes", false, "Skip confirmation prompt")
}