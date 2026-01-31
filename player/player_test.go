package player

import (
	"go-tic-tac-toe/types"
	"testing"
)

func TestIsValid(t *testing.T) {
	tests := []struct {
		name           string
		positions      []types.PositionStatus
		positionChosen int
		expected       bool
	}{
		{
			name: "Valid position",
			positions: []types.PositionStatus{
				types.P_EMPTY, types.P_EMPTY, types.P_EMPTY,
				types.P_EMPTY, types.P_EMPTY, types.P_EMPTY,
				types.P_EMPTY, types.P_EMPTY, types.P_EMPTY,
			},
			positionChosen: 0,
			expected:       true,
		},
		{
			name: "Invalid position (out of range)",
			positions: []types.PositionStatus{
				types.P_EMPTY, types.P_EMPTY, types.P_EMPTY,
				types.P_EMPTY, types.P_EMPTY, types.P_EMPTY,
				types.P_EMPTY, types.P_EMPTY, types.P_EMPTY,
			},
			positionChosen: 9,
			expected:       false,
		},
		{
			name: "Invalid position (already taken)",
			positions: []types.PositionStatus{
				types.P_1, types.P_EMPTY, types.P_EMPTY,
				types.P_EMPTY, types.P_EMPTY, types.P_EMPTY,
				types.P_EMPTY, types.P_EMPTY, types.P_EMPTY,
			},
			positionChosen: 0,
			expected:       false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isValid(tt.positions, tt.positionChosen)
			if result != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, result)
			}
		})
	}
}
