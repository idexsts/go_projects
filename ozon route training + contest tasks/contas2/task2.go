package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
)

func NumberOfDivs(a int, b int, d int) int {
	/*amod := a % d

	if amod != 0 {
		a += (d - amod)
	}

	b -= b % d
	if a > b {
		return 0
	} else {
		return (b-a)/d + 1
	}*/
	low := (a + d - 1) / d
	up := b / d
	return up - low + 1
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	var t int
	fmt.Fscan(in, &t)
	for i := 0; i < t; i++ {
		var leng int
		var l []int
		var r []int
		var x int
		fmt.Fscan(in, &leng)
		for j := 0; j < leng; j++ {
			fmt.Fscan(in, &x)
			l = append(l, x)
		}
		for j := 0; j < leng; j++ {
			fmt.Fscan(in, &x)
			r = append(r, x)
		}
		n := make([]int, leng)
		for j := 0; j < leng; j++ {
			n[j] = j + 1
		}
		//fmt.Println(l)
		//fmt.Println(r)
		//fmt.Println(n)
		var dc uint64 = 1
		for k := 0; k < leng; k++ {
			dc = dc * (uint64(NumberOfDivs(l[k], r[k], n[k]))) % (uint64(math.Pow(10, 9)) + 7)
		}
		fmt.Println(dc)
		ans := dc % (uint64(math.Pow(10, 9)) + 7)
		fmt.Fprintln(out, ans)
	}
}
