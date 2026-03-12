package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
)

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()
	var t int
	fmt.Fscan(in, &t)
	for t > 0 {
		t--
		var n, k, m int
		fmt.Fscan(in, &n, &k)
		fmt.Fscan(in, &m)
		boxes := make([]int, 30)

		for i := 0; i < m; i++ {
			var box int
			fmt.Fscan(in, &box)
			boxes[box] += 1
		}
		//fmt.Println(boxes)

		machines := 0

		for !allDelivered(boxes) {
			machines++
			currentLoad := 0

			for i := 29; i > -1; i-- {
				for currentLoad+(1<<i) <= k && boxes[i] != 0 {
					currentLoad += 1 << i
					boxes[i]--
					if currentLoad == k {
						break
					}
				}
			}
			//fmt.Println(currentLoad)

		}
		trips := int(math.Ceil(float64(machines) / float64(n)))
		fmt.Fprintln(out, trips)
	}
}

func allDelivered(boxes []int) bool {
	count := 0
	for _, d := range boxes {
		if d == 0 {
			count += 1
		} else {
			return false
		}
	}
	if count == 30 {
		return true
	}
	return true
}
