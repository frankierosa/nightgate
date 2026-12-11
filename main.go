package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/frankierosa/nightgate/mkvreader"
)

// scannedMovie struct holds information about a scanned movie, including its file path, duration in seconds, and title, etc.
type scannedMovie struct {
	Path            string
	DurationSeconds float64
	Title           string
}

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

	// Call the ReadDuration function from the mkvreader package for each known MKV and check the result.
	var results []scannedMovie

	for _, path := range movies {
		duration, err := mkvreader.ReadDuration(path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Could not read duration for %q: %v\n", path, err)
			continue
		}

		// Extract the movie title from the file path by removing the directory and file extension.
		name := filepath.Base(path)
		movieTitle := strings.TrimSuffix(name, filepath.Ext(name))

		// Append the scanned movie information to the results slice.
		results = append(results, scannedMovie{
			Path:            path,
			DurationSeconds: duration,
			Title:           movieTitle, // Set the title to the extracted movie title
		})
	}

	// Print the results in a readable format, showing the title and duration in minutes.
	for _, movie := range results {
		fmt.Printf("%s: %.2f minutes\n", movie.Title, movie.DurationSeconds/60)
	}
}
