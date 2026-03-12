package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func removing(s []string, index int) []string {
	return append(s[:index], s[index+1:]...)
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()
	var t int
	fmt.Fscan(in, &t)
	for i := 0; i < t; i++ {
		var ch string
		fmt.Fscan(in, &ch)
		arr := strings.Split(ch, "")
		//fmt.Println(arr)
		var snew []string
		n := len(arr)
		if n == 1 {
			fmt.Fprintln(out, "0")
		} else {
			snew = arr
			for j := 0; j < n-1; j++ {
				if arr[j] < arr[j+1] {
					snew = removing(arr, j)
					//fmt.Println(snew)
					break
				}
				if n == len(snew) {
					snew = removing(arr, n-1)
				}
			}

			s := strings.Join(snew, "")
			fmt.Fprintln(out, s)
		}
	}
}
