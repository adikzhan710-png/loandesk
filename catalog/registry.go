// Go 1.26 | loandesk | Go runtime
package catalog

import (
	"errors"
	"sync"
)

var (
	ErrNotFound    = errors.New("book not found")
	ErrOnLoan      = errors.New("book is already on loan")
	ErrNotBorrowed = errors.New("book is not on loan to this member")
)

const EarlierLoan = "(earlier loan)"

type Registry struct {
	ids   map[int]bool
	mu    sync.Mutex // Protects all reads and writes to loans.
	loans map[int]string
}

func NewRegistry(books []Book) *Registry {
	r := &Registry{ids: make(map[int]bool), loans: make(map[int]string)}
	for _, book := range books {
		r.ids[book.ID] = true
		if book.LoanDays > 0 {
			r.loans[book.ID] = EarlierLoan
		}
	}
	return r
}

func (r *Registry) Borrow(id int, member string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.ids[id] {
		return ErrNotFound
	}
	if _, taken := r.loans[id]; taken {
		return ErrOnLoan
	}
	r.loans[id] = member
	return nil
}

func (r *Registry) Return(id int, member string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.ids[id] {
		return ErrNotFound
	}
	if holder, taken := r.loans[id]; !taken || holder != member {
		return ErrNotBorrowed
	}
	delete(r.loans, id)
	return nil
}

func (r *Registry) Holder(id int) (string, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	holder, taken := r.loans[id]
	return holder, taken
}

func (r *Registry) Available() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.ids) - len(r.loans)
}

func (r *Registry) Total() int {
	return len(r.ids)
}
