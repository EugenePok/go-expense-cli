package main

import "testing"

func TestSummaryCalculation(t *testing.T) {
	testcases := []struct {
		name     string
		expenses []Expense
		want     float64
	}{
		{"empty", []Expense{}, 0},
		{"single", []Expense{
			{Amount: 10},
		}, 10},
		{"multiple", []Expense{
			{Amount: 20},
			{Amount: 50},
			{Amount: 10},
		}, 80},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			got := calculateSummary(tc.expenses)
			if got != tc.want {
				t.Errorf("got %.2f, want %.2f", got, tc.want)
			}
		})
	}
}
