package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strconv"
	"time"
)

type Expense struct {
	ID          int       `json:"id"`
	Description string    `json:"description"`
	Amount      float64   `json:"amount"`
	CreatedOn   time.Time `json:"created_on"`
}

func addExpenseWithoutSave(expenses []Expense, desc string, amount float64) ([]Expense, error) {
	expense := Expense{
		ID:          len(expenses) + 1,
		Description: desc,
		Amount:      amount,
		CreatedOn:   time.Now(),
	}
	expenses = append(expenses, expense)
	return expenses, nil
}

func addExpense(desc string, amount float64) error {
	expenses, err := ReadFromFile()
	if err != nil {
		return err
	}
	expenses, err = addExpenseWithoutSave(expenses, desc, amount)
	return SaveToFile(expenses)
}

func getExpenses() ([]Expense, error) {
	expenses, err := ReadFromFile()
	if err != nil {
		return []Expense{}, err
	}
	return expenses, nil
}

func listExpense() error {
	expenses, err := getExpenses()
	if err != nil {
		return nil
	}
	fmt.Printf("%-4s %-20s %8s\n", "ID", "Description", "Amount")
	for _, e := range expenses {
		fmt.Printf("%-4d %-20s %8.2f\n", e.ID, e.Description, e.Amount)
	}
	return nil
}

func calculateSummary(expenses []Expense) float64 {
	var total float64
	for _, e := range expenses {
		total += e.Amount
	}
	return total
}

func summary() error {
	expenses, err := getExpenses()
	if err != nil {
		return nil
	}
	total := calculateSummary(expenses)
	fmt.Printf("Total: $%.2f\n", total)
	return nil
}

func uploadCsv(csvFilePath string) error {
	file, err := os.Open(csvFilePath)
	if err != nil {
		return err
	}
	defer file.Close()
	expenses, err := ReadFromFile()
	if err != nil {
		return err
	}
	reader := csv.NewReader(file)
	reader.FieldsPerRecord = 2
	if _, err := reader.Read(); err != nil {
		if err == io.EOF {
			return SaveToFile(expenses)
		}
		return err
	}
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		amount, parseErr := strconv.ParseFloat(record[1], 64)
		if parseErr != nil {
			return parseErr
		}
		expenses, err = addExpenseWithoutSave(expenses, record[0], amount)
		if err != nil {
			return err
		}
	}
	return SaveToFile(expenses)
}
