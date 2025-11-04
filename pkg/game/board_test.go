// ABOUTME: Test suite for Ultimate Tic-Tac-Toe board implementation
// ABOUTME: Covers board initialization, state management, and core operations
package game

import "testing"

func TestNewBoard(t *testing.T) {
	board := NewBoard()

	if board.CurrentPlayer != PlayerX {
		t.Errorf("Expected first player to be X, got %v", board.CurrentPlayer)
	}

	if board.GameState != InProgress {
		t.Errorf("Expected game state to be InProgress, got %v", board.GameState)
	}

	if board.ActiveBoard != -1 {
		t.Errorf("Expected active board to be -1 (any), got %d", board.ActiveBoard)
	}

	// All local boards should be empty
	for i := 0; i < 9; i++ {
		for j := 0; j < 9; j++ {
			if board.LocalBoards[i].Cells[j] != Empty {
				t.Errorf("Expected all cells to be Empty, got %v at board %d cell %d",
					board.LocalBoards[i].Cells[j], i, j)
			}
		}
	}
}
