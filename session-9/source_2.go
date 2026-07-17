package main

import "fmt"

func main() {
	a := [3]int{1, 2, 3}
	b := a[:1]

	fmt.Println("a= ", a)
	fmt.Println("b= ", b)

	c := b[:2]

	fmt.Println("c= ", c)

	fmt.Println("Len(b)", len(b))
	fmt.Println("Cap(b)", cap(b))

	fmt.Println("len(c)", len(c))
	fmt.Println("cap(c)", cap(c))

	d := c[0:1:1] // [i:j:k] len j-i cap k-i
	fmt.Println("d= ", d)

	fmt.Println("Len(d)", len(d))
	fmt.Println("Cap(d)", cap(d))

	// e := d[0:2]
	// fmt.Println("e= ", e)

	// fmt.Println("Len(e)", len(e))
	// fmt.Println("Cap(e)", cap(e))

}
