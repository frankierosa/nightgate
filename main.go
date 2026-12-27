package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/frankierosa/nightgate/internal/catalog"
	"github.com/frankierosa/nightgate/internal/mkvreader"
)

func main() {
	// Define a command-line flag to specify the directory to search for .mkv files. The default value is set to the current directory (".").
	cmdDir := flag.String("dir", ".", "Directory to search for .mkv files")

	// Define a command-line flag to specify the catalog directory to search for json file. The default value is set to the current catalog directory (".").
	cmdCatalog := flag.String("catalog", "catalog.json", "Path to the catalog JSON file")

	flag.Parse()

	// LoadEntries reads catalog entries from a JSON file. If not exist, print an error message and exit the program.
	loadEntries, err := catalog.LoadEntries(*cmdCatalog)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading catalog: %v\n", err)
		os.Exit(1)
	}

	// Check if the provided directory exists and is indeed a directory. If not, print an error message and exit the program.
	fmt.Println("Fetching movies...")
	movies, err := mkvreader.ReadPath(*cmdDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading directory: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("Movie fetching completed.")

	// Call the Build function from the catalog package to process the list of movie paths, reading their durations and extracting titles. The function returns successfully processed entries and any recorded probe failures.
	entries, failures := catalog.Build(*cmdDir, movies, mkvreader.ReadDuration)
	if len(failures) > 0 {
		fmt.Println("Probe failures encountered:")
		for _, failure := range failures {
			fmt.Fprintf(os.Stderr, "Failed to probe %q: %v\n", failure.Path, failure.Err)
		}
	}

	// Print the results in a readable format, showing the title and duration in minutes.
	for _, entry := range entries {
		fmt.Printf("%s: %.2f minutes\n", entry.Title, entry.DurationSeconds/60)
	}

	// MergeEntries get entries and scanned and get the key as relative path and return the result.
	scanEntries := catalog.MergeEntries(loadEntries, entries)

	// saving entries into catalog.json
	saveErr := catalog.SaveEntries(*cmdCatalog, scanEntries)
	if saveErr != nil {
		fmt.Fprintf(os.Stderr, "Unable to save entries: %v\n", saveErr)
		os.Exit(1)
	}

}
