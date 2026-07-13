package main

import "fmt"

func doMap(m1 map[int]int) {
	m1[3] = 0              // It will take effect, because the map is passed by reference
	m1 = make(map[int]int) // When we assign to it, it becomes a local variable. It is valid also for slices
	m1[4] = 4
	fmt.Println("m1", m1)
}

func main() {
	m := map[int]int{4: 1, 7: 2, 8: 3}
	doMap(m)
	fmt.Println("m", m)
}
