package routes

import (
	"os"
	"path/filepath"
	"time"
)

// FindAudioFile attempts to find the audio file in the monitor directory.
// It checks standard Asterisk/FreePBX directory structures based on the call date.
// Returns the relative path (if requested or found), the FileInfo, and an error.
func FindAudioFile(monitorDir, baseFilename string, callDate time.Time) (string, os.FileInfo, error) {
	// Standard extensions
	exts := []string{".wav", ".mp3", ""}
	
	year := callDate.Format("2006")
	month := callDate.Format("01")
	day := callDate.Format("02")

	// Relative paths to check
	possibleDirs := []string{
		"",
		filepath.Join(year, month, day),
		filepath.Join(year, month),
		filepath.Join(year),
	}

	for _, relDir := range possibleDirs {
		dir := filepath.Join(monitorDir, relDir)
		for _, ext := range exts {
			relPath := filepath.Join(relDir, baseFilename+ext)
			fullPath := filepath.Join(dir, baseFilename+ext)
			if info, err := os.Stat(fullPath); err == nil {
				return relPath, info, nil
			}
		}
	}
	
	return "", nil, os.ErrNotExist
}
