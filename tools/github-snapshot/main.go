package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type bucket struct {
	Name  string `json:"name"`
	Query string `json:"query"`
	Sort  string `json:"sort"`
	Limit int    `json:"limit"`
}

type repoOwner struct {
	Login string `json:"login"`
	Type  string `json:"type"`
}

type ghRepo struct {
	FullName        string    `json:"fullName"`
	Name            string    `json:"name"`
	Description     string    `json:"description"`
	URL             string    `json:"url"`
	CreatedAt       string    `json:"createdAt"`
	PushedAt        string    `json:"pushedAt"`
	UpdatedAt       string    `json:"updatedAt"`
	StargazersCount int       `json:"stargazersCount"`
	ForksCount      int       `json:"forksCount"`
	Language        string    `json:"language"`
	Owner           repoOwner `json:"owner"`
}

type snapshotRecord struct {
	SnapshotAt      time.Time `json:"snapshot_at"`
	FullName        string    `json:"full_name"`
	Name            string    `json:"name"`
	Description     string    `json:"description,omitempty"`
	URL             string    `json:"url"`
	CreatedAt       string    `json:"created_at,omitempty"`
	PushedAt        string    `json:"pushed_at,omitempty"`
	UpdatedAt       string    `json:"updated_at,omitempty"`
	StargazersCount int       `json:"stargazers_count"`
	ForksCount      int       `json:"forks_count"`
	Language        string    `json:"language,omitempty"`
	Owner           string    `json:"owner,omitempty"`
	OwnerType       string    `json:"owner_type,omitempty"`
	Buckets         []string  `json:"buckets"`
	BucketCount     int       `json:"bucket_count"`
	SeenBefore      bool      `json:"seen_before"`
	PreviousStars   *int      `json:"previous_stars,omitempty"`
	StarDelta       *int      `json:"star_delta,omitempty"`
}

func main() {
	defaultConfig := filepath.Join("config", "github-candidate-buckets.json")
	configPath := flag.String("config", defaultConfig, "Path to the GitHub bucket config JSON file")
	outPath := flag.String("out", filepath.Join("captures", "github", time.Now().UTC().Format("2006-01-02")+".jsonl"), "Path to the output JSONL snapshot")
	previousPath := flag.String("previous", "", "Optional previous snapshot JSONL file to compute star deltas")
	flag.Parse()

	buckets, err := loadBuckets(*configPath)
	must(err)
	previous, err := loadPreviousSnapshot(*previousPath)
	must(err)

	snapshotAt := time.Now().UTC()
	records := map[string]*snapshotRecord{}
	for _, bucket := range buckets {
		repos, err := runBucket(bucket)
		must(err)
		for _, repo := range repos {
			record, ok := records[repo.FullName]
			if !ok {
				record = &snapshotRecord{
					SnapshotAt:      snapshotAt,
					FullName:        repo.FullName,
					Name:            repo.Name,
					Description:     repo.Description,
					URL:             repo.URL,
					CreatedAt:       repo.CreatedAt,
					PushedAt:        repo.PushedAt,
					UpdatedAt:       repo.UpdatedAt,
					StargazersCount: repo.StargazersCount,
					ForksCount:      repo.ForksCount,
					Language:        repo.Language,
					Owner:           repo.Owner.Login,
					OwnerType:       repo.Owner.Type,
				}
				if prev, exists := previous[repo.FullName]; exists {
					record.SeenBefore = true
					stars := prev.StargazersCount
					delta := repo.StargazersCount - prev.StargazersCount
					record.PreviousStars = &stars
					record.StarDelta = &delta
				}
				records[repo.FullName] = record
			}
			record.Buckets = appendIfMissing(record.Buckets, bucket.Name)
			record.BucketCount = len(record.Buckets)
		}
	}

	must(os.MkdirAll(filepath.Dir(*outPath), 0755))
	must(writeSnapshot(*outPath, records))
	fmt.Printf("wrote %d repos to %s\n", len(records), *outPath)
}

func loadBuckets(path string) ([]bucket, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}
	var buckets []bucket
	if err := json.Unmarshal(data, &buckets); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	for i := range buckets {
		if buckets[i].Limit <= 0 {
			buckets[i].Limit = 100
		}
		if buckets[i].Sort == "" {
			buckets[i].Sort = "updated"
		}
	}
	return buckets, nil
}

func runBucket(bucket bucket) ([]ghRepo, error) {
	args := []string{
		"search", "repos", bucket.Query,
		"--limit", fmt.Sprintf("%d", bucket.Limit),
		"--sort", bucket.Sort,
		"--json", "fullName,name,description,url,createdAt,pushedAt,updatedAt,stargazersCount,forksCount,language,owner",
	}
	cmd := exec.Command("gh", args...)
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("gh search repos for bucket %s: %w", bucket.Name, err)
	}
	var repos []ghRepo
	if err := json.Unmarshal(output, &repos); err != nil {
		return nil, fmt.Errorf("parse gh output for bucket %s: %w", bucket.Name, err)
	}
	return repos, nil
}

func loadPreviousSnapshot(path string) (map[string]snapshotRecord, error) {
	if strings.TrimSpace(path) == "" {
		return map[string]snapshotRecord{}, nil
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open previous snapshot: %w", err)
	}
	defer file.Close()

	records := map[string]snapshotRecord{}
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		var record snapshotRecord
		if err := json.Unmarshal(scanner.Bytes(), &record); err != nil {
			return nil, fmt.Errorf("parse previous snapshot line: %w", err)
		}
		records[record.FullName] = record
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read previous snapshot: %w", err)
	}
	return records, nil
}

func writeSnapshot(path string, records map[string]*snapshotRecord) error {
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create snapshot file: %w", err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	keys := make([]string, 0, len(records))
	for fullName := range records {
		keys = append(keys, fullName)
	}
	sort.Strings(keys)
	for _, fullName := range keys {
		if err := encoder.Encode(records[fullName]); err != nil {
			return fmt.Errorf("write snapshot record: %w", err)
		}
	}
	return nil
}

func appendIfMissing(values []string, value string) []string {
	for _, existing := range values {
		if existing == value {
			return values
		}
	}
	return append(values, value)
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
