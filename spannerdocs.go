// Package spannerdocs provides pre-compressed Spanner reference documentation
// as embedded files for use by LLM-based tools.
//
// Documents are sourced from https://github.com/apstndb/spanner-docs-mirror
// and compressed with zstd. The package covers all reference/standard-sql/
// pages including GoogleSQL syntax, GQL, and function references.
//
// Usage:
//
//	import spannerdocs "github.com/apstndb/spanner-docs-embed"
//
//	// Read a decompressed document
//	content, err := spannerdocs.ReadContent("query-syntax")
//
//	// Read compressed bytes (for custom caching)
//	data, err := spannerdocs.ReadCompressed("query-syntax")
//
//	// List all available documents
//	names := spannerdocs.Names()
package spannerdocs

import (
	"embed"
	"fmt"
	"io/fs"
	"strings"
	"sync"

	"github.com/klauspost/compress/zstd"
)

//go:generate go run cmd/compress-docs/main.go

//go:embed data/*.zst
var CompressedDocs embed.FS

// SourceCommit is the spanner-docs-mirror commit used to generate these docs.
const SourceCommit = "d70e49d2557fa9c427da2492f232af16cc40049a"

var decoderOnce sync.Once
var globalDecoder *zstd.Decoder

func decoder() *zstd.Decoder {
	decoderOnce.Do(func() {
		// zstd.NewReader with nil source never returns error
		globalDecoder, _ = zstd.NewReader(nil)
	})
	return globalDecoder
}

// Names returns the base names of all available documents (without extension).
// For example: "query-syntax", "graph-patterns", "aggregate_functions".
func Names() []string {
	entries, err := CompressedDocs.ReadDir("data")
	if err != nil {
		return nil
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".zst") {
			names = append(names, strings.TrimSuffix(e.Name(), ".zst"))
		}
	}
	return names
}

// ReadCompressed reads and returns the compressed bytes for the named document.
// The name should be the base name without extension (e.g., "query-syntax").
func ReadCompressed(name string) ([]byte, error) {
	return CompressedDocs.ReadFile("data/" + name + ".zst")
}

// ReadContent reads, decompresses, and returns the content of the named document.
// The name should be the base name without extension (e.g., "query-syntax").
func ReadContent(name string) (string, error) {
	data, err := ReadCompressed(name)
	if err != nil {
		return "", err
	}
	decoded, err := decoder().DecodeAll(data, nil)
	if err != nil {
		return "", fmt.Errorf("decompress %s: %w", name, err)
	}
	return string(decoded), nil
}

// ReadAllCompressed reads all compressed documents and returns a map of base name to compressed bytes.
func ReadAllCompressed() (map[string][]byte, error) {
	entries, err := CompressedDocs.ReadDir("data")
	if err != nil {
		return nil, err
	}
	result := make(map[string][]byte, len(entries))
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".zst") {
			continue
		}
		data, err := CompressedDocs.ReadFile("data/" + e.Name())
		if err != nil {
			return nil, err
		}
		base := strings.TrimSuffix(e.Name(), ".zst")
		result[base] = data
	}
	return result, nil
}

// ReadAllContent reads and decompresses all documents, returning a map of base name to content.
func ReadAllContent() (map[string]string, error) {
	entries, err := CompressedDocs.ReadDir("data")
	if err != nil {
		return nil, err
	}
	dec := decoder()
	result := make(map[string]string, len(entries))
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".zst") {
			continue
		}
		data, err := CompressedDocs.ReadFile("data/" + e.Name())
		if err != nil {
			return nil, err
		}
		decoded, err := dec.DecodeAll(data, nil)
		if err != nil {
			return nil, fmt.Errorf("decompress %s: %w", e.Name(), err)
		}
		base := strings.TrimSuffix(e.Name(), ".zst")
		result[base] = string(decoded)
	}
	return result, nil
}

// WalkDocs calls fn for each embedded document entry.
// This provides access to the underlying fs.DirEntry metadata.
func WalkDocs(fn func(name string, entry fs.DirEntry) error) error {
	entries, err := CompressedDocs.ReadDir("data")
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".zst") {
			continue
		}
		base := strings.TrimSuffix(e.Name(), ".zst")
		if err := fn(base, e); err != nil {
			return err
		}
	}
	return nil
}
