package main

import "fmt"

func doArray(b [3]int) int {
	b[0] = 0
	return b[1]
}

func main() {
	a := [3]int{1, 2, 3}
	v := doArray(a)
	fmt.Println(a, v)
}
