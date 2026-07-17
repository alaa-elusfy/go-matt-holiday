package main

import "fmt"

func main() {
	a := [...]int{1, 2, 3}
	b := a[:1]
	c := b[:2]
	// c := b[:2:2] // This will make the result different

	fmt.Printf("a[%p] = %v\n", &a, a)
	fmt.Printf("b[%p] = %[1]v\n", b)
	fmt.Printf("c[%p] = %[1]v\n", c)

	c = append(c, 5) // If we used c := b[:2:2], the capacity of 'c' is 2, and there is no more spaces, so another place will be reallocated, and it will not be the same location as slice 'a'.
	fmt.Printf("a[%p] = %v\n", &a, a)
	fmt.Printf("c[%p] = %[1]v\n", c)

	// c[0] = 9
	// fmt.Printf("a[%p] = %v\n", &a, a)
	// fmt.Printf("c[%p] = %[1]v\n", c)
}
