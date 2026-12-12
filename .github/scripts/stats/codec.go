package main

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"
)

const (
	indexYamlName      = "index.v2.yaml"
	indexFormatVersion = 2
	statsFormatVersion = 1
	maxIndexYamlBytes  = 33_554_432
)

func parseIndexZip(zipBytes []byte) (map[string]string, error) {
	zr, err := zip.NewReader(bytes.NewReader(zipBytes), int64(len(zipBytes)))
	if err != nil {
		return nil, err
	}
	idx := slices.IndexFunc(zr.File, func(f *zip.File) bool { return f.Name == indexYamlName })
	if idx < 0 {
		return nil, fmt.Errorf("%s not found in archive", indexYamlName)
	}
	indexFile := zr.File[idx]
	if indexFile.UncompressedSize64 > maxIndexYamlBytes {
		return nil, fmt.Errorf("%s exceeds %d bytes", indexYamlName, maxIndexYamlBytes)
	}

	rc, err := indexFile.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()

	raw, err := io.ReadAll(io.LimitReader(rc, maxIndexYamlBytes+1))
	if err != nil {
		return nil, err
	}
	if len(raw) > maxIndexYamlBytes {
		return nil, fmt.Errorf("%s exceeds %d bytes", indexYamlName, maxIndexYamlBytes)
	}

	var doc struct {
		Version uint64 `yaml:"version"`
		Bundles []struct {
			Id       string `yaml:"id"`
			Versions []struct {
				File struct {
					Path string `yaml:"path"`
				} `yaml:"file"`
			} `yaml:"versions"`
		} `yaml:"bundles"`
	}
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		return nil, err
	}
	if doc.Version != indexFormatVersion {
		return nil, fmt.Errorf("unsupported index version %d (want %d)", doc.Version, indexFormatVersion)
	}

	pathToBundle := make(map[string]string)
	for _, b := range doc.Bundles {
		for _, v := range b.Versions {
			if p := strings.TrimPrefix(v.File.Path, "/"); b.Id != "" && p != "" {
				pathToBundle[p] = b.Id
			}
		}
	}
	return pathToBundle, nil
}

func matchesExisting(path string, entries []bundleStatEntry) (bool, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return false, nil
		}
		return false, err
	}
	var doc struct {
		Version     uint64 `yaml:"version"`
		GeneratedAt string `yaml:"generatedAt"`
		Bundles     map[string]struct {
			Total uint64 `yaml:"total"`
		} `yaml:"bundles"`
	}
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	if err := dec.Decode(&doc); err != nil || doc.Version != statsFormatVersion || len(doc.Bundles) != len(entries) {
		return false, nil
	}
	for _, entry := range entries {
		if cur, ok := doc.Bundles[entry.BundleId]; !ok || cur.Total != entry.Total {
			return false, nil
		}
	}
	return true, nil
}

// encodeStatsYaml builds yaml.Node trees directly so bundles preserve total-descending order instead of Go map order.
func encodeStatsYaml(now time.Time, entries []bundleStatEntry) ([]byte, error) {
	bundlesNode := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
	for _, entry := range entries {
		bundlesNode.Content = append(bundlesNode.Content,
			&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: entry.BundleId},
			&yaml.Node{
				Kind: yaml.MappingNode,
				Tag:  "!!map",
				Content: []*yaml.Node{
					{Kind: yaml.ScalarNode, Tag: "!!str", Value: "total"},
					{Kind: yaml.ScalarNode, Tag: "!!int", Value: strconv.FormatUint(entry.Total, 10)},
				},
			},
		)
	}

	root := &yaml.Node{
		Kind: yaml.MappingNode,
		Tag:  "!!map",
		Content: []*yaml.Node{
			{Kind: yaml.ScalarNode, Tag: "!!str", Value: "version"},
			{Kind: yaml.ScalarNode, Tag: "!!int", Value: strconv.FormatInt(statsFormatVersion, 10)},
			{Kind: yaml.ScalarNode, Tag: "!!str", Value: "generatedAt"},
			{Kind: yaml.ScalarNode, Tag: "!!str", Value: now.UTC().Format(time.RFC3339), Style: yaml.DoubleQuotedStyle},
			{Kind: yaml.ScalarNode, Tag: "!!str", Value: "bundles"},
			bundlesNode,
		},
	}

	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(root); err != nil {
		return nil, err
	}
	if err := enc.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
