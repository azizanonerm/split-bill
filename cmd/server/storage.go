package main

import (
	"encoding/json"
	"os"
)

const dataFile = "data.json"

func loadStore() error {
	store = Store{NextGroupID: 1, NextMemberID: 1, NextExpenseID: 1}

	file, err := os.Open(dataFile)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	defer file.Close()

	if err := json.NewDecoder(file).Decode(&store); err != nil {
		return err
	}
	if store.NextGroupID == 0 {
		store.NextGroupID = 1
	}
	if store.NextMemberID == 0 {
		store.NextMemberID = 1
	}
	if store.NextExpenseID == 0 {
		store.NextExpenseID = 1
	}
	return nil
}

func saveStore() error {
	file, err := os.Create(dataFile)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	return encoder.Encode(store)
}
