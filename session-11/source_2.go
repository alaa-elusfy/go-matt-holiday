package main

import (
	"fmt"
	"time"
)

type Employee struct {
	Name   string
	Number int
	Boss   *Employee
	Hired  time.Time
}

func main() {
	e := Employee{
		"John",
		2,
		nil,
		time.Now(),
	}

	b := Employee{
		Name:   "Alaa",
		Number: 1,
		Hired:  time.Now(),
	}

	e.Boss = &b

	fmt.Printf("%T %+[1]v\n", e)
	fmt.Printf("%T %+[1]v\n", b)

	// This also a valid code, b is a pointer to a struct, and then we assign the address to e.Boss
	// b := &Employee{
	// 	Name:   "Alaa",
	// 	Number: 1,
	// 	Hired:  time.Now(),
	// }

	// e.Boss = b

}
