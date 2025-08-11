package cmd

import (
    "fmt"
    "os"
    "path/filepath"

    "github.com/kepinserius/vault-cli/internal/audit"
    "github.com/kepinserius/vault-cli/internal/crypto"
    "github.com/kepinserius/vault-cli/internal/keyring"
    "github.com/kepinserius/vault-cli/internal/storage"
    "github.com/kepinserius/vault-cli/pkg/ui"
    "github.com/spf13/cobra"
)

var (
	useKeyring bool
	force      bool
)

// initCmd represents the init command
var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize the vault with a master password",
	Long: `Initialize the vault with a master password. This will create a new vault file
and set up encryption with a master password. The master password is used to encrypt
and decrypt all secrets stored in the vault.`,
	Run: func(cmd *cobra.Command, args []string) {
		// Get default store path
		storePath, err := storage.GetDefaultStorePath()
		if err != nil {
			ui.ExitWithError("Failed to get default store path: %v", err)
		}

		// Check if store already exists
		if _, err := os.Stat(storePath); err == nil && !force {
			ui.PrintWarning("Vault already exists at %s", storePath)
			if !ui.Confirm("Do you want to reinitialize the vault? This will delete all existing secrets.", false) {
				ui.PrintInfo("Initialization cancelled")
				return
			}
		}

		// Create directory if it doesn't exist
		dir := filepath.Dir(storePath)
		if err := os.MkdirAll(dir, 0700); err != nil {
			ui.ExitWithError("Failed to create directory: %v", err)
		}

		// Create encryptor
		encryptor := crypto.NewEncryptor()

		// Generate salt
		salt, err := encryptor.GenerateSalt()
		if err != nil {
			ui.ExitWithError("Failed to generate salt: %v", err)
		}

		// Create new store
		store := storage.NewStore(salt, storePath)

		// Get master password
		var password string
		if useKeyring {
			// Check if keyring is available
			kr := keyring.NewKeyringManager()
			if !kr.IsAvailable() {
				ui.ExitWithError("System keyring is not available")
			}

			// Check if password already exists in keyring
			if kr.HasStoredPassword() {
				if !ui.Confirm("Master password already exists in keyring. Overwrite?", false) {
					ui.PrintInfo("Using existing master password from keyring")
					var err error
					password, err = kr.GetPassword()
					if err != nil {
						ui.ExitWithError("Failed to get password from keyring: %v", err)
					}
				} else {
					password = promptForNewPassword()
					if err := kr.StorePassword(password); err != nil {
						ui.ExitWithError("Failed to store password in keyring: %v", err)
					}
				}
			} else {
				password = promptForNewPassword()
				if err := kr.StorePassword(password); err != nil {
					ui.ExitWithError("Failed to store password in keyring: %v", err)
				}
			}
		} else {
			password = promptForNewPassword()
		}

		// Save store
		if err := store.Save(); err != nil {
			ui.ExitWithError("Failed to save store: %v", err)
		}

        ui.PrintSuccess("%s Vault initialized successfully at %s", ui.SuccessColor.Sprintf("%s", "✔"), storePath)
		if useKeyring {
            ui.PrintInfo("%s Master password stored in system keyring", ui.InfoColor.Sprintf("%s", "ℹ"))
		} else {
            ui.PrintWarning("%s Remember your master password! It cannot be recovered if lost.", ui.WarnColor.Sprintf("%s", "⚠"))
		}

        // Audit
        logAudit(audit.EventInit, storePath, "useKeyring="+fmt.Sprint(useKeyring))
	},
}

func promptForNewPassword() string {
	// Prompt for master password
	password, err := ui.ReadPassword("Enter master password: ")
	if err != nil {
		ui.ExitWithError("Failed to read password: %v", err)
	}

	// Validate password
	if err := ui.ValidatePassword(password); err != nil {
		ui.ExitWithError("Invalid password: %v", err)
	}

	// Confirm password
	confirmPassword, err := ui.ReadPassword("Confirm master password: ")
	if err != nil {
		ui.ExitWithError("Failed to read password: %v", err)
	}

	// Check passwords match
	if password != confirmPassword {
		ui.ExitWithError("Passwords do not match")
	}

	return password
}

func init() {
	RootCmd.AddCommand(initCmd)
	initCmd.Flags().BoolVar(&useKeyring, "use-keyring", false, "Store master password in system keyring")
	initCmd.Flags().BoolVar(&force, "force", false, "Force reinitialization even if vault already exists")
}