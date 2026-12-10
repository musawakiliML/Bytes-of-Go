package main

import (
	"fmt"
	"strings"
)

func main() {
	fmt.Println("You find yourself in a dimly lit cavern.")

	var commands = "walks outside"
	var exit = strings.Contains(commands, "outsides")

	fmt.Println("You leave the cave:", exit)
}
