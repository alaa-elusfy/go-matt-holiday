package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	os.File
	f1, _ := os.Open("a.txt")
	f2, _ := os.Create("out.txt")

	n, _ := io.Copy(f2, f1)

	fmt.Println("copied", n, "bytes")
}
}
