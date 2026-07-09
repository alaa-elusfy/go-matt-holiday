package main

import "fmt"

func main() {
	a := 2
	b := 2.1

	fmt.Printf("a: %8T %[1]v\n", a) // %8T -> Write the type on 8 characters. %[1]v -> Use the parameter at postion 1 instead of using fmt.Printf("a: %8T %v\n", a, a)
	fmt.Printf("b: %8T %[1]v\n", b)

	// You can't assing an integer to a float or a float to an int directly
	a = int(b)
	fmt.Printf("a: %8T %[1]v\n", a)
	b = float64(a)
	fmt.Printf("b: %8T %[1]v\n", b)

}
