package library

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// Define Indetity struct to crea ID and Name Fields.
type Identity struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// ReadIdentity will read from the path(root) and return the json decode.
func ReadIdentity(root string) (Identity, error) {
	// Define root path
	file := filepath.Join(root, ".nightgate-library")

	// read the file from root path
	readFile, err := os.ReadFile(file)
	if err != nil {
		return Identity{}, err
	}

	// Declade identity as Identity struct.
	var identity Identity

	// Decode the bytes into an Identity using json.Unmarshal.
	decErr := json.Unmarshal(readFile, &identity)
	if decErr != nil {
		return Identity{}, decErr
	}

	if strings.TrimSpace(identity.ID) == "" {
		return Identity{}, errors.New("library ID is empty or missing")

	} else if strings.TrimSpace(identity.ID) != identity.ID {
		return Identity{}, errors.New("library ID cannot have leading or trailing whitespace")

	}

	return identity, nil
}

// ValidateIdentity check and compare libray and return when the IDs match.
func ValidateIdentity(identity Identity, expectedID string) error {

	// Verifies that the dentity.ID contains a value and has no surrounding whitespace.
	if strings.TrimSpace(identity.ID) == "" {
		return errors.New("library ID is empty or missing")

	} else if strings.TrimSpace(identity.ID) != identity.ID {
		return errors.New("library ID cannot have leading or trailing whitespace")
	}

	// Verifies that the expectedID contains a value and has no surrounding whitespace.
	if strings.TrimSpace(expectedID) == "" {
		return errors.New("catalog ID is empty or missing")

	} else if strings.TrimSpace(expectedID) != expectedID {
		return errors.New("catalog ID cannot have leading or trailing whitespace")
	}

	if identity.ID != expectedID {
		return errors.New("library ID and catalog ID don't match")
	}

	return nil
}
