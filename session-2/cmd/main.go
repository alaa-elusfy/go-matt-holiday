package main

import (
	"fmt"
	"os"

	hello "github.com/alaa-elusfy/go-matt-holiday"
)

func main() {
	fmt.Println(hello.Say(os.Args[1:]))
}
