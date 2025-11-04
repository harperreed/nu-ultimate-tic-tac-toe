// ABOUTME: Tests for view rendering functions
// ABOUTME: Validates board display and styling logic
package main

import (
	"strings"
	"testing"

	"github.com/harper/ultimate-ttt-bot/pkg/game"
)

func TestRenderBoard(t *testing.T) {
	board := game.NewBoard()

	// Make a few moves
	board.MakeMove(game.Move{LocalBoard: 4, Cell: 4})
	board.MakeMove(game.Move{LocalBoard: 4, Cell: 0})

	result := renderBoard(board, 4, 4)

	// Check that the result contains expected elements
	if len(result) == 0 {
		t.Error("renderBoard returned empty string")
	}

	// Should contain game state info
	if !strings.Contains(result, "Current Player:") {
		t.Error("renderBoard should contain 'Current Player:'")
	}

	if !strings.Contains(result, "Game State:") {
		t.Error("renderBoard should contain 'Game State:'")
	}

	if !strings.Contains(result, "Active Board:") {
		t.Error("renderBoard should contain 'Active Board:'")
	}
}

func TestRenderCell(t *testing.T) {
	tests := []struct {
		name        string
		cell        game.Player
		boardIdx    int
		cellIdx     int
		cursorBoard int
		cursorCell  int
		isActive    bool
		shouldStyle bool
	}{
		{
			name:        "empty cell in active board",
			cell:        game.Empty,
			boardIdx:    4,
			cellIdx:     4,
			cursorBoard: 0,
			cursorCell:  0,
			isActive:    true,
			shouldStyle: true,
		},
		{
			name:        "cursor cell",
			cell:        game.Empty,
			boardIdx:    4,
			cellIdx:     4,
			cursorBoard: 4,
			cursorCell:  4,
			isActive:    true,
			shouldStyle: true,
		},
		{
			name:        "X cell",
			cell:        game.PlayerX,
			boardIdx:    0,
			cellIdx:     0,
			cursorBoard: 4,
			cursorCell:  4,
			isActive:    false,
			shouldStyle: true,
		},
		{
			name:        "O cell",
			cell:        game.PlayerO,
			boardIdx:    0,
			cellIdx:     0,
			cursorBoard: 4,
			cursorCell:  4,
			isActive:    false,
			shouldStyle: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := renderCell(tt.cell, tt.boardIdx, tt.cellIdx, tt.cursorBoard, tt.cursorCell, tt.isActive)

			if len(result) == 0 {
				t.Error("renderCell returned empty string")
			}
		})
	}
}

func TestPlayerStyled(t *testing.T) {
	xStyled := playerStyled(game.PlayerX)
	if len(xStyled) == 0 {
		t.Error("playerStyled(PlayerX) returned empty string")
	}

	oStyled := playerStyled(game.PlayerO)
	if len(oStyled) == 0 {
		t.Error("playerStyled(PlayerO) returned empty string")
	}
}
