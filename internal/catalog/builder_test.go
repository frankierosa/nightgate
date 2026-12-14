package catalog_test

import (
	"fmt"
	"testing"

	"github.com/frankierosa/nightgate/internal/catalog"
)

// TestBuildContinuesAfterProbeFailure tests that the Build function continues processing other paths even after encountering a probe failure.
func TestBuildContinuesAfterProbeFailure(t *testing.T) {
	// Mock readDuration function that simulates a probe failure for a specific path.
	mockReadDuration := func(path string) (float64, error) {
		if path == "fail.mkv" {
			return 0, fmt.Errorf("probe failure")
		}
		return 120.0, nil // Return a dummy duration for other paths
	}

	paths := []string{"movie1.mkv", "fail.mkv", "movie2.mkv"}
	libraryRoot := "."

	entries, failures := catalog.Build(libraryRoot, paths, mockReadDuration)

	// Check that the probe failure is recorded.
	if len(failures) != 1 {
		t.Fatalf("Expected 1 probe failure, got %d", len(failures))
	}

	if failures[0].Path != "fail.mkv" {
		t.Errorf("Expected probe failure for 'fail.mkv', got '%s'", failures[0].Path)
	}

	// Check that the successful entries are recorded.
	if len(entries) != 2 {
		t.Fatalf("Expected 2 successful entries, got %d", len(entries))
	}

	expectedTitles := []string{"movie1", "movie2"}
	for i, entry := range entries {
		if entry.Title != expectedTitles[i] {
			t.Errorf("Expected title '%s', got '%s'", expectedTitles[i], entry.Title)
		}
	}
}
