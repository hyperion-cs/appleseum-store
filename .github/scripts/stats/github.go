package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
)

const (
	perPage          = 100
	maxPages         = 200
	maxJsonBytes     = 33_554_432
	maxIndexZipBytes = 33_554_432
	maxErrBodyBytes  = 4_096
	githubApiVersion = "2022-11-28"
	userAgent        = "Appleseum"
)

type githubRelease struct {
	TagName string        `json:"tag_name"`
	Draft   bool          `json:"draft"`
	Assets  []githubAsset `json:"assets"`
}

type githubAsset struct {
	Name               string `json:"name"`
	Url                string `json:"url"`
	BrowserDownloadUrl string `json:"browser_download_url"`
	DownloadCount      int64  `json:"download_count"`
}

func fetchLatestRelease(ctx context.Context, client *http.Client, apiBase, token, owner, repo string) (githubRelease, error) {
	var latest githubRelease
	urlStr := fmt.Sprintf("%s/repos/%s/%s/releases/latest", apiBase, owner, repo)
	if _, err := getJson(ctx, client, urlStr, apiBase, token, &latest); err != nil {
		return githubRelease{}, fmt.Errorf("fetch latest release: %w", err)
	}
	return latest, nil
}

func listReleases(ctx context.Context, client *http.Client, apiBase, token, owner, repo string) ([]githubRelease, error) {
	var all []githubRelease
	nextUrl := fmt.Sprintf("%s/repos/%s/%s/releases?per_page=%d&page=1", apiBase, owner, repo, perPage)
	for page := 1; nextUrl != ""; page++ {
		if page > maxPages {
			return nil, fmt.Errorf("exceeded %d release pages", maxPages)
		}
		var items []githubRelease
		linkHeader, err := getJson(ctx, client, nextUrl, apiBase, token, &items)
		if err != nil {
			return nil, fmt.Errorf("fetch releases page %d: %w", page, err)
		}
		all = append(all, items...)
		nextUrl = nextLinkUrl(linkHeader)
	}
	return all, nil
}

func downloadAsset(ctx context.Context, client *http.Client, apiBase, token string, asset githubAsset) ([]byte, error) {
	targetUrl, accept := asset.Url, "application/octet-stream"
	if targetUrl == "" {
		targetUrl, accept = asset.BrowserDownloadUrl, ""
	}
	if targetUrl == "" {
		return nil, fmt.Errorf("asset %q has no download URL", asset.Name)
	}
	body, _, err := httpGet(ctx, client, targetUrl, accept, apiBase, token, maxIndexZipBytes)
	return body, err
}

func getJson(ctx context.Context, client *http.Client, targetUrl, apiBase, token string, out any) (string, error) {
	body, linkHeader, err := httpGet(ctx, client, targetUrl, "application/vnd.github+json", apiBase, token, maxJsonBytes)
	if err != nil {
		return "", err
	}
	return linkHeader, json.Unmarshal(body, out)
}

func httpGet(ctx context.Context, client *http.Client, targetUrl, accept, apiBase, token string, maxBytes int64) ([]byte, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetUrl, nil)
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("User-Agent", userAgent)
	if accept != "" {
		req.Header.Set("Accept", accept)
	}
	// Attach API headers/credentials only to the configured GitHub API host, never to external download hosts.
	if sameHost(targetUrl, apiBase) {
		req.Header.Set("X-GitHub-Api-Version", githubApiVersion)
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		errBody, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrBodyBytes))
		return nil, "", fmt.Errorf("HTTP %d from %s: %s", resp.StatusCode, targetUrl, strings.TrimSpace(string(errBody)))
	}
	if resp.ContentLength > maxBytes {
		return nil, "", fmt.Errorf("response from %s exceeds %d bytes", targetUrl, maxBytes)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes+1))
	if err != nil {
		return nil, "", err
	}
	if int64(len(body)) > maxBytes {
		return nil, "", fmt.Errorf("response from %s exceeds %d bytes", targetUrl, maxBytes)
	}
	return body, resp.Header.Get("Link"), nil
}

func sameHost(rawTarget, rawBase string) bool {
	target, err := url.Parse(rawTarget)
	if err != nil || target.Host == "" {
		return false
	}
	base, err := url.Parse(rawBase)
	if err != nil || base.Host == "" {
		return false
	}
	return strings.EqualFold(target.Host, base.Host)
}

func nextLinkUrl(linkHeader string) string {
	for part := range strings.SplitSeq(linkHeader, ",") {
		part = strings.TrimSpace(part)
		end := strings.IndexByte(part, '>')
		if !strings.HasPrefix(part, "<") || end <= 1 {
			continue
		}
		for param := range strings.SplitSeq(part[end+1:], ";") {
			if rel, ok := strings.CutPrefix(strings.TrimSpace(param), "rel="); ok {
				if slices.Contains(strings.Fields(strings.Trim(rel, `"`)), "next") {
					return part[1:end]
				}
			}
		}
	}
	return ""
}
