package cmd

import (
    "os"
    "path/filepath"

    "github.com/kepinserius/vault-cli/internal/audit"
    "github.com/kepinserius/vault-cli/internal/backup"
    "github.com/kepinserius/vault-cli/internal/storage"
    "github.com/kepinserius/vault-cli/pkg/ui"
    "github.com/spf13/cobra"
)

var (
	restoreBucket string
	restoreRegion string
	restoreKey    string
)

// restoreCmd downloads the vault file from S3
var restoreCmd = &cobra.Command{
	Use:   "restore",
	Short: "Restore the vault file from S3",
	Long:  `Download the encrypted vault file from an S3 bucket and overwrite local vault file.`,
	Run: func(cmd *cobra.Command, args []string) {
		// Resolve vault path
		storePath, err := storage.GetDefaultStorePath()
		if err != nil {
			ui.ExitWithError("Failed to get store path: %v", err)
		}

		// Ensure directory exists
		dir := filepath.Dir(storePath)
		if err := os.MkdirAll(dir, 0700); err != nil {
			ui.ExitWithError("Failed to create directory: %v", err)
		}

		client, err := backup.NewS3Client(restoreBucket, restoreRegion)
		if err != nil {
			ui.ExitWithError("Failed to init S3 client: %v", err)
		}

		if err := client.RestoreFile(restoreKey, storePath); err != nil {
			ui.ExitWithError("Restore failed: %v", err)
		}

        ui.PrintSuccess("%s Restored vault from s3://%s/%s", ui.SuccessColor.Sprintf("%s", "✔"), restoreBucket, restoreKey)
		logAudit(audit.EventRestore, restoreBucket+"/"+restoreKey, "")
	},
}

func init() {
	RootCmd.AddCommand(restoreCmd)
	restoreCmd.Flags().StringVar(&restoreBucket, "bucket", "", "S3 bucket name (required)")
	restoreCmd.Flags().StringVar(&restoreRegion, "region", "", "AWS region (required)")
	restoreCmd.Flags().StringVar(&restoreKey, "key", "", "S3 object key (required)")
	restoreCmd.MarkFlagRequired("bucket")
	restoreCmd.MarkFlagRequired("region")
	restoreCmd.MarkFlagRequired("key")
}
