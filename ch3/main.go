package main

import (
	"fmt"
	"os"
)

func main(){
	Bookworms, err := loadBookworms("testdata/bookworms.json")
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "failed to load bookworms: %s\n", err)
		os.Exit(1)
	}

	// fmt.Print(Bookworms)
	test := booksCount(Bookworms)
	fmt.Println(test)
}