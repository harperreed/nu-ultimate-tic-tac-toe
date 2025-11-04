// ABOUTME: Board management for Ultimate Tic-Tac-Toe game
// ABOUTME: Handles board state, move application, and game rules
package game

// Board represents the complete game state
type Board struct {
	LocalBoards   [9]LocalBoard
	GlobalBoard   GlobalBoard
	CurrentPlayer Player
	ActiveBoard   int       // -1 means any board
	GameState     GameState
}

// NewBoard creates a new game board with initial state
func NewBoard() *Board {
	return &Board{
		CurrentPlayer: PlayerX,
		ActiveBoard:   -1, // First player can choose any board
		GameState:     InProgress,
	}
}

// IsValidMove checks if a move is legal in the current board state
func (b *Board) IsValidMove(move Move) bool {
	// Check board index is valid
	if move.LocalBoard < 0 || move.LocalBoard > 8 {
		return false
	}

	// Check cell index is valid
	if move.Cell < 0 || move.Cell > 8 {
		return false
	}

	// Cannot play in won board
	if b.LocalBoards[move.LocalBoard].Winner != Empty {
		return false
	}

	// Cannot play in occupied cell
	if b.LocalBoards[move.LocalBoard].Cells[move.Cell] != Empty {
		return false
	}

	// If active board is set, must play in that board
	if b.ActiveBoard != -1 && b.ActiveBoard != move.LocalBoard {
		return false
	}

	return true
}

// GetLegalMoves returns all valid moves in the current state
func (b *Board) GetLegalMoves() []Move {
	var moves []Move

	// Determine which boards to check
	boardsToCheck := []int{}
	if b.ActiveBoard == -1 {
		// Can play in any non-won board
		for i := 0; i < 9; i++ {
			if b.LocalBoards[i].Winner == Empty && !b.LocalBoards[i].IsFull {
				boardsToCheck = append(boardsToCheck, i)
			}
		}
	} else {
		// Must play in active board (if not won/full)
		if b.LocalBoards[b.ActiveBoard].Winner == Empty && !b.LocalBoards[b.ActiveBoard].IsFull {
			boardsToCheck = append(boardsToCheck, b.ActiveBoard)
		} else {
			// Active board is won/full, can play anywhere
			for i := 0; i < 9; i++ {
				if b.LocalBoards[i].Winner == Empty && !b.LocalBoards[i].IsFull {
					boardsToCheck = append(boardsToCheck, i)
				}
			}
		}
	}

	// Find all empty cells in allowed boards
	for _, boardIdx := range boardsToCheck {
		for cellIdx := 0; cellIdx < 9; cellIdx++ {
			if b.LocalBoards[boardIdx].Cells[cellIdx] == Empty {
				moves = append(moves, Move{LocalBoard: boardIdx, Cell: cellIdx})
			}
		}
	}

	return moves
}
