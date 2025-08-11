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
	backupBucket string
	backupRegion string
	backupPrefix string
)

// backupCmd uploads the vault file to S3
var backupCmd = &cobra.Command{
	Use:   "backup",
	Short: "Backup the vault file to S3",
	Long:  `Upload the encrypted vault file to an S3 bucket.`,
	Run: func(cmd *cobra.Command, args []string) {
		// Resolve vault path
		storePath, err := storage.GetDefaultStorePath()
		if err != nil {
			ui.ExitWithError("Failed to get store path: %v", err)
		}

		// Ensure file exists
		if _, err := os.Stat(storePath); err != nil {
			ui.ExitWithError("Vault file not found at %s", storePath)
		}

		// Default prefix: filename
		if backupPrefix == "" {
			backupPrefix = filepath.Base(storePath)
		}

		client, err := backup.NewS3Client(backupBucket, backupRegion)
		if err != nil {
			ui.ExitWithError("Failed to init S3 client: %v", err)
		}

		if err := client.BackupFile(storePath, backupPrefix); err != nil {
			ui.ExitWithError("Backup failed: %v", err)
		}

        ui.PrintSuccess("%s Backed up vault to s3://%s/%s", ui.SuccessColor.Sprintf("%s", "✔"), backupBucket, backupPrefix)
		logAudit(audit.EventBackup, backupBucket+"/"+backupPrefix, "")
	},
}

func init() {
	RootCmd.AddCommand(backupCmd)
	backupCmd.Flags().StringVar(&backupBucket, "bucket", "", "S3 bucket name (required)")
	backupCmd.Flags().StringVar(&backupRegion, "region", "", "AWS region (required)")
	backupCmd.Flags().StringVar(&backupPrefix, "key", "", "S3 object key (default: vault filename)")
	backupCmd.MarkFlagRequired("bucket")
	backupCmd.MarkFlagRequired("region")
}
