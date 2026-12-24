package catalog

import (
	// JSON package from the standard library
	"encoding/json"
	"errors"
	"io/fs"
	"os"
)

// MergeEntries get entries and scanned and get the key as relative path and return the result.
func MergeEntries(entries, scanned []Entry) []Entry {

	var result []Entry

	// Create a map to hold the path entries, using the relative path as the key.
	byPath := make(map[string]Entry)

	for _, entry := range entries {
		byPath[entry.RelativePath] = entry
	}

	for _, scan := range scanned {
		byPath[scan.RelativePath] = scan
	}

	for _, entry := range byPath {
		result = append(result, entry)
	}

	return result
}

// LoadEntries reads catalog entries from a JSON file.
func LoadEntries(path string) ([]Entry, error) {
	r, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil

	} else if err != nil {
		return nil, err
	}

	//Slice to store the Json-encode data into []Entry.
	var entries []Entry

	decodeErr := json.Unmarshal(r, &entries)
	if decodeErr != nil {
		return nil, decodeErr
	}

	return entries, nil
}

// SaveEntries it writes the entries as JSON to the supplied path
func SaveEntries(path string, entries []Entry) error {
	data, err := json.Marshal(entries)
	if err != nil {
		return err
	}

	wrErr := os.WriteFile(path, data, 0644)
	if wrErr != nil {
		return wrErr
	}
	return nil
}
