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
