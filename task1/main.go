package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

const CalWidth = 21

func daysIn(year int, month time.Month) int {
	return time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

func PrintCalendar(year int, month time.Month, mark int) {
	title := fmt.Sprintf("%s %d", month, year)
	fmt.Printf("%s%s\n", strings.Repeat(" ", max(0, (CalWidth-len(title))/2)), title)
	fmt.Println(" Mo Tu We Th Fr Sa Su")

	first := time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)
	column := (int(first.Weekday()) + 6) % 7
	fmt.Print(strings.Repeat("   ", column))

	days := daysIn(year, month)
	for day := 1; day <= days; day++ {
		cell := strconv.Itoa(day)
		if day == mark {
			cell = "*" + cell
		}
		fmt.Printf("%3s", cell)

		column++
		if column == 7 || day == days {
			fmt.Println()
			column = 0
		}
	}
}

func CountDays(year int, month time.Month) (workdays, weekend int) {
	for day := 1; day <= daysIn(year, month); day++ {
		switch time.Date(year, month, day, 0, 0, 0, 0, time.UTC).Weekday() {
		case time.Saturday, time.Sunday:
			weekend++
		default:
			workdays++
		}
	}
	return workdays, weekend
}

func main() {
	PrintCalendar(2026, time.September, 15)
	fmt.Println()
	PrintCalendar(2026, time.November, 0)
	fmt.Println()
	PrintCalendar(2027, time.February, 0)
	fmt.Println()

	for _, m := range []struct {
		year  int
		month time.Month
	}{{2026, time.September}, {2027, time.February}} {
		workdays, weekend := CountDays(m.year, m.month)
		fmt.Printf("%s %d: %d workdays, %d weekend days\n", m.month, m.year, workdays, weekend)
	}
}
