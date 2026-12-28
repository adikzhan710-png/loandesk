// Go 1.26 | a5 | Go runtime
package main

import "fmt"

func produce(done <-chan struct{}) <-chan int {
	numbers := make(chan int)
	go func() {
		defer close(numbers)
		for n := 1; ; n++ {
			select {
			case numbers <- n:
			case <-done:
				return
			}
		}
	}()
	return numbers
}

func main() {
	done := make(chan struct{})
	numbers := produce(done)

	for range 3 {
		fmt.Println(<-numbers)
	}
	close(done)
	for range numbers {
	}
	fmt.Println("producer stopped")
}
