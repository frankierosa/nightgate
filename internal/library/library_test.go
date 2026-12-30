package library

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

// TestReadIdentityValid valided values store into id and name fields.
func TestReadIdentityValid(t *testing.T) {
	// Create a temp directory.
	tempDir := t.TempDir()

	// Create some JSON records.
	data := []byte(`{
    "id": "home-movies-001",
    "name": "Home Movie Library"
}`)

	// Create a marker ".nightgate-library" into temp directory.
	path := filepath.Join(tempDir, ".nightgate-library")
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatalf("failed to create test file %s: %v", path, err)
	}

	// Read the identity with the temporary directory.
	ridentity, err := ReadIdentity(tempDir)
	if err != nil {
		t.Fatalf("ReadIdentity returned an error: %v", err)

	} else if ridentity.ID != "home-movies-001" || ridentity.Name != "Home Movie Library" {
		t.Fatalf("unexpected identity: %+v", ridentity)
	}
}

// TestReadIdentityMissingMarker will check for missing marker.
func TestReadIdentityMissingMarker(t *testing.T) {
	// Create a temp directory.
	tempDir := t.TempDir()

	// Read the identity with the temporary directory.
	_, err := ReadIdentity(tempDir)
	if err == nil {
		t.Fatalf("ReadIdentity returned an error: %v", err)

	} else if !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("expected a missing file error, got %v", err)
	}
}

func TestReadIdentityInvalidJSON(t *testing.T) {
	// Create a temp directory.
	tempDir := t.TempDir()

	// Create an invalid JSON.
	data := []byte(`{
    "id": .,
    "name": 
}`)

	// Create a marker ".nightgate-library" into temp directory.
	path := filepath.Join(tempDir, ".nightgate-library")
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatalf("failed to create test file %s: %v", path, err)
	}

	// Read the identity with the temporary directory.
	_, err := ReadIdentity(tempDir)
	if err == nil {
		t.Fatal("expected an error for malformed JSON")
	}
}

// TestReadIdentityEmptyID test an empty id.
func TestReadIdentityEmptyID(t *testing.T) {
	// Create a temp directory.
	tempDir := t.TempDir()

	// Create an JSON. The ID is empty, which makes the identity invalid.
	data := []byte(`{
    "id": "",
	"name": "Home Movie Library"
}`)

	// Create a marker ".nightgate-library" into temp directory.
	path := filepath.Join(tempDir, ".nightgate-library")
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatalf("failed to create test file %s: %v", path, err)
	}

	// Read the identity with the temporary directory.
	_, err := ReadIdentity(tempDir)
	if err == nil {
		t.Fatal("expected an error for an empty library ID")
	}
}

// TestReadIdentityInvalidWhitespaceID test invalid whitespaceID for different scenarios.
func TestReadIdentityInvalidWhitespaceID(t *testing.T) {
	// creating table driven testing
	cases := []struct {
		name string
		id   string
	}{
		{"blank", "   "},
		{"leading space", " home-movies-001"},
		{"trailing space", "home-movies-001 "},
	}

	// Loop through the cases
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Create a temp directory.
			tempDir := t.TempDir()

			// Create identiry with Identity Stuct
			identity := Identity{
				ID:   tc.id,
				Name: "Home Movie Library",
			}

			// data will get the decode json id and name
			data, err := json.Marshal(identity)
			if err != nil {
				t.Fatalf("failed to encode identity: %v", err)
			}

			// Create a marker ".nightgate-library" into temp directory.
			path := filepath.Join(tempDir, ".nightgate-library")
			if err := os.WriteFile(path, data, 0644); err != nil {
				t.Fatalf("failed to create test file %s: %v", path, err)
			}

			// Read the identity with the temporary directory.
			_, err = ReadIdentity(tempDir)
			if err == nil {
				t.Fatalf("expected an error for ID %q", tc.id)
			}

		})
	}
}
