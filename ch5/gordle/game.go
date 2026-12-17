package gordle

import "fmt"

type Game struct{	
}

func New() *Game{
	g := &Game{}

	return g
}
// prints hello world
func (g *Game) Hello(){
	fmt.Println("HELLO WORLD")
}