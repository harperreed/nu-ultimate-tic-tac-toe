// ABOUTME: Core type definitions for Ultimate Tic-Tac-Toe game
// ABOUTME: Includes players, board states, and move representation
package game

// Player represents X or O
type Player int

const (
	Empty Player = iota
	PlayerX
	PlayerO
)

func (p Player) String() string {
	switch p {
	case PlayerX:
		return "X"
	case PlayerO:
		return "O"
	default:
		return " "
	}
}

// Opponent returns the opposite player
func (p Player) Opponent() Player {
	if p == PlayerX {
		return PlayerO
	}
	return PlayerX
}

// GameState represents the current state of the game
type GameState int

const (
	InProgress GameState = iota
	XWon
	OWon
	Draw
)

func (gs GameState) String() string {
	switch gs {
	case InProgress:
		return "In Progress"
	case XWon:
		return "X Won"
	case OWon:
		return "O Won"
	case Draw:
		return "Draw"
	default:
		return "Unknown"
	}
}

// LocalBoard represents a single 3x3 tic-tac-toe board
type LocalBoard struct {
	Cells  [9]Player
	Winner Player
	IsFull bool
}

// GlobalBoard represents the meta-game (who won which local board)
type GlobalBoard struct {
	Winners [9]Player
}

// Move represents a move in the game
type Move struct {
	LocalBoard int // 0-8
	Cell       int // 0-8
}
