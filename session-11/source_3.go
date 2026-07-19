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
	c := map[string]*Employee{}

	c["Alaa"] = &Employee{"Alaa", 1, nil, time.Now()}
	c["John"] = &Employee{
		Name:   "John",
		Number: 2,
		Boss:   c["Alaa"],
		Hired:  time.Now(),
	}

	fmt.Printf("%T %+[1]v\n", c["Alaa"])
	fmt.Printf("%T %+[1]v\n", c["John"])
}
