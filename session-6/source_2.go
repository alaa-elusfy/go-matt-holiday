package main

import (
	"fmt"
)

func main() {
	s := []int{1, 2, 3}
	a := [3]rune{'a', 'b', 'c'} // rune is an alias to int32
	m := map[string]int{"and": 1, "or": 2}

	fmt.Printf("%T\n", s)
	fmt.Printf("%v\n", s)
	fmt.Printf("%#v\n", s)
	fmt.Println()

	fmt.Printf("%T\n", a)
	fmt.Printf("%v\n", a)
	fmt.Printf("%c\n", a)
	fmt.Printf("%q\n", a)
	fmt.Printf("%#v\n", a)
	fmt.Println()

	fmt.Printf("%T\n", m)
	fmt.Printf("%v\n", m)
	fmt.Printf("%#v\n", m)
	fmt.Println()

	str := "a string"
	b := []byte(str)

	fmt.Printf("%T\n", str)
	fmt.Printf("%q\n", str)
	fmt.Printf("%v\n", str)
	fmt.Printf("%#v\n", str)
	fmt.Println()

	fmt.Printf("%v\n", b)
	fmt.Printf("%v\n", string(b))

}
