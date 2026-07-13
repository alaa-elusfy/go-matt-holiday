package main

import "fmt"

func doSlice(b []int) int {
	b[0] = 0
	fmt.Printf("b@ %p\n", b)
	return b[1]
}

func main() {
	a := []int{1, 2, 3}
	fmt.Printf("a@ %p\n", a)
	v := doSlice(a)
	fmt.Println(a, v)
}
