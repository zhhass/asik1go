package main

import (
	"fmt"
	"strings"
	"time"
)

const CalWidth = 21 // 7 cells of 3 characters

func daysIn(year int, month time.Month) int {
	return time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

func PrintCalendar(year int, month time.Month, mark int) {
	title := fmt.Sprintf("%s %d", month, year)
	pad := (CalWidth - len(title)) / 2
	if pad < 0 {
		pad = 0
	}
	fmt.Printf("%s%s\n", strings.Repeat(" ", pad), title)

	for _, d := range []string{"Mo", "Tu", "We", "Th", "Fr", "Sa", "Su"} {
		fmt.Printf("%3s", d)
	}
	fmt.Println()

	first := time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)
	offset := (int(first.Weekday()) + 6) % 7
	fmt.Print(strings.Repeat(" ", offset*3))

	n := daysIn(year, month)
	for d := 1; d <= n; d++ {
		if d == mark {
			fmt.Printf("*%2d", d)
		} else {
			fmt.Printf("%3d", d)
		}
		if (offset+d-1)%7 == 6 || d == n {
			fmt.Println()
		}
	}
}

func CountDays(year int, month time.Month) (workdays, weekend int) {
	n := daysIn(year, month)
	for d := 1; d <= n; d++ {
		switch time.Date(year, month, d, 0, 0, 0, 0, time.UTC).Weekday() {
		case time.Saturday, time.Sunday:
			weekend++
		default:
			workdays++
		}
	}
	return
}

func main() {
	PrintCalendar(2026, time.September, 15)
	fmt.Println()
	PrintCalendar(2026, time.November, 0)
	fmt.Println()
	PrintCalendar(2027, time.February, 0)
	fmt.Println()
	for _, c := range []struct {
		y int
		m time.Month
	}{{2026, time.September}, {2027, time.February}} {
		w, e := CountDays(c.y, c.m)
		fmt.Printf("%s %d: %d workdays, %d weekend days\n", c.m, c.y, w, e)
	}
}
