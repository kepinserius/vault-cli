package cmd

import (
    "fmt"
    "os"
    "path/filepath"

    "github.com/kepinserius/vault-cli/internal/audit"
    "github.com/kepinserius/vault-cli/pkg/ui"
    "github.com/spf13/cobra"
    "github.com/spf13/viper"
)

var (
	cfgFile     string
	verbose     bool
    auditEnabled bool
    auditFile    string
    noColor      bool
	RootCmd     = &cobra.Command{
		Use:   "vault-cli",
		Short: "A secure CLI tool for managing secrets and API keys",
		Long: `Vault CLI is a secure command-line tool for developers to store, retrieve, 
	and manage API keys and secrets. It uses strong encryption (AES-256-GCM) with 
	Argon2id key derivation to protect your sensitive data.`,
	}
)

// Required flags for backup/restore will be defined in respective command files

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() error {
	return RootCmd.Execute()
}

func init() {
	cobra.OnInitialize(initConfig)

	// Global flags
	RootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.config/vault-cli/config.yaml)")
	RootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "enable verbose output")
    // Audit flags
    RootCmd.PersistentFlags().BoolVar(&auditEnabled, "audit", false, "enable audit logging")
    RootCmd.PersistentFlags().StringVar(&auditFile, "audit-file", "", "audit log file path (default is $HOME/.config/vault-cli/audit.log)")
    // Color control
    RootCmd.PersistentFlags().BoolVar(&noColor, "no-color", false, "disable colored output")
}

// initConfig reads in config file and ENV variables if set
func initConfig() {
	if cfgFile != "" {
		// Use config file from the flag
		viper.SetConfigFile(cfgFile)
	} else {
		// Find home directory
		home, err := os.UserHomeDir()
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		// Search config in .config/vault-cli directory with name "config.yaml"
		configDir := filepath.Join(home, ".config", "vault-cli")
		viper.AddConfigPath(configDir)
		viper.SetConfigType("yaml")
		viper.SetConfigName("config")

		// Create config directory if it doesn't exist
		if _, err := os.Stat(configDir); os.IsNotExist(err) {
			os.MkdirAll(configDir, 0700)
		}
	}

	// Read in environment variables that match
	viper.AutomaticEnv()

	// If a config file is found, read it in
	if err := viper.ReadInConfig(); err == nil && verbose {
		fmt.Println("Using config file:", viper.ConfigFileUsed())
	}

    // Apply color setting
    ui.SetColorEnabled(!noColor)
}

// Backup/Restore command registration happens here to keep root minimal.

// logAudit logs an audit event when audit is enabled. Safe to call from any command.
func logAudit(eventType audit.EventType, resource, details string) {
    if !auditEnabled {
        return
    }
    // Determine log file path
    filePath := auditFile
    if filePath == "" {
        var err error
        filePath, err = audit.GetDefaultAuditLogPath()
        if err != nil {
            // Do not interrupt command flow due to audit errors
            if verbose {
                fmt.Println("Audit disabled due to path error:", err)
            }
            return
        }
    }
    logger, err := audit.NewLogger(filePath, true)
    if err != nil {
        if verbose {
            fmt.Println("Failed to init audit logger:", err)
        }
        return
    }
    if err := logger.Log(eventType, resource, details); err != nil && verbose {
        fmt.Println("Failed to write audit log:", err)
    }
}