package main

import (
	"fmt"
	"log"
	"monkey/repl"
	"os"
	"os/user"
)

func main() {
	person, err := user.Current()

	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Welcome to the Monkey Language Program %s! \n", person.Username)
	fmt.Println("Feel free to type in any command \n.")
	repl.Start(os.Stdin, os.Stdout)
}
