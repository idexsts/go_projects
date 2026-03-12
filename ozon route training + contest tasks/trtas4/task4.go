package main

import (
	"bufio"
	"fmt"
	"os"
)

func maxLength(l int, tC [][]int) []int {
	ress := make([]int, l)
	for idx, tCase := range tC {
		dl := tCase[0]
		reqs := tCase[1:]
		maxl := 0
		begin := 0
		cC := make(map[int]int)

		for end := 0; end < dl; end++ {
			client := reqs[end]
			cC[client]++

			for len(cC) > 2 {
				clientS := reqs[begin]
				cC[clientS]--
				if cC[clientS] == 0 {
					delete(cC, clientS)
				}
				begin++
			}

			if maxl < end-begin+1 {
				maxl = end - begin + 1
			}
		}
		ress[idx] = maxl
	}
	return ress
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()
	var t int
	fmt.Fscan(in, &t)
	testCases := make([][]int, t)

	for i := 0; i < t; i++ {
		var dl int
		fmt.Fscan(in, &dl)
		caseData := make([]int, dl+1)
		caseData[0] = dl
		for j := 0; j < dl; j++ {
			var x int
			fmt.Fscan(in, &x)
			caseData[j+1] = x
		}
		testCases[i] = caseData
	}

	result := maxLength(t, testCases)
	for _, res := range result {
		fmt.Fprintln(out, res)
	}

}
