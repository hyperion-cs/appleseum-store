package main

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"go.yaml.in/yaml/v3"
)

func TestRunCollectAndSort(t *testing.T) {
	zipBytes := buildTestIndexZip(t, map[string][]string{
		"com.multi.app": {"2026-12-01-001/com.multi.app-1.0.ipa", "2026-12-02-001/com.multi.app-2.0.ipa"},
		"com.tie.alpha": {"2026-12-01-001/com.tie.alpha-1.0.ipa"},
		"com.tie.beta":  {"2026-12-01-001/com.tie.beta-1.0.ipa"},
		"com.zero.app":  {"2026-12-01-001/com.zero.app-1.0.ipa"},
	})

	srv := startMockGithub(t, zipBytes, func(w http.ResponseWriter, r *http.Request) {
		srvUrl := "http://" + r.Host
		if r.URL.Query().Get("page") == "2" {
			_ = json.NewEncoder(w).Encode([]githubRelease{{
				TagName: "2026-12-01-001",
				Assets: []githubAsset{
					{Name: "com.multi.app-1.0.ipa", DownloadCount: 15},
					{Name: "com.tie.beta-1.0.ipa", DownloadCount: 30},
					{Name: "com.tie.alpha-1.0.ipa", DownloadCount: 30},
					{Name: "com.zero.app-1.0.ipa", DownloadCount: 0},
				},
			}})
			return
		}
		w.Header().Set("Link", fmt.Sprintf(`<%s/repos/hyperion-cs/appleseum-store/releases?per_page=100&page=2>; rel="next"`, srvUrl))
		_ = json.NewEncoder(w).Encode([]githubRelease{
			{
				TagName: "2026-12-02-001",
				Assets: []githubAsset{
					{Name: indexArchiveAssetName, DownloadCount: 999},
					{Name: "SHA256SUMS", DownloadCount: 500},
					{Name: "com.multi.app-2.0.ipa", DownloadCount: 40},
					{Name: "com.not.in.index-1.0.ipa", DownloadCount: 120},
				},
			},
			{
				TagName: "2026-12-02-draft",
				Draft:   true,
				Assets:  []githubAsset{{Name: "com.zero.app-1.0.ipa", DownloadCount: 9_999}},
			},
		})
	})

	outPath := filepath.Join(t.TempDir(), "stats.yaml")
	changed, entries, err := run(context.Background(), srv.Client(), config{
		repo:    "hyperion-cs/appleseum-store",
		outPath: outPath,
		apiBase: srv.URL,
		now:     parseTestTime(t, "2026-12-12T03:17:00Z"),
	})
	if err != nil || !changed || len(entries) != 3 {
		t.Fatalf("unexpected run result: changed=%v len=%d err=%v", changed, len(entries), err)
	}

	gotBytes, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("read output: %v", err)
	}
	wantYaml := "version: 1\ngeneratedAt: \"2026-12-12T03:17:00Z\"\nbundles:\n  com.multi.app:\n    total: 55\n  com.tie.alpha:\n    total: 30\n  com.tie.beta:\n    total: 30\n"
	if string(gotBytes) != wantYaml {
		t.Fatalf("YAML mismatch:\ngot:\n%s\nwant:\n%s", string(gotBytes), wantYaml)
	}
}

func TestRunUnchangedAndStrictExisting(t *testing.T) {
	zipBytes := buildTestIndexZip(t, map[string][]string{
		"com.alpha.app": {"2026-12-01-001/com.alpha.app-1.0.ipa"},
		"com.beta.app":  {"2026-12-01-001/com.beta.app-1.0.ipa"},
	})

	var betaDownloads atomic.Int64
	betaDownloads.Store(10)

	srv := startMockGithub(t, zipBytes, func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode([]githubRelease{{
			TagName: "2026-12-01-001",
			Assets: []githubAsset{
				{Name: "com.alpha.app-1.0.ipa", DownloadCount: 20},
				{Name: "com.beta.app-1.0.ipa", DownloadCount: betaDownloads.Load()},
			},
		}})
	})

	statsPath := filepath.Join(t.TempDir(), "stats.yaml")
	t1 := parseTestTime(t, "2026-12-12T03:17:00Z")
	t2 := parseTestTime(t, "2026-12-13T03:17:00Z")

	changed, _, err := run(context.Background(), srv.Client(), config{repo: "hyperion-cs/appleseum-store", outPath: statsPath, apiBase: srv.URL, now: t1})
	if err != nil || !changed {
		t.Fatalf("first run failed: changed=%v err=%v", changed, err)
	}
	firstContent, err := os.ReadFile(statsPath)
	if err != nil {
		t.Fatalf("read stats: %v", err)
	}

	changed, _, err = run(context.Background(), srv.Client(), config{repo: "hyperion-cs/appleseum-store", outPath: statsPath, apiBase: srv.URL, now: t2})
	if err != nil || changed {
		t.Fatalf("second run expected unchanged: changed=%v err=%v", changed, err)
	}
	if secondContent, err := os.ReadFile(statsPath); err != nil || string(secondContent) != string(firstContent) {
		t.Fatalf("expected unchanged file, err=%v", err)
	}

	// Unknown fields in existing stats.yaml must trigger regeneration.
	withExtra := append(append([]byte(nil), firstContent...), []byte("unknownField: true\n")...)
	if err := os.WriteFile(statsPath, withExtra, filePerm); err != nil {
		t.Fatalf("write unknownField stats: %v", err)
	}
	if changed, _, err = run(context.Background(), srv.Client(), config{repo: "hyperion-cs/appleseum-store", outPath: statsPath, apiBase: srv.URL, now: t2}); err != nil || !changed {
		t.Fatalf("expected rewrite on unknownField: changed=%v err=%v", changed, err)
	}

	betaDownloads.Store(25)
	changed, entries, err := run(context.Background(), srv.Client(), config{repo: "hyperion-cs/appleseum-store", outPath: statsPath, apiBase: srv.URL, now: t2})
	if err != nil || !changed || entries[0].BundleId != "com.beta.app" || entries[0].Total != 25 {
		t.Fatalf("third run mismatch: changed=%v entries=%+v err=%v", changed, entries, err)
	}
}

func TestNextLinkUrlAndMissingIndex(t *testing.T) {
	if got := nextLinkUrl(""); got != "" {
		t.Fatalf("empty Link: got %q", got)
	}
	if got := nextLinkUrl(`<https://api.github.com/items?page=1>; rel="prev"`); got != "" {
		t.Fatalf("prev only: got %q", got)
	}
	if got := nextLinkUrl(`<https://api.github.com/items?page=1>; rel="prev", <https://api.github.com/items?page=3>; rel="next"`); got != "https://api.github.com/items?page=3" {
		t.Fatalf("next link mismatch: got %q", got)
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(githubRelease{TagName: "2026-12-01-001", Assets: []githubAsset{{Name: "index.zip"}}})
	}))
	defer srv.Close()

	if _, err := collectStats(context.Background(), srv.Client(), srv.URL, "", "hyperion-cs", "appleseum-store"); err == nil || !strings.Contains(err.Error(), indexArchiveAssetName) {
		t.Fatalf("expected missing %s error, got %v", indexArchiveAssetName, err)
	}
}

func startMockGithub(t *testing.T, zipBytes []byte, listHandler http.HandlerFunc) *httptest.Server {
	t.Helper()
	var srvUrl string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/hyperion-cs/appleseum-store/releases/latest":
			_ = json.NewEncoder(w).Encode(githubRelease{
				TagName: "2026-12-01-001",
				Assets:  []githubAsset{{Name: indexArchiveAssetName, Url: srvUrl + "/assets/index.v2.zip"}},
			})
		case "/assets/index.v2.zip":
			_, _ = w.Write(zipBytes)
		case "/repos/hyperion-cs/appleseum-store/releases":
			listHandler(w, r)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	srvUrl = srv.URL
	return srv
}

func buildTestIndexZip(t *testing.T, bundles map[string][]string) []byte {
	t.Helper()
	type fileRef struct {
		Path string `yaml:"path"`
	}
	type ver struct {
		File fileRef `yaml:"file"`
	}
	type bndl struct {
		Id       string `yaml:"id"`
		Versions []ver  `yaml:"versions"`
	}
	doc := struct {
		Version uint64 `yaml:"version"`
		Bundles []bndl `yaml:"bundles"`
	}{Version: indexFormatVersion}
	for id, paths := range bundles {
		b := bndl{Id: id}
		for _, p := range paths {
			b.Versions = append(b.Versions, ver{File: fileRef{Path: p}})
		}
		doc.Bundles = append(doc.Bundles, b)
	}

	raw, err := yaml.Marshal(doc)
	if err != nil {
		t.Fatalf("marshal index: %v", err)
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create(indexYamlName)
	if err != nil {
		t.Fatalf("create zip entry: %v", err)
	}
	if _, err := w.Write(raw); err != nil {
		t.Fatalf("write zip entry: %v", err)
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("close zip: %v", err)
	}
	return buf.Bytes()
}

func parseTestTime(t *testing.T, raw string) time.Time {
	t.Helper()
	ts, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		t.Fatalf("parse time %q: %v", raw, err)
	}
	return ts
}
