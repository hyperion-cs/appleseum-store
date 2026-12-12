package main

import (
	"cmp"
	"context"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const (
	defApiBase            = "https://api.github.com"
	httpTimeout           = 30 * time.Second
	indexArchiveAssetName = "index.v2.zip"
	dirPerm               = 0o755
	filePerm              = 0o644
)

type config struct {
	repo    string
	outPath string
	apiBase string
	token   string
	now     time.Time
}

type bundleStatEntry struct {
	BundleId string
	Total    uint64
}

func main() {
	repo := flag.String("repo", os.Getenv("GITHUB_REPOSITORY"), "GitHub repository in owner/repo format")
	outPath := flag.String("out", "", "Output path for stats.yaml")
	apiBase := flag.String("api-base", defApiBase, "GitHub REST API base URL")
	flag.Parse()

	cfg := config{
		repo:    strings.TrimSpace(*repo),
		outPath: strings.TrimSpace(*outPath),
		apiBase: strings.TrimRight(strings.TrimSpace(*apiBase), "/"),
		token:   strings.TrimSpace(os.Getenv("GITHUB_TOKEN")),
		now:     time.Now().UTC().Truncate(time.Second),
	}

	changed, entries, err := run(context.Background(), &http.Client{Timeout: httpTimeout}, cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	if !changed {
		fmt.Printf("stats unchanged (%d bundles)\n", len(entries))
		return
	}
	fmt.Printf("wrote %s (%d bundles)\n", cfg.outPath, len(entries))
}

func run(ctx context.Context, client *http.Client, cfg config) (bool, []bundleStatEntry, error) {
	owner, name, ok := strings.Cut(cfg.repo, "/")
	if !ok || owner == "" || name == "" || strings.Contains(name, "/") || strings.ContainsAny(cfg.repo, " \t\r\n") {
		return false, nil, fmt.Errorf("invalid -repo %q: expected owner/repo", cfg.repo)
	}
	if cfg.outPath == "" {
		return false, nil, errors.New("-out path is required")
	}
	if cfg.apiBase == "" {
		cfg.apiBase = defApiBase
	}
	if cfg.now.IsZero() {
		cfg.now = time.Now().UTC().Truncate(time.Second)
	}

	entries, err := collectStats(ctx, client, cfg.apiBase, cfg.token, owner, name)
	if err != nil {
		return false, nil, err
	}
	same, err := matchesExisting(cfg.outPath, entries)
	if err != nil {
		return false, nil, err
	}
	if same {
		return false, entries, nil
	}

	yamlBytes, err := encodeStatsYaml(cfg.now, entries)
	if err != nil {
		return false, nil, err
	}
	if err := os.MkdirAll(filepath.Dir(cfg.outPath), dirPerm); err != nil {
		return false, nil, err
	}
	if err := os.WriteFile(cfg.outPath, yamlBytes, filePerm); err != nil {
		return false, nil, err
	}
	return true, entries, nil
}

func collectStats(ctx context.Context, client *http.Client, apiBase, token, owner, repo string) ([]bundleStatEntry, error) {
	latest, err := fetchLatestRelease(ctx, client, apiBase, token, owner, repo)
	if err != nil {
		return nil, err
	}
	idx := slices.IndexFunc(latest.Assets, func(a githubAsset) bool { return a.Name == indexArchiveAssetName })
	if idx < 0 {
		return nil, fmt.Errorf("latest release %q has no %s asset", latest.TagName, indexArchiveAssetName)
	}

	zipBytes, err := downloadAsset(ctx, client, apiBase, token, latest.Assets[idx])
	if err != nil {
		return nil, fmt.Errorf("download %s: %w", indexArchiveAssetName, err)
	}
	pathToBundle, err := parseIndexZip(zipBytes)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", indexArchiveAssetName, err)
	}

	releases, err := listReleases(ctx, client, apiBase, token, owner, repo)
	if err != nil {
		return nil, err
	}

	totals := make(map[string]uint64)
	for _, rel := range releases {
		if rel.Draft {
			continue
		}
		for _, asset := range rel.Assets {
			if asset.DownloadCount <= 0 || !strings.HasSuffix(strings.ToLower(asset.Name), ".ipa") {
				continue
			}
			if bundleId, ok := pathToBundle[rel.TagName+"/"+asset.Name]; ok {
				totals[bundleId] += uint64(asset.DownloadCount)
			}
		}
	}

	entries := make([]bundleStatEntry, 0, len(totals))
	for bundleId, total := range totals {
		entries = append(entries, bundleStatEntry{BundleId: bundleId, Total: total})
	}
	slices.SortFunc(entries, func(a, b bundleStatEntry) int {
		if c := cmp.Compare(b.Total, a.Total); c != 0 {
			return c
		}
		return cmp.Compare(a.BundleId, b.BundleId)
	})
	return entries, nil
}
