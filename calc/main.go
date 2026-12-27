// Command calc adds the whole numbers it is given, with or without a
// leading plus sign and spaces around them.
package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Sum adds the numbers in args, or says which one isn't a number.
func Sum(args []string) (int, error) {
	total := 0
	for _, a := range args {
		n, err := strconv.Atoi(strings.TrimPrefix(strings.TrimSpace(a), "+"))
		if err != nil {
			return 0, fmt.Errorf("%q is not a whole number", a)
		}
		total += n
	}
	return total, nil
}

func main() {
	total, err := Sum(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	fmt.Println(total)
}
