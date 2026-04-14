package cmd

import (
	"context"

	"github.com/paolo/x-cli/internal/api"
	"github.com/paolo/x-cli/internal/models"
	"github.com/spf13/cobra"
)

var bookmarksCount int
var bookmarksCursor string
var bookmarksAll bool
var bookmarksMaxPages int
var bookmarksJSONL bool
var bookmarksOut string

var bookmarksCmd = &cobra.Command{
	Use:   "bookmarks",
	Short: "View your bookmarks timeline",
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := api.NewClient()
		if err != nil {
			return err
		}
		return runPaginatedTweets(paginatedTweetRunOptions{
			Command:  "x-cli bookmarks",
			Source:   "bookmarks",
			Cursor:   bookmarksCursor,
			Count:    bookmarksCount,
			All:      bookmarksAll,
			MaxPages: bookmarksMaxPages,
			JSONL:    bookmarksJSONL,
			OutPath:  bookmarksOut,
			WaitIfNeeded: func() {
				if client.LastRateLimit != nil {
					client.LastRateLimit.WaitIfNeeded()
				}
			},
		}, func(cursor string) (page models.TimelinePage, rawJSON []byte, err error) {
			return client.GetBookmarks(context.Background(), bookmarksCount, cursor)
		})
	},
}

func init() {
	bookmarksCmd.Flags().IntVar(&bookmarksCount, "count", 20, "Number of bookmarks per page")
	bookmarksCmd.Flags().StringVar(&bookmarksCursor, "cursor", "", "Pagination cursor")
	bookmarksCmd.Flags().BoolVar(&bookmarksAll, "all", false, "Auto-paginate through all bookmarks")
	bookmarksCmd.Flags().IntVar(&bookmarksMaxPages, "max-pages", 10, "Max pages when using --all")
	bookmarksCmd.Flags().BoolVar(&bookmarksJSONL, "jsonl", false, "Emit normalized tweet records as JSON Lines")
	bookmarksCmd.Flags().StringVar(&bookmarksOut, "out", "", "Write JSON or JSONL output to a file")
	rootCmd.AddCommand(bookmarksCmd)
}
