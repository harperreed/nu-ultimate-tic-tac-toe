// ABOUTME: HTTP server implementation for web interface
// ABOUTME: Manages game sessions and routes API requests
package server

import (
	"net/http"
	"sync"

	"github.com/harper/ultimate-ttt-bot/pkg/ai"
	"github.com/harper/ultimate-ttt-bot/pkg/game"
)

type Server struct {
	addr     string
	games    map[string]*game.Board
	aiEngine *ai.Engine
	mu       sync.RWMutex
}

func NewServer(addr string) *Server {
	return &Server{
		addr:     addr,
		games:    make(map[string]*game.Board),
		aiEngine: ai.NewEngine(6),
	}
}

func (s *Server) Start() error {
	mux := http.NewServeMux()

	// API routes
	mux.HandleFunc("/api/new-game", s.handleNewGame)
	mux.HandleFunc("/api/make-move", s.handleMakeMove)
	mux.HandleFunc("/api/suggest-move", s.handleSuggestMove)
	mux.HandleFunc("/api/game/", s.handleGetGame)

	// Static files
	mux.Handle("/", http.FileServer(http.Dir("web/static")))

	return http.ListenAndServe(s.addr, mux)
}
