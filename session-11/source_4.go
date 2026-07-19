package main

import "fmt"

func main() {
	var album = struct {
		title  string
		artist string
		year   int
		copies int
	}{
		"The White Album",
		"The Beatles",
		1968,
		100,
	}

	var pAlbum = &album

	fmt.Println(album, pAlbum)

}
