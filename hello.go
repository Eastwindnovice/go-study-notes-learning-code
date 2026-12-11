package main

import (
	"fmt"

	"rsc.io/quote"

	"github.com/Eastwindnovice/go-study-notes-learning-code/greetings"

	"log"
)

func main() {
	fmt.Println("Hello, World!")
	fmt.Println(quote.Go())

	log.SetPrefix("greetings: ")
	log.SetFlags(0)
	names := []string{"Gladys", "Samantha", "Darrin"}

	// message, err := greetings.Hello("Sam")
	messages, err := greetings.Hellos(names)
	if err != nil {
		log.Fatal(err)
	}

	// fmt.Println(message)
	fmt.Println(messages)
}
