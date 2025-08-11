package cmd

import (
    "fmt"
    "sort"
    "time"

    "github.com/kepinserius/vault-cli/internal/audit"
    "github.com/kepinserius/vault-cli/internal/storage"
    "github.com/kepinserius/vault-cli/pkg/ui"
    "github.com/spf13/cobra"
)

var (
	filterTag string
)

// listCmd represents the list command
var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all secrets in the vault",
	Long: `List all secrets in the vault. This command shows the names and metadata of all secrets,
but not their values. You can filter the list by tag.`,
    Run: func(cmd *cobra.Command, args []string) {
        // Get store path
        storePath, err := storage.GetDefaultStorePath()
        if err != nil {
            ui.PrintError("Failed to get store path: %v", err)
            return
        }

        // Load store
        store, err := storage.LoadStore(storePath)
        if err != nil {
            ui.PrintError("Failed to load store: %v", err)
            return
        }

        // Get secret names
        var names []string
        if filterTag != "" {
            names = store.ListSecretsByTag(filterTag)
            if len(names) == 0 {
                ui.PrintInfo("No secrets found with tag '%s'", filterTag)
                return
            }
        } else {
            names = store.ListSecrets()
            if len(names) == 0 {
                ui.PrintInfo("No secrets found in vault")
                return
            }
        }

        // Sort names alphabetically
        sort.Strings(names)

        // Render table using UI helper
        rows := make([][]string, 0, len(names))
        for _, name := range names {
            secret, _ := store.GetSecret(name)
            rows = append(rows, []string{
                ui.Highlight(name),
                secret.Description,
                ui.FormatTags(secret.Tags),
                secret.Created.Format(time.RFC3339),
                secret.Updated.Format(time.RFC3339),
            })
        }
        ui.RenderTable(cmd.OutOrStdout(), []string{"NAME", "DESCRIPTION", "TAGS", "CREATED", "UPDATED"}, rows)

        // Print summary
        if filterTag != "" {
            ui.PrintInfo("\nFound %d secrets with tag '%s'", len(names), filterTag)
        } else {
            ui.PrintInfo("\nTotal secrets: %d", len(names))
        }

        // Audit
        logAudit(audit.EventList, "", fmt.Sprintf("count=%d,tag=%s", len(names), filterTag))
    },
}

func init() {
	RootCmd.AddCommand(listCmd)
	listCmd.Flags().StringVar(&filterTag, "tag", "", "Filter secrets by tag")
}