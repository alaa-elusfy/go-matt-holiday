package main

import "fmt"

func main() {
	items := [][2]byte{{1, 2}, {3, 4}, {5, 6}}
	a := [][]byte{}

	for _, item := range items {
		a = append(a, item[:])
	}

	fmt.Println(items)
	fmt.Println(a)
}

// This will print the expected result, because `item` gets a new location each time.
// [[1 2] [3 4] [5 6]]
// [[1 2] [3 4] [5 6]]
// Not as the previous versions of go(< 1.22), `item` is a copy and it has the same location.
// [[1 2] [3 4] [5 6]]
// [[5 6] [5 6] [5 6]]
