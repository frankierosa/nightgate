package catalog_test

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/frankierosa/nightgate/internal/catalog"
)

// TestMergeEntriesKeepsLatestScan compare entry and scanned and decide with the newer relative path.
func TestMergeEntriesKeepsLatestScan(t *testing.T) {
	entry := catalog.Entry{
		RelativePath:    "movie.mkv",
		DurationSeconds: 120,
	}

	scanned := catalog.Entry{
		RelativePath:    "movie.mkv",
		DurationSeconds: 125,
	}

	//
	entries := catalog.MergeEntries([]catalog.Entry{entry}, []catalog.Entry{scanned})
	if len(entries) != 1 {
		t.Fatalf("expected 1 catalog entry, got %d", len(entries))
	}
	if entries[0].DurationSeconds != 125 {
		t.Fatalf("expected latest duration 125, got %.2f", entries[0].DurationSeconds)
	}
}

// TestLoadEntriesReadsCatalogFromJSON will load the entries from JSON.
func TestLoadEntriesReadsCatalogFromJSON(t *testing.T) {

	// create a temp dir.
	root := t.TempDir()

	// JSON Arry with some data
	data := []byte(`
    [
        {"Title": "Test1", "RelativePath": "movie1.mkv", "DurationSeconds": 125},
		{"Title": "Test2", "RelativePath": "movie2.mkv", "DurationSeconds": 120},
		{"Title": "Test3", "RelativePath": "movie3.mkv", "DurationSeconds": 135}
    ]`)

	path := filepath.Join(root, "data.json")
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatalf("Failed to create test file %s: %v", path, err)
	}

	entries, err := catalog.LoadEntries(path)
	if err != nil {
		t.Fatalf("LoadEntries returned an error %v: ", err)

	} else if len(entries) != 3 {
		t.Fatalf("Expected 3 entries, got %d", len(entries))

	} else if entries[0].Title != "Test1" || entries[0].RelativePath != "movie1.mkv" || entries[0].DurationSeconds != 125 {
		t.Fatalf("Entries fields don't match: %+v: ", entries[0])

	} else if entries[1].Title != "Test2" || entries[1].RelativePath != "movie2.mkv" || entries[1].DurationSeconds != 120 {
		t.Fatalf("Entries fields don't match: %+v: ", entries[1])

	} else if entries[2].Title != "Test3" || entries[2].RelativePath != "movie3.mkv" || entries[2].DurationSeconds != 135 {
		t.Fatalf("Entries fields don't match %+v: ", entries[2])

	}
}

// TestLoadEntriesMissingFileReturnsEmpty check for missing catalog file.
func TestLoadEntriesMissingFileReturnsEmpty(t *testing.T) {

	// creating a temp dir but without a file
	tDir := t.TempDir()

	path := filepath.Join(tDir, "catalog.json")

	entries, err := catalog.LoadEntries(path)
	if err != nil {
		t.Fatalf("LoadEntries returned an error: %v: ", err)

	} else if len(entries) != 0 {
		t.Fatalf("expected 0 entries, got %d: ", len(entries))
	}
}

// TestLoadEntriesMalformedJSON to check invalid JSON
func TestLoadEntriesMalformedJSON(t *testing.T) {

	// creating a temp dir
	tDir := t.TempDir()

	data := []byte("[]not-json")

	path := filepath.Join(tDir, "data.json")
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatalf("Failed to create test file %s: %v", path, err)
	}

	entries, err := catalog.LoadEntries(path)
	if err == nil {
		t.Fatalf("Expected an error for malformed JSON, got: %v", entries)
	}
}

// TestSaveEntriesWriteToJSON
func TestSaveEntriesWriteToJSON(t *testing.T) {

	// create a temp directory
	tDir := t.TempDir()

	entries := []catalog.Entry{
		{
			Title:           "001",
			RelativePath:    "movie.mkv",
			DurationSeconds: 120,
		},
		{
			Title:           "002",
			RelativePath:    "movie2.mkv",
			DurationSeconds: 125,
		},
		{
			Title:           "003",
			RelativePath:    "movie3.mkv",
			DurationSeconds: 130,
		},
	}

	path := filepath.Join(tDir, "catalog.json")
	err := catalog.SaveEntries(path, entries)
	if err != nil {
		t.Fatalf("Failed to write into file %v:", err)
	}

	catalogs, err := catalog.LoadEntries(path)
	if err != nil {
		t.Fatalf("LoadEntries failed: %v", err)

	} else if !reflect.DeepEqual(catalogs, entries) {
		t.Fatalf("Entries don't match.\nExpected: %+v\nActual: %+v", entries, catalogs)
	}

}

// TestSaveEntriesReturnsErrorForInvalidPath will check for an invalid path
func TestSaveEntriesReturnsErrorForInvalidPath(t *testing.T) {
	// create a temp directory
	tDir := t.TempDir()

	// Create some dummy records
	entries := []catalog.Entry{
		{
			Title:           "001",
			RelativePath:    "movie.mkv",
			DurationSeconds: 120,
		},
		{
			Title:           "002",
			RelativePath:    "movie2.mkv",
			DurationSeconds: 125,
		},
		{
			Title:           "003",
			RelativePath:    "movie3.mkv",
			DurationSeconds: 130,
		},
	}

	path := filepath.Join(tDir, "missing", "catalog.json")
	err := catalog.SaveEntries(path, entries)
	if err == nil {
		t.Fatal("expected an error when saving to a missing directory")
	}

}
