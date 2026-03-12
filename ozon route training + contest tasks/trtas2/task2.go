package main

import (
	"bufio"
	"fmt"

	//"math"
	"os"
)

func main() {
	var count int
	var p int
	var n int
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()
	var sf, s int
	var a int
	var x int
	var it float64
	fmt.Fscan(in, &count)
	for i := 0; i < count; i++ {
		s = 0
		sf = 0

		fmt.Fscan(in, &n, &p)
		for j := 0; j < n; j++ {
			a = 0
			fmt.Fscan(in, &a)
			x = a * p
			sf += a * p / 100

			s += x
		}
		it = float64(s)/100 - float64(sf)
		fmt.Fprintf(out, "%.2f\n", it)
	}
}
