package main

import (
	"bufio"
	"fmt"

	//"math"
	"os"
)

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()
	var t, n int
	fmt.Fscan(in, &t)
	for i := 0; i < t; i++ {
		fmt.Fscan(in, &n)
		arr := [10]int{}
		sum := 0
		for j := 0; j <= n; j++ {
			var ost int

			number := make(map[int]int)
			x := j

			if x == 0 {
				number[x]++
			} else {
				for x > 0 {
					ost = x % 10
					number[ost]++
					x = x / 10
				}
			}

			for key, val := range number {
				if val > arr[key] {
					arr[key] = val
				}
			}

		}
		for _, value := range arr {
			sum = sum + value
		}
		fmt.Fprintln(out, sum)
	}

}
