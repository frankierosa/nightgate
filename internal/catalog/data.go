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

// LoadEntries gives MergeEntries the saved records from the previous run. Keep Entry as it is and leave SaveEntries and the CLI wiring for later.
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
