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
	directory := flag.String("dir", ".", "Directory to search for .mkv files")
	flag.Parse()

	// Check if the provided directory exists and is indeed a directory. If not, print an error message and exit the program.
	fmt.Println("Fetching movies...")
	movies, err := mkvreader.ReadPath(*directory)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading directory: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("Movie fetching completed.")

	
	// Call the Build function from the catalog package to process the list of movie paths, reading their durations and extracting titles. The function returns successfully processed entries and any recorded probe failures.
	entries, failures := catalog.Build(*directory, movies, mkvreader.ReadDuration)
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
}
