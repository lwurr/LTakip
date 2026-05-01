package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

const dataFileName = "data.json"

func defaultDataPath() string {
	exe, err := os.Executable()
	if err != nil {
		return dataFileName
	}
	return filepath.Join(filepath.Dir(exe), dataFileName)
}

func LoadData(path string) (DataStore, error) {
	var data DataStore

	content, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return DataStore{Records: []Record{}}, nil
	}
	if err != nil {
		return data, err
	}
	if len(content) == 0 {
		return DataStore{Records: []Record{}}, nil
	}
	if err := json.Unmarshal(content, &data); err != nil {
		return data, err
	}
	if data.Records == nil {
		data.Records = []Record{}
	}
	return data, nil
}

func SaveData(path string, data DataStore) error {
	if data.Records == nil {
		data.Records = []Record{}
	}
	content, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, content, 0644)
}

func ImportData(path string) (DataStore, error) {
	return LoadData(path)
}

func ExportData(path string, data DataStore) error {
	return SaveData(path, data)
}
