package board

import (
	"fmt"
	"go-tic-tac-toe/opponent"
	"go-tic-tac-toe/player"
	"go-tic-tac-toe/types"
	"go-tic-tac-toe/utils"
)

type Board struct {
	Positions      []types.PositionStatus
	Status         types.BoardStatus
	Player         *player.Player
	Opponent       *opponent.Opponent
	ClosingMessage string
}

func CreateBoard(player *player.Player, opponent *opponent.Opponent, boardSize int) *Board {
	return &Board{
		Positions: initializePositions(boardSize),
		Status:    types.WAITING_P1,
		Player:    player,
		Opponent:  opponent,
	}
}

func (b *Board) Start() {
	for {
		if b.Status == types.WAITING_P1 {
			positionChosen := b.Player.CanPlay(b.Positions)
			b.updatePositions(positionChosen, types.P_1)
			if utils.IsWin(types.P_1, b.Positions) {
				b.ClosingMessage = "Voce venceu!"
				b.Status = types.CLOSED
			} else if utils.IsTie(b.Positions) {
				b.ClosingMessage = "Empate!"
				b.Status = types.CLOSED
			} else {
				b.Status = types.WAITING_P2
			}
		} else if b.Status == types.WAITING_P2 {
			positionChosen := b.Opponent.CanPlay(b.Positions)
			b.updatePositions(positionChosen, types.P_2)
			if utils.IsWin(types.P_2, b.Positions) {
				b.ClosingMessage = "Adversario venceu!"
				b.Status = types.CLOSED
			} else if utils.IsTie(b.Positions) {
				b.ClosingMessage = "Empate!"
				b.Status = types.CLOSED
			} else {
				b.Status = types.WAITING_P1
			}
		} else {
			fmt.Println(b.ClosingMessage)
			fmt.Println("Partida Encerrada!")
			break
		}
	}
}

func (b *Board) updatePositions(positionChosen int, s types.PositionStatus) {
	b.Positions[positionChosen] = s
}

func initializePositions(boardSize int) []types.PositionStatus {
	var positions []types.PositionStatus

	qtdPositions := boardSize * boardSize

	for i := 0; i < qtdPositions; i++ {
		positions = append(positions, types.P_EMPTY)
	}

	return positions
}
