package main

import (
	"go-tic-tac-toe/board"
	"go-tic-tac-toe/opponent"
	"go-tic-tac-toe/player"
)

func main() {
	boardSize := 4
	p := player.CreatePlayer(boardSize)
	o := opponent.CreateOpponent()
	b := board.CreateBoard(p, o, boardSize)
	b.Start()
}
