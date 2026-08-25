package main

import (
	"fmt"
	"strconv"
	"strings"
)

type IntSlice []int

func (is IntSlice) String() string {
	var strs []string

	for _, v := range is {
		strs = append(strs, strconv.Itoa(v))
	}

	return "[" + strings.Join(strs, ";") + "]"
}

func main() {
	var v IntSlice = []int{1, 2, 3}
	var s fmt.Stringer = v // This is possible beacuse v satisfies Stringer interface(it implements the method String)

	for i, x := range v {
		fmt.Printf("%d: %d\n", i, x)
	}

	fmt.Printf("%T %[1]v\n", v) // Printf checks if the object is a Stringer, if it is, it uses it as a Stringer (invokes .String() method)
	fmt.Printf("%T %[1]v\n", s)
}
