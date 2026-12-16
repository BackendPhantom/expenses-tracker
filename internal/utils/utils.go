package utils

import (
	"bufio"
	"expensetracker/internal/domain"
	"fmt"
	"math"
	"strings"
	"time"
)

func Menu(scanner *bufio.Scanner, title string, options ...string) string {
	fmt.Println("\n====", title, "====")
	for i, option := range options {
		fmt.Printf("%d. %s\n", i+1, option)
	}
	fmt.Print("Select an option: ")
	if !scanner.Scan() {
		return ""
	}
	return strings.TrimSpace(scanner.Text())
}

func CalculateNextOccurenceDate(startDate time.Time, frequency domain.RecurringExpenseFrequency) (time.Time, error) {
	switch frequency {
	case domain.DailyRecurring:
		return startDate.AddDate(0, 0, 1), nil
	case domain.WeeklyRecurring:
		return startDate.AddDate(0, 0, 7), nil
	case domain.MonthlyRecurring:
		return startDate.AddDate(0, 1, 0), nil
	case domain.YearlyRecurring:
		return startDate.AddDate(1, 0, 0), nil
	default:
		return time.Time{},
			fmt.Errorf("Invalid frequency: %s", frequency)
	}
}

func StringToLowerCase(text string) string {
	return strings.ToLower(text)
}
func StringToTitleCase(text string) string {
	return strings.ToTitle(text)
}

func ValidateExpenseAllocation(expenseAmount int64, totalAllocationAmount ...int64) error {
	if expenseAmount <= 0 {
		return fmt.Errorf("Expense amount must be greater than zero")
	}
	var totalAllocated int64
	for _, allocation := range totalAllocationAmount {
		if allocation <= 0 {
			return fmt.Errorf("Allocation amount must be greater than zero")
		}
		totalAllocated += allocation
	}

	if totalAllocated > expenseAmount {
		return fmt.Errorf("Total allocation amount (%d) exceeds the expense amount (%d)", totalAllocated, expenseAmount)
	}
	return nil
}

func SavetoKobo(amount float64) int64 {
	return int64(math.Round(amount * 100))
}


