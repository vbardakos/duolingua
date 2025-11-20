package main

import (
	"fmt"
	tkn "github.com/vbardakos/duolingua/tokenizer"
)

func main() {
	source := `
type Point { x: int, y: int }
view Coords : Point { select x, y }
connect MovingAverage -> Log
`
	lxr := tkn.NewLexer(source)
	for tok := lxr.NextToken(); tok.Type != tkn.EOF; tok = lxr.NextToken() {
		fmt.Printf("%+v\n", tok)
	}
}
