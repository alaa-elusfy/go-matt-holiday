package main

import "fmt"

func main() {
	a, b := 12, 345
	c, d := 1.2, 3.45

	fmt.Printf("%d %d\n", a, b)
	fmt.Printf("%x %x\n", a, b)
	fmt.Printf("%X %X\n", a, b)
	fmt.Printf("%#x %#x\n", a, b)
	fmt.Println()

	fmt.Printf("%f %.2f\n", c, d)
	fmt.Println()

	fmt.Printf("|%9d|%9d|\n", a, b)
	fmt.Printf("|%09d|%09d|\n", a, b)
	fmt.Printf("|%-9d|%-9d|\n", a, b)
	fmt.Printf("|%9f|%9.2f|\n", c, d) // Use at least 9 characters
}
