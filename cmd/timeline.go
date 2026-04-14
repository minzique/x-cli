package cmd

import (
	"context"
	"fmt"
	"strings"

	"github.com/paolo/x-cli/internal/api"
	"github.com/paolo/x-cli/internal/models"
	"github.com/spf13/cobra"
)

var timelineCount int
var timelineCursor string
var timelineAll bool
var timelineMaxPages int
var timelineJSONL bool
var timelineOut string

var timelineCmd = &cobra.Command{
	Use:   "timeline",
	Short: "Timeline commands",
}

var timelineHomeCmd = &cobra.Command{
	Use:   "home",
	Short: "View your home timeline",
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := api.NewClient()
		if err != nil {
			return err
		}
		return runPaginatedTweets(paginatedTweetRunOptions{
			Command:  "x-cli timeline home",
			Source:   "timeline/home",
			Cursor:   timelineCursor,
			Count:    timelineCount,
			All:      timelineAll,
			MaxPages: timelineMaxPages,
			JSONL:    timelineJSONL,
			OutPath:  timelineOut,
			WaitIfNeeded: func() {
				if client.LastRateLimit != nil {
					client.LastRateLimit.WaitIfNeeded()
				}
			},
		}, func(cursor string) (page models.TimelinePage, rawJSON []byte, err error) {
			return client.GetHomeTimeline(context.Background(), timelineCount, cursor)
		})
	},
}

var timelineLatestCmd = &cobra.Command{
	Use:   "latest",
	Short: "View your latest/following home timeline",
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := api.NewClient()
		if err != nil {
			return err
		}
		return runPaginatedTweets(paginatedTweetRunOptions{
			Command:  "x-cli timeline latest",
			Source:   "timeline/latest",
			Cursor:   timelineCursor,
			Count:    timelineCount,
			All:      timelineAll,
			MaxPages: timelineMaxPages,
			JSONL:    timelineJSONL,
			OutPath:  timelineOut,
			WaitIfNeeded: func() {
				if client.LastRateLimit != nil {
					client.LastRateLimit.WaitIfNeeded()
				}
			},
		}, func(cursor string) (page models.TimelinePage, rawJSON []byte, err error) {
			return client.GetHomeLatestTimeline(context.Background(), timelineCount, cursor)
		})
	},
}

var timelineUserCmd = &cobra.Command{
	Use:   "user <handle>",
	Short: "View a user's tweets",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		handle := strings.TrimPrefix(args[0], "@")
		client, err := api.NewClient()
		if err != nil {
			return err
		}

		userID, err := client.ResolveUserID(context.Background(), handle)
		if err != nil {
			return fmt.Errorf("resolve @%s: %w", handle, err)
		}

		return runPaginatedTweets(paginatedTweetRunOptions{
			Command:  fmt.Sprintf("x-cli timeline user @%s", handle),
			Source:   "timeline/user",
			Query:    handle,
			Cursor:   timelineCursor,
			Count:    timelineCount,
			All:      timelineAll,
			MaxPages: timelineMaxPages,
			JSONL:    timelineJSONL,
			OutPath:  timelineOut,
			WaitIfNeeded: func() {
				if client.LastRateLimit != nil {
					client.LastRateLimit.WaitIfNeeded()
				}
			},
		}, func(cursor string) (page models.TimelinePage, rawJSON []byte, err error) {
			return client.GetUserTweets(context.Background(), userID, timelineCount, cursor)
		})
	},
}

func init() {
	timelineCmd.PersistentFlags().IntVar(&timelineCount, "count", 20, "Number of tweets per page")
	timelineCmd.PersistentFlags().StringVar(&timelineCursor, "cursor", "", "Pagination cursor")
	timelineCmd.PersistentFlags().BoolVar(&timelineAll, "all", false, "Auto-paginate through all results")
	timelineCmd.PersistentFlags().IntVar(&timelineMaxPages, "max-pages", 10, "Max pages when using --all")
	timelineCmd.PersistentFlags().BoolVar(&timelineJSONL, "jsonl", false, "Emit normalized tweet records as JSON Lines")
	timelineCmd.PersistentFlags().StringVar(&timelineOut, "out", "", "Write JSON or JSONL output to a file")

	timelineCmd.AddCommand(timelineHomeCmd, timelineLatestCmd, timelineUserCmd)
	rootCmd.AddCommand(timelineCmd)
}
