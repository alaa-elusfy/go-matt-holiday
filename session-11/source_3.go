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
	c := map[string]*Employee{} // Most of the time, declare a map to struct pointers, not structs !! `c := map[string]Employee{}`

	c["Alaa"] = &Employee{"Alaa", 1, nil, time.Now()}
	c["Alaa"].Number++ // This is invalid, cannot assign to struct field in a map in case: `c := map[string]Employee{}`
	c["John"] = &Employee{
		Name:   "John",
		Number: 2,
		Boss:   c["Alaa"], // We can not take the address of a map entry &c["Alaa"] < This is invalid
		Hired:  time.Now(),
	}

	fmt.Printf("%T %+[1]v\n", c["Alaa"])
	fmt.Printf("%T %+[1]v\n", c["John"])
}
