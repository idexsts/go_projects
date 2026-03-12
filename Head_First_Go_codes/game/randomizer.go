// игра, в которой нужно угадать случайное число от 1 до 100 за 10 попыток
package main

import (
	"bufio"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strconv"
	"strings"
)

func main() {
	target := rand.Intn(100) + 1
	//fmt.Println("There is a number: ", target)
	fmt.Println("I've chosen a random number between 1 and 100 :)")
	fmt.Println("Can you guess it?")
	reader := bufio.NewReader(os.Stdin)

	success := false
	for guesses := 0; guesses < 10; guesses++ {
		fmt.Println("You have", 10-guesses, "guesses left.")

		fmt.Print("Make a guess: ")
		input, err := reader.ReadString('\n')
		if err != nil {
			log.Fatal(err)
		}
		input = strings.TrimSpace(input)
		guess, err := strconv.Atoi(input)
		if err != nil {
			log.Fatal(err)
		}
		if guess < target {
			fmt.Println("Oops...Ur guess was lower")
		} else if guess > target {
			fmt.Println("Ur guess was higher")
		} else {
			success = true
			fmt.Println("You got it")
			break
		}
	}
	if !success {
		fmt.Println("Sorry, you didn't guess my number, it was:", target)
	}

}
