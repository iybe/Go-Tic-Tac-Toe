package utils

import (
	"go-tic-tac-toe/types"
	"math"
)

func IsTie(positions []types.PositionStatus) bool {
	if IsWin(types.P_1, positions) || IsWin(types.P_2, positions) {
		return false
	}

	for _, p := range positions {
		if p == types.P_EMPTY {
			return false
		}
	}
	return true
}

func IsWin(s types.PositionStatus, positions []types.PositionStatus) bool {
	return validateWinRow(s, positions) || validateWinColumn(s, positions) || validateWinDiagonal(s, positions)
}

func validateWinRow(s types.PositionStatus, positions []types.PositionStatus) bool {
	boardSize := int(math.Sqrt(float64(len(positions))))

	for i := 0; i < boardSize; i++ {
		win := true
		for j := 0; j < boardSize; j++ {
			pos := (i * boardSize) + j
			if positions[pos] != s {
				win = false
				break
			}
		}
		if win {
			return true
		}
	}

	return false
}

func validateWinColumn(s types.PositionStatus, positions []types.PositionStatus) bool {
	boardSize := int(math.Sqrt(float64(len(positions))))

	for i := 0; i < boardSize; i++ {
		win := true
		for j := 0; j < boardSize; j++ {
			pos := i + (j * boardSize)
			if positions[pos] != s {
				win = false
				break
			}
		}
		if win {
			return true
		}
	}

	return false
}

func validateWinDiagonal(s types.PositionStatus, positions []types.PositionStatus) bool {
	boardSize := int(math.Sqrt(float64(len(positions))))

	win := true
	for i := 0; i < boardSize; i++ {
		pos := i * (boardSize + 1)
		if positions[pos] != s {
			win = false
			break
		}
	}
	if win {
		return true
	}

	win = true
	for i := 0; i < boardSize; i++ {
		pos := (i + 1) * (boardSize - 1)
		if positions[pos] != s {
			win = false
			break
		}
	}
	return win
}

func GetValidPositions(positions []types.PositionStatus) []int {
	var positionsValids []int

	for i, p := range positions {
		if p == types.P_EMPTY {
			positionsValids = append(positionsValids, i)
		}
	}

	return positionsValids
}

func GetSliceCopy[T any](s []T) []T {
	newSlice := make([]T, len(s))
	copy(newSlice, s)
	return newSlice
}

func GetOtherPlayer(actual types.PositionStatus) types.PositionStatus {
	if actual == types.P_1 {
		return types.P_2
	}
	return types.P_1
}
