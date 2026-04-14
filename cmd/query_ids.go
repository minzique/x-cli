package cmd

import (
	"context"
	"fmt"

	"github.com/fatih/color"
	"github.com/paolo/x-cli/internal/api"
	"github.com/paolo/x-cli/internal/auth"
	"github.com/spf13/cobra"
)

var queryIDsCmd = &cobra.Command{
	Use:   "query-ids",
	Short: "Inspect or refresh X GraphQL query IDs",
}

var queryIDsShowCmd = &cobra.Command{
	Use:   "show",
	Short: "Show the current query IDs in use",
	RunE: func(cmd *cobra.Command, args []string) error {
		queryIDs := api.CurrentQueryIDs()
		for _, operationName := range api.SortedQueryIDOperations(queryIDs) {
			fmt.Printf("%s\t%s\n", operationName, queryIDs[operationName])
		}
		return nil
	},
}

var queryIDsRefreshCmd = &cobra.Command{
	Use:   "refresh",
	Short: "Refresh query IDs from X bundles and authenticated routes",
	RunE: func(cmd *cobra.Command, args []string) error {
		creds, _ := auth.Load()
		queryIDs, err := api.RefreshQueryIDs(context.Background(), creds)
		if err != nil {
			return err
		}
		cachePath, err := api.QueryIDCachePath()
		if err != nil {
			return err
		}
		color.Green("✓ Refreshed query IDs")
		fmt.Printf("  Cache:    %s\n", cachePath)
		fmt.Printf("  Updated:  %d operations\n", len(queryIDs))
		for _, operationName := range api.SortedQueryIDOperations(queryIDs) {
			fmt.Printf("  %s\t%s\n", operationName, queryIDs[operationName])
		}
		return nil
	},
}

func init() {
	queryIDsCmd.AddCommand(queryIDsShowCmd, queryIDsRefreshCmd)
	rootCmd.AddCommand(queryIDsCmd)
}
