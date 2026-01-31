package player

import (
	"fmt"
	"go-tic-tac-toe/types"
	"os"
	"os/exec"
)

type Player struct {
	BoardSize int
}

func CreatePlayer(boardSize int) *Player {
	return &Player{
		BoardSize: boardSize,
	}
}

func (p *Player) CanPlay(positions []types.PositionStatus) (positionChosen int) {
	clearTerminal()
	fmt.Println("Sua vez de jogar!")
	printBoard(positions, p.BoardSize)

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
	if !(positionChosen >= 0 && positionChosen < len(positions)) {
		return false
	}
	return positions[positionChosen] == types.P_EMPTY
}

func clearTerminal() {
	cmd := exec.Command("clear")
	cmd.Stdout = os.Stdout
	cmd.Run()
}

func printBoard(positions []types.PositionStatus, boardSize int) {
	for i := 0; i < boardSize; i++ {
		for j := 0; j < boardSize; j++ {
			pos := i*boardSize + j
			s := convertPositionStatus(positions[pos])
			if j < boardSize-1 {
				fmt.Printf(" %s |", s)
			} else {
				fmt.Printf(" %s ", s)
			}
		}
		fmt.Print("    ")
		for j := 0; j < boardSize; j++ {
			pos := i*boardSize + j
			if j < boardSize-1 {
				fmt.Printf("%2d |", pos)
			} else {
				fmt.Printf("%2d ", pos)
			}
		}
		if i < boardSize-1 {
			fmt.Println("\n" + generateSeparator(boardSize) + "    " + generateSeparator(boardSize))
		} else {
			fmt.Println()
		}
	}
}

func generateSeparator(boardSize int) string {
	separator := ""
	for i := 0; i < boardSize; i++ {
		if i < boardSize-1 {
			separator += "---+"
		} else {
			separator += "---"
		}
	}
	return separator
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
