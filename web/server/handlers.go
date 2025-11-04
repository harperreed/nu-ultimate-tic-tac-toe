// ABOUTME: HTTP request handlers for game API endpoints
// ABOUTME: Implements REST API for game operations
package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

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
		GameID     string `json:"gameId"`
		LocalBoard int    `json:"localBoard"`
		Cell       int    `json:"cell"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	s.mu.Lock()
	board, exists := s.games[req.GameID]
	if !exists {
		s.mu.Unlock()
		http.Error(w, "Game not found", http.StatusNotFound)
		return
	}

	move := game.Move{LocalBoard: req.LocalBoard, Cell: req.Cell}
	err := board.MakeMove(move)
	s.mu.Unlock()

	if err != nil {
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
	return fmt.Sprintf("game-%d", time.Now().UnixNano())
}
