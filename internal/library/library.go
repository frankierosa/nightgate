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

	// Declade indentiry as Identity struct.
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
