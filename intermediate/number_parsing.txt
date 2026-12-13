package main

import (
	"fmt"
	"strconv"
)

func main() {
	numStr := "12345"
	num, err := strconv.Atoi(numStr)
	if err != nil {
		fmt.Println("Can not convert to int")
	}
	fmt.Println("Parsed number: ", num)
	
	// used when we want specific size, or base...
	num1, err := strconv.ParseInt(numStr, 10, 32 )
	if err != nil {
		fmt.Println("Can not parse")
	}
	fmt.Println(num1)

	floatstr := "3.14"
	floatnum, err := strconv.ParseFloat(floatstr, 32)
	if err != nil {
		fmt.Printf("%s can not be parsed", floatstr)
	}

	fmt.Println(floatnum)

	
	binaryStr := "10101"
	num2, err := strconv.ParseInt(binaryStr, 10, 32 )
	if err != nil {
		fmt.Println("Can not parse")
	}
	fmt.Println(num2)
}