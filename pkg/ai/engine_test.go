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

		if stats.MaxDepthReached > engine.MaxDepth {
			t.Errorf("Expected max depth <= %d, got %d", engine.MaxDepth, stats.MaxDepthReached)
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
