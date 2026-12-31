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
	// creating a test case table to different scenario for whitepsace
	cases := []struct {
		name       string
		actualID   string
		expectedID string
		wantError  string
	}{
		{
			name:       "actual leading space",
			actualID:   " home-001",
			expectedID: "home-001",
			wantError:  "library ID cannot have leading or trailing whitespace",
		},
		{
			name:       "actual trailing space",
			actualID:   "home-001 ",
			expectedID: "home-001",
			wantError:  "library ID cannot have leading or trailing whitespace",
		},
		{
			name:       "expected leading space",
			actualID:   "home-001",
			expectedID: " home-001",
			wantError:  "catalog ID cannot have leading or trailing whitespace",
		},
		{
			name:       "expected trailing space",
			actualID:   "home-001",
			expectedID: "home-001 ",
			wantError:  "catalog ID cannot have leading or trailing whitespace",
		},
	}

	// Loop through the cases
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Create a temp directory.
			tempDir := t.TempDir()

			// Create identiry with Identity Stuct
			identity := Identity{
				ID:   tc.actualID,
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
				t.Fatalf("expected an error for ID %q", tc.actualID)
			}

		})
	}
}

// TestValidateIdentityMatchingID will test for matching IDs.
func TestValidateIdentityMatchingID(t *testing.T) {
	identity := Identity{
		ID:   "home-movies-001",
		Name: "Home Movie Library",
	}

	expectedID := "home-movies-001"

	err := ValidateIdentity(identity, expectedID)
	if err != nil {
		t.Fatalf("expected matching IDs to succeed, got error: %v", err)
	}
}

// TestValidateIdentityDifferentID will test for differnt IDs.
func TestValidateIdentityDifferentID(t *testing.T) {
	identity := Identity{
		ID:   "family-movies-002",
		Name: "Home Movie Library",
	}

	expectedID := "home-movies-001"

	err := ValidateIdentity(identity, expectedID)
	if err == nil {
		t.Fatal("expected an error for different library IDs")
	}
}

// TestValidateIdentityEmptyActualID will test for library IDs.
func TestValidateIdentityEmptyActualID(t *testing.T) {
	identity := Identity{
		ID:   "",
		Name: "Home Movie Library",
	}

	expectedID := "home-movies-001"

	err := ValidateIdentity(identity, expectedID)
	if err == nil {
		t.Fatal("expected an error for empty library IDs")
	}
}

// TestValidateIdentityEmptyExpectedID will test for empty expectedIDs.
func TestValidateIdentityEmptyExpectedID(t *testing.T) {
	identity := Identity{
		ID:   "home-movies-001",
		Name: "Home Movie Library",
	}

	expectedID := ""

	err := ValidateIdentity(identity, expectedID)
	if err == nil {
		t.Fatal("expected an error for empty expectedIDs")
	}
}

// TestValidateIdentityInvalidWhitespace will test for Identity invalid whitespace
func TestValidateIdentityInvalidWhitespace(t *testing.T) {
	// creating table driven testing diffent scenario for whitespace.
	cases := []struct {
		name       string
		actualID   string
		expectedID string
		wantError  string
	}{
		{
			name:       "actual leading space",
			actualID:   " home-001",
			expectedID: "home-001",
			wantError:  "library ID cannot have leading or trailing whitespace",
		},
		{
			name:       "actual trailing space",
			actualID:   "home-001 ",
			expectedID: "home-001",
			wantError:  "library ID cannot have leading or trailing whitespace",
		},
		{
			name:       "expected leading space",
			actualID:   "home-001",
			expectedID: " home-001",
			wantError:  "catalog ID cannot have leading or trailing whitespace",
		},
		{
			name:       "expected trailing space",
			actualID:   "home-001",
			expectedID: "home-001 ",
			wantError:  "catalog ID cannot have leading or trailing whitespace",
		},
	}

	// Loop through the cases
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			identity := Identity{
				ID: tc.actualID,
			}
			err := ValidateIdentity(identity, tc.expectedID)
			if err == nil {
				t.Fatal("expected a validation error")

			}
			if err.Error() != tc.wantError {
				t.Errorf("expected error %q, got %q", tc.wantError, err.Error())
			}
		})
	}
}
