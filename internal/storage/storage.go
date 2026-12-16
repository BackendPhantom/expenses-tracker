package storage

import (
	"encoding/json"
	"errors"
	"expensetracker/internal/domain"
	"os"
)

// func WriteStateToFile(state interface{}, file io.Writer) error {
// 	// Implement the logic to write the state to the file
// 	os.ReadFile()
// 	os.WriteFile()
// 	json.CallMethodsWithLegacySemantics()
// 	return nil
// }

func File(dataItem domain.State) error{
	
	data, err := json.MarshalIndent(dataItem, "", "\t")
	if err != nil {
		return err
	}

	err = os.WriteFile("file.json", data, 0644)
	if err != nil {
		return err
	}
	println("bytes written successfully")
	return nil
}

func LoadState()(domain.State, error){
	// 
	file, err := os.Open("file.json")
	if errors.Is(err, os.ErrNotExist){
		return domain.NewState(), nil
	}
	if err != nil{
		return domain.State{}, err
	}
	defer file.Close()

	var state domain.State

	err = json.NewDecoder(file).Decode(&state)
	return state, err
}