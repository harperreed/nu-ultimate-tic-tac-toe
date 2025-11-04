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

	actualDepth := e.MaxDepth - depth
	if actualDepth > stats.MaxDepthReached {
		stats.MaxDepthReached = actualDepth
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
