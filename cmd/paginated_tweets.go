package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/paolo/x-cli/internal/models"
	"github.com/paolo/x-cli/internal/output"
)

type tweetPageFetcher func(cursor string) (models.TimelinePage, []byte, error)

type paginatedTweetRunOptions struct {
	Command      string
	Source       string
	Query        string
	Product      string
	Cursor       string
	Count        int
	All          bool
	MaxPages     int
	JSONL        bool
	OutPath      string
	WaitIfNeeded func()
}

type jsonlTweetRecord struct {
	Source    string        `json:"source"`
	Query     string        `json:"query,omitempty"`
	Product   string        `json:"product,omitempty"`
	Page      int           `json:"page"`
	CursorIn  string        `json:"cursor_in,omitempty"`
	CursorOut string        `json:"cursor_out,omitempty"`
	FetchedAt time.Time     `json:"fetched_at"`
	URL       string        `json:"url,omitempty"`
	Tweet     *models.Tweet `json:"tweet"`
}

type jsonPageEnvelope struct {
	Source    string          `json:"source"`
	Query     string          `json:"query,omitempty"`
	Product   string          `json:"product,omitempty"`
	Page      int             `json:"page"`
	CursorIn  string          `json:"cursor_in,omitempty"`
	CursorOut string          `json:"cursor_out,omitempty"`
	FetchedAt time.Time       `json:"fetched_at"`
	Raw       json.RawMessage `json:"raw"`
}

func runPaginatedTweets(opts paginatedTweetRunOptions, fetch tweetPageFetcher) error {
	if jsonOutput && opts.JSONL {
		return fmt.Errorf("use only one of --json or --jsonl")
	}
	if opts.OutPath != "" && !jsonOutput && !opts.JSONL {
		return fmt.Errorf("--out requires --json or --jsonl")
	}

	writer, closeWriter, err := openOptionalOutput(opts.OutPath)
	if err != nil {
		return err
	}
	defer closeWriter()

	var (
		cursor      = opts.Cursor
		totalTweets int
		jsonPages   []jsonPageEnvelope
	)

	pagesToFetch := 1
	if opts.All {
		pagesToFetch = opts.MaxPages
		if pagesToFetch <= 0 {
			pagesToFetch = 10
		}
	}

	for pageNum := 1; pageNum <= pagesToFetch; pageNum++ {
		page, rawJSON, err := fetch(cursor)
		if err != nil {
			return err
		}

		metaFetchedAt := time.Now().UTC()
		if opts.JSONL {
			if err := writeTweetRecordsJSONL(writer, opts, pageNum, cursor, page.NextCursor, metaFetchedAt, page.Tweets); err != nil {
				return err
			}
		} else if jsonOutput {
			jsonPages = append(jsonPages, jsonPageEnvelope{
				Source:    opts.Source,
				Query:     opts.Query,
				Product:   opts.Product,
				Page:      pageNum,
				CursorIn:  cursor,
				CursorOut: page.NextCursor,
				FetchedAt: metaFetchedAt,
				Raw:       json.RawMessage(rawJSON),
			})
		} else {
			output.PrintTweets(page.Tweets, false, nil)
			if !opts.All {
				output.PrintCursor(opts.Command, page.NextCursor)
			}
		}

		totalTweets += len(page.Tweets)
		cursor = page.NextCursor
		if !opts.All || cursor == "" || len(page.Tweets) == 0 {
			break
		}
		if opts.WaitIfNeeded != nil {
			opts.WaitIfNeeded()
		}
	}

	if jsonOutput {
		if opts.All {
			encoder := json.NewEncoder(writer)
			encoder.SetIndent("", "  ")
			if err := encoder.Encode(jsonPages); err != nil {
				return fmt.Errorf("write json output: %w", err)
			}
		} else if len(jsonPages) > 0 {
			outputWriter := writer
			if outputWriter == os.Stdout {
				output.PrintTweets(nil, true, jsonPages[0].Raw)
			} else {
				var value interface{}
				if err := json.Unmarshal(jsonPages[0].Raw, &value); err != nil {
					if _, err := outputWriter.Write(jsonPages[0].Raw); err != nil {
						return fmt.Errorf("write raw json: %w", err)
					}
					if _, err := outputWriter.Write([]byte("\n")); err != nil {
						return fmt.Errorf("write trailing newline: %w", err)
					}
				} else {
					encoder := json.NewEncoder(outputWriter)
					encoder.SetIndent("", "  ")
					if err := encoder.Encode(value); err != nil {
						return fmt.Errorf("write json output: %w", err)
					}
				}
			}
		}
	}

	if opts.OutPath != "" && !opts.All && cursor != "" {
		fmt.Fprintf(os.Stderr, "Next page: %s --cursor %q\n", opts.Command, cursor)
	}
	if !jsonOutput && !opts.JSONL && opts.All {
		fmt.Printf("\nFetched %d tweets across up to %d pages.\n", totalTweets, pagesToFetch)
	}

	return nil
}

func writeTweetRecordsJSONL(w io.Writer, opts paginatedTweetRunOptions, pageNum int, cursorIn string, cursorOut string, fetchedAt time.Time, tweets []*models.Tweet) error {
	encoder := json.NewEncoder(w)
	for _, tweet := range tweets {
		record := jsonlTweetRecord{
			Source:    opts.Source,
			Query:     opts.Query,
			Product:   opts.Product,
			Page:      pageNum,
			CursorIn:  cursorIn,
			CursorOut: cursorOut,
			FetchedAt: fetchedAt,
			Tweet:     tweet,
		}
		if tweet != nil {
			record.URL = tweet.Permalink()
		}
		if err := encoder.Encode(record); err != nil {
			return fmt.Errorf("write jsonl record: %w", err)
		}
	}
	return nil
}

func openOptionalOutput(path string) (io.Writer, func() error, error) {
	if path == "" {
		return os.Stdout, func() error { return nil }, nil
	}
	file, err := os.Create(path)
	if err != nil {
		return nil, nil, fmt.Errorf("create output file: %w", err)
	}
	return file, file.Close, nil
}
