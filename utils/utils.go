package utils

import "tic-tac-toe/types"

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
	// 0 1 2
	// 3 4 5
	// 6 7 8

	winningPositions := [][]int{
		{0, 1, 2},
		{3, 4, 5},
		{6, 7, 8},
		{0, 3, 6},
		{1, 4, 7},
		{2, 5, 8},
		{0, 4, 8},
		{2, 4, 6},
	}

	for _, wp := range winningPositions {
		win := true
		for _, p := range wp {
			if positions[p] != s {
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
