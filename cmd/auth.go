package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/fatih/color"
	"github.com/paolo/x-cli/internal/auth"
	"github.com/spf13/cobra"
)

var authImportCookies string
var authImportCookiesFile string
var authImportHARFile string
var authImportScreenName string
var authImportUserID string
var authImportBearerToken string

var authExportOut string
var authExportFormat string

var authCmd = &cobra.Command{
	Use:   "auth",
	Short: "Manage authentication",
}

var authLoginCmd = &cobra.Command{
	Use:   "login",
	Short: "Log in to X via browser",
	RunE: func(cmd *cobra.Command, args []string) error {
		creds, err := auth.BrowserLogin(context.Background())
		if err != nil {
			return err
		}
		if err := auth.Save(creds); err != nil {
			return err
		}
		color.Green("✓ Logged in as %s (user ID: %s)", creds.ScreenName, creds.UserID)
		return nil
	},
}

var authImportCmd = &cobra.Command{
	Use:   "import",
	Short: "Import credentials from a raw cookie header, file, or HAR export",
	RunE: func(cmd *cobra.Command, args []string) error {
		provided := 0
		if strings.TrimSpace(authImportCookies) != "" {
			provided++
		}
		if strings.TrimSpace(authImportCookiesFile) != "" {
			provided++
		}
		if strings.TrimSpace(authImportHARFile) != "" {
			provided++
		}
		if provided == 0 {
			return fmt.Errorf("provide one of --cookies, --cookies-file, or --har")
		}
		if provided > 1 {
			return fmt.Errorf("use only one of --cookies, --cookies-file, or --har")
		}

		var (
			creds *auth.Credentials
			err   error
		)
		switch {
		case strings.TrimSpace(authImportHARFile) != "":
			creds, err = auth.CredentialsFromHAR(authImportHARFile, authImportScreenName, authImportUserID, authImportBearerToken)
		case strings.TrimSpace(authImportCookiesFile) != "":
			data, readErr := os.ReadFile(authImportCookiesFile)
			if readErr != nil {
				return fmt.Errorf("read cookies file: %w", readErr)
			}
			creds, err = auth.CredentialsFromCookieHeader(string(data), authImportScreenName, authImportUserID, authImportBearerToken)
		default:
			creds, err = auth.CredentialsFromCookieHeader(authImportCookies, authImportScreenName, authImportUserID, authImportBearerToken)
		}
		if err != nil {
			return err
		}
		if err := auth.Save(creds); err != nil {
			return err
		}

		path, err := auth.CredentialsPath()
		if err != nil {
			return err
		}
		color.Green("✓ Imported credentials")
		fmt.Printf("  Path:     %s\n", path)
		fmt.Printf("  Account:  %s\n", displayOrUnknown(creds.ScreenName))
		fmt.Printf("  User ID:  %s\n", displayOrUnknown(creds.UserID))
		fmt.Printf("  Since:    %s\n", creds.CreatedAt.Format("2006-01-02 15:04:05"))
		return nil
	},
}

var authExportCmd = &cobra.Command{
	Use:   "export",
	Short: "Export the current credentials to a file for secure reuse",
	RunE: func(cmd *cobra.Command, args []string) error {
		if strings.TrimSpace(authExportOut) == "" {
			return fmt.Errorf("provide --out")
		}
		creds, err := auth.Load()
		if err != nil {
			return err
		}

		var content string
		switch authExportFormat {
		case "cookies":
			content = creds.Cookies + "\n"
		case "cookie-header":
			content = "Cookie: " + creds.Cookies + "\n"
		case "json":
			contentBytes, marshalErr := json.MarshalIndent(creds, "", "  ")
			if marshalErr != nil {
				return fmt.Errorf("marshal credentials: %w", marshalErr)
			}
			content = string(contentBytes) + "\n"
		default:
			return fmt.Errorf("invalid --format %q (use: cookies, cookie-header, json)", authExportFormat)
		}

		if err := os.WriteFile(authExportOut, []byte(content), 0600); err != nil {
			return fmt.Errorf("write export file: %w", err)
		}
		color.Green("✓ Exported credentials")
		fmt.Printf("  Out:      %s\n", authExportOut)
		fmt.Printf("  Format:   %s\n", authExportFormat)
		fmt.Printf("  Account:  %s\n", displayOrUnknown(creds.ScreenName))
		return nil
	},
}

var authStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show current auth status",
	RunE: func(cmd *cobra.Command, args []string) error {
		creds, err := auth.Load()
		if err != nil {
			fmt.Fprintln(os.Stderr, "Not logged in.")
			fmt.Fprintln(os.Stderr, "Run: x-cli auth login")
			fmt.Fprintln(os.Stderr, "Or:  x-cli auth import --cookies 'ct0=...; auth_token=...' ")
			return nil
		}
		path, err := auth.CredentialsPath()
		if err != nil {
			return err
		}
		color.Green("✓ Logged in")
		fmt.Printf("  Path:     %s\n", path)
		fmt.Printf("  Account:  %s\n", displayOrUnknown(creds.ScreenName))
		fmt.Printf("  User ID:  %s\n", displayOrUnknown(creds.UserID))
		fmt.Printf("  Since:    %s\n", creds.CreatedAt.Format("2006-01-02 15:04:05"))
		return nil
	},
}

var authLogoutCmd = &cobra.Command{
	Use:   "logout",
	Short: "Clear stored credentials",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := auth.Clear(); err != nil {
			return err
		}
		fmt.Println("Logged out.")
		return nil
	},
}

func init() {
	authImportCmd.Flags().StringVar(&authImportCookies, "cookies", "", "Raw Cookie header string containing at least auth_token and ct0")
	authImportCmd.Flags().StringVar(&authImportCookiesFile, "cookies-file", "", "Path to a file containing a raw Cookie header string")
	authImportCmd.Flags().StringVar(&authImportHARFile, "har", "", "Path to a HAR export containing authenticated X requests")
	authImportCmd.Flags().StringVar(&authImportScreenName, "screen-name", "", "Optional account handle (with or without @)")
	authImportCmd.Flags().StringVar(&authImportUserID, "user-id", "", "Optional user ID override (otherwise inferred from twid when present)")
	authImportCmd.Flags().StringVar(&authImportBearerToken, "bearer-token", "", "Optional bearer token override (defaults to the X web bearer token)")

	authExportCmd.Flags().StringVar(&authExportOut, "out", "", "Path to write the exported credentials file")
	authExportCmd.Flags().StringVar(&authExportFormat, "format", "cookie-header", "Export format: cookies, cookie-header, or json")

	authCmd.AddCommand(authLoginCmd, authImportCmd, authExportCmd, authStatusCmd, authLogoutCmd)
	rootCmd.AddCommand(authCmd)
}

func displayOrUnknown(value string) string {
	if strings.TrimSpace(value) == "" {
		return "(unknown)"
	}
	return value
}
