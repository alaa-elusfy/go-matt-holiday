package main

import (
	"fmt"
	"os"
)

func main() {
	var sum float64
	var n int

	for {
		var val float64
		if _, err := fmt.Fscanln(os.Stdin, &val); err != nil {
			break
		}

		sum += val
		n++ // In go, we can only put the ++ or -- after the statement, and it must be in a separate line, not in another expression like other languages.
	}

	if n == 0 {
		fmt.Fprintln(os.Stderr, "no values")
		os.Exit(-1)
	}

	fmt.Println("The average is", sum/float64(n))
}

// We can get values from a file, instead of the Stdin like this: go run source_2.go < nums.txt or cat nums.txt | go run source_2.go
