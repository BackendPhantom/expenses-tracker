package storage

import (
	"encoding/json"
	"errors"
	"expensetracker/internal/domain"
	"io"
	"os"
	"path/filepath"
)

// func WriteStateToFile(state interface{}, file io.Writer) error {
// 	// Implement the logic to write the state to the file
// 	os.ReadFile()
// 	os.WriteFile()
// 	json.CallMethodsWithLegacySemantics()
// 	return nil
// }

func File(dataItem domain.State) error {
	data, err := json.MarshalIndent(dataItem, "", "\t")
	if err != nil {
		return err
	}

	const filePath = "file.json"
	tempFile, err := os.CreateTemp(filepath.Dir(filePath), ".file.json-*")
	if err != nil {
		return err
	}
	tempPath := tempFile.Name()
	defer func() {
		_ = tempFile.Close()
		_ = os.Remove(tempPath)
	}()

	if err := tempFile.Chmod(0644); err != nil {
		return err
	}
	written, err := tempFile.Write(data)
	if err != nil {
		return err
	}
	if written != len(data) {
		return io.ErrShortWrite
	}
	if err := tempFile.Sync(); err != nil {
		return err
	}
	if err := tempFile.Close(); err != nil {
		return err
	}

	return os.Rename(tempPath, filePath)
}

func LoadState() (domain.State, error) {
	file, err := os.Open("file.json")
	if errors.Is(err, os.ErrNotExist) {
		return domain.NewState(), nil
	}
	if err != nil {
		return domain.State{}, err
	}
	defer file.Close()

	var state domain.State

	err = json.NewDecoder(file).Decode(&state)
	if errors.Is(err, io.EOF) {
		return domain.NewState(), nil
	}
	return state, err
}
