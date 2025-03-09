package main

import (
	"tic-tac-toe/board"
	"tic-tac-toe/opponent"
	"tic-tac-toe/player"
)

func main() {
	boardSize := 4
	p := player.CreatePlayer(boardSize)
	o := opponent.CreateOpponent()
	b := board.CreateBoard(p, o, boardSize)
	b.Start()
}
