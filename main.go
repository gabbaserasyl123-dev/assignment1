package main

import (
	"fmt"

	"github.com/gabbaserasyl123-dev/assignment1/library"
)

func main() {
	lib := library.NewLibrary()
	b := library.Book{ID: "B1", Title: "Go", Author: "Donovan"}
	fmt.Println(lib.AddBook(b))
	fmt.Println(lib.AddBook(b))
}
