// Go 1.26 | loandesk | Go runtime
package catalog

import (
	"encoding/csv"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
)

type Book struct {
	ID       int
	Title    string
	LoanDays int
}

func (b Book) Available() bool {
	return b.LoanDays == 0
}

func LoadCSV(r io.Reader) ([]Book, error) {
	reader := csv.NewReader(r)
	header, err := reader.Read()
	if err != nil || !slices.Equal(header, []string{"id", "title", "loan_days"}) {
		return nil, fmt.Errorf("line 1: expected header id,title,loan_days")
	}
	if line, _ := reader.FieldPos(0); line != 1 {
		return nil, fmt.Errorf("line 1: missing header")
	}

	var books []Book
	first_seen := make(map[int]int)
	for {
		row, err := reader.Read()
		if err == io.EOF {
			return books, nil
		}
		if err != nil {
			if e, ok := err.(*csv.ParseError); ok {
				return nil, fmt.Errorf("line %d: %w", e.Line, e.Err)
			}
			return nil, fmt.Errorf("line %d: %w", len(books)+2, err)
		}

		line, _ := reader.FieldPos(0)
		id, err := strconv.Atoi(row[0])
		if err != nil || id < 0 {
			return nil, fmt.Errorf("line %d: invalid id %q", line, row[0])
		}
		if first, ok := first_seen[id]; ok {
			return nil, fmt.Errorf("line %d: duplicate id %d (first seen on line %d)", line, id, first)
		}
		if strings.TrimSpace(row[1]) == "" {
			return nil, fmt.Errorf("line %d: empty title", line)
		}
		days, err := strconv.Atoi(row[2])
		if err != nil || days < 0 {
			return nil, fmt.Errorf("line %d: invalid loan_days %q", line, row[2])
		}
		first_seen[id] = line
		books = append(books, Book{ID: id, Title: row[1], LoanDays: days})
	}
}

func Sequential(books []Book) int {
	count := 0
	for _, book := range books {
		if book.Available() {
			count++
		}
	}
	return count
}
