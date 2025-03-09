package main

import (
	"tic-tac-toe/board"
	"tic-tac-toe/opponent"
	"tic-tac-toe/player"
)

func main() {
	p := player.CreatePlayer()
	o := opponent.CreateOpponent()
	b := board.CreateBoard(p, o)
	b.Start()
}
