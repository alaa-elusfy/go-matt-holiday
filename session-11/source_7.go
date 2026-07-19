package main

import (
	"encoding/json"
	"fmt"
)

type Response struct {
	Page int `json:"page"` // Fields start with capital letters are exported, and json encodes them, else it will not, if they are in lowercase.
	//Private fields of a struct are not exported, and not encoded
	Words []string `json:"words,omitempty"` // omitempty: if it is empty don't show it
}

func main() {
	r := &Response{Page: 1, Words: []string{"up", "in", "out"}}
	// r := &Response{Page: 1, Words: []string{"up", "in", "out"}}
	fmt.Printf("%#v\n", r)

	j, _ := json.Marshal(r) // Wether we user &Response or Response, it will work fine
	fmt.Println(string(j))

	var r2 Response

	_ = json.Unmarshal(j, &r2)
	fmt.Printf("%#v\n", r2)
}
