package main

import "fmt"

func main() {
	// channels are a way for goroutines to communicate with each other and synchronize their execution.
	// they provide a means to send and receive values of a specified type between goroutines.

	// greetString := "Hello"
	// greetings := make(chan string) // an unbuffered channel has this characteristic: the sender and receiver must be ready to communicate with each other.
	
	// greetings <- greetString // blocking because it is continously trying to receive values, it is ready to receive continous flow of data.

	// receiver := <- greetings
	// fmt.Println(receiver)

	greetings := make(chan string)
	greetString := "Hello"

	go func () {
		greetings <- greetString
	}()

	receiver := <- greetings
	fmt.Println(receiver)
}