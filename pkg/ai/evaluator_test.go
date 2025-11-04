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

	t.Run("empty board scores exactly zero", func(t *testing.T) {
		board := game.NewBoard()
		board.CurrentPlayer = game.PlayerX

		score := eval.Evaluate(board)

		if score != 0.0 {
			t.Errorf("Expected exactly 0.0 for empty board, got %f", score)
		}
	})

	t.Run("X controls center board", func(t *testing.T) {
		board := game.NewBoard()
		board.CurrentPlayer = game.PlayerX

		// X wins center board (index 4)
		board.GlobalBoard.Winners[4] = game.PlayerX

		score := eval.Evaluate(board)

		// Center board win: (1.0 + 0.5 center bonus) * 100 = 150
		expected := 150.0
		if score != expected {
			t.Errorf("Expected %f for X controlling center board, got %f", expected, score)
		}
	})

	t.Run("local board mark advantages", func(t *testing.T) {
		board := game.NewBoard()
		board.CurrentPlayer = game.PlayerX

		// X has 3 marks in board 0, O has 1 mark
		board.LocalBoards[0].Cells[0] = game.PlayerX
		board.LocalBoards[0].Cells[1] = game.PlayerX
		board.LocalBoards[0].Cells[4] = game.PlayerX // center cell
		board.LocalBoards[0].Cells[2] = game.PlayerO

		// O has 2 marks in board 1, X has 0
		board.LocalBoards[1].Cells[3] = game.PlayerO
		board.LocalBoards[1].Cells[5] = game.PlayerO

		score := eval.Evaluate(board)

		// Board 0: (3-1) marks + 0.1 center = 2.1
		// Board 1: (0-2) marks = -2.0
		// Total: (2.1 - 2.0) * 10 = 1.0
		expected := 1.0
		epsilon := 0.0001
		if math.Abs(score-expected) > epsilon {
			t.Errorf("Expected %f for local mark advantages, got %f", expected, score)
		}
	})
}
