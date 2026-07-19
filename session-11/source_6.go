package main

import "fmt"

type album1 struct {
	title string
}

type album2 struct {
	title string
}

func main() {
	var a1 = album1{
		"The White Album",
	}

	var a2 = album2{
		"The Black Album",
	}

	// a1 = a2 // This is invalid, because they are not the same name type
	a1 = album1(a2) // They are convertible
	fmt.Println(a1, a2)
}
