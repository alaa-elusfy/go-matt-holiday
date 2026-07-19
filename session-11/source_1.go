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
	var emp1 Employee

	emp1.Name = "Alaa"
	emp1.Number = 1
	emp1.Hired = time.Now()

	fmt.Printf("%T %[1]v\n", emp1)
	fmt.Printf("%T %+[1]v\n", emp1)

	var emp2 = Employee{
		"John",
		2,
		nil,
		time.Now(),
	}

	fmt.Printf("%T %+[1]v\n", emp2)

	var emp3 = Employee{
		Name:   "Jane",
		Number: 3,
		Hired:  time.Now(),
	}

	fmt.Printf("%T %+[1]v\n", emp3)
}
