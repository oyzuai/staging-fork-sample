// Command greeter says hello to whoever it is given.
package main

import (
	"fmt"
	"os"
	"strings"
)

// Hello greets name, or the world when name is empty.
func Hello(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		name = "world"
	}
	return "Hello, " + name + "!"
}

// Goodbye says goodbye to name, or the world when name is empty.
func Goodbye(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		name = "world"
	}
	return "Goodbye, " + name + "!"
}

func main() {
	fmt.Println(Hello(strings.Join(os.Args[1:], " ")))
}
