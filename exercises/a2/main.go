// Go 1.26 | a2 | Go runtime
package main

import "fmt"

func main() {
	ids := make(chan int)
	go func() {
		ids <- 42
	}()
	fmt.Println(<-ids)

	snapshot := []int{42, 7, 0, 18, 23, 51}
	snapshot_ids := make(chan int)
	go func() {
		for _, id := range snapshot {
			snapshot_ids <- id
		}
	}()

	for i := range len(snapshot) {
		if i > 0 {
			fmt.Print(" ")
		}
		fmt.Print(<-snapshot_ids)
	}
	fmt.Println()
}
