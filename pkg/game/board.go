// ABOUTME: Board management for Ultimate Tic-Tac-Toe game
// ABOUTME: Handles board state, move application, and game rules
package game

import (
	"fmt"
	"strings"
)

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

// MakeMove applies a move to the board and updates game state
func (b *Board) MakeMove(move Move) error {
	// Validate move
	if !b.IsValidMove(move) {
		return fmt.Errorf("invalid move: board=%d, cell=%d", move.LocalBoard, move.Cell)
	}

	// Apply move
	b.LocalBoards[move.LocalBoard].Cells[move.Cell] = b.CurrentPlayer

	// Check if this move won the local board
	winner := checkLocalWin(&b.LocalBoards[move.LocalBoard])
	if winner != Empty {
		b.LocalBoards[move.LocalBoard].Winner = winner
		b.GlobalBoard.Winners[move.LocalBoard] = winner
	}

	// Check if board is full
	if isLocalBoardFull(&b.LocalBoards[move.LocalBoard]) {
		b.LocalBoards[move.LocalBoard].IsFull = true
	}

	// Check for global win
	globalWinner := b.checkGlobalWin()
	if globalWinner == PlayerX {
		b.GameState = XWon
	} else if globalWinner == PlayerO {
		b.GameState = OWon
	} else if b.isGlobalDraw() {
		b.GameState = Draw
	}

	// Set next active board
	nextBoard := move.Cell
	if b.LocalBoards[nextBoard].Winner != Empty || b.LocalBoards[nextBoard].IsFull {
		// Next board is won or full, player can choose any board
		b.ActiveBoard = -1
	} else {
		b.ActiveBoard = nextBoard
	}

	// Switch player
	b.CurrentPlayer = b.CurrentPlayer.Opponent()

	return nil
}

// checkGlobalWin checks if the global board has been won
func (b *Board) checkGlobalWin() Player {
	winners := b.GlobalBoard.Winners

	// Check rows
	for row := 0; row < 3; row++ {
		if winners[row*3] != Empty &&
			winners[row*3] == winners[row*3+1] &&
			winners[row*3] == winners[row*3+2] {
			return winners[row*3]
		}
	}

	// Check columns
	for col := 0; col < 3; col++ {
		if winners[col] != Empty &&
			winners[col] == winners[col+3] &&
			winners[col] == winners[col+6] {
			return winners[col]
		}
	}

	// Check diagonals
	if winners[0] != Empty &&
		winners[0] == winners[4] &&
		winners[0] == winners[8] {
		return winners[0]
	}

	if winners[2] != Empty &&
		winners[2] == winners[4] &&
		winners[2] == winners[6] {
		return winners[2]
	}

	return Empty
}

// isGlobalDraw checks if the game is a draw (all boards decided, no winner)
func (b *Board) isGlobalDraw() bool {
	for i := 0; i < 9; i++ {
		// If any board is still playable, not a draw yet
		if b.LocalBoards[i].Winner == Empty && !b.LocalBoards[i].IsFull {
			return false
		}
	}
	return true
}

// Clone creates a deep copy of the board for AI search
func (b *Board) Clone() *Board {
	clone := &Board{
		CurrentPlayer: b.CurrentPlayer,
		ActiveBoard:   b.ActiveBoard,
		GameState:     b.GameState,
	}

	// Copy local boards
	for i := 0; i < 9; i++ {
		clone.LocalBoards[i] = b.LocalBoards[i]
	}

	// Copy global board
	clone.GlobalBoard = b.GlobalBoard

	return clone
}

// String returns ASCII representation of the board
func (b *Board) String() string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("Current Player: %s\n", b.CurrentPlayer))
	sb.WriteString(fmt.Sprintf("Game State: %s\n", b.GameState))
	if b.ActiveBoard == -1 {
		sb.WriteString("Active Board: Any\n")
	} else {
		sb.WriteString(fmt.Sprintf("Active Board: %d\n", b.ActiveBoard))
	}
	sb.WriteString("\n")

	// Draw the board in a 3x3 grid of 3x3 boards
	for bigRow := 0; bigRow < 3; bigRow++ {
		// Draw 3 rows of cells for this row of boards
		for smallRow := 0; smallRow < 3; smallRow++ {
			// Draw 3 boards horizontally
			for bigCol := 0; bigCol < 3; bigCol++ {
				boardIdx := bigRow*3 + bigCol

				// Draw 3 cells of this board
				for smallCol := 0; smallCol < 3; smallCol++ {
					cellIdx := smallRow*3 + smallCol
					cell := b.LocalBoards[boardIdx].Cells[cellIdx]
					sb.WriteString(cell.String())

					if smallCol < 2 {
						sb.WriteString("|")
					}
				}

				if bigCol < 2 {
					sb.WriteString(" │ ")
				}
			}
			sb.WriteString("\n")

			// Draw horizontal separator within board
			if smallRow < 2 {
				for bigCol := 0; bigCol < 3; bigCol++ {
					sb.WriteString("─────")
					if bigCol < 2 {
						sb.WriteString(" │ ")
					}
				}
				sb.WriteString("\n")
			}
		}

		// Draw separator between rows of boards
		if bigRow < 2 {
			sb.WriteString("═════════════════════════\n")
		}
	}

	return sb.String()
}
