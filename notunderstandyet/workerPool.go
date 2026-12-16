package main

import (
	"fmt"
	"time"
)

type ticketRequest struct {
	personID int
	numTickets int
	cost int
}

// simulate processing a request for tickets
func ticketProcessor(request <-chan ticketRequest, results chan<- int) {
	for req := range request {
		fmt.Printf("Processing %d ticket(e) of personID %d for the total cost of %d\n", req.numTickets, req.personID, req.cost)
		time.Sleep(time.Second)
		results <- req.personID
	}
}

func main() {
	numRequests := 5 
	price := 5
	ticketRequests := make(chan ticketRequest, numRequests)
	ticketResults := make(chan int)

	// start ticket processor/worker
	for range 3 {
		go ticketProcessor(ticketRequests, ticketResults)
	}

	// receive ticket request
	for i := 0; i < numRequests; i++ {
		ticketRequests <- ticketRequest{personID: i + 1, numTickets: i + 1, cost: price * (i + 1)}
	}
	close(ticketRequests)

	for range numRequests {
		personID := <- ticketResults
		fmt.Printf("Ticket request for personID %d has been processed\n", personID)
	}
}


// ==== BASIC WORKER POOL IMPLEMENTATION ====
// func worker(id int, tasks <- chan int, results chan<- int) {
// 	for task := range tasks {
// 		fmt.Printf("Worker id %d is processing task %d\n", id, task)
// 		time.Sleep(time.Second)
// 		results <- task * 2
// 	}
// }

// func main() {
// 	// workerPool used to manage a pool of workers to process tasks concurrently. workers here are goroutines that will be spawned to handle tasks from the taskQueue channel. The workerPool will listen for incoming tasks and distribute them to available workers for processing.
// 	numsWorkers := 3
// 	numsJobs := 10
// 	tasks := make(chan int, numsJobs)
// 	results := make(chan int, numsJobs)

// 	for i:= range numsWorkers {
// 		go worker(i, tasks, results)
// 	}

// 	// send values to the tasks channel
// 	for i := range numsJobs {
// 		tasks <- i
// 	}

// 	close(tasks)

// 	// collect the results
// 	for range numsJobs {
// 		results := <- results
// 		fmt.Println("Result: ", results)
// 	}
// }