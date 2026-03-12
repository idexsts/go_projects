package main

import "fmt"

func main() {
	myInt := 6
	myFloat := 8.9
	var myFloatPoint *float64
	var myIntPointer *int
	myIntPointer = &myInt
	myFloatPoint = &myFloat
	fmt.Println(*myIntPointer)
	*myIntPointer = 7
	fmt.Println(*myIntPointer)
	fmt.Println(myInt)
	fmt.Println(*myFloatPoint)

}
