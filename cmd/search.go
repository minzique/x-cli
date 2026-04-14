package cmd

import (
	"context"
	"fmt"
	"strings"

	"github.com/paolo/x-cli/internal/api"
	"github.com/paolo/x-cli/internal/models"
	"github.com/spf13/cobra"
)

var searchCount int
var searchCursor string
var searchType string
var searchAll bool
var searchMaxPages int
var searchJSONL bool
var searchOut string

var searchCmd = &cobra.Command{
	Use:   "search <query>",
	Short: "Search for tweets",
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		query := strings.Join(args, " ")

		product, ok := api.SearchProducts[searchType]
		if !ok {
			return fmt.Errorf("invalid search type: %s (use: top, latest, people, media)", searchType)
		}

		client, err := api.NewClient()
		if err != nil {
			return err
		}

		return runPaginatedTweets(paginatedTweetRunOptions{
			Command:  fmt.Sprintf("x-cli search \"%s\"", query),
			Source:   "search",
			Query:    query,
			Product:  product,
			Cursor:   searchCursor,
			Count:    searchCount,
			All:      searchAll,
			MaxPages: searchMaxPages,
			JSONL:    searchJSONL,
			OutPath:  searchOut,
			WaitIfNeeded: func() {
				if client.LastRateLimit != nil {
					client.LastRateLimit.WaitIfNeeded()
				}
			},
		}, func(cursor string) (page models.TimelinePage, rawJSON []byte, err error) {
			return client.Search(context.Background(), query, product, searchCount, cursor)
		})
	},
}

func init() {
	searchCmd.Flags().IntVar(&searchCount, "count", 20, "Number of results")
	searchCmd.Flags().StringVar(&searchCursor, "cursor", "", "Pagination cursor")
	searchCmd.Flags().StringVar(&searchType, "type", "top", "Search type: top, latest, people, media")
	searchCmd.Flags().BoolVar(&searchAll, "all", false, "Auto-paginate through all results")
	searchCmd.Flags().IntVar(&searchMaxPages, "max-pages", 10, "Max pages when using --all")
	searchCmd.Flags().BoolVar(&searchJSONL, "jsonl", false, "Emit normalized tweet records as JSON Lines")
	searchCmd.Flags().StringVar(&searchOut, "out", "", "Write JSON or JSONL output to a file")
	rootCmd.AddCommand(searchCmd)
}
