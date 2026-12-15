package main

import (
	"fmt"
	"time"
)

func main() {
	// done := make(chan struct{})

	// go func() {
	// 	fmt.Println("Working...")
	// 	time.Sleep(2 * time.Second)
	// 	done <- struct{}{}
	// }()

	// <- done
	// fmt.Println("Finished")


	numGoroutines := 3
	done := make(chan struct{})
	
	for i := 0; i < numGoroutines; i++ {
		go func(id int) {
			fmt.Printf("Goroutine %d working...\n", id)
			time.Sleep(time.Duration(id+1) * time.Second)
			fmt.Printf("Goroutine %d finished\n", id)
			done <- struct{}{}
		}(i)
	}
	
	// for i := 0; i < numGoroutines; i++ {
	// 	<-done// wait for the go routine to finish
	// }

	time.Sleep(5 * time.Second)
}