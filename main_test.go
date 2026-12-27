package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestMissingLibraryPreservesCatalog checks the CLI's behavior when the
// library directory cannot be read. A missing drive must not erase saved data.
func TestMissingLibraryPreservesCatalog(t *testing.T) {
	// Keep the executable and fixture in a temporary directory so the test
	// cannot modify a personal catalog or require an external drive.
	dir := t.TempDir()
	binary := filepath.Join(dir, "nightgate")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	// Build the actual CLI so we can inspect its exit status and stderr.
	build := exec.Command("go", "build", "-o", binary, ".")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build NightGate: %v\n%s", err, output)
	}

	// Seed a valid catalog and retain the exact bytes for comparison.
	catalogPath := filepath.Join(dir, "catalog.json")
	original := []byte(`[{"Title":"Saved movie","RelativePath":"movie.mkv","DurationSeconds":120}]`)
	if err := os.WriteFile(catalogPath, original, 0600); err != nil {
		t.Fatalf("write catalog fixture: %v", err)
	}

	// The library path is deliberately absent. The CLI should stop before saving.
	cmd := exec.Command(binary, "-dir", filepath.Join(dir, "missing"), "-catalog", catalogPath)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	err := cmd.Run()
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) || exitErr.ExitCode() != 1 {
		t.Fatalf("expected exit status 1, got %v; stderr: %s", err, stderr.String())
	}
	if !strings.Contains(stderr.String(), "Error reading directory:") {
		t.Fatalf("expected directory error on stderr, got %q", stderr.String())
	}

	// Compare the file bytes to verify that the failed scan left it untouched.
	got, err := os.ReadFile(catalogPath)
	if err != nil {
		t.Fatalf("read catalog after scan: %v", err)
	}
	if !bytes.Equal(got, original) {
		t.Fatalf("catalog changed after failed scan: got %q, want %q", got, original)
	}
}
