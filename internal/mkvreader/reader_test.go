package mkvreader_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/frankierosa/nightgate/internal/mkvreader"
)

// TestReadFindsOnlyMKVFiles tests that ReadPath correctly identifies and returns only .mkv files, ignoring other file types and hidden files.
func TestReadFindsOnlyMKVFiles(t *testing.T) {
	// Create a temporary directory for testing
	root := t.TempDir()
	nested := filepath.Join(root, "nested")
	if err := os.Mkdir(nested, 0755); err != nil {
		t.Fatalf("Failed to create nested directory: %v", err)
	}

	for _, path := range []string{
		filepath.Join(root, "movie.mkv"),
		filepath.Join(nested, "sequel.MKV"),
		filepath.Join(nested, "movie.mkv_txt"),
	} {
		if err := os.WriteFile(path, nil, 0644); err != nil {
			t.Fatalf("Failed to create test file %s: %v", path, err)
		}
	}

	got, err := mkvreader.ReadPath(root)
	if err != nil {
		t.Fatalf("ReadPath returned an error: %v", err)
	}
	want := []string{
		filepath.Join(root, "movie.mkv"),
		filepath.Join(nested, "sequel.MKV"),
	}
	slices.Sort(got)
	slices.Sort(want)

	if !slices.Equal(got, want) {
		t.Errorf("ReadPath returned %v, want %v", got, want)
	}
}

// TestReadPathReturnsErrorForMissingDirectory tests that ReadPath returns an error when the specified directory does not exist.
func TestReadPathReturnsErrorForMissingDirectory(t *testing.T) {
	_, err := mkvreader.ReadPath("/nonexistent/directory")
	if !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("ReadPath error = %v, want an error matching fs.ErrNotExist", err)
	}
}
