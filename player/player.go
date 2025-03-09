package player

import (
	"fmt"
	"tic-tac-toe/types"
)

type Player struct {
}

func CreatePlayer() *Player {
	return &Player{}
}

func (p *Player) CanPlay(positions []types.PositionStatus) (positionChosen int) {
	fmt.Println("Sua vez de jogar!")
	printBoard(positions)

	for {
		fmt.Print("Digite a posição escolhida: ")
		fmt.Scan(&positionChosen)
		if isValid(positions, positionChosen) {
			break
		} else {
			fmt.Println("Posição invalida!")
		}
	}

	return positionChosen
}

func isValid(positions []types.PositionStatus, positionChosen int) bool {
	if !(positionChosen >= 0 && positionChosen <= types.SIZE_BOARD-1) {
		return false
	}
	return positions[positionChosen] == types.P_EMPTY
}

func printBoard(positions []types.PositionStatus) {
	for i := 0; i < 3; i++ {
		pos1 := i * 3
		pos2 := (i * 3) + 1
		pos3 := (i * 3) + 2
		s1 := convertPositionStatus(positions[pos1])
		s2 := convertPositionStatus(positions[pos2])
		s3 := convertPositionStatus(positions[pos3])
		fmt.Printf("( %s | %s | %s )   ( %d | %d | %d )\n", s1, s2, s3, pos1, pos2, pos3)
	}
}

func convertPositionStatus(t types.PositionStatus) string {
	switch t {
	case types.P_1:
		return "X"
	case types.P_2:
		return "O"
	default:
		return "_"
	}
}
