package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strings"
)

func main() {
	var k int
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	fmt.Fscan(in, &k)
	numbers := make([]string, k)
	for i := 0; i < k; i++ {
		fmt.Fscan(in, &(numbers[i]))

	}
	for i := 0; i < k; i++ {
		rule := regexp.MustCompile(`([a-zA-Z]\\d\\d[a-zA-Z][a-zA-Z])|([a-zA-Z]\\d[a-zA-Z][a-zA-Z])`)

		res := rule.FindAllString(numbers[i], 999)

		if pass := rule.ReplaceAllString(numbers[i], ""); len(pass) == 0 && len(res) != 0 {
			fmt.Fprintln(out, strings.Join(res, " "))
		} else {
			fmt.Fprintln(out, "-")
		}

	}
}
