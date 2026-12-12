package utils

import (
	"bufio"
	"expensetracker/internal/domain"
	"fmt"
	"os"
	"strings"
	"time"
)

func Menu(title string, options ...string) string {
	scanner := bufio.NewScanner(os.Stdin)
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

func StringToLowerCase(text string)string{
	return StringToLowerCase(text)
}