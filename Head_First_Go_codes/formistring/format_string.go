package main

import "fmt"

//тут просто лежит пробный код с форматированным выводом
func main() {
	resultString := fmt.Sprintf("%0.2f\n", 1.0/3.0)
	fmt.Println(resultString)
	fmt.Printf("%#v %#v %#v\n\n", "", "\n", "\t")
	fmt.Printf("%12s | %s\n", "Product", "Cost in Cents")
	fmt.Println("-----------------------------")
	fmt.Printf("%12s | %2d\n", "Stamps", 50)
	fmt.Printf("%12s | %2d\n", "Paper Clips", 5)
	fmt.Printf("%12s | %2d\n", "Tape", 99)
}
