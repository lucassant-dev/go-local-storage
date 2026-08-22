package json

import (
	"fmt"
	"io"
	"os"
	"path"
	"strings"
)

func handleFileToJson(name string) (string, error) {
	if err := validateFile(name); err != nil {
		return "", err
	}
	
	if !strings.HasSuffix(name, ".json") {
		name += ".json"
	}
	return name, nil
} 

func validateFile(name string) error {
	transversalPath := path.Clean(name) != name || strings.HasPrefix(name, "..")
	if transversalPath || strings.ContainsAny(name, ` .<>:"/\|?*`+"\x00") {
		return fmt.Errorf("Invalid file name: %s", name)
	}
	
	len := len(name)
	if len < 2 {
		return fmt.Errorf("Too short file name: %s", name)
	}
	if len > 30 {
		return fmt.Errorf("Too long file name: %s", name)
	}
	
	return nil
}

func openFile(path string) (*os.File, error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		file.Close()
		return nil, fmt.Errorf("Error opening file: %w", err)
	}

	info, err := file.Stat()
	if err != nil {
		file.Close()
		return nil, fmt.Errorf("Error opening file: %w", err)
	}

	if info.Size() == 0 {
		if err := writeEmptyArray(file); err != nil {
			return nil, err
		}
	}
	
	return file, nil
}

func writeEmptyArray(file *os.File) error {
	if err := file.Truncate(0); err != nil {
		return fmt.Errorf("Error truncating file: %w", err)
	}

	if err := pointToFileStart(file); err != nil {
		return err
	}
	
	if _, err := file.WriteString("[]"); err != nil {
		return fmt.Errorf("Error writing empty array on file: %w", err)
	}

	if err := pointToFileStart(file); err != nil {
		return err
	}
	
	return nil
}

func pointToFileStart(file *os.File) error {
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return fmt.Errorf("Error seeking file pointer: %w", err)
	}
	return nil
}
