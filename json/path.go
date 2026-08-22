package json

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func createStorageDir(pathDirs ...string) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("Error accessing user's home dir: %w", err)
	}

	for i := range pathDirs {
		if err := validateDir(pathDirs[i]); err != nil {
			return "", err
		}
	}

	finalPathDirs := append([]string{home, ".local", "share"}, pathDirs...)
	path := filepath.Join(finalPathDirs...)
	
	if err := os.MkdirAll(path, 0700); err != nil {
		return "", fmt.Errorf("Error creating storage directory %s: %w", path, err)
	}

	return path, nil
}

func validateDir(name string) error {
	transversalPath := filepath.Clean(name) != name || strings.HasPrefix(name, "..")
	if transversalPath || strings.ContainsAny(name, ` .<>:"/\|?*`+"\x00") {
		return fmt.Errorf("Invalid directory name: %s", name)
	}

	len := len(name)
	if len < 2 {
		return fmt.Errorf("Too short directory name: %s", name)
	}
	if len > 30 {
		return fmt.Errorf("Too long directory name: %s", name)
	}

	return nil
}
