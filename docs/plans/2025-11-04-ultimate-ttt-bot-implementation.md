# Ultimate Tic-Tac-Toe Bot Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Build a game bot for Ultimate Tic-Tac-Toe with CLI (Bubbletea) and Web interfaces, using minimax with alpha-beta pruning for strong AI play.

**Architecture:** Layered Go packages - core game engine (rules-only), AI engine (minimax search), CLI (Bubbletea TUI), and web server (HTTP API + WebSocket). Each layer is independently testable with clear interfaces.

**Tech Stack:** Go 1.21+, Bubbletea/Lipgloss (CLI), Gorilla WebSocket (web), standard library for HTTP

---

## Task 1: Project Setup and Module Initialization

**Files:**
- Create: `go.mod`
- Create: `.gitignore`
- Create: `Makefile`

**Step 1: Initialize Go module**

```bash
go mod init github.com/harper/ultimate-ttt-bot
```

Expected: Creates `go.mod` with module declaration

**Step 2: Create .gitignore**

Create `.gitignore`:
```
# Binaries
/bin/
*.exe
*.exe~
*.dll
*.so
*.dylib

# Test binary
*.test

# Output
*.out

# Go workspace
go.work

# IDE
.idea/
.vscode/
*.swp
*.swo
*~

# OS
.DS_Store
```

**Step 3: Create Makefile for common tasks**

Create `Makefile`:
```makefile
.PHONY: test build cli web clean

test:
	go test -v ./...

test-coverage:
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out

build: cli web

cli:
	go build -o bin/ttt-cli ./cmd/cli

web:
	go build -o bin/ttt-web ./cmd/web

clean:
	rm -rf bin/
	rm -f coverage.out

lint:
	go vet ./...
	go fmt ./...
```

**Step 4: Commit**

```bash
git add go.mod .gitignore Makefile
git commit -m "chore: initialize Go project with build tooling"
```

---

## Task 2: Game Engine - Core Types and Board Representation

**Files:**
- Create: `pkg/game/types.go`
- Create: `pkg/game/board.go`
- Create: `pkg/game/board_test.go`

**Step 1: Write the failing test**

Create `pkg/game/board_test.go`:
```go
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
```

**Step 2: Run test to verify it fails**

```bash
go test ./pkg/game -v
```

Expected: FAIL - undefined types and functions

**Step 3: Write core types**

Create `pkg/game/types.go`:
```go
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
```

Create `pkg/game/board.go`:
```go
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
```

**Step 4: Run test to verify it passes**

```bash
go test ./pkg/game -v
```

Expected: PASS

**Step 5: Commit**

```bash
git add pkg/game/
git commit -m "feat(game): add core types and board initialization"
```

---

## Task 3: Game Engine - Move Validation

**Files:**
- Modify: `pkg/game/board.go`
- Modify: `pkg/game/board_test.go`

**Step 1: Write the failing test**

Add to `pkg/game/board_test.go`:
```go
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
```

**Step 2: Run test to verify it fails**

```bash
go test ./pkg/game -v
```

Expected: FAIL - undefined methods

**Step 3: Write minimal implementation**

Add to `pkg/game/board.go`:
```go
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
```

**Step 4: Run test to verify it passes**

```bash
go test ./pkg/game -v
```

Expected: PASS

**Step 5: Commit**

```bash
git add pkg/game/
git commit -m "feat(game): add move validation and legal move generation"
```

---

## Task 4: Game Engine - Local Board Win Detection

**Files:**
- Modify: `pkg/game/board.go`
- Modify: `pkg/game/board_test.go`

**Step 1: Write the failing test**

Add to `pkg/game/board_test.go`:
```go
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
```

**Step 2: Run test to verify it fails**

```bash
go test ./pkg/game -v
```

Expected: FAIL - undefined function

**Step 3: Write minimal implementation**

Add to `pkg/game/board.go`:
```go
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
```

**Step 4: Run test to verify it passes**

```bash
go test ./pkg/game -v
```

Expected: PASS

**Step 5: Commit**

```bash
git add pkg/game/
git commit -m "feat(game): add local board win detection"
```

---

## Task 5: Game Engine - Global Win Detection and Move Application

**Files:**
- Modify: `pkg/game/board.go`
- Modify: `pkg/game/board_test.go`

**Step 1: Write the failing test**

Add to `pkg/game/board_test.go`:
```go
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
```

**Step 2: Run test to verify it fails**

```bash
go test ./pkg/game -v
```

Expected: FAIL - undefined methods

**Step 3: Write minimal implementation**

Add to `pkg/game/board.go`:
```go
import "fmt"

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
```

**Step 4: Run test to verify it passes**

```bash
go test ./pkg/game -v
```

Expected: PASS

**Step 5: Commit**

```bash
git add pkg/game/
git commit -m "feat(game): add move application and global win detection"
```

---

## Task 6: Game Engine - Board Cloning and String Representation

**Files:**
- Modify: `pkg/game/board.go`
- Modify: `pkg/game/board_test.go`

**Step 1: Write the failing test**

Add to `pkg/game/board_test.go`:
```go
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
```

**Step 2: Run test to verify it fails**

```bash
go test ./pkg/game -v
```

Expected: FAIL - undefined methods

**Step 3: Write minimal implementation**

Add to `pkg/game/board.go`:
```go
import "strings"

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
```

**Step 4: Run test to verify it passes**

```bash
go test ./pkg/game -v
```

Expected: PASS

**Step 5: Commit**

```bash
git add pkg/game/
git commit -m "feat(game): add board cloning and string representation"
```

---

## Task 7: AI Engine - Evaluation Function

**Files:**
- Create: `pkg/ai/evaluator.go`
- Create: `pkg/ai/evaluator_test.go`

**Step 1: Write the failing test**

Create `pkg/ai/evaluator_test.go`:
```go
// ABOUTME: Test suite for position evaluation function
// ABOUTME: Validates scoring of terminal and non-terminal positions
package ai

import (
	"math"
	"testing"

	"github.com/harper/ultimate-ttt-bot/pkg/game"
)

func TestEvaluate(t *testing.T) {
	eval := NewSimpleEvaluator()

	t.Run("X won position", func(t *testing.T) {
		board := game.NewBoard()
		board.GameState = game.XWon
		board.CurrentPlayer = game.PlayerX

		score := eval.Evaluate(board)
		if score != math.Inf(1) {
			t.Errorf("Expected +Inf for X win from X perspective, got %f", score)
		}
	})

	t.Run("O won position", func(t *testing.T) {
		board := game.NewBoard()
		board.GameState = game.OWon
		board.CurrentPlayer = game.PlayerX

		score := eval.Evaluate(board)
		if score != math.Inf(-1) {
			t.Errorf("Expected -Inf for O win from X perspective, got %f", score)
		}
	})

	t.Run("draw position", func(t *testing.T) {
		board := game.NewBoard()
		board.GameState = game.Draw

		score := eval.Evaluate(board)
		if score != 0 {
			t.Errorf("Expected 0 for draw, got %f", score)
		}
	})

	t.Run("empty board slightly favors center", func(t *testing.T) {
		board := game.NewBoard()
		board.CurrentPlayer = game.PlayerX

		score := eval.Evaluate(board)

		// Should be small positive (center advantage)
		if score < 0 || score > 100 {
			t.Errorf("Expected small positive score for empty board, got %f", score)
		}
	})
}
```

**Step 2: Run test to verify it fails**

```bash
go test ./pkg/ai -v
```

Expected: FAIL - package does not exist

**Step 3: Write minimal implementation**

Create `pkg/ai/evaluator.go`:
```go
// ABOUTME: Position evaluation for Ultimate Tic-Tac-Toe AI
// ABOUTME: Implements heuristic scoring based on board control and threats
package ai

import (
	"math"

	"github.com/harper/ultimate-ttt-bot/pkg/game"
)

// Evaluator interface for position evaluation
type Evaluator interface {
	Evaluate(board *game.Board) float64
}

// SimpleEvaluator implements a heuristic evaluation function
type SimpleEvaluator struct{}

// NewSimpleEvaluator creates a new simple evaluator
func NewSimpleEvaluator() *SimpleEvaluator {
	return &SimpleEvaluator{}
}

// Evaluate returns a score from the current player's perspective
func (e *SimpleEvaluator) Evaluate(board *game.Board) float64 {
	// Terminal states
	switch board.GameState {
	case game.XWon:
		if board.CurrentPlayer == game.PlayerX {
			return math.Inf(1)
		}
		return math.Inf(-1)
	case game.OWon:
		if board.CurrentPlayer == game.PlayerO {
			return math.Inf(1)
		}
		return math.Inf(-1)
	case game.Draw:
		return 0
	}

	// Non-terminal: evaluate position
	score := 0.0

	// Evaluate global board control
	score += e.evaluateGlobalBoard(board) * 100

	// Evaluate local board control
	score += e.evaluateLocalBoards(board) * 10

	return score
}

// evaluateGlobalBoard scores based on global board position
func (e *SimpleEvaluator) evaluateGlobalBoard(board *game.Board) float64 {
	score := 0.0
	player := board.CurrentPlayer

	for i := 0; i < 9; i++ {
		winner := board.GlobalBoard.Winners[i]
		if winner == player {
			score += 1.0
			// Bonus for center board
			if i == 4 {
				score += 0.5
			}
		} else if winner != game.Empty {
			score -= 1.0
			if i == 4 {
				score -= 0.5
			}
		}
	}

	return score
}

// evaluateLocalBoards scores based on local board positions
func (e *SimpleEvaluator) evaluateLocalBoards(board *game.Board) float64 {
	score := 0.0
	player := board.CurrentPlayer

	for boardIdx := 0; boardIdx < 9; boardIdx++ {
		// Skip won boards
		if board.LocalBoards[boardIdx].Winner != game.Empty {
			continue
		}

		// Count our marks vs opponent marks
		ourMarks := 0
		oppMarks := 0

		for cellIdx := 0; cellIdx < 9; cellIdx++ {
			cell := board.LocalBoards[boardIdx].Cells[cellIdx]
			if cell == player {
				ourMarks++
				// Bonus for center cell
				if cellIdx == 4 {
					score += 0.1
				}
			} else if cell != game.Empty {
				oppMarks++
				if cellIdx == 4 {
					score -= 0.1
				}
			}
		}

		// Bonus for having more control
		score += float64(ourMarks - oppMarks)
	}

	return score
}
```

**Step 4: Run test to verify it passes**

```bash
go test ./pkg/ai -v
```

Expected: PASS

**Step 5: Commit**

```bash
git add pkg/ai/
git commit -m "feat(ai): add position evaluation function"
```

---

## Task 8: AI Engine - Minimax with Alpha-Beta Pruning

**Files:**
- Create: `pkg/ai/engine.go`
- Create: `pkg/ai/engine_test.go`

**Step 1: Write the failing test**

Create `pkg/ai/engine_test.go`:
```go
// ABOUTME: Test suite for minimax AI engine
// ABOUTME: Validates search algorithm and best move selection
package ai

import (
	"testing"
	"time"

	"github.com/harper/ultimate-ttt-bot/pkg/game"
)

func TestFindBestMove(t *testing.T) {
	t.Run("finds winning move", func(t *testing.T) {
		board := game.NewBoard()
		board.CurrentPlayer = game.PlayerX

		// Set up board where X can win board 0
		board.LocalBoards[0].Cells[0] = game.PlayerX
		board.LocalBoards[0].Cells[1] = game.PlayerX
		// Cell 2 is the winning move

		board.ActiveBoard = 0

		engine := NewEngine(3)
		move, score, stats := engine.FindBestMove(board)

		// Should find the winning move
		if move.LocalBoard != 0 || move.Cell != 2 {
			t.Errorf("Expected winning move at board 0, cell 2, got board %d, cell %d",
				move.LocalBoard, move.Cell)
		}

		// Score should be high
		if score < 0 {
			t.Errorf("Expected positive score for winning position, got %f", score)
		}

		// Should have searched some nodes
		if stats.NodesSearched == 0 {
			t.Error("Expected nodes to be searched")
		}
	})

	t.Run("respects max depth", func(t *testing.T) {
		board := game.NewBoard()

		engine := NewEngine(2)
		_, _, stats := engine.FindBestMove(board)

		if stats.MaxDepthReached > 2 {
			t.Errorf("Expected max depth 2, got %d", stats.MaxDepthReached)
		}
	})

	t.Run("returns valid move", func(t *testing.T) {
		board := game.NewBoard()

		engine := NewEngine(3)
		move, _, _ := engine.FindBestMove(board)

		if !board.IsValidMove(move) {
			t.Errorf("FindBestMove returned invalid move: %+v", move)
		}
	})
}

func TestAlphaBetaPruning(t *testing.T) {
	board := game.NewBoard()

	// Run same search with depth 4
	engine := NewEngine(4)
	_, _, statsWithPruning := engine.FindBestMove(board)

	// Should have pruned some branches
	if statsWithPruning.BranchesPruned == 0 {
		t.Error("Expected some branches to be pruned")
	}

	// Should complete in reasonable time
	if statsWithPruning.ThinkingTime > 5*time.Second {
		t.Errorf("Search took too long: %v", statsWithPruning.ThinkingTime)
	}
}
```

**Step 2: Run test to verify it fails**

```bash
go test ./pkg/ai -v
```

Expected: FAIL - undefined types

**Step 3: Write minimal implementation**

Create `pkg/ai/engine.go`:
```go
// ABOUTME: Minimax AI engine with alpha-beta pruning
// ABOUTME: Implements game tree search for optimal move selection
package ai

import (
	"math"
	"time"

	"github.com/harper/ultimate-ttt-bot/pkg/game"
)

// SearchStats contains information about the search process
type SearchStats struct {
	NodesSearched   int
	BranchesPruned  int
	MaxDepthReached int
	ThinkingTime    time.Duration
}

// Engine implements minimax search with alpha-beta pruning
type Engine struct {
	MaxDepth  int
	Evaluator Evaluator
}

// NewEngine creates a new AI engine
func NewEngine(maxDepth int) *Engine {
	return &Engine{
		MaxDepth:  maxDepth,
		Evaluator: NewSimpleEvaluator(),
	}
}

// FindBestMove searches for the best move using minimax
func (e *Engine) FindBestMove(board *game.Board) (game.Move, float64, SearchStats) {
	startTime := time.Now()
	stats := SearchStats{}

	moves := board.GetLegalMoves()
	if len(moves) == 0 {
		return game.Move{}, 0, stats
	}

	bestMove := moves[0]
	bestScore := math.Inf(-1)
	alpha := math.Inf(-1)
	beta := math.Inf(1)

	for _, move := range moves {
		// Make move on clone
		clone := board.Clone()
		clone.MakeMove(move)

		// Search from opponent's perspective (so negate)
		score := -e.minimax(clone, e.MaxDepth-1, -beta, -alpha, &stats)

		if score > bestScore {
			bestScore = score
			bestMove = move
		}

		// Update alpha
		if score > alpha {
			alpha = score
		}
	}

	stats.ThinkingTime = time.Since(startTime)
	return bestMove, bestScore, stats
}

// minimax implements the minimax algorithm with alpha-beta pruning
func (e *Engine) minimax(board *game.Board, depth int, alpha, beta float64, stats *SearchStats) float64 {
	stats.NodesSearched++

	if depth > stats.MaxDepthReached {
		stats.MaxDepthReached = depth
	}

	// Terminal node or max depth
	if board.GameState != game.InProgress || depth == 0 {
		return e.Evaluator.Evaluate(board)
	}

	moves := board.GetLegalMoves()
	if len(moves) == 0 {
		return e.Evaluator.Evaluate(board)
	}

	maxScore := math.Inf(-1)

	for _, move := range moves {
		// Make move on clone
		clone := board.Clone()
		clone.MakeMove(move)

		// Recursively search (negamax style)
		score := -e.minimax(clone, depth-1, -beta, -alpha, stats)

		if score > maxScore {
			maxScore = score
		}

		// Alpha-beta pruning
		if score > alpha {
			alpha = score
		}

		if alpha >= beta {
			stats.BranchesPruned++
			break
		}
	}

	return maxScore
}
```

**Step 4: Run test to verify it passes**

```bash
go test ./pkg/ai -v
```

Expected: PASS

**Step 5: Commit**

```bash
git add pkg/ai/
git commit -m "feat(ai): add minimax search with alpha-beta pruning"
```

---

## Task 9: CLI - Basic Bubbletea Setup

**Files:**
- Create: `cmd/cli/main.go`
- Create: `cmd/cli/model.go`

**Step 1: Install dependencies**

```bash
go get github.com/charmbracelet/bubbletea@latest
go get github.com/charmbracelet/lipgloss@latest
```

**Step 2: Write basic CLI structure**

Create `cmd/cli/main.go`:
```go
// ABOUTME: Entry point for Ultimate Tic-Tac-Toe CLI application
// ABOUTME: Initializes Bubbletea TUI and runs the game loop
package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	p := tea.NewProgram(initialModel(), tea.WithAltScreen())

	if _, err := p.Run(); err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}
}
```

Create `cmd/cli/model.go`:
```go
// ABOUTME: Bubbletea model for game state and UI management
// ABOUTME: Handles game logic integration and user interactions
package main

import (
	"github.com/charmbracelet/bubbletea"

	"github.com/harper/ultimate-ttt-bot/pkg/game"
	"github.com/harper/ultimate-ttt-bot/pkg/ai"
)

type gameMode int

const (
	modeMenu gameMode = iota
	modeHumanVsAI
	modeAIVsAI
	modeAnalysis
)

type model struct {
	board     *game.Board
	aiEngine  *ai.Engine
	mode      gameMode
	cursorRow int
	cursorCol int
	message   string
}

func initialModel() model {
	return model{
		board:    game.NewBoard(),
		aiEngine: ai.NewEngine(6),
		mode:     modeMenu,
		message:  "Welcome to Ultimate Tic-Tac-Toe!",
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "n":
			// New game
			m.board = game.NewBoard()
			m.mode = modeHumanVsAI
			m.message = "New game started! You are X."
		}
	}

	return m, nil
}

func (m model) View() string {
	s := m.message + "\n\n"

	if m.mode == modeMenu {
		s += "Press 'n' for new game\n"
		s += "Press 'q' to quit\n"
	} else {
		s += m.board.String()
		s += "\nPress 'q' to quit\n"
	}

	return s
}
```

**Step 3: Test CLI runs**

```bash
go run ./cmd/cli
```

Expected: TUI starts, shows menu, can press 'n' for new game, 'q' to quit

**Step 4: Commit**

```bash
git add cmd/cli/ go.mod go.sum
git commit -m "feat(cli): add basic Bubbletea TUI structure"
```

---

## Task 10: CLI - Board Rendering with Lipgloss

**Files:**
- Create: `cmd/cli/view.go`
- Modify: `cmd/cli/model.go`

**Step 1: Write board rendering code**

Create `cmd/cli/view.go`:
```go
// ABOUTME: View rendering functions for CLI using Lipgloss
// ABOUTME: Formats board display with colors and highlighting
package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/harper/ultimate-ttt-bot/pkg/game"
)

var (
	activeStyle = lipgloss.NewStyle().
			Background(lipgloss.Color("62")).
			Foreground(lipgloss.Color("230")).
			Bold(true)

	wonXStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("9")).
			Bold(true)

	wonOStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("12")).
			Bold(true)

	cursorStyle = lipgloss.NewStyle().
			Background(lipgloss.Color("220")).
			Foreground(lipgloss.Color("0"))
)

func renderBoard(board *game.Board, cursorBoard, cursorCell int) string {
	var sb strings.Builder

	// Header
	sb.WriteString(fmt.Sprintf("Current Player: %s\n", playerStyled(board.CurrentPlayer)))
	sb.WriteString(fmt.Sprintf("Game State: %s\n", board.GameState))
	if board.ActiveBoard == -1 {
		sb.WriteString("Active Board: Any\n")
	} else {
		sb.WriteString(fmt.Sprintf("Active Board: %d\n", board.ActiveBoard))
	}
	sb.WriteString("\n")

	// Render 3x3 grid of boards
	for bigRow := 0; bigRow < 3; bigRow++ {
		// Render 3 rows of cells
		for smallRow := 0; smallRow < 3; smallRow++ {
			for bigCol := 0; bigCol < 3; bigCol++ {
				boardIdx := bigRow*3 + bigCol
				isActive := board.ActiveBoard == -1 || board.ActiveBoard == boardIdx

				// Render 3 cells
				for smallCol := 0; smallCol < 3; smallCol++ {
					cellIdx := smallRow*3 + smallCol
					cell := board.LocalBoards[boardIdx].Cells[cellIdx]

					cellStr := renderCell(cell, boardIdx, cellIdx, cursorBoard, cursorCell, isActive)
					sb.WriteString(cellStr)

					if smallCol < 2 {
						sb.WriteString("│")
					}
				}

				if bigCol < 2 {
					sb.WriteString("  ")
				}
			}
			sb.WriteString("\n")

			if smallRow < 2 {
				for bigCol := 0; bigCol < 3; bigCol++ {
					sb.WriteString("─────")
					if bigCol < 2 {
						sb.WriteString("  ")
					}
				}
				sb.WriteString("\n")
			}
		}

		if bigRow < 2 {
			sb.WriteString("\n")
		}
	}

	return sb.String()
}

func renderCell(cell game.Player, boardIdx, cellIdx, cursorBoard, cursorCell int, isActive bool) string {
	cellStr := cell.String()
	if cellStr == " " {
		cellStr = "·"
	}

	// Apply cursor styling
	if boardIdx == cursorBoard && cellIdx == cursorCell {
		return cursorStyle.Render(cellStr)
	}

	// Apply active board styling
	if isActive && cell == game.Empty {
		return activeStyle.Render(cellStr)
	}

	// Apply player styling
	if cell == game.PlayerX {
		return wonXStyle.Render(cellStr)
	} else if cell == game.PlayerO {
		return wonOStyle.Render(cellStr)
	}

	return cellStr
}

func playerStyled(p game.Player) string {
	if p == game.PlayerX {
		return wonXStyle.Render("X")
	}
	return wonOStyle.Render("O")
}
```

**Step 2: Update model to use new rendering**

Modify `cmd/cli/model.go` - replace the `View()` method:
```go
func (m model) View() string {
	s := m.message + "\n\n"

	if m.mode == modeMenu {
		s += "Press 'n' for new game (Human vs AI)\n"
		s += "Press 'a' for AI vs AI\n"
		s += "Press 'q' to quit\n"
	} else {
		s += renderBoard(m.board, m.cursorRow*3+m.cursorCol, 0)
		s += "\n\nArrow keys to move, Enter to play, 'q' to quit\n"
	}

	return s
}
```

**Step 3: Test rendering**

```bash
go run ./cmd/cli
```

Expected: Board displays with colors and styling

**Step 4: Commit**

```bash
git add cmd/cli/
git commit -m "feat(cli): add colorful board rendering with lipgloss"
```

---

## Task 11: CLI - Human Move Input

**Files:**
- Modify: `cmd/cli/model.go`

**Step 1: Add cursor navigation**

Modify `cmd/cli/model.go` - update the `Update()` method:
```go
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit

		case "n":
			m.board = game.NewBoard()
			m.mode = modeHumanVsAI
			m.cursorRow = 1
			m.cursorCol = 1
			m.message = "New game! You are X. Use arrows and Enter."

		case "a":
			m.board = game.NewBoard()
			m.mode = modeAIVsAI
			m.message = "AI vs AI mode"
			return m, m.makeAIMove()

		case "up", "k":
			if m.mode != modeMenu {
				m.cursorRow = (m.cursorRow + 2) % 3
			}

		case "down", "j":
			if m.mode != modeMenu {
				m.cursorRow = (m.cursorRow + 1) % 3
			}

		case "left", "h":
			if m.mode != modeMenu {
				m.cursorCol = (m.cursorCol + 2) % 3
			}

		case "right", "l":
			if m.mode != modeMenu {
				m.cursorCol = (m.cursorCol + 1) % 3
			}

		case "enter", " ":
			if m.mode == modeHumanVsAI && m.board.CurrentPlayer == game.PlayerX {
				return m, m.makeHumanMove()
			}
		}

	case aiMoveMsg:
		move := game.Move(msg)
		err := m.board.MakeMove(move)
		if err != nil {
			m.message = fmt.Sprintf("AI move error: %v", err)
			return m, nil
		}

		// Check if game over
		if m.board.GameState != game.InProgress {
			m.message = fmt.Sprintf("Game Over! %s", m.board.GameState)
			return m, nil
		}

		// If AI vs AI, make another move
		if m.mode == modeAIVsAI {
			return m, tea.Tick(500*time.Millisecond, func(t time.Time) tea.Msg {
				return m.makeAIMove()()
			})
		}

		m.message = "Your turn!"
	}

	return m, nil
}
```

**Step 2: Add move execution methods**

Add to `cmd/cli/model.go`:
```go
import (
	"fmt"
	"time"
)

type aiMoveMsg game.Move

func (m *model) makeHumanMove() tea.Cmd {
	return func() tea.Msg {
		// Calculate board and cell from cursor
		boardRow := m.cursorRow
		boardCol := m.cursorCol

		// For simplicity, always select center cell of selected board
		// In a full implementation, we'd have a second cursor level
		boardIdx := boardRow*3 + boardCol

		// Find first legal move in this board
		moves := m.board.GetLegalMoves()
		for _, move := range moves {
			if move.LocalBoard == boardIdx {
				err := m.board.MakeMove(move)
				if err != nil {
					m.message = fmt.Sprintf("Invalid move: %v", err)
					return nil
				}

				// Check game over
				if m.board.GameState != game.InProgress {
					m.message = fmt.Sprintf("Game Over! %s", m.board.GameState)
					return nil
				}

				// AI's turn
				m.message = "AI is thinking..."
				return m.makeAIMove()()
			}
		}

		m.message = "No legal moves in that board"
		return nil
	}
}

func (m *model) makeAIMove() tea.Cmd {
	return func() tea.Msg {
		move, _, _ := m.aiEngine.FindBestMove(m.board)
		return aiMoveMsg(move)
	}
}
```

**Step 3: Test human input**

```bash
go run ./cmd/cli
```

Expected: Can navigate cursor, make moves, AI responds

**Step 4: Commit**

```bash
git add cmd/cli/
git commit -m "feat(cli): add human move input and cursor navigation"
```

---

## Task 12: CLI - Improve Move Selection with Two-Level Cursor

**Files:**
- Modify: `cmd/cli/model.go`
- Modify: `cmd/cli/view.go`

**Step 1: Add cell-level cursor**

Modify `cmd/cli/model.go` - add to model struct:
```go
type model struct {
	board        *game.Board
	aiEngine     *ai.Engine
	mode         gameMode
	cursorBoard  int  // 0-8
	cursorCell   int  // 0-8
	message      string
}
```

Update `initialModel()`:
```go
func initialModel() model {
	return model{
		board:       game.NewBoard(),
		aiEngine:    ai.NewEngine(6),
		mode:        modeMenu,
		cursorBoard: 4, // Start at center board
		cursorCell:  4, // Start at center cell
		message:     "Welcome to Ultimate Tic-Tac-Toe!",
	}
}
```

Update navigation in `Update()`:
```go
		case "up", "k":
			if m.mode != modeMenu {
				cellRow := m.cursorCell / 3
				cellCol := m.cursorCell % 3
				cellRow = (cellRow + 2) % 3
				m.cursorCell = cellRow*3 + cellCol
			}

		case "down", "j":
			if m.mode != modeMenu {
				cellRow := m.cursorCell / 3
				cellCol := m.cursorCell % 3
				cellRow = (cellRow + 1) % 3
				m.cursorCell = cellRow*3 + cellCol
			}

		case "left", "h":
			if m.mode != modeMenu {
				cellRow := m.cursorCell / 3
				cellCol := m.cursorCell % 3
				cellCol = (cellCol + 2) % 3
				m.cursorCell = cellRow*3 + cellCol
			}

		case "right", "l":
			if m.mode != modeMenu {
				cellRow := m.cursorCell / 3
				cellCol := m.cursorCell % 3
				cellCol = (cellCol + 1) % 3
				m.cursorCell = cellRow*3 + cellCol
			}

		case "tab":
			// Switch boards
			if m.mode != modeMenu {
				m.cursorBoard = (m.cursorBoard + 1) % 9
			}
```

Update `makeHumanMove()`:
```go
func (m *model) makeHumanMove() tea.Cmd {
	return func() tea.Msg {
		move := game.Move{
			LocalBoard: m.cursorBoard,
			Cell:       m.cursorCell,
		}

		if !m.board.IsValidMove(move) {
			m.message = "Invalid move! Try again."
			return nil
		}

		err := m.board.MakeMove(move)
		if err != nil {
			m.message = fmt.Sprintf("Error: %v", err)
			return nil
		}

		if m.board.GameState != game.InProgress {
			m.message = fmt.Sprintf("Game Over! %s", m.board.GameState)
			return nil
		}

		m.message = "AI is thinking..."
		return m.makeAIMove()()
	}
}
```

Update `View()`:
```go
func (m model) View() string {
	s := m.message + "\n\n"

	if m.mode == modeMenu {
		s += "Press 'n' for new game (Human vs AI)\n"
		s += "Press 'a' for AI vs AI\n"
		s += "Press 'q' to quit\n"
	} else {
		s += renderBoard(m.board, m.cursorBoard, m.cursorCell)
		s += "\n\nArrows: move cursor | Tab: switch board | Enter: play | q: quit\n"
	}

	return s
}
```

**Step 2: Test improved navigation**

```bash
go run ./cmd/cli
```

Expected: Can navigate cells with arrows, switch boards with Tab, make any legal move

**Step 3: Commit**

```bash
git add cmd/cli/
git commit -m "feat(cli): add two-level cursor for precise move selection"
```

---

## Task 13: Web - Basic HTTP Server Setup

**Files:**
- Create: `cmd/web/main.go`
- Create: `web/server/server.go`
- Create: `web/server/handlers.go`

**Step 1: Install dependencies**

```bash
go get github.com/gorilla/websocket@latest
```

**Step 2: Write basic server**

Create `cmd/web/main.go`:
```go
// ABOUTME: Entry point for Ultimate Tic-Tac-Toe web server
// ABOUTME: Starts HTTP server for web-based gameplay
package main

import (
	"fmt"
	"log"

	"github.com/harper/ultimate-ttt-bot/web/server"
)

func main() {
	srv := server.NewServer(":8080")

	fmt.Println("Starting Ultimate Tic-Tac-Toe server on http://localhost:8080")

	if err := srv.Start(); err != nil {
		log.Fatal(err)
	}
}
```

Create `web/server/server.go`:
```go
// ABOUTME: HTTP server implementation for web interface
// ABOUTME: Manages game sessions and routes API requests
package server

import (
	"net/http"
	"sync"

	"github.com/harper/ultimate-ttt-bot/pkg/game"
	"github.com/harper/ultimate-ttt-bot/pkg/ai"
)

type Server struct {
	addr     string
	games    map[string]*game.Board
	aiEngine *ai.Engine
	mu       sync.RWMutex
}

func NewServer(addr string) *Server {
	return &Server{
		addr:     addr,
		games:    make(map[string]*game.Board),
		aiEngine: ai.NewEngine(6),
	}
}

func (s *Server) Start() error {
	mux := http.NewServeMux()

	// API routes
	mux.HandleFunc("/api/new-game", s.handleNewGame)
	mux.HandleFunc("/api/make-move", s.handleMakeMove)
	mux.HandleFunc("/api/suggest-move", s.handleSuggestMove)
	mux.HandleFunc("/api/game/", s.handleGetGame)

	// Static files
	mux.Handle("/", http.FileServer(http.Dir("web/static")))

	return http.ListenAndServe(s.addr, mux)
}
```

Create `web/server/handlers.go`:
```go
// ABOUTME: HTTP request handlers for game API endpoints
// ABOUTME: Implements REST API for game operations
package server

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/harper/ultimate-ttt-bot/pkg/game"
)

func (s *Server) handleNewGame(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	board := game.NewBoard()
	gameID := generateGameID()

	s.mu.Lock()
	s.games[gameID] = board
	s.mu.Unlock()

	response := map[string]interface{}{
		"gameId": gameID,
		"board":  board,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (s *Server) handleMakeMove(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		GameID     string     `json:"gameId"`
		LocalBoard int        `json:"localBoard"`
		Cell       int        `json:"cell"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	s.mu.Lock()
	board, exists := s.games[req.GameID]
	s.mu.Unlock()

	if !exists {
		http.Error(w, "Game not found", http.StatusNotFound)
		return
	}

	move := game.Move{LocalBoard: req.LocalBoard, Cell: req.Cell}
	if err := board.MakeMove(move); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	response := map[string]interface{}{
		"board": board,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (s *Server) handleSuggestMove(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		GameID string `json:"gameId"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	s.mu.RLock()
	board, exists := s.games[req.GameID]
	s.mu.RUnlock()

	if !exists {
		http.Error(w, "Game not found", http.StatusNotFound)
		return
	}

	move, score, stats := s.aiEngine.FindBestMove(board)

	response := map[string]interface{}{
		"move":  move,
		"score": score,
		"stats": stats,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (s *Server) handleGetGame(w http.ResponseWriter, r *http.Request) {
	gameID := strings.TrimPrefix(r.URL.Path, "/api/game/")

	s.mu.RLock()
	board, exists := s.games[gameID]
	s.mu.RUnlock()

	if !exists {
		http.Error(w, "Game not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(board)
}

func generateGameID() string {
	// Simple ID generation - use UUID in production
	return fmt.Sprintf("game-%d", time.Now().UnixNano())
}
```

Add imports to `web/server/handlers.go`:
```go
import (
	"fmt"
	"time"
)
```

**Step 3: Test server starts**

```bash
go run ./cmd/web
```

Expected: Server starts on port 8080

**Step 4: Commit**

```bash
git add cmd/web/ web/server/ go.mod go.sum
git commit -m "feat(web): add basic HTTP server with game API"
```

---

## Task 14: Web - Frontend HTML and JavaScript

**Files:**
- Create: `web/static/index.html`
- Create: `web/static/style.css`
- Create: `web/static/app.js`

**Step 1: Create HTML structure**

Create `web/static/index.html`:
```html
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Ultimate Tic-Tac-Toe</title>
    <link rel="stylesheet" href="style.css">
</head>
<body>
    <div class="container">
        <h1>Ultimate Tic-Tac-Toe</h1>

        <div class="controls">
            <button id="new-game">New Game</button>
            <button id="ai-move">AI Move</button>
            <span id="status">Click "New Game" to start</span>
        </div>

        <div id="game-board" class="game-board">
            <!-- Will be populated by JavaScript -->
        </div>

        <div class="info">
            <h3>Game Info</h3>
            <p>Current Player: <span id="current-player">-</span></p>
            <p>Game State: <span id="game-state">-</span></p>
            <p>Active Board: <span id="active-board">-</span></p>
        </div>
    </div>

    <script src="app.js"></script>
</body>
</html>
```

Create `web/static/style.css`:
```css
* {
    margin: 0;
    padding: 0;
    box-sizing: border-box;
}

body {
    font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif;
    background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
    min-height: 100vh;
    display: flex;
    justify-content: center;
    align-items: center;
    padding: 20px;
}

.container {
    background: white;
    border-radius: 20px;
    padding: 30px;
    box-shadow: 0 20px 60px rgba(0,0,0,0.3);
    max-width: 800px;
}

h1 {
    text-align: center;
    color: #667eea;
    margin-bottom: 20px;
}

.controls {
    display: flex;
    gap: 10px;
    margin-bottom: 20px;
    align-items: center;
}

button {
    padding: 10px 20px;
    background: #667eea;
    color: white;
    border: none;
    border-radius: 5px;
    cursor: pointer;
    font-size: 16px;
    transition: background 0.3s;
}

button:hover {
    background: #5568d3;
}

button:disabled {
    background: #ccc;
    cursor: not-allowed;
}

#status {
    margin-left: auto;
    font-weight: bold;
    color: #667eea;
}

.game-board {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    gap: 10px;
    margin-bottom: 20px;
}

.local-board {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    gap: 2px;
    padding: 10px;
    background: #f0f0f0;
    border-radius: 8px;
    cursor: pointer;
    transition: background 0.2s;
}

.local-board.active {
    background: #ffeb3b;
    box-shadow: 0 0 10px rgba(255, 235, 59, 0.5);
}

.local-board.won {
    opacity: 0.6;
}

.cell {
    aspect-ratio: 1;
    display: flex;
    align-items: center;
    justify-content: center;
    background: white;
    border-radius: 4px;
    font-size: 24px;
    font-weight: bold;
    cursor: pointer;
    transition: background 0.2s;
}

.cell:hover:not(.occupied) {
    background: #e0e0e0;
}

.cell.occupied {
    cursor: not-allowed;
}

.cell.x {
    color: #e53935;
}

.cell.o {
    color: #1e88e5;
}

.info {
    background: #f5f5f5;
    padding: 15px;
    border-radius: 8px;
}

.info h3 {
    margin-bottom: 10px;
    color: #667eea;
}

.info p {
    margin: 5px 0;
}
```

Create `web/static/app.js`:
```javascript
let gameId = null;
let currentBoard = null;

document.getElementById('new-game').addEventListener('click', startNewGame);
document.getElementById('ai-move').addEventListener('click', makeAIMove);

async function startNewGame() {
    const response = await fetch('/api/new-game', { method: 'POST' });
    const data = await response.json();

    gameId = data.gameId;
    currentBoard = data.board;

    renderBoard();
    updateInfo();
    document.getElementById('status').textContent = 'Your turn! (X)';
}

function renderBoard() {
    const boardContainer = document.getElementById('game-board');
    boardContainer.innerHTML = '';

    if (!currentBoard) return;

    for (let i = 0; i < 9; i++) {
        const localBoard = document.createElement('div');
        localBoard.className = 'local-board';
        localBoard.dataset.boardIndex = i;

        // Check if this board is active
        const isActive = currentBoard.ActiveBoard === -1 || currentBoard.ActiveBoard === i;
        const isWon = currentBoard.LocalBoards[i].Winner !== 0;

        if (isActive && !isWon) {
            localBoard.classList.add('active');
        }
        if (isWon) {
            localBoard.classList.add('won');
        }

        for (let j = 0; j < 9; j++) {
            const cell = document.createElement('div');
            cell.className = 'cell';
            cell.dataset.boardIndex = i;
            cell.dataset.cellIndex = j;

            const cellValue = currentBoard.LocalBoards[i].Cells[j];
            if (cellValue === 1) {
                cell.textContent = 'X';
                cell.classList.add('x', 'occupied');
            } else if (cellValue === 2) {
                cell.textContent = 'O';
                cell.classList.add('o', 'occupied');
            }

            if (cellValue === 0 && isActive && !isWon) {
                cell.addEventListener('click', handleCellClick);
            }

            localBoard.appendChild(cell);
        }

        boardContainer.appendChild(localBoard);
    }
}

async function handleCellClick(event) {
    const boardIndex = parseInt(event.target.dataset.boardIndex);
    const cellIndex = parseInt(event.target.dataset.cellIndex);

    document.getElementById('status').textContent = 'Processing...';

    const response = await fetch('/api/make-move', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
            gameId: gameId,
            localBoard: boardIndex,
            cell: cellIndex
        })
    });

    const data = await response.json();
    currentBoard = data.board;

    renderBoard();
    updateInfo();

    if (currentBoard.GameState !== 0) {
        document.getElementById('status').textContent = getGameStateText();
        return;
    }

    document.getElementById('status').textContent = 'AI thinking...';
    await makeAIMove();
}

async function makeAIMove() {
    const response = await fetch('/api/suggest-move', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ gameId: gameId })
    });

    const data = await response.json();
    const move = data.move;

    const moveResponse = await fetch('/api/make-move', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
            gameId: gameId,
            localBoard: move.LocalBoard,
            cell: move.Cell
        })
    });

    const moveData = await moveResponse.json();
    currentBoard = moveData.board;

    renderBoard();
    updateInfo();

    if (currentBoard.GameState !== 0) {
        document.getElementById('status').textContent = getGameStateText();
    } else {
        document.getElementById('status').textContent = 'Your turn! (X)';
    }
}

function updateInfo() {
    if (!currentBoard) return;

    const playerText = currentBoard.CurrentPlayer === 1 ? 'X' : 'O';
    document.getElementById('current-player').textContent = playerText;
    document.getElementById('game-state').textContent = getGameStateText();

    const activeBoard = currentBoard.ActiveBoard === -1 ? 'Any' : currentBoard.ActiveBoard;
    document.getElementById('active-board').textContent = activeBoard;
}

function getGameStateText() {
    if (!currentBoard) return '-';

    switch (currentBoard.GameState) {
        case 0: return 'In Progress';
        case 1: return 'X Won!';
        case 2: return 'O Won!';
        case 3: return 'Draw';
        default: return 'Unknown';
    }
}
```

**Step 2: Test web UI**

```bash
go run ./cmd/web
```

Open http://localhost:8080 in browser

Expected: Can play against AI in browser with visual board

**Step 3: Commit**

```bash
git add web/static/
git commit -m "feat(web): add interactive frontend with HTML/CSS/JS"
```

---

## Task 15: Final Integration Testing and README

**Files:**
- Create: `README.md`
- Create: `test_integration.sh`

**Step 1: Write README**

Create `README.md`:
```markdown
# Ultimate Tic-Tac-Toe Bot

A game bot for Ultimate Tic-Tac-Toe with both CLI and Web interfaces, powered by minimax AI with alpha-beta pruning.

## Features

- **Game Engine**: Full Ultimate Tic-Tac-Toe rules implementation
- **AI**: Minimax with alpha-beta pruning for strong play
- **CLI**: Beautiful terminal UI using Bubbletea and Lipgloss
- **Web**: Interactive web interface with real-time gameplay
- **Analysis**: AI move suggestions and position evaluation

## Installation

```bash
go mod download
make build
```

## Usage

### CLI

```bash
./bin/ttt-cli
```

Controls:
- Arrow keys: Move cursor
- Tab: Switch board
- Enter: Make move
- n: New game
- a: AI vs AI mode
- q: Quit

### Web

```bash
./bin/ttt-web
```

Open http://localhost:8080 in your browser.

## Development

### Run Tests

```bash
make test
```

### Test Coverage

```bash
make test-coverage
```

### Lint

```bash
make lint
```

## Architecture

```
├── cmd/
│   ├── cli/     # Bubbletea TUI
│   └── web/     # HTTP server
├── pkg/
│   ├── game/    # Game rules and board
│   ├── ai/      # Minimax AI engine
│   └── analysis/  # Game analysis
└── web/
    ├── server/  # HTTP handlers
    └── static/  # Frontend
```

## How It Works

### Ultimate Tic-Tac-Toe Rules

1. Play tic-tac-toe on a 3x3 grid of 3x3 boards
2. Your move determines which board your opponent plays on next
3. Win 3 boards in a row to win the game
4. If sent to a won/full board, play anywhere

### AI Algorithm

The bot uses minimax search with alpha-beta pruning:
1. Search game tree to configurable depth (default: 6)
2. Evaluate positions based on board control and threats
3. Prune branches that can't improve the result
4. Select move with best score

## License

MIT
```

**Step 2: Create integration test script**

Create `test_integration.sh`:
```bash
#!/bin/bash

set -e

echo "Running integration tests..."

echo "1. Testing game engine..."
go test -v ./pkg/game

echo "2. Testing AI engine..."
go test -v ./pkg/ai

echo "3. Testing CLI builds..."
go build -o /tmp/ttt-cli ./cmd/cli

echo "4. Testing web server builds..."
go build -o /tmp/ttt-web ./cmd/web

echo "5. Testing web server starts..."
/tmp/ttt-web &
SERVER_PID=$!
sleep 2

# Test API endpoint
curl -f http://localhost:8080/ > /dev/null || (echo "Web server failed to start" && exit 1)

kill $SERVER_PID

echo ""
echo "✅ All integration tests passed!"
```

**Step 3: Make script executable and run**

```bash
chmod +x test_integration.sh
./test_integration.sh
```

Expected: All tests pass

**Step 4: Commit**

```bash
git add README.md test_integration.sh
git commit -m "docs: add README and integration tests"
```

---

## Execution Choice

Plan complete and saved to `docs/plans/2025-11-04-ultimate-ttt-bot-implementation.md`.

Two execution options:

**1. Subagent-Driven (this session)** - I dispatch fresh subagent per task, review between tasks, fast iteration

**2. Parallel Session (separate)** - Open new session with executing-plans, batch execution with checkpoints

Which approach would you like, Doctor Biz?
