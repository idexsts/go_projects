package main

import (
	"bufio"
	"fmt"
	"os"
)

func checklist(slice []int, j int) []int {
	if len(slice) == 0 {
		slice = append(slice, j)
	}
	flag := false
	for _, gets := range slice {
		if gets == j {
			flag = true
			break
		}
	}
	if !flag {
		slice = append(slice, j)
	}

	return slice

}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	var t int
	fmt.Fscan(in, &t)

	for k := 0; k < t; k++ {
		var n int
		fmt.Fscan(in, &n)
		mass := []int{}
		m := make(map[int]int)
		for l := 0; l < n; l++ {
			var i int
			fmt.Fscan(in, &i)
			m[i]++
			mass = checklist(mass, i)
		}
		sum := 0
		for _, num := range mass {
			sum += (m[num] - m[num]/3) * num
		}
		fmt.Fprintln(out, sum)
	}

}
