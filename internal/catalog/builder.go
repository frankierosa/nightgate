package catalog

import (
	"path/filepath"
	"strings"
)

// Entry struct holds information about a scanned movie, including its file path, duration in seconds, and title, etc.
type Entry struct {
	Title           string
	RelativePath    string
	DurationSeconds float64
}

// ProbeFailure struct holds information about a failed probe attempt, including the file path and the error encountered.
type ProbeFailure struct {
	Path string
	Err  error
}

// Build processes a list of file paths, reading their durations and extracting titles, while handling any probe failures that occur during the process.Then, return the successfully processed entries and any recorded probe failures.
func Build(
	libraryRoot string,
	paths []string,
	readDuration func(path string) (float64, error),
) (entries []Entry, failures []ProbeFailure) {

	// Iterate over each provided file path, attempting to read its duration and extract its title. If a probe failure occurs, it is recorded, and the function continues processing the remaining paths.
	for _, path := range paths {
		duration, err := readDuration(path)
		if err != nil {
			failures = append(failures, ProbeFailure{Path: path, Err: err})
			continue
		}

		// Extract the movie title from the file path by removing the directory and file extension.
		name := filepath.Base(path)
		movieTitle := strings.TrimSuffix(name, filepath.Ext(name))

		// Calculate the relative path of the movie file with respect to the library root.
		relativePath, err := filepath.Rel(libraryRoot, path)
		if err != nil {
			failures = append(failures, ProbeFailure{Path: path, Err: err})
			continue
		}

		// Append the scanned movie information to the results slice.
		entries = append(entries, Entry{
			RelativePath:    relativePath,
			DurationSeconds: duration,
			Title:           movieTitle, // Set the title to the extracted movie title
		})
	}
	return entries, failures
}
