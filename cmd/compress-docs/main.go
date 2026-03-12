//go:build ignore

// compress-docs reads Markdown files from the spanner-docs-mirror repository
// and compresses them with zstd into the data/ directory for embedding.
//
// Usage:
//
//	go run ./cmd/compress-docs [source-dir]
//
// source-dir defaults to ../spanner-docs-mirror/docs/docs.cloud.google.com/spanner/docs/reference/standard-sql
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/klauspost/compress/zstd"
)

const defaultSourceDir = "spanner-docs-mirror/docs/docs.cloud.google.com/spanner/docs/reference/standard-sql"

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	sourceDir := defaultSourceDir
	if len(os.Args) > 1 {
		sourceDir = os.Args[1]
	}

	entries, err := os.ReadDir(sourceDir)
	if err != nil {
		return fmt.Errorf("read source dir %s: %w", sourceDir, err)
	}

	if err := os.MkdirAll("data", 0o755); err != nil {
		return fmt.Errorf("create data dir: %w", err)
	}

	enc, err := zstd.NewWriter(nil, zstd.WithEncoderLevel(zstd.SpeedDefault))
	if err != nil {
		return fmt.Errorf("create encoder: %w", err)
	}
	defer enc.Close()

	var totalRaw, totalCompressed int64
	var count int

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") || entry.Name() == "README.md" {
			continue
		}

		mdPath := filepath.Join(sourceDir, entry.Name())
		data, err := os.ReadFile(mdPath)
		if err != nil {
			return fmt.Errorf("read %s: %w", mdPath, err)
		}

		compressed := enc.EncodeAll(data, nil)
		base := strings.TrimSuffix(entry.Name(), ".md")
		zstPath := filepath.Join("data", base+".zst")
		if err := os.WriteFile(zstPath, compressed, 0o644); err != nil {
			return fmt.Errorf("write %s: %w", zstPath, err)
		}

		totalRaw += int64(len(data))
		totalCompressed += int64(len(compressed))
		count++

		ratio := float64(len(data)) / float64(len(compressed))
		fmt.Printf("%s → %s (%d → %d bytes, %.1fx)\n", entry.Name(), zstPath, len(data), len(compressed), ratio)
	}

	if count == 0 {
		return fmt.Errorf("no .md files found in %s", sourceDir)
	}

	overallRatio := float64(totalRaw) / float64(totalCompressed)
	fmt.Printf("\n%d files compressed: %d → %d bytes (%.1fx overall)\n", count, totalRaw, totalCompressed, overallRatio)
	return nil
}
