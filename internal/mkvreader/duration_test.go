package mkvreader_test

import (
	"errors"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/frankierosa/nightgate/internal/mkvreader"
)

// TestReadDurationValidMKV tests the ReadDuration function with a valid MKV file to ensure it returns the correct duration.
func TestReadDurationValidMKV(t *testing.T) {
	mkvFile, err := mkvreader.ReadDuration(filepath.Join("testdata", "two-seconds.mkv"))
	if err != nil {
		t.Fatalf("Error reading MKV duration: %v", err)
	}
	if math.IsNaN(mkvFile) {
		t.Fatalf("Expected a numeric duration, got: %v", mkvFile)
	}
	if math.Abs(mkvFile-2.0) > 0.01 {
		t.Fatalf("ReadDuration returned %.6f seconds, want about 2.0", mkvFile)
	}
}

// TestReadDurationInvalidMKV tests the ReadDuration function with an invalid MKV file to ensure it returns an error and includes the expected ffprobe diagnostic message.
func TestReadDurationInvalidMKV(t *testing.T) {
	mkvFile := filepath.Join(t.TempDir(), "bad.mkv")
	err := os.WriteFile(mkvFile, []byte("not a valid mkv file"), 0644)
	if err != nil {
		t.Fatalf("Error creating temporary file: %v", err)
	}

	_, err = mkvreader.ReadDuration(mkvFile)
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		t.Fatalf("Expected an exit error, got: %v", err)
	}
	if !strings.Contains(err.Error(), "Invalid data found when processing input") {
		t.Fatalf("Expected ffprobe diagnostic, got: %v", err)
	}
}
