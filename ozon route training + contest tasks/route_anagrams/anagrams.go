package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strings"
)

func Reverse(input string) string {
	s := strings.Split(input, "")
	sort.Sort(sort.Reverse(sort.StringSlice(s)))
	return strings.Join(s, "")
}

func main() {
	s1 := ""
	s2 := ""
	var count int
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()
	fmt.Fscan(in, &count)
	l := 0
	for i := 0; i < count; i++ {
		fmt.Fscan(in, &l)
		fmt.Fscan(in, &s1)
		fmt.Fscan(in, &s2)
		sf := strings.Split(s1, "")
		sort.Strings(sf)
		s1 = strings.Join(sf, "")
		s2 = Reverse(s2)
		if s1 < s2 {
			fmt.Fprintln(out, "Yes")
		} else {
			fmt.Fprintln(out, "No")
		}
	}

}
