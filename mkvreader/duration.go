package mkvreader

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

// ReadDuration gets runtime via ffprobe.
func ReadDuration(path string) (float64, error) {
	excmd := exec.Command("ffprobe", "-v", "error", "-show_entries", "format=duration", "-of", "default=noprint_wrappers=1:nokey=1", path)

	output, err := excmd.Output()
	if err != nil {
		return 0, fmt.Errorf("ffprobe failed: %w: %s", err, output)
	}

	duration, err := strconv.ParseFloat(strings.TrimSpace(string(output)), 64)
	if err != nil {
		return 0, fmt.Errorf("parse ffprobe duration: %w", err)
	}
	return duration, nil
}
