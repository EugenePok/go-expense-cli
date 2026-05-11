package main

import (
	"fmt"
	"time"
)

type Expense struct {
	ID          int       `json:"id"`
	Description string    `json:"description"`
	Amount      float64   `json:"amount"`
	CreatedOn   time.Time `json:"created_on"`
}

func addExpense(desc string, amount float64) error {
	expenses, err := ReadFromFile()
	if err != nil {
		return err
	}

	expense := Expense{
		ID:          len(expenses) + 1,
		Description: desc,
		Amount:      amount,
		CreatedOn:   time.Now(),
	}
	expenses = append(expenses, expense)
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
