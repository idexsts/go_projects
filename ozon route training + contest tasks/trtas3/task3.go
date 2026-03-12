package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
)

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()
	var t int
	var count int
	fmt.Fscan(in, &t)

	for k := 0; k < t; k++ {
		fmt.Fscan(in, &count)
		count = (count - count/3) / 2
		//fmt.Println("number of versh", count)
		var input []int
		p := make(map[int]int)
		for i := 0; i < count; i++ {
			var versh, chk int
			fmt.Fscan(in, &versh, &chk)
			//fmt.Println(versh, chk)
			input = append(input, versh)
			for j := 0; j < chk; j++ {
				var a int
				fmt.Fscan(in, &a)
				p[a] = versh
			}

		}
		sort.Ints(input)
		//fmt.Println(input)
		//fmt.Println(p)
		for _, s := range input {
			if _, ok := p[s]; ok {
				continue
			} else {
				fmt.Fprintln(out, s)
			}
		}
	}
}
