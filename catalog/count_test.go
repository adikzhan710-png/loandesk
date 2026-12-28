// Go 1.26 | catalog.test | Go runtime
package catalog

import (
	"strconv"
	"testing"
	"testing/synctest"
)

func TestCounts(t *testing.T) {
	tests := []struct {
		name  string
		books []Book
		want  int
	}{
		{"empty", nil, 0},
		{"all available", []Book{{ID: 1}, {ID: 2}}, 2},
		{"all on loan", []Book{{ID: 1, LoanDays: 1}, {ID: 2, LoanDays: 3}}, 0},
		{"only id zero", []Book{{ID: 0}}, 1},
		{"lecture snapshot", []Book{
			{ID: 42}, {ID: 7, LoanDays: 30}, {ID: 0},
			{ID: 18, LoanDays: 5}, {ID: 23}, {ID: 51},
		}, 4},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := Sequential(test.books); got != test.want {
				t.Errorf("Sequential() = %d, want %d", got, test.want)
			}
			for _, workers := range []int{1, 2, 8} {
				t.Run(strconv.Itoa(workers)+" workers", func(t *testing.T) {
					report := Collect(Run(test.books, workers, nil))
					if err := report.Verify(test.books); err != nil {
						t.Errorf("Verify() = %v", err)
					}
					if report.Available != test.want {
						t.Errorf("Collect().Available = %d, want %d", report.Available, test.want)
					}
					if got := WithMutex(test.books, workers); got != test.want {
						t.Errorf("WithMutex() = %d, want %d", got, test.want)
					}
				})
			}
		})
	}
}

func TestVerifyRejectsInvalidReports(t *testing.T) {
	books := []Book{{ID: 0}, {ID: 7, LoanDays: 30}}
	tests := []struct {
		name   string
		report Report
	}{
		{"missing id", Report{Records: 1, Available: 1, Seen: map[int]int{0: 1}}},
		{"duplicate id", Report{Records: 2, Available: 1, Seen: map[int]int{0: 2}}},
		{"wrong id", Report{Records: 2, Available: 1, Seen: map[int]int{0: 1, 5: 1}}},
		{"wrong count", Report{Records: 2, Available: 2, Seen: map[int]int{0: 1, 7: 1}}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := test.report.Verify(books); err == nil {
				t.Error("Verify() accepted an invalid report")
			}
		})
	}
}

func TestRunCancelWithoutReceiving(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		done := make(chan struct{})
		results := Run([]Book{{ID: 0}, {ID: 7}, {ID: 42}}, 2, done)
		synctest.Wait()
		close(done)
		synctest.Wait()

		select {
		case result, ok := <-results:
			if !ok {
				return
			}
			t.Errorf("received %+v after cancellation, want a closed channel", result)
		default:
			t.Error("results was still open after cancellation")
		}

		// Let the goroutines finish even when a worker lacks cancellation.
		for range results {
		}
	})
}

func TestRunCancelAfterOneResult(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		done := make(chan struct{})
		results := Run([]Book{{ID: 0}, {ID: 7}, {ID: 42}}, 2, done)

		if _, ok := <-results; !ok {
			t.Fatal("results closed before the first book")
		}
		close(done)
		for range results {
		}
	})
}
