package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
)

func main() {
	var count int
	var p int
	var n int
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	var s, sf float64
	var a int
	var x float64
	fmt.Fscan(in, &count)
	for i := 0; i < count; i++ {
		s = 0
		sf = 0
		fmt.Fscan(in, &n, &p)
		for j := 0; j < n; j++ {
			a = 0
			fmt.Fscan(in, &a)
			x = float64(a*p) / 100
			sf += math.Floor(x)
			s += math.Floor(x*100) / 100
		}
		fmt.Fprintf(out, "%.2f", s-sf)
	}
}
