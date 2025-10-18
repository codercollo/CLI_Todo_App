// adding persistence to the To-do app
package main

import (
	"encoding/json"
	"os"
)

// Generic storage type that can handle any data type
type Storage[T any] struct {
	FileName string
}

// Creates a new Storage instance with a file name
func NewStorage[T any](fileName string) *Storage[T] {
	return &Storage[T]{FileName: fileName}
}

// Write/saves data of any type to the fields as JSON
func (s *Storage[T]) Save(data T) error {
	fileData, err := json.MarshalIndent(data, "", " ")
	if err != nil {
		return err

	}
	//Writes JSON data to the file with rw-r--r-- permissions
	return os.WriteFile(s.FileName, fileData, 0644)
}

// Loads JSON data from the file and unmarshals{decode to Go} it into the provide variable
// Reads and restores data from a JSON file
func (s *Storage[T]) Load(data *T) error {
	fileData, err := os.ReadFile(s.FileName)
	if err != nil {
		return err
	}
	//Decodes the JSON file content into the data struncture
	return json.Unmarshal(fileData, data)
}
