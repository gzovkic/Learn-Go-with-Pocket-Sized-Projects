package main

import "fmt"

func main(){
	greeting := greet("en")
		fmt.Println(greeting)
}

type language string

var phrasebook = map[language] string{
	"el": "Χαίρετε Κόσμε",
	"en": "Hello world",
	"fr": "Bonjour le monde",
	"he": "םלוע םולש",
	"ur": "ایند ولیہ",
	"vi": "Xin chào Thế Giới",
}

func greet(l language) string{
	greeting, ok := phrasebook[l]
	if !ok {
		return (fmt.Sprintf("unsupported language: %q", l))
	}

	return(greeting)
}