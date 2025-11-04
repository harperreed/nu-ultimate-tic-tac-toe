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
