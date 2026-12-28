// Go 1.26 | a6 | Go runtime
package main

import (
	"fmt"
	"sync"
)

func withMutex() int {
	var wg sync.WaitGroup
	var mu sync.Mutex
	n := 0
	for range 2 {
		wg.Go(func() {
			for range 10000 {
				mu.Lock()
				n++
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	return n
}

func withChannel() int {
	totals := make(chan int)
	for range 2 {
		go func() {
			n := 0
			for range 10000 {
				n++
			}
			totals <- n
		}()
	}

	total := 0
	for range 2 {
		total += <-totals
	}
	return total
}

func main() {
	fmt.Println("mutex:", withMutex())
	fmt.Println("channel:", withChannel())
}
