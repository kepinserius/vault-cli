package cmd

import (
	"fmt"
	"sort"
	"strings"
	"text/tabwriter"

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
			ui.ExitWithError("Failed to get store path: %v", err)
		}

		// Load store
		store, err := storage.LoadStore(storePath)
		if err != nil {
			ui.ExitWithError("Failed to load store: %v", err)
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

		// Create tabwriter for aligned output
		w := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "NAME\tDESCRIPTION\tTAGS\tCREATED\tUPDATED")

		// Print each secret
		for _, name := range names {
			secret, _ := store.GetSecret(name)
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n",
				name,
				secret.Description,
				strings.Join(secret.Tags, ", "),
				secret.CreatedAt,
				secret.UpdatedAt,
			)
		}

		// Flush tabwriter
		w.Flush()

		// Print summary
		if filterTag != "" {
			ui.PrintInfo("\nFound %d secrets with tag '%s'", len(names), filterTag)
		} else {
			ui.PrintInfo("\nTotal secrets: %d", len(names))
		}
	},
}

func init() {
	RootCmd.AddCommand(listCmd)
	listCmd.Flags().StringVar(&filterTag, "tag", "", "Filter secrets by tag")
}