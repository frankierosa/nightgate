package mkvreader

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ReadPath reads the specified directory and prints the names of all .mkv files found, excluding those that start with "._". It also recursively searches through subdirectories.
func ReadPath(directory string) ([]string, error) {
	readDir, err := os.ReadDir(directory)
	if err != nil {
		return nil, err
	}

	// Initialize a slice to hold the paths of found .mkv files
	var movies []string
	for _, file := range readDir {
		if file.IsDir() {
			subMovies, err := ReadPath(filepath.Join(directory, file.Name()))
			if err != nil {
				return nil, err
			}
			movies = append(movies, subMovies...)
			continue
		}

		// Check if the file is an .mkv file and does not start with "._"
		name := file.Name()
		if !strings.HasPrefix(name, "._") && strings.EqualFold(filepath.Ext(name), ".mkv") {
			moviePath := filepath.Join(directory, name)
			fmt.Println("Found movie:", moviePath)
			movies = append(movies, moviePath)
		}
	}

	return movies, nil
}
