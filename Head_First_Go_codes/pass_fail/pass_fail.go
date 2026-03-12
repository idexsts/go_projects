// pass_fail сообщает, сдал ли пользователь экзамен.
package main

import (
	"fmt"
	"keyboard"
	"log"
)

func main() {

	fmt.Print("Enter a grade: ")
	grade, err := keyboard.GetFloat()
	if err != nil {
		log.Fatal(err)
	}
	var status string
	if grade >= 60 {
		status = "passed"
	} else {
		status = "failed"
	}
	fmt.Println("Exam with grade of", grade, "is", status)

}
