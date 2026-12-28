// Go 1.26 | catalog.test | Go runtime
package catalog

import (
	"errors"
	"strconv"
	"testing"
)

func TestSimulate(t *testing.T) {
	books := []Book{
		{ID: 42}, {ID: 7, LoanDays: 30}, {ID: 0}, {ID: 18, LoanDays: 5},
		{ID: 23}, {ID: 51}, {ID: 3, LoanDays: 14}, {ID: 64},
		{ID: 12, LoanDays: 7}, {ID: 77}, {ID: 90, LoanDays: 21}, {ID: 5},
	}
	ids := make([]int, len(books))
	for i, book := range books {
		ids[i] = book.ID
	}

	for _, count := range []int{1, 3, 8} {
		t.Run(strconv.Itoa(count)+" members", func(t *testing.T) {
			members := make([]string, count)
			for i := range members {
				members[i] = strconv.Itoa(i)
			}

			registry := NewRegistry(books)
			outcomes := Simulate(registry, members, ids)
			total := len(members) * len(ids)
			if len(outcomes) != total {
				t.Errorf("outcomes = %d, want %d", len(outcomes), total)
			}

			type attempt struct {
				member string
				id     int
			}

			attempts := make(map[attempt]int)
			holders := make(map[int]string)
			per_member := make(map[string]int)
			for _, outcome := range outcomes {
				attempts[attempt{outcome.Member, outcome.BookID}]++
				if outcome.Err != nil {
					if !errors.Is(outcome.Err, ErrOnLoan) {
						t.Errorf("unexpected error for book %d: %v", outcome.BookID, outcome.Err)
					}
					continue
				}
				if previous, ok := holders[outcome.BookID]; ok {
					t.Errorf("book %d lent to both %q and %q", outcome.BookID, previous, outcome.Member)
				}
				holders[outcome.BookID] = outcome.Member
				per_member[outcome.Member]++
			}

			for _, book := range books {
				want := EarlierLoan
				if book.Available() {
					want = holders[book.ID]
				}
				if holder, ok := registry.Holder(book.ID); !ok || holder != want {
					t.Errorf("Holder(%d) = %q, %t, want %q, true", book.ID, holder, ok, want)
				}
			}

			summary := Summarize(outcomes)
			if summary.Borrowed != 7 || summary.Rejected != total-7 {
				t.Errorf("summary = %+v, want 7 borrowed and %d rejected", summary, total-7)
			}
			for _, member := range members {
				if got, want := summary.PerMember[member], per_member[member]; got != want {
					t.Errorf("summary.PerMember[%q] = %d, want %d", member, got, want)
				}
				for _, id := range ids {
					if got := attempts[attempt{member, id}]; got != 1 {
						t.Errorf("member %q tried book %d %d times, want 1", member, id, got)
					}
				}
			}
		})
	}
}
