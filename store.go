package main

import (
	"encoding/json"
	"os"
)

const fileName = "expense.json"

func SaveToFile(expenses []Expense) error {
	data, err := json.MarshalIndent(expenses, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(fileName, data, 0644)
}

func ReadFromFile() ([]Expense, error) {
	data, err := os.ReadFile(fileName)
	if err != nil {
		if os.IsNotExist(err) {
			return []Expense{}, nil
		}
		return nil, err
	}

	var expense []Expense
	err = json.Unmarshal(data, &expense)
	if err != nil {
		return nil, err
	}
	return expense, nil
}
