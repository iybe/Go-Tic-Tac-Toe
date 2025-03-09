package board

import (
	"testing"
	"tic-tac-toe/types"
)

func TestInitializePositions(t *testing.T) {
	expected := []types.PositionStatus{
		types.P_EMPTY, types.P_EMPTY, types.P_EMPTY,
		types.P_EMPTY, types.P_EMPTY, types.P_EMPTY,
		types.P_EMPTY, types.P_EMPTY, types.P_EMPTY,
	}

	result := initializePositions()

	if len(result) != len(expected) {
		t.Errorf("expected length %v, got %v", len(expected), len(result))
	}

	for i, v := range result {
		if v != expected[i] {
			t.Errorf("expected %v at index %d, got %v", expected[i], i, v)
		}
	}
}
