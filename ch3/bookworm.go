package main

import (
	"encoding/json"
	"os"
)

type Bookworm struct {

	Name string		`json:"name"`
	Books []Book	`json:"books"`

}

type Book struct {
	Author string	`json:"author"`
	Title string	`json:"title"`
}

func loadBookworms(filePath string) ([]Bookworm, error) {
	f, err := os.Open(filePath)
	if err != nil{
		return nil, err
	}
	defer f.Close()

	var bookworms []Bookworm

	err = json.NewDecoder(f).Decode(&bookworms)
	if err != nil {
		return nil, err
	}

	return bookworms, nil
}

func booksCount(bookworms []Bookworm) map[Book]uint{

	count := make(map[Book]uint)
	for _, bw := range bookworms{
		for _, book := range bw.Books {
			count[book]++
		}
	}
	return(count)
}

func findCommonBooks(bookworms []Bookworm) []Book{
	return nil
}