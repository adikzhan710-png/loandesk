// Go 1.26 | catalog.test | Go runtime
package catalog

import (
	"errors"
	"strconv"
	"sync"
	"testing"
)

func TestRegistryBorrowAndReturn(t *testing.T) {
	registry := NewRegistry([]Book{{ID: 0}, {ID: 7, LoanDays: 30}})
	if got := registry.Total(); got != 2 {
		t.Errorf("Total() = %d, want 2", got)
	}
	if got := registry.Available(); got != 1 {
		t.Errorf("initial Available() = %d, want 1", got)
	}
	if holder, ok := registry.Holder(7); !ok || holder != EarlierLoan {
		t.Errorf("Holder(7) = %q, %t, want %q, true", holder, ok, EarlierLoan)
	}

	tests := []struct {
		name string
		call func() error
		want error
	}{
		{"borrow missing", func() error { return registry.Borrow(99, "A") }, ErrNotFound},
		{"return missing", func() error { return registry.Return(99, "A") }, ErrNotFound},
		{"return available", func() error { return registry.Return(0, "A") }, ErrNotBorrowed},
		{"borrow earlier loan", func() error { return registry.Borrow(7, "A") }, ErrOnLoan},
		{"borrow available", func() error { return registry.Borrow(0, "A") }, nil},
		{"borrow already borrowed", func() error { return registry.Borrow(0, "B") }, ErrOnLoan},
		{"return by wrong member", func() error { return registry.Return(0, "B") }, ErrNotBorrowed},
		{"return by holder", func() error { return registry.Return(0, "A") }, nil},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := test.call(); !errors.Is(err, test.want) {
				t.Errorf("error = %v, want %v", err, test.want)
			}
		})
	}

	if holder, ok := registry.Holder(0); ok {
		t.Errorf("returned book still has holder %q", holder)
	}
	if got := registry.Available(); got != 1 {
		t.Errorf("Available() after return = %d, want 1", got)
	}
}

func TestRegistryConcurrentBorrow(t *testing.T) {
	registry := NewRegistry([]Book{{ID: 0}})
	const members = 100
	var attempts [members]error
	start := make(chan struct{})
	var wg sync.WaitGroup

	for i := range members {
		wg.Go(func() {
			<-start
			attempts[i] = registry.Borrow(0, strconv.Itoa(i))
		})
	}
	close(start)
	wg.Wait()

	successes := 0
	for i, err := range attempts {
		switch {
		case err == nil:
			successes++
			if holder, ok := registry.Holder(0); !ok || holder != strconv.Itoa(i) {
				t.Errorf("Holder(0) = %q, %t, want %q, true", holder, ok, strconv.Itoa(i))
			}
		case !errors.Is(err, ErrOnLoan):
			t.Errorf("Borrow() error = %v, want ErrOnLoan", err)
		}
	}
	if successes != 1 {
		t.Errorf("successful borrows = %d, want 1", successes)
	}
}
