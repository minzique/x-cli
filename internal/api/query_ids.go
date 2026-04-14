package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/chromedp"
	"github.com/paolo/x-cli/internal/auth"
)

var (
	bundleURLPattern       = regexp.MustCompile(`https://abs\.twimg\.com/responsive-web/client-web[^"']+\.js`)
	queryDefinitionPattern = regexp.MustCompile(`queryId:"([^"]+)",operationName:"([^"]+)",operationType:"(query|mutation)"`)
	queryIDCacheLoadOnce   sync.Once
)

type queryIDCache struct {
	UpdatedAt time.Time         `json:"updated_at"`
	QueryIDs  map[string]string `json:"query_ids"`
}

func ensureQueryIDCacheLoaded() {
	queryIDCacheLoadOnce.Do(func() {
		cache, err := loadQueryIDCache()
		if err != nil || cache == nil {
			return
		}
		applyQueryIDs(cache.QueryIDs)
	})
}

func applyQueryIDs(queryIDs map[string]string) {
	for operationName, queryID := range queryIDs {
		endpoint, ok := Endpoints[operationName]
		if !ok || strings.TrimSpace(queryID) == "" {
			continue
		}
		endpoint.QueryID = queryID
		Endpoints[operationName] = endpoint
	}
}

func QueryIDCachePath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("get home dir: %w", err)
	}
	dir := filepath.Join(home, ".x-cli")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", fmt.Errorf("create config dir: %w", err)
	}
	return filepath.Join(dir, "query_ids.json"), nil
}

func loadQueryIDCache() (*queryIDCache, error) {
	path, err := QueryIDCachePath()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("read query id cache: %w", err)
	}
	var cache queryIDCache
	if err := json.Unmarshal(data, &cache); err != nil {
		return nil, fmt.Errorf("parse query id cache: %w", err)
	}
	if cache.QueryIDs == nil {
		cache.QueryIDs = map[string]string{}
	}
	return &cache, nil
}

func saveQueryIDCache(queryIDs map[string]string) error {
	path, err := QueryIDCachePath()
	if err != nil {
		return err
	}
	cache := queryIDCache{
		UpdatedAt: time.Now(),
		QueryIDs:  queryIDs,
	}
	data, err := json.MarshalIndent(cache, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal query id cache: %w", err)
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		return fmt.Errorf("write query id cache: %w", err)
	}
	return nil
}

func CurrentQueryIDs() map[string]string {
	queryIDs := make(map[string]string, len(Endpoints))
	for operationName, endpoint := range Endpoints {
		queryIDs[operationName] = endpoint.QueryID
	}
	return queryIDs
}

func RefreshQueryIDs(ctx context.Context, creds *auth.Credentials) (map[string]string, error) {
	queryIDs := CurrentQueryIDs()
	bundleQueryIDs, err := discoverQueryIDsFromBundles(ctx)
	if err != nil {
		return nil, err
	}
	for operationName, queryID := range bundleQueryIDs {
		queryIDs[operationName] = queryID
	}

	if creds != nil {
		routeQueryIDs, err := discoverQueryIDsFromAuthenticatedRoutes(ctx, creds)
		if err == nil {
			for operationName, queryID := range routeQueryIDs {
				queryIDs[operationName] = queryID
			}
		}
	}

	applyQueryIDs(queryIDs)
	if err := saveQueryIDCache(queryIDs); err != nil {
		return nil, err
	}
	return queryIDs, nil
}

func discoverQueryIDsFromBundles(ctx context.Context) (map[string]string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://x.com/", nil)
	if err != nil {
		return nil, fmt.Errorf("build homepage request: %w", err)
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch homepage: %w", err)
	}
	defer resp.Body.Close()

	html, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read homepage: %w", err)
	}

	bundleURLs := bundleURLPattern.FindAllString(string(html), -1)
	if len(bundleURLs) == 0 {
		return nil, fmt.Errorf("no bundle URLs found on homepage")
	}

	seenURLs := map[string]struct{}{}
	queryIDs := map[string]string{}
	for _, bundleURL := range bundleURLs {
		if _, seen := seenURLs[bundleURL]; seen {
			continue
		}
		seenURLs[bundleURL] = struct{}{}

		bundleReq, err := http.NewRequestWithContext(ctx, http.MethodGet, bundleURL, nil)
		if err != nil {
			return nil, fmt.Errorf("build bundle request: %w", err)
		}
		bundleReq.Header.Set("User-Agent", req.Header.Get("User-Agent"))
		bundleResp, err := http.DefaultClient.Do(bundleReq)
		if err != nil {
			return nil, fmt.Errorf("fetch bundle %s: %w", bundleURL, err)
		}
		bundleData, err := io.ReadAll(bundleResp.Body)
		bundleResp.Body.Close()
		if err != nil {
			return nil, fmt.Errorf("read bundle %s: %w", bundleURL, err)
		}

		for _, match := range queryDefinitionPattern.FindAllStringSubmatch(string(bundleData), -1) {
			queryIDs[match[2]] = match[1]
		}
	}
	return queryIDs, nil
}

func discoverQueryIDsFromAuthenticatedRoutes(ctx context.Context, creds *auth.Credentials) (map[string]string, error) {
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", true),
		chromedp.Flag("disable-gpu", true),
		chromedp.UserAgent("Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"),
	)
	allocCtx, cancel := chromedp.NewExecAllocator(ctx, opts...)
	defer cancel()
	browserCtx, cancel := chromedp.NewContext(allocCtx)
	defer cancel()

	queryIDs := map[string]string{}
	chromedp.ListenTarget(browserCtx, func(ev interface{}) {
		request, ok := ev.(*network.EventRequestWillBeSent)
		if !ok {
			return
		}
		queryID, operationName, ok := parseGraphQLRequestURL(request.Request.URL)
		if !ok {
			return
		}
		queryIDs[operationName] = queryID
	})

	err := chromedp.Run(browserCtx,
		network.Enable(),
		chromedp.Navigate("https://x.com/"),
		chromedp.Sleep(1500*time.Millisecond),
		chromedp.ActionFunc(func(ctx context.Context) error {
			cookies := auth.CookiesToHTTP(creds.Cookies)
			params := make([]*network.CookieParam, 0, len(cookies))
			for _, cookie := range cookies {
				param := &network.CookieParam{
					Name:   cookie.Name,
					Value:  cookie.Value,
					Domain: ".x.com",
					Path:   "/",
					Secure: true,
				}
				params = append(params, param)
			}
			return network.SetCookies(params).Do(ctx)
		}),
		chromedp.Navigate("https://x.com/home"),
		chromedp.Sleep(4*time.Second),
		chromedp.Navigate("https://x.com/i/bookmarks"),
		chromedp.Sleep(6*time.Second),
	)
	if err != nil {
		return nil, fmt.Errorf("capture authenticated routes: %w", err)
	}
	return queryIDs, nil
}

func parseGraphQLRequestURL(rawURL string) (string, string, bool) {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return "", "", false
	}
	parts := strings.Split(strings.Trim(parsed.Path, "/"), "/")
	for idx := 0; idx < len(parts)-2; idx++ {
		if parts[idx] == "graphql" {
			queryID := parts[idx+1]
			operationName := parts[idx+2]
			if queryID != "" && operationName != "" {
				return queryID, operationName, true
			}
		}
	}
	return "", "", false
}

func SortedQueryIDOperations(queryIDs map[string]string) []string {
	operations := make([]string, 0, len(queryIDs))
	for operationName := range queryIDs {
		operations = append(operations, operationName)
	}
	sort.Strings(operations)
	return operations
}
