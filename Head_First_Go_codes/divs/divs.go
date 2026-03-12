package main

import "fmt"

func NumberOfDivs(a int, b int, d int) int {
	low := (a + d - 1) / d
	up := b / d
	return up - low + 1
}

func main() {
	var a, b, d int
	fmt.Scan(&a, &b, &d)
	fmt.Println(NumberOfDivs(a, b, d))
}
