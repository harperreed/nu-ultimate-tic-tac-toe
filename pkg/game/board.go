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

// checkLocalWin checks if a local board has been won
func checkLocalWin(board *LocalBoard) Player {
	// Check rows
	for row := 0; row < 3; row++ {
		if board.Cells[row*3] != Empty &&
			board.Cells[row*3] == board.Cells[row*3+1] &&
			board.Cells[row*3] == board.Cells[row*3+2] {
			return board.Cells[row*3]
		}
	}

	// Check columns
	for col := 0; col < 3; col++ {
		if board.Cells[col] != Empty &&
			board.Cells[col] == board.Cells[col+3] &&
			board.Cells[col] == board.Cells[col+6] {
			return board.Cells[col]
		}
	}

	// Check diagonal (top-left to bottom-right)
	if board.Cells[0] != Empty &&
		board.Cells[0] == board.Cells[4] &&
		board.Cells[0] == board.Cells[8] {
		return board.Cells[0]
	}

	// Check diagonal (top-right to bottom-left)
	if board.Cells[2] != Empty &&
		board.Cells[2] == board.Cells[4] &&
		board.Cells[2] == board.Cells[6] {
		return board.Cells[2]
	}

	return Empty
}

// isLocalBoardFull checks if a local board has no empty cells
func isLocalBoardFull(board *LocalBoard) bool {
	for _, cell := range board.Cells {
		if cell == Empty {
			return false
		}
	}
	return true
}
