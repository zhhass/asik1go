package main

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// ---------- Task 1: Month calendar ----------

const CalWidth = 21 // 7 cells of 3 characters

// daysIn returns the number of days in the month (day 0 of next month = last day of this one).
func daysIn(year int, month time.Month) int {
	return time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

func PrintCalendar(year int, month time.Month, mark int) {
	// Title centred over the 21-character grid.
	title := fmt.Sprintf("%s %d", month, year)
	pad := (CalWidth - len(title)) / 2
	if pad < 0 {
		pad = 0
	}
	fmt.Printf("%s%s\n", strings.Repeat(" ", pad), title)

	// Header: each name right-aligned in a 3-character cell.
	for _, d := range []string{"Mo", "Tu", "We", "Th", "Fr", "Sa", "Su"} {
		fmt.Printf("%3s", d)
	}
	fmt.Println()

	first := time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)
	offset := (int(first.Weekday()) + 6) % 7 // Monday = 0 ... Sunday = 6
	fmt.Print(strings.Repeat(" ", offset*3))

	n := daysIn(year, month)
	for d := 1; d <= n; d++ {
		if d == mark {
			fmt.Printf("*%2d", d) // marked day: '*' takes the leading space
		} else {
			fmt.Printf("%3d", d)
		}
		// New line after each Sunday, and after the last day (exactly one newline).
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

// ---------- Task 2: Catalog items ----------

type Item interface {
	ID() string
	Title() string
	LoanDays() int
}

type Book struct {
	id, title, author string
	pages             int
} // 21 days

type Magazine struct {
	id, title string
	issue     int
} // 7 days

type DVD struct {
	id, title string
	minutes   int
} // 3 days

func (b Book) ID() string     { return b.id }
func (b Book) Title() string  { return b.title }
func (b Book) LoanDays() int  { return 21 }
func (m Magazine) ID() string { return m.id }
func (m Magazine) Title() string {
	return m.title
}
func (m Magazine) LoanDays() int { return 7 }
func (d DVD) ID() string         { return d.id }
func (d DVD) Title() string      { return d.title }
func (d DVD) LoanDays() int      { return 3 }

// fmt.Stringer
func (b Book) String() string     { return fmt.Sprintf("Book %s %q", b.id, b.title) }
func (m Magazine) String() string { return fmt.Sprintf("Magazine %s %q", m.id, m.title) }
func (d DVD) String() string      { return fmt.Sprintf("DVD %s %q", d.id, d.title) }

// ByTitle implements sort.Interface (case-insensitive by title).
type ByTitle []Item

func (s ByTitle) Len() int      { return len(s) }
func (s ByTitle) Swap(i, j int) { s[i], s[j] = s[j], s[i] }
func (s ByTitle) Less(i, j int) bool {
	return strings.ToLower(s[i].Title()) < strings.ToLower(s[j].Title())
}

func DueDate(it Item, borrowed time.Time) time.Time {
	return borrowed.AddDate(0, 0, it.LoanDays())
}

func Describe(it Item) string {
	switch v := it.(type) {
	case Book:
		return fmt.Sprintf("by %s, %d pages", v.author, v.pages)
	case Magazine:
		return fmt.Sprintf("issue %d", v.issue)
	case DVD:
		return fmt.Sprintf("%d min", v.minutes)
	default:
		return ""
	}
}

// ---------- main ----------

func main() {
	// Task 1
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

	fmt.Println()

	// Task 2
	items := []Item{
		Book{"B-1", "The Gopher's Handbook", "A. Gopher", 352},
		Book{"B-2", "web Apps with Gin", "D. Coder", 280},
		Magazine{"M-3", "Algorithms Today", 7},
		Magazine{"M-7", "Go Monthly", 42},
		DVD{"D-1", "Gophers in Space", 95},
	}
	sort.Sort(ByTitle(items))

	borrowed := time.Date(2026, time.September, 1, 0, 0, 0, 0, time.UTC)
	for _, it := range items {
		fmt.Printf("%-4s %-21s %-24s due %s\n",
			it.ID(), it.Title(), Describe(it), DueDate(it, borrowed).Format("02 Jan 2006"))
	}

	var s fmt.Stringer = items[0].(fmt.Stringer)
	fmt.Println(s)
	fmt.Println(items[2])
}
