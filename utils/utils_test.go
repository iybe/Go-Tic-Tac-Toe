package utils

import (
	"go-tic-tac-toe/types"
	"testing"
)

func TestIsTie(t *testing.T) {
	tests := []struct {
		name      string
		positions []types.PositionStatus
		expected  bool
	}{
		{
			name: "No tie, empty positions",
			positions: []types.PositionStatus{
				types.P_EMPTY, types.P_EMPTY, types.P_EMPTY,
				types.P_EMPTY, types.P_EMPTY, types.P_EMPTY,
				types.P_EMPTY, types.P_EMPTY, types.P_EMPTY,
			},
			expected: false,
		},
		{
			name: "No tie, some positions filled",
			positions: []types.PositionStatus{
				types.P_1, types.P_2, types.P_EMPTY,
				types.P_EMPTY, types.P_1, types.P_2,
				types.P_2, types.P_1, types.P_EMPTY,
			},
			expected: false,
		},
		{
			name: "Tie, all positions filled",
			positions: []types.PositionStatus{
				types.P_1, types.P_2, types.P_1,
				types.P_2, types.P_1, types.P_2,
				types.P_2, types.P_1, types.P_2,
			},
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsTie(tt.positions)
			if result != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, result)
			}
		})
	}
}

func TestIsWin(t *testing.T) {
	tests := []struct {
		name      string
		positions []types.PositionStatus
		player    types.PositionStatus
		expected  bool
	}{
		{
			name: "Player 1 wins horizontally on the first row",
			positions: []types.PositionStatus{
				types.P_1, types.P_1, types.P_1,
				types.P_EMPTY, types.P_EMPTY, types.P_EMPTY,
				types.P_EMPTY, types.P_EMPTY, types.P_EMPTY,
			},
			player:   types.P_1,
			expected: true,
		},
		{
			name: "Player 2 wins vertically on the first column",
			positions: []types.PositionStatus{
				types.P_2, types.P_EMPTY, types.P_EMPTY,
				types.P_2, types.P_EMPTY, types.P_EMPTY,
				types.P_2, types.P_EMPTY, types.P_EMPTY,
			},
			player:   types.P_2,
			expected: true,
		},
		{
			name: "Player 1 wins diagonally",
			positions: []types.PositionStatus{
				types.P_1, types.P_EMPTY, types.P_EMPTY,
				types.P_EMPTY, types.P_1, types.P_EMPTY,
				types.P_EMPTY, types.P_EMPTY, types.P_1,
			},
			player:   types.P_1,
			expected: true,
		},
		{
			name: "No win",
			positions: []types.PositionStatus{
				types.P_1, types.P_2, types.P_1,
				types.P_2, types.P_1, types.P_2,
				types.P_2, types.P_1, types.P_2,
			},
			player:   types.P_1,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsWin(tt.player, tt.positions)
			if result != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, result)
			}
		})
	}
}

func TestGetValidPositions(t *testing.T) {
	tests := []struct {
		name      string
		positions []types.PositionStatus
		expected  []int
	}{
		{
			name: "All positions empty",
			positions: []types.PositionStatus{
				types.P_EMPTY, types.P_EMPTY, types.P_EMPTY,
				types.P_EMPTY, types.P_EMPTY, types.P_EMPTY,
				types.P_EMPTY, types.P_EMPTY, types.P_EMPTY,
			},
			expected: []int{0, 1, 2, 3, 4, 5, 6, 7, 8},
		},
		{
			name: "Some positions filled",
			positions: []types.PositionStatus{
				types.P_1, types.P_EMPTY, types.P_2,
				types.P_EMPTY, types.P_1, types.P_EMPTY,
				types.P_2, types.P_EMPTY, types.P_EMPTY,
			},
			expected: []int{1, 3, 5, 7, 8},
		},
		{
			name: "One position empty",
			positions: []types.PositionStatus{
				types.P_1, types.P_2, types.P_1,
				types.P_2, types.P_1, types.P_2,
				types.P_2, types.P_1, types.P_EMPTY,
			},
			expected: []int{8},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := GetValidPositions(tt.positions)
			if len(result) != len(tt.expected) {
				t.Errorf("expected %v, got %v", tt.expected, result)
			}
			for i, v := range result {
				if v != tt.expected[i] {
					t.Errorf("expected %v, got %v", tt.expected, result)
					break
				}
			}
		})
	}
}

func TestGetSliceCopy(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected []int
	}{
		{
			name:     "Copy of empty slice",
			input:    []int{},
			expected: []int{},
		},
		{
			name:     "Copy of slice from int with elements",
			input:    []int{1, 2, 3},
			expected: []int{1, 2, 3},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := GetSliceCopy(tt.input)
			if len(result) != len(tt.expected) {
				t.Errorf("expected length %v, got %v", len(tt.expected), len(result))
			}
			for i, v := range result {
				if v != tt.expected[i] {
					t.Errorf("expected %v at index %d, got %v", tt.expected[i], i, v)
				}
			}
		})
	}
}

func TestValidateWinRow(t *testing.T) {
	tests := []struct {
		name      string
		positions []types.PositionStatus
		player    types.PositionStatus
		expected  bool
	}{
		{
			name: "Player 1 wins row on 3x3 board",
			positions: []types.PositionStatus{
				types.P_EMPTY, types.P_EMPTY, types.P_EMPTY,
				types.P_1, types.P_1, types.P_1,
				types.P_EMPTY, types.P_EMPTY, types.P_EMPTY,
			},
			player:   types.P_1,
			expected: true,
		},
		{
			name: "Player 2 wins row on 4x4 board",
			positions: []types.PositionStatus{
				types.P_2, types.P_2, types.P_2, types.P_2,
				types.P_EMPTY, types.P_EMPTY, types.P_EMPTY, types.P_EMPTY,
				types.P_EMPTY, types.P_EMPTY, types.P_EMPTY, types.P_EMPTY,
				types.P_EMPTY, types.P_EMPTY, types.P_EMPTY, types.P_EMPTY,
			},
			player:   types.P_2,
			expected: true,
		},
		{
			name: "No win on 3x3 board",
			positions: []types.PositionStatus{
				types.P_1, types.P_2, types.P_1,
				types.P_2, types.P_1, types.P_2,
				types.P_2, types.P_1, types.P_2,
			},
			player:   types.P_1,
			expected: false,
		},
		{
			name: "No win on 4x4 board",
			positions: []types.PositionStatus{
				types.P_1, types.P_2, types.P_1, types.P_2,
				types.P_2, types.P_1, types.P_2, types.P_1,
				types.P_1, types.P_2, types.P_1, types.P_2,
				types.P_2, types.P_1, types.P_2, types.P_1,
			},
			player:   types.P_1,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := validateWinRow(tt.player, tt.positions)
			if result != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, result)
			}
		})
	}
}

func TestValidateWinColumn(t *testing.T) {
	tests := []struct {
		name      string
		positions []types.PositionStatus
		player    types.PositionStatus
		expected  bool
	}{
		{
			name: "Player 1 wins column on 3x3 board",
			positions: []types.PositionStatus{
				types.P_1, types.P_EMPTY, types.P_EMPTY,
				types.P_1, types.P_EMPTY, types.P_EMPTY,
				types.P_1, types.P_EMPTY, types.P_EMPTY,
			},
			player:   types.P_1,
			expected: true,
		},
		{
			name: "Player 2 wins column on 4x4 board",
			positions: []types.PositionStatus{
				types.P_2, types.P_EMPTY, types.P_EMPTY, types.P_EMPTY,
				types.P_2, types.P_EMPTY, types.P_EMPTY, types.P_EMPTY,
				types.P_2, types.P_EMPTY, types.P_EMPTY, types.P_EMPTY,
				types.P_2, types.P_EMPTY, types.P_EMPTY, types.P_EMPTY,
			},
			player:   types.P_2,
			expected: true,
		},
		{
			name: "No win on 3x3 board",
			positions: []types.PositionStatus{
				types.P_1, types.P_2, types.P_1,
				types.P_2, types.P_1, types.P_2,
				types.P_2, types.P_1, types.P_2,
			},
			player:   types.P_1,
			expected: false,
		},
		{
			name: "No win on 4x4 board",
			positions: []types.PositionStatus{
				types.P_1, types.P_2, types.P_1, types.P_2,
				types.P_2, types.P_1, types.P_2, types.P_1,
				types.P_1, types.P_2, types.P_1, types.P_2,
				types.P_2, types.P_1, types.P_2, types.P_1,
			},
			player:   types.P_1,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := validateWinColumn(tt.player, tt.positions)
			if result != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, result)
			}
		})
	}
}

func TestValidateWinDiagonal(t *testing.T) {
	tests := []struct {
		name      string
		positions []types.PositionStatus
		player    types.PositionStatus
		expected  bool
	}{
		{
			name: "Player 1 wins main diagonal on 3x3 board",
			positions: []types.PositionStatus{
				types.P_1, types.P_EMPTY, types.P_EMPTY,
				types.P_EMPTY, types.P_1, types.P_EMPTY,
				types.P_EMPTY, types.P_EMPTY, types.P_1,
			},
			player:   types.P_1,
			expected: true,
		},
		{
			name: "Player 2 wins anti-diagonal on 3x3 board",
			positions: []types.PositionStatus{
				types.P_EMPTY, types.P_EMPTY, types.P_2,
				types.P_EMPTY, types.P_2, types.P_EMPTY,
				types.P_2, types.P_EMPTY, types.P_EMPTY,
			},
			player:   types.P_2,
			expected: true,
		},
		{
			name: "Player 1 wins main diagonal on 4x4 board",
			positions: []types.PositionStatus{
				types.P_1, types.P_EMPTY, types.P_EMPTY, types.P_EMPTY,
				types.P_EMPTY, types.P_1, types.P_EMPTY, types.P_EMPTY,
				types.P_EMPTY, types.P_EMPTY, types.P_1, types.P_EMPTY,
				types.P_EMPTY, types.P_EMPTY, types.P_EMPTY, types.P_1,
			},
			player:   types.P_1,
			expected: true,
		},
		{
			name: "Player 2 wins anti-diagonal on 4x4 board",
			positions: []types.PositionStatus{
				types.P_EMPTY, types.P_EMPTY, types.P_EMPTY, types.P_2,
				types.P_EMPTY, types.P_EMPTY, types.P_2, types.P_EMPTY,
				types.P_EMPTY, types.P_2, types.P_EMPTY, types.P_EMPTY,
				types.P_2, types.P_EMPTY, types.P_EMPTY, types.P_EMPTY,
			},
			player:   types.P_2,
			expected: true,
		},
		{
			name: "No win on 3x3 board",
			positions: []types.PositionStatus{
				types.P_1, types.P_2, types.P_1,
				types.P_2, types.P_1, types.P_2,
				types.P_2, types.P_1, types.P_2,
			},
			player:   types.P_1,
			expected: false,
		},
		{
			name: "No win on 4x4 board",
			positions: []types.PositionStatus{
				types.P_1, types.P_2, types.P_1, types.P_2,
				types.P_2, types.P_1, types.P_2, types.P_1,
				types.P_1, types.P_2, types.P_1, types.P_2,
				types.P_2, types.P_1, types.P_2, types.P_2,
			},
			player:   types.P_1,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := validateWinDiagonal(tt.player, tt.positions)
			if result != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, result)
			}
		})
	}
}
