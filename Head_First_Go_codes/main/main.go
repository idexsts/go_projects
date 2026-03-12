package main

import (
	"fmt"
	"strings"
)

func main() {
	broken := "gshit rshitcks"
	replacer := strings.NewReplacer("shit", "o")
	fixed := replacer.Replace(broken)
	fmt.Println(fixed)
}
