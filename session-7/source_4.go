package main

import "fmt"

func doMapPointer(m1 *map[int]int) {
	(*m1)[3] = 0            // Dereference the pointer and then index it.
	*m1 = make(map[int]int) // Use a pointer to change the old map by a new one.
	(*m1)[4] = 4
	fmt.Println("m1", *m1)
}

func main() {
	m := map[int]int{4: 1, 7: 2, 8: 3}
	fmt.Println("m", m)
	doMapPointer(&m)
	fmt.Println("m", m)
}
