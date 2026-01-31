package board

import (
	"go-tic-tac-toe/types"
	"testing"
)

func TestInitializePositions(t *testing.T) {
	tests := []struct {
		name      string
		boardSize int
		expected  []types.PositionStatus
	}{
		{
			name:      "3x3 board",
			boardSize: 3,
			expected: []types.PositionStatus{
				types.P_EMPTY, types.P_EMPTY, types.P_EMPTY,
				types.P_EMPTY, types.P_EMPTY, types.P_EMPTY,
				types.P_EMPTY, types.P_EMPTY, types.P_EMPTY,
			},
		},
		{
			name:      "4x4 board",
			boardSize: 4,
			expected: []types.PositionStatus{
				types.P_EMPTY, types.P_EMPTY, types.P_EMPTY, types.P_EMPTY,
				types.P_EMPTY, types.P_EMPTY, types.P_EMPTY, types.P_EMPTY,
				types.P_EMPTY, types.P_EMPTY, types.P_EMPTY, types.P_EMPTY,
				types.P_EMPTY, types.P_EMPTY, types.P_EMPTY, types.P_EMPTY,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := initializePositions(tt.boardSize)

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
