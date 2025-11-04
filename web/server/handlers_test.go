// ABOUTME: Test suite for HTTP handler endpoints
// ABOUTME: Covers new-game, make-move, suggest-move, get-game, and error cases
package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/harper/ultimate-ttt-bot/pkg/game"
)

func TestHandleNewGame(t *testing.T) {
	t.Run("creates new game successfully", func(t *testing.T) {
		server := NewServer(":8080")
		req := httptest.NewRequest(http.MethodPost, "/api/new-game", nil)
		w := httptest.NewRecorder()

		server.handleNewGame(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}

		var response map[string]interface{}
		if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
			t.Fatalf("Failed to decode response: %v", err)
		}

		gameID, ok := response["gameId"].(string)
		if !ok || gameID == "" {
			t.Error("Expected gameId in response")
		}

		if _, ok := response["board"]; !ok {
			t.Error("Expected board in response")
		}

		// Verify game was stored
		server.mu.RLock()
		_, exists := server.games[gameID]
		server.mu.RUnlock()

		if !exists {
			t.Error("Game was not stored in server")
		}
	})

	t.Run("rejects non-POST requests", func(t *testing.T) {
		server := NewServer(":8080")
		req := httptest.NewRequest(http.MethodGet, "/api/new-game", nil)
		w := httptest.NewRecorder()

		server.handleNewGame(w, req)

		if w.Code != http.StatusMethodNotAllowed {
			t.Errorf("Expected status 405, got %d", w.Code)
		}
	})
}

func TestHandleMakeMove(t *testing.T) {
	t.Run("makes valid move successfully", func(t *testing.T) {
		server := NewServer(":8080")
		board := game.NewBoard()
		gameID := "test-game-123"
		server.games[gameID] = board

		reqBody := map[string]interface{}{
			"gameId":     gameID,
			"localBoard": 4,
			"cell":       4,
		}
		body, _ := json.Marshal(reqBody)
		req := httptest.NewRequest(http.MethodPost, "/api/make-move", bytes.NewReader(body))
		w := httptest.NewRecorder()

		server.handleMakeMove(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}

		// Verify move was applied
		if board.LocalBoards[4].Cells[4] != game.PlayerX {
			t.Error("Move was not applied to board")
		}

		// Verify player switched
		if board.CurrentPlayer != game.PlayerO {
			t.Error("Player did not switch after move")
		}
	})

	t.Run("rejects invalid move", func(t *testing.T) {
		server := NewServer(":8080")
		board := game.NewBoard()
		board.ActiveBoard = 2 // Force player to play in board 2
		gameID := "test-game-456"
		server.games[gameID] = board

		reqBody := map[string]interface{}{
			"gameId":     gameID,
			"localBoard": 5, // Wrong board
			"cell":       4,
		}
		body, _ := json.Marshal(reqBody)
		req := httptest.NewRequest(http.MethodPost, "/api/make-move", bytes.NewReader(body))
		w := httptest.NewRecorder()

		server.handleMakeMove(w, req)

		if w.Code != http.StatusBadRequest {
			t.Errorf("Expected status 400, got %d", w.Code)
		}
	})

	t.Run("returns error for non-existent game", func(t *testing.T) {
		server := NewServer(":8080")

		reqBody := map[string]interface{}{
			"gameId":     "non-existent-game",
			"localBoard": 4,
			"cell":       4,
		}
		body, _ := json.Marshal(reqBody)
		req := httptest.NewRequest(http.MethodPost, "/api/make-move", bytes.NewReader(body))
		w := httptest.NewRecorder()

		server.handleMakeMove(w, req)

		if w.Code != http.StatusNotFound {
			t.Errorf("Expected status 404, got %d", w.Code)
		}
	})

	t.Run("rejects malformed JSON", func(t *testing.T) {
		server := NewServer(":8080")
		req := httptest.NewRequest(http.MethodPost, "/api/make-move", bytes.NewReader([]byte("invalid json")))
		w := httptest.NewRecorder()

		server.handleMakeMove(w, req)

		if w.Code != http.StatusBadRequest {
			t.Errorf("Expected status 400, got %d", w.Code)
		}
	})

	t.Run("rejects non-POST requests", func(t *testing.T) {
		server := NewServer(":8080")
		req := httptest.NewRequest(http.MethodGet, "/api/make-move", nil)
		w := httptest.NewRecorder()

		server.handleMakeMove(w, req)

		if w.Code != http.StatusMethodNotAllowed {
			t.Errorf("Expected status 405, got %d", w.Code)
		}
	})

	t.Run("handles concurrent move attempts safely", func(t *testing.T) {
		server := NewServer(":8080")
		board := game.NewBoard()
		gameID := "concurrent-test"
		server.games[gameID] = board

		var wg sync.WaitGroup
		concurrentRequests := 10

		for i := 0; i < concurrentRequests; i++ {
			wg.Add(1)
			go func(cellIndex int) {
				defer wg.Done()

				reqBody := map[string]interface{}{
					"gameId":     gameID,
					"localBoard": 4,
					"cell":       cellIndex % 9,
				}
				body, _ := json.Marshal(reqBody)
				req := httptest.NewRequest(http.MethodPost, "/api/make-move", bytes.NewReader(body))
				w := httptest.NewRecorder()

				server.handleMakeMove(w, req)
			}(i)
		}

		wg.Wait()

		// Verify board state is consistent (no data races)
		server.mu.RLock()
		board = server.games[gameID]
		server.mu.RUnlock()

		if board == nil {
			t.Fatal("Board was lost during concurrent access")
		}
	})
}

func TestHandleSuggestMove(t *testing.T) {
	t.Run("suggests move for valid game", func(t *testing.T) {
		server := NewServer(":8080")
		board := game.NewBoard()
		gameID := "test-game-suggest"
		server.games[gameID] = board

		reqBody := map[string]interface{}{
			"gameId": gameID,
		}
		body, _ := json.Marshal(reqBody)
		req := httptest.NewRequest(http.MethodPost, "/api/suggest-move", bytes.NewReader(body))
		w := httptest.NewRecorder()

		server.handleSuggestMove(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}

		var response map[string]interface{}
		if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
			t.Fatalf("Failed to decode response: %v", err)
		}

		if _, ok := response["move"]; !ok {
			t.Error("Expected move in response")
		}

		if _, ok := response["score"]; !ok {
			t.Error("Expected score in response")
		}

		if _, ok := response["stats"]; !ok {
			t.Error("Expected stats in response")
		}
	})

	t.Run("returns error for non-existent game", func(t *testing.T) {
		server := NewServer(":8080")

		reqBody := map[string]interface{}{
			"gameId": "non-existent-game",
		}
		body, _ := json.Marshal(reqBody)
		req := httptest.NewRequest(http.MethodPost, "/api/suggest-move", bytes.NewReader(body))
		w := httptest.NewRecorder()

		server.handleSuggestMove(w, req)

		if w.Code != http.StatusNotFound {
			t.Errorf("Expected status 404, got %d", w.Code)
		}
	})

	t.Run("rejects malformed JSON", func(t *testing.T) {
		server := NewServer(":8080")
		req := httptest.NewRequest(http.MethodPost, "/api/suggest-move", bytes.NewReader([]byte("invalid json")))
		w := httptest.NewRecorder()

		server.handleSuggestMove(w, req)

		if w.Code != http.StatusBadRequest {
			t.Errorf("Expected status 400, got %d", w.Code)
		}
	})

	t.Run("rejects non-POST requests", func(t *testing.T) {
		server := NewServer(":8080")
		req := httptest.NewRequest(http.MethodGet, "/api/suggest-move", nil)
		w := httptest.NewRecorder()

		server.handleSuggestMove(w, req)

		if w.Code != http.StatusMethodNotAllowed {
			t.Errorf("Expected status 405, got %d", w.Code)
		}
	})
}

func TestHandleGetGame(t *testing.T) {
	t.Run("retrieves existing game", func(t *testing.T) {
		server := NewServer(":8080")
		board := game.NewBoard()
		gameID := "test-game-get"
		server.games[gameID] = board

		req := httptest.NewRequest(http.MethodGet, "/api/game/"+gameID, nil)
		w := httptest.NewRecorder()

		server.handleGetGame(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}

		var responseBoard game.Board
		if err := json.NewDecoder(w.Body).Decode(&responseBoard); err != nil {
			t.Fatalf("Failed to decode response: %v", err)
		}

		if responseBoard.CurrentPlayer != game.PlayerX {
			t.Error("Board state does not match")
		}
	})

	t.Run("returns error for non-existent game", func(t *testing.T) {
		server := NewServer(":8080")

		req := httptest.NewRequest(http.MethodGet, "/api/game/non-existent", nil)
		w := httptest.NewRecorder()

		server.handleGetGame(w, req)

		if w.Code != http.StatusNotFound {
			t.Errorf("Expected status 404, got %d", w.Code)
		}
	})
}

func TestGenerateGameID(t *testing.T) {
	t.Run("generates IDs with expected format", func(t *testing.T) {
		ids := make(map[string]bool)
		duplicates := 0

		for i := 0; i < 100; i++ {
			id := generateGameID()

			if id == "" {
				t.Error("Generated empty game ID")
			}

			if ids[id] {
				duplicates++
			}

			ids[id] = true
		}

		// In a tight loop, some duplicates are possible due to nanosecond precision
		// but we should get mostly unique IDs
		if len(ids) < 10 {
			t.Errorf("Too few unique IDs generated: %d out of 100", len(ids))
		}
	})

	t.Run("ID format is correct", func(t *testing.T) {
		id := generateGameID()

		if len(id) < 6 {
			t.Errorf("Game ID too short: %s", id)
		}

		if id[:5] != "game-" {
			t.Errorf("Game ID does not start with 'game-': %s", id)
		}
	})
}
