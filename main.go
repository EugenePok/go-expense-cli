package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go-expense-cli <command> [args]")
		os.Exit(1)
	}

	var err error
	switch os.Args[1] {
	case "add":
		if len(os.Args) < 4 {
			fmt.Println("Usage: add <description> <amount>")
			os.Exit(1)
		}
		amount, parseErr := strconv.ParseFloat(os.Args[3], 64)
		if parseErr != nil {
			fmt.Println("Invalid amount : ", os.Args[3])
			os.Exit(1)
		}
		err = addExpense(os.Args[2], amount)

	case "list":
		listExpense()
	case "summary":
		summary()
	case "uploadCsv":
		err = uploadCsv(os.Args[2])
	case "uploadCsvConcurrent":
		err = uploadCsvConcurrent(os.Args[2])
	default:
		fmt.Println("Unknown command ", os.Args[1])
		os.Exit(1)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}
