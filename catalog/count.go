// Go 1.26 | loandesk | Go runtime
package catalog

import (
	"fmt"
	"sync"
)

type Result struct {
	ID        int
	Available bool
}

func feed(books []Book, jobs chan<- Book, done <-chan struct{}) {
	defer close(jobs)
	for _, book := range books {
		select {
		case jobs <- book:
		case <-done:
			return
		}
	}
}

func worker(jobs <-chan Book, results chan<- Result, done <-chan struct{}) {
	for book := range jobs {
		select {
		case results <- Result{ID: book.ID, Available: book.Available()}:
		case <-done:
			return
		}
	}
}

func Run(books []Book, workers int, done <-chan struct{}) <-chan Result {
	if workers < 1 {
		panic("workers must be at least 1")
	}
	jobs := make(chan Book)
	results := make(chan Result)
	var wg sync.WaitGroup
	wg.Go(func() { feed(books, jobs, done) })
	for range workers {
		wg.Go(func() { worker(jobs, results, done) })
	}
	go func() {
		wg.Wait()
		close(results)
	}()
	return results
}

type Report struct {
	Records   int
	Available int
	Seen      map[int]int
}

func Collect(results <-chan Result) Report {
	report := Report{Seen: make(map[int]int)}
	for result := range results {
		report.Records++
		report.Seen[result.ID]++
		if result.Available {
			report.Available++
		}
	}
	return report
}

func (r Report) Verify(books []Book) error {
	if r.Records != len(books) || len(r.Seen) != len(books) {
		return fmt.Errorf("expected %d books, got %d results with %d distinct IDs", len(books), r.Records, len(r.Seen))
	}
	for _, book := range books {
		if r.Seen[book.ID] != 1 {
			return fmt.Errorf("book %d seen %d times", book.ID, r.Seen[book.ID])
		}
	}
	if want := Sequential(books); r.Available != want {
		return fmt.Errorf("expected %d available books, got %d", want, r.Available)
	}
	return nil
}

func WithMutex(books []Book, workers int) int {
	if workers < 1 {
		panic("workers must be at least 1")
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	count := 0
	for k := range workers {
		wg.Go(func() {
			for i := k; i < len(books); i += workers {
				if books[i].Available() {
					mu.Lock()
					count++
					mu.Unlock()
				}
			}
		})
	}
	wg.Wait()
	return count
}
