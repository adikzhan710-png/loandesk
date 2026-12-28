// Go 1.26 | loandesk | Go runtime
package catalog

import "sync"

type Outcome struct {
	Member string
	BookID int
	Err    error
}

func Simulate(reg *Registry, members []string, ids []int) []Outcome {
	results := make(chan Outcome)
	var wg sync.WaitGroup
	for k, member := range members {
		wg.Go(func() {
			for i := range ids {
				id := ids[(k+i)%len(ids)]
				err := reg.Borrow(id, member)
				results <- Outcome{Member: member, BookID: id, Err: err}
			}
		})
	}
	go func() {
		wg.Wait()
		close(results)
	}()

	var outcomes []Outcome
	for result := range results {
		outcomes = append(outcomes, result)
	}
	return outcomes
}

type Summary struct {
	Borrowed  int
	Rejected  int
	PerMember map[string]int
}

func Summarize(outcomes []Outcome) Summary {
	s := Summary{PerMember: make(map[string]int)}
	for _, outcome := range outcomes {
		if outcome.Err != nil {
			s.Rejected++
		} else {
			s.Borrowed++
			s.PerMember[outcome.Member]++
		}
	}
	return s
}
