package main

import (
	"fmt"

	"github.com/frankierosa/nightgate/mkvreader"
)

// Struct declaration
type scannedMovie struct {
	Path            string
	DurationSeconds float64
}

func main() {
	// Specify the directory to search for .mkv files
	directory := "/Volumes/Movies" // Replace with the actual directory path

	// Call the ReadPath function from the mkvreader package to read the specified directory amd fetch .mkv files.
	fmt.Println("Fetching movies...")
	movies, err := mkvreader.ReadPath(directory)
	if err != nil {
		fmt.Println("Error fetching movies:", err)
		return
	}
	fmt.Println("Movie fetching completed.")

	// Call the ReadDuration function from the mkvreader package for each known MKV and check the result.
	var results []scannedMovie

	for _, path := range movies {
		duration, err := mkvreader.ReadDuration(path)
		if err != nil {
			fmt.Println("Error checking movie duration:", err)
			return
		}
		results = append(results, scannedMovie{
			Path:            path,
			DurationSeconds: duration,
		})
	}

	for _, movie := range results {
		fmt.Printf("%s: %.2f minutes\n", movie.Path, movie.DurationSeconds/60)
	}
}
