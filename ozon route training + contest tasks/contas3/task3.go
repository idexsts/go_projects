package main

import (
	"bufio"
	"fmt"
	"os"
	"reflect"
	"sort"
	"strings"
)

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()
	var t int
	fmt.Fscan(in, &t)
	for i := 0; i < t; i++ {
		var l int
		fmt.Fscan(in, &l)
		var arr []string
		var x string
		for j := 0; j < l; j++ {
			fmt.Fscan(in, &x)
			arr = append(arr, x)
		}

		fmt.Println(arr)

		sort.Strings(arr)
		fmt.Println("sorted 1: ", arr)

		test, _ := bufio.NewReader(os.Stdin).ReadString('\n')
		fmt.Println(test)

		//s1 := strings.Join(arr, " ")
		arrt := strings.Split(test, " ")
		fmt.Println(arrt)
		/*if s1 == s2 {
			fmt.Fprintln(out, "yes")
		} else {
			fmt.Fprintln(out, "no")
		}*/
		if reflect.DeepEqual(arr, arrt) {
			fmt.Fprintln(out, "yes")
		} else {
			fmt.Fprintln(out, "no")
		}

	}
	//fmt.Println(reflect.DeepEqual(s, c))
}
