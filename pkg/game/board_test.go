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

func TestIsValidMove(t *testing.T) {
	tests := []struct {
		name      string
		setup     func(*Board)
		move      Move
		wantValid bool
	}{
		{
			name:      "first move can be anywhere",
			setup:     func(b *Board) {},
			move:      Move{LocalBoard: 4, Cell: 4},
			wantValid: true,
		},
		{
			name: "must play in active board",
			setup: func(b *Board) {
				b.ActiveBoard = 2
			},
			move:      Move{LocalBoard: 2, Cell: 4},
			wantValid: true,
		},
		{
			name: "cannot play in wrong board",
			setup: func(b *Board) {
				b.ActiveBoard = 2
			},
			move:      Move{LocalBoard: 5, Cell: 4},
			wantValid: false,
		},
		{
			name: "cannot play in occupied cell",
			setup: func(b *Board) {
				b.LocalBoards[4].Cells[4] = PlayerX
			},
			move:      Move{LocalBoard: 4, Cell: 4},
			wantValid: false,
		},
		{
			name: "cannot play in won board",
			setup: func(b *Board) {
				b.LocalBoards[3].Winner = PlayerX
			},
			move:      Move{LocalBoard: 3, Cell: 4},
			wantValid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			board := NewBoard()
			tt.setup(board)

			if got := board.IsValidMove(tt.move); got != tt.wantValid {
				t.Errorf("IsValidMove() = %v, want %v", got, tt.wantValid)
			}
		})
	}
}

func TestGetLegalMoves(t *testing.T) {
	board := NewBoard()
	moves := board.GetLegalMoves()

	// First move: all 81 cells should be legal
	if len(moves) != 81 {
		t.Errorf("Expected 81 legal moves at start, got %d", len(moves))
	}

	// After setting active board, only 9 cells should be legal
	board.ActiveBoard = 4
	moves = board.GetLegalMoves()
	if len(moves) != 9 {
		t.Errorf("Expected 9 legal moves in board 4, got %d", len(moves))
	}

	// After marking cell as taken, should have 8 legal moves
	board.LocalBoards[4].Cells[4] = PlayerX
	moves = board.GetLegalMoves()
	if len(moves) != 8 {
		t.Errorf("Expected 8 legal moves after one taken, got %d", len(moves))
	}
}

func TestCheckLocalWin(t *testing.T) {
	tests := []struct {
		name   string
		cells  [9]Player
		winner Player
	}{
		{
			name: "top row win",
			cells: [9]Player{
				PlayerX, PlayerX, PlayerX,
				Empty, Empty, Empty,
				Empty, Empty, Empty,
			},
			winner: PlayerX,
		},
		{
			name: "middle row win",
			cells: [9]Player{
				Empty, Empty, Empty,
				PlayerO, PlayerO, PlayerO,
				Empty, Empty, Empty,
			},
			winner: PlayerO,
		},
		{
			name: "right column win",
			cells: [9]Player{
				Empty, Empty, PlayerX,
				Empty, Empty, PlayerX,
				Empty, Empty, PlayerX,
			},
			winner: PlayerX,
		},
		{
			name: "diagonal win (top-left to bottom-right)",
			cells: [9]Player{
				PlayerO, Empty, Empty,
				Empty, PlayerO, Empty,
				Empty, Empty, PlayerO,
			},
			winner: PlayerO,
		},
		{
			name: "diagonal win (top-right to bottom-left)",
			cells: [9]Player{
				Empty, Empty, PlayerX,
				Empty, PlayerX, Empty,
				PlayerX, Empty, Empty,
			},
			winner: PlayerX,
		},
		{
			name: "no winner yet",
			cells: [9]Player{
				PlayerX, PlayerO, Empty,
				Empty, PlayerX, Empty,
				Empty, Empty, Empty,
			},
			winner: Empty,
		},
		{
			name: "draw (full board, no winner)",
			cells: [9]Player{
				PlayerX, PlayerO, PlayerX,
				PlayerX, PlayerO, PlayerO,
				PlayerO, PlayerX, PlayerX,
			},
			winner: Empty,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			board := &LocalBoard{Cells: tt.cells}
			winner := checkLocalWin(board)

			if winner != tt.winner {
				t.Errorf("checkLocalWin() = %v, want %v", winner, tt.winner)
			}
		})
	}
}

func TestMakeMove(t *testing.T) {
	t.Run("basic move application", func(t *testing.T) {
		board := NewBoard()
		move := Move{LocalBoard: 4, Cell: 4}

		err := board.MakeMove(move)
		if err != nil {
			t.Fatalf("MakeMove() error = %v", err)
		}

		// Cell should be marked
		if board.LocalBoards[4].Cells[4] != PlayerX {
			t.Errorf("Expected cell to be PlayerX, got %v", board.LocalBoards[4].Cells[4])
		}

		// Active board should be set to cell index
		if board.ActiveBoard != 4 {
			t.Errorf("Expected active board to be 4, got %d", board.ActiveBoard)
		}

		// Player should switch
		if board.CurrentPlayer != PlayerO {
			t.Errorf("Expected current player to be O, got %v", board.CurrentPlayer)
		}
	})

	t.Run("detect local board win", func(t *testing.T) {
		board := NewBoard()

		// X wins top row of board 0
		board.MakeMove(Move{LocalBoard: 0, Cell: 0})
		board.MakeMove(Move{LocalBoard: 0, Cell: 3})
		board.MakeMove(Move{LocalBoard: 3, Cell: 0})
		board.MakeMove(Move{LocalBoard: 0, Cell: 4})
		board.MakeMove(Move{LocalBoard: 4, Cell: 0})
		board.MakeMove(Move{LocalBoard: 0, Cell: 5})
		board.MakeMove(Move{LocalBoard: 5, Cell: 0})
		board.MakeMove(Move{LocalBoard: 0, Cell: 2})

		if board.LocalBoards[0].Winner != PlayerO {
			t.Errorf("Expected board 0 winner to be O, got %v", board.LocalBoards[0].Winner)
		}
	})

	t.Run("invalid move returns error", func(t *testing.T) {
		board := NewBoard()
		board.ActiveBoard = 2

		err := board.MakeMove(Move{LocalBoard: 5, Cell: 4})
		if err == nil {
			t.Error("Expected error for invalid move, got nil")
		}
	})
}

func TestCheckGlobalWin(t *testing.T) {
	tests := []struct {
		name    string
		winners [9]Player
		want    Player
	}{
		{
			name: "X wins top row",
			winners: [9]Player{
				PlayerX, PlayerX, PlayerX,
				Empty, Empty, Empty,
				Empty, Empty, Empty,
			},
			want: PlayerX,
		},
		{
			name: "O wins diagonal",
			winners: [9]Player{
				PlayerO, Empty, Empty,
				Empty, PlayerO, Empty,
				Empty, Empty, PlayerO,
			},
			want: PlayerO,
		},
		{
			name: "no winner",
			winners: [9]Player{
				PlayerX, PlayerO, Empty,
				Empty, Empty, Empty,
				Empty, Empty, Empty,
			},
			want: Empty,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			board := &Board{
				GlobalBoard: GlobalBoard{Winners: tt.winners},
			}

			winner := board.checkGlobalWin()
			if winner != tt.want {
				t.Errorf("checkGlobalWin() = %v, want %v", winner, tt.want)
			}
		})
	}
}

func TestClone(t *testing.T) {
	original := NewBoard()
	original.MakeMove(Move{LocalBoard: 4, Cell: 4})
	original.MakeMove(Move{LocalBoard: 4, Cell: 0})

	clone := original.Clone()

	// Clone should have same state
	if clone.CurrentPlayer != original.CurrentPlayer {
		t.Errorf("Clone player mismatch")
	}
	if clone.ActiveBoard != original.ActiveBoard {
		t.Errorf("Clone active board mismatch")
	}

	// Modifying clone should not affect original
	clone.MakeMove(Move{LocalBoard: 0, Cell: 0})

	if original.LocalBoards[0].Cells[0] != Empty {
		t.Error("Modifying clone affected original")
	}
}

func TestString(t *testing.T) {
	board := NewBoard()
	board.MakeMove(Move{LocalBoard: 4, Cell: 4})

	str := board.String()

	if len(str) == 0 {
		t.Error("String() returned empty string")
	}

	// Should contain X (the move we made)
	if !contains(str, "X") {
		t.Error("String() should contain X")
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && (s[:len(substr)] == substr || contains(s[1:], substr)))
}
