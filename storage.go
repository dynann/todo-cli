package main

import (
	"encoding/json"
	"os"
)

type Storage[T any] struct {
	FileName string
}

func NewStorage[T any](fileName string) *Storage[T] {
	return &Storage[T]{FileName: fileName}
}

func (s *Storage[T]) save(data T) error {
	fileData, err := json.MarshalIndent(data, "", "   ") //convert string into json pretty
	if err != nil {
		return err
	}

	return os.WriteFile(s.FileName, fileData, 0644) // write data to file, 0644 is permission, owner can read/write, others can read
}

func (s *Storage[T]) Load(data *T) error {
	fileData, err := os.ReadFile(s.FileName)
	if err != nil {
		return err
	}

	//convert json, and populate data 
	//decode back to provided variable
	return json.Unmarshal(fileData, data) 
}