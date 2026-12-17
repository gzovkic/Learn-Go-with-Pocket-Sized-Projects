package gordle

import (
	"bufio"
	"fmt"
	"io"
	"os"
)

type Game struct{	
	reader *bufio.Reader
}

func New(playerInput io.Reader) *Game{
	g := &Game{
		reader: bufio.NewReader(playerInput),
	}

	return g
}

func (g *Game) Play(){
	fmt.Println("Welcome to Gordle!")

	fmt.Printf("Enter a guess:\n")
}

const solutionLength = 5

// ask reads input until a valid suggestion is made (and returned).
func (g *Game) ask() []rune {
	fmt.Println("Enter a %d-character guess:\n", solutionLength)

	for {
		playerInput, _ = err := g.reader.ReadLine()
		if err != nil {
			_, _ = fmt.Fprintf(os.Stderr, "Gordle failed to read your guess: %s\n", err.Error())
			continue
		}

		guess := []rune(string(playerInput))
	
		//later things
	}
}

// prints hello world
func (g *Game) Hello(){
	fmt.Println("HELLO WORLD")
}
