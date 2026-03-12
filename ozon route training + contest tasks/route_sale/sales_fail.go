package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

func main() {
	a := ""
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()
	fmt.Fscan(in, &a)
	arr := strings.Split(a, "")
	arrd := strings.Split(a, "")
	//fmt.Println(arr, arrd)
	for i := 0; i < len(arrd)/2; i++ {
		arrd[len(arrd)-1-i] = arrd[i]
	}
	s1 := strings.Join(arr, "")
	s2 := strings.Join(arrd, "")
	fmt.Println(s1, s2)
	n, err1 := strconv.Atoi(s1)
	if err1 != nil {
		log.Fatal(err1)
	}
	p, err2 := strconv.Atoi(s2)
	if err2 != nil {
		log.Fatal(err2)
	}
	fmt.Fprintln(out, p-n)
}
