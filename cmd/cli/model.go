// ABOUTME: Bubbletea model for game state and UI management
// ABOUTME: Handles game logic integration and user interactions
package main

import (
	"fmt"
	"time"

	"github.com/charmbracelet/bubbletea"

	"github.com/harper/ultimate-ttt-bot/pkg/ai"
	"github.com/harper/ultimate-ttt-bot/pkg/game"
)

type gameMode int

const (
	modeMenu gameMode = iota
	modeHumanVsAI
	modeAIVsAI
	modeAnalysis
)

type model struct {
	board       *game.Board
	aiEngine    *ai.Engine
	mode        gameMode
	cursorBoard int
	cursorCell  int
	message     string
}

type aiMoveMsg game.Move

func initialModel() model {
	return model{
		board:       game.NewBoard(),
		aiEngine:    ai.NewEngine(6),
		mode:        modeMenu,
		cursorBoard: 4,
		cursorCell:  4,
		message:     "Welcome to Ultimate Tic-Tac-Toe!",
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
			m.board = game.NewBoard()
			m.mode = modeHumanVsAI
			m.cursorBoard = 4
			m.cursorCell = 4
			m.message = "New game! You are X. Use arrows and Enter."

		case "a":
			m.board = game.NewBoard()
			m.mode = modeAIVsAI
			m.message = "AI vs AI mode"
			return m, m.makeAIMove()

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
			if m.mode != modeMenu {
				m.cursorBoard = (m.cursorBoard + 1) % 9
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

		if m.board.GameState != game.InProgress {
			m.message = fmt.Sprintf("Game Over! %s", m.board.GameState)
			return m, nil
		}

		if m.mode == modeAIVsAI {
			return m, tea.Tick(500*time.Millisecond, func(t time.Time) tea.Msg {
				return m.makeAIMove()()
			})
		}

		m.message = "Your turn!"
	}

	return m, nil
}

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

func (m *model) makeAIMove() tea.Cmd {
	return func() tea.Msg {
		move, _, _ := m.aiEngine.FindBestMove(m.board)
		return aiMoveMsg(move)
	}
}
