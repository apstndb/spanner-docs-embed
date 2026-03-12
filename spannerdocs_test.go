package spannerdocs

import (
	"io/fs"
	"testing"
)

func TestNames(t *testing.T) {
	names := Names()
	if len(names) == 0 {
		t.Fatal("Names() returned empty slice")
	}

	// Spot-check known documents
	want := map[string]bool{
		"query-syntax":         true,
		"graph-patterns":       true,
		"aggregate_functions":  true,
		"data-types":           true,
		"string_functions":     true,
		"json_functions":       true,
		"data-definition-language": true,
	}
	got := make(map[string]bool, len(names))
	for _, n := range names {
		got[n] = true
	}
	for name := range want {
		if !got[name] {
			t.Errorf("Names() missing expected document %q", name)
		}
	}
}

func TestReadCompressed(t *testing.T) {
	data, err := ReadCompressed("query-syntax")
	if err != nil {
		t.Fatalf("ReadCompressed(query-syntax): %v", err)
	}
	if len(data) == 0 {
		t.Fatal("ReadCompressed returned empty data")
	}
	// zstd magic number: 0xFD2FB528
	if len(data) < 4 || data[0] != 0x28 || data[1] != 0xB5 || data[2] != 0x2F || data[3] != 0xFD {
		t.Error("data does not start with zstd magic number")
	}
}

func TestReadCompressed_NotFound(t *testing.T) {
	_, err := ReadCompressed("nonexistent-doc")
	if err == nil {
		t.Fatal("expected error for nonexistent document")
	}
}

func TestReadContent(t *testing.T) {
	content, err := ReadContent("query-syntax")
	if err != nil {
		t.Fatalf("ReadContent(query-syntax): %v", err)
	}
	if len(content) == 0 {
		t.Fatal("ReadContent returned empty content")
	}
	// Should contain GoogleSQL-related content
	if !containsAny(content, "SELECT", "GoogleSQL", "query") {
		t.Error("ReadContent(query-syntax) does not contain expected SQL keywords")
	}
}

func TestReadContent_NotFound(t *testing.T) {
	_, err := ReadContent("nonexistent-doc")
	if err == nil {
		t.Fatal("expected error for nonexistent document")
	}
}

func TestReadAllCompressed(t *testing.T) {
	all, err := ReadAllCompressed()
	if err != nil {
		t.Fatalf("ReadAllCompressed(): %v", err)
	}
	if len(all) == 0 {
		t.Fatal("ReadAllCompressed returned empty map")
	}
	if _, ok := all["query-syntax"]; !ok {
		t.Error("ReadAllCompressed missing query-syntax")
	}
}

func TestReadAllContent(t *testing.T) {
	all, err := ReadAllContent()
	if err != nil {
		t.Fatalf("ReadAllContent(): %v", err)
	}
	if len(all) == 0 {
		t.Fatal("ReadAllContent returned empty map")
	}
	// Verify all entries are non-empty decompressed content
	for name, content := range all {
		if len(content) == 0 {
			t.Errorf("ReadAllContent[%s] is empty", name)
		}
	}
	// Names() count should match
	names := Names()
	if len(all) != len(names) {
		t.Errorf("ReadAllContent count %d != Names() count %d", len(all), len(names))
	}
}

func TestWalkDocs(t *testing.T) {
	var count int
	err := WalkDocs(func(name string, entry fs.DirEntry) error {
		count++
		if name == "" {
			t.Error("WalkDocs yielded empty name")
		}
		info, err := entry.Info()
		if err != nil {
			t.Errorf("entry.Info() for %s: %v", name, err)
		}
		if info.Size() == 0 {
			t.Errorf("entry %s has zero size", name)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("WalkDocs: %v", err)
	}
	if count == 0 {
		t.Fatal("WalkDocs yielded zero entries")
	}
	names := Names()
	if count != len(names) {
		t.Errorf("WalkDocs count %d != Names() count %d", count, len(names))
	}
}

func TestRoundTrip_AllDocs(t *testing.T) {
	names := Names()
	for _, name := range names {
		compressed, err := ReadCompressed(name)
		if err != nil {
			t.Errorf("ReadCompressed(%s): %v", name, err)
			continue
		}
		content, err := ReadContent(name)
		if err != nil {
			t.Errorf("ReadContent(%s): %v", name, err)
			continue
		}
		if len(content) == 0 {
			t.Errorf("%s: decompressed content is empty", name)
		}
		if len(compressed) >= len(content) {
			t.Errorf("%s: compressed (%d) >= decompressed (%d)", name, len(compressed), len(content))
		}
	}
}

func TestSourceCommit(t *testing.T) {
	if len(SourceCommit) != 40 {
		t.Errorf("SourceCommit length %d, want 40", len(SourceCommit))
	}
}

func containsAny(s string, substrs ...string) bool {
	for _, sub := range substrs {
		if contains(s, sub) {
			return true
		}
	}
	return false
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && searchString(s, sub)
}

func searchString(s, sub string) bool {
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
