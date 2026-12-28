// Go 1.26 | catalog.test | Go runtime
package catalog

import (
	"slices"
	"strings"
	"testing"
)

func TestLoadCSV(t *testing.T) {
	input := "id,title,loan_days\n0,\"Go, by Example\",0\n7,Concurrency in Practice,30\n"
	want := []Book{
		{ID: 0, Title: "Go, by Example", LoanDays: 0},
		{ID: 7, Title: "Concurrency in Practice", LoanDays: 30},
	}

	got, err := LoadCSV(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got, want) {
		t.Errorf("LoadCSV() = %+v, want %+v", got, want)
	}
}

func TestLoadCSVInvalid(t *testing.T) {
	const header = "id,title,loan_days\n"
	tests := []struct {
		name   string
		input  string
		prefix string
	}{
		{"missing header", "", "line 1:"},
		{"incorrect header", "book_id,title,loan_days\n", "line 1:"},
		{"nonnumeric id", header + "x,Go,0\n", "line 2:"},
		{"fractional id", header + "1.5,Go,0\n", "line 2:"},
		{"negative id", header + "-1,Go,0\n", "line 2:"},
		{"empty title", header + "1,,0\n", "line 2:"},
		{"negative loan days", header + "1,Go,-1\n", "line 2:"},
		{"nonnumeric loan days", header + "1,Go,x\n", "line 2:"},
		{"fractional loan days", header + "1,Go,1.5\n", "line 2:"},
		{"missing field", header + "1,Go\n", "line 2:"},
		{"extra field", header + "1,Go,0,extra\n", "line 2:"},
		{"malformed quote", header + "1,\"Go,0\n", "line 2:"},
		{"duplicate id", header + "7,Go,0\n0,Data,0\n7,Go again,5\n", "line 4: duplicate id 7 (first seen on line 2)"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := LoadCSV(strings.NewReader(test.input))
			if err == nil || !strings.HasPrefix(err.Error(), test.prefix) {
				t.Errorf("LoadCSV() error = %v, want prefix %q", err, test.prefix)
			}
		})
	}
}
