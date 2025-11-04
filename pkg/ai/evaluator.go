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

// Evaluate returns a score from X's perspective (for use with negamax)
// Terminal states: XWon = +Inf, OWon = -Inf, Draw = 0
// The minimax/negamax search handles perspective flipping
func (e *SimpleEvaluator) Evaluate(board *game.Board) float64 {
	// Terminal states - always from X's perspective
	switch board.GameState {
	case game.XWon:
		return math.Inf(1)
	case game.OWon:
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
