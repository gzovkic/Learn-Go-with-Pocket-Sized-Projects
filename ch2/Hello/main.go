package main

import (
	"fmt"
	"flag"
)

func main(){
	var lang string
		flag.StringVar(&lang,
		"lang",
		"en",
		"The required language, e.g. en, ur...")
	flag.Parse()

	greeting := greet(language(lang))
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
	"de": "Hallo welt",
}

func greet(l language) string{
	greeting, ok := phrasebook[l]
	if !ok {
		return (fmt.Sprintf("unsupported language: %q", l))
	}

	return(greeting)
}