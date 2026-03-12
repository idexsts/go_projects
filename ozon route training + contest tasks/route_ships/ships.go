package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	var tC int
	fmt.Fscan(in, &tC)

	for i := 0; i < tC; i++ {
		m := make(map[int]int)

		for j := 0; j < 10; j++ {
			var k int
			fmt.Fscan(in, &k)
			m[k] = m[k] + 1
		}
		if m[1] == 4 && m[2] == 3 && m[3] == 2 && m[4] == 1 {
			fmt.Fprintln(out, "YES")
		} else {
			fmt.Fprintln(out, "NO")
		}
	}
}
