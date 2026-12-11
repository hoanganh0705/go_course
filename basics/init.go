package main

import "fmt"

func init () {
	fmt.Println("Initializing package...")
}


func init () {
	fmt.Println("Initializing package2...")
}

func init () {
	fmt.Println("Initializing package3...")
}

func main() {
	// the init function is a special function that can be declared in any package 
	// it used to perform initialization tasks for the package before it is used 
	// the init function has no parameters and no return values, it's declared like any other function, but with the name init 
	// go executes init function automatically when the package is initialized 
	// this happens before the main function is executed
	// within a single package, go executes init functions in the order in which they are declared 
	// if there are mutiple init functions, they execute sequentially following their textual order in the package file 
}