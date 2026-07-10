package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	s := "élite"

	fmt.Printf("%8T %[1]v\n", s)
	fmt.Printf("%8T %[1]v\n", []rune(s))
	fmt.Printf("%8T %[1]v %d\n", []byte(s), len(s)) // len(string) -> The physical length of the string. (Number of bytes, not number of runes)

	fmt.Println("------------------------------------")
	fmt.Printf("Number of runes in %s is %d\n", s, utf8.RuneCountInString(s))
	fmt.Println("------------------------------------")
}
