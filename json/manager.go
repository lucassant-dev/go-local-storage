package json

import (
	"encoding/json"
	"fmt"
	"os"
	"path"
)

type Manager[T comparable] struct {
	file *os.File
}

func NewManager[T comparable](dirName string, fileName string) (*Manager[T], error) {
	jsonFileName, err := handleFileToJson(fileName)
	if err != nil {
		return nil, err
	}

	storagePath, err := createStorageDir(dirName, "storage")
	if err != nil {
		return nil, err
	}

	filePath := path.Join(storagePath, jsonFileName)

	file, err := openFile(filePath)
	if err != nil {
		return nil, err
	}

	return &Manager[T]{file}, nil
}

func (m Manager[T]) List() ([]T, error) {
	var list []T

	if err := json.NewDecoder(m.file).Decode(&list); err != nil {
		return nil, fmt.Errorf("Error reading storage file: %w", err)
	}

	return list, nil
}

func (m Manager[T]) Save(item T) error {
	list, err := m.List()
	if err != nil {
		return err
	}

	list = append(list, item)

	if err := pointToFileStart(m.file); err != nil {
		return err
	}
	
	if err := json.NewEncoder(m.file).Encode(list); err != nil {
		return fmt.Errorf("Error writing on file: %w", err)
	}

	if err := pointToFileStart(m.file); err != nil {
		return err
	}

	return nil
}

func (m Manager[T]) Close() error {
	return m.file.Close()
}
