package main

import "fmt"

func main() {
	greeting := greet("en")
	// Function Println is capitalized as it is exported
	fmt.Println(greeting)
}

type language string

func greet(l language) string {
	switch l {
	case "en":
		return "Hello world"
	case "fr":
		return "Bonjour le monde"
	default:
		return ""
	}

}
