package opponent

import (
	"go-tic-tac-toe/types"
	"testing"
)

func TestMinimax(t *testing.T) {
	tests := []struct {
		name      string
		positions []types.PositionStatus
		depth     int
		isMax     bool
		expected  int
	}{
		{
			name: "Maximizing player can win",
			positions: []types.PositionStatus{
				types.P_1, types.P_1, types.P_EMPTY,
				types.P_2, types.P_2, types.P_EMPTY,
				types.P_EMPTY, types.P_EMPTY, types.P_EMPTY,
			},
			depth:    0,
			isMax:    true,
			expected: 9,
		},
		{
			name: "Minimizing player can win",
			positions: []types.PositionStatus{
				types.P_1, types.P_1, types.P_EMPTY,
				types.P_2, types.P_2, types.P_EMPTY,
				types.P_EMPTY, types.P_EMPTY, types.P_EMPTY,
			},
			depth:    0,
			isMax:    false,
			expected: -9,
		},
		{
			name: "Tie game",
			positions: []types.PositionStatus{
				types.P_1, types.P_2, types.P_1,
				types.P_2, types.P_1, types.P_2,
				types.P_2, types.P_1, types.P_2,
			},
			depth:    0,
			isMax:    true,
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := minimax(tt.positions, tt.depth, tt.isMax, -999999, 999999)
			if result != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, result)
			}
		})
	}
}
