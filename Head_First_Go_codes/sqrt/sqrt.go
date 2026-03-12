package main

import "fmt"

func main() {
	x := 2.0

	ans := sqrt(x)
	fmt.Println(ans)

	y := 5
	//z := 3
	if (y>>1)&1 != 0 {
		fmt.Println("yes")
	} else {
		fmt.Println("no")
	}
	r := 11
	r = r & (^2)
	fmt.Println(r)
}
func sqrt(x float64) float64 {
	l := 0.0
	r := x
	var m float64
	for i := 0; i < 100; i++ {
		m = (l + r) / 2
		if m*m < x {
			l = m
		} else {
			r = m
		}
	}
	return l
}
