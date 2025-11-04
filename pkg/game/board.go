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
