# Ultimate Tic-Tac-Toe Bot Design

**Date:** 2025-11-04
**Status:** Approved
**Language:** Go

## Overview

A game bot for Ultimate Tic-Tac-Toe with three primary purposes:
1. Play against human opponents interactively
2. Demonstrate AI concepts (minimax, alpha-beta pruning, heuristics)
3. Analyze games and provide strategic insights

## Requirements

### Functional Requirements
- **Game Engine**: Full Ultimate Tic-Tac-Toe rules implementation
- **AI Algorithm**: Minimax with alpha-beta pruning
- **AI Strength**: Strong but practical (fast response, good heuristics, not exhaustive)
- **Interfaces**: Both CLI (Bubbletea TUI) and Web UI
- **Analysis**: Post-game and live position analysis with move suggestions

### Non-Functional Requirements
- **Performance**: < 1 second response time for AI moves at depth 6-8
- **Educational**: Expose search statistics (nodes, pruning, thinking time)
- **Maintainability**: Clean layered architecture with testable components
- **Scalability**: Support 100+ concurrent web games

## Architecture

### Layered Package Structure

```
ultimate-ttt-bot/
├── cmd/
│   ├── cli/           # Bubbletea TUI application
│   └── web/           # Web server with HTTP API
├── pkg/
│   ├── game/          # Game engine (rules, board state, validation)
│   ├── ai/            # AI engine (minimax, evaluation, search)
│   └── analysis/      # Game analysis utilities
├── web/
│   ├── static/        # HTML, CSS, JavaScript
│   └── server/        # HTTP handlers and WebSocket
├── go.mod
└── go.sum
```

**Design Principles:**
- `pkg/game` is AI-agnostic and handles all game rules
- `pkg/ai` depends on `pkg/game` but not vice versa
- Both interfaces (`cmd/cli` and `cmd/web`) consume the same core packages
- Clear separation enables independent testing and educational demonstration

## Component Design

### 1. Game Engine (`pkg/game`)

**Core Types:**

```go
type Board struct {
    LocalBoards [9]LocalBoard    // 9 local tic-tac-toe boards
    GlobalBoard GlobalBoard       // The meta-game board
    CurrentPlayer Player          // X or O
    ActiveBoard int               // Which local board must be played (-1 = any)
    GameState GameState           // InProgress, XWon, OWon, Draw
}

type Move struct {
    LocalBoard int   // Which local board (0-8)
    Cell int         // Which cell in that board (0-8)
}
```

**Responsibilities:**
- Track all board state (local and global)
- Enforce Ultimate Tic-Tac-Toe rules:
  - Active board constraint (must play where last opponent played)
  - Local board win detection
  - Global board win detection (3 local boards in a row)
  - Handle full/won boards (send to any available board)
- Move validation and generation
- Board cloning for AI search

**Public Interface:**
- `NewBoard() *Board` - Initialize new game
- `IsValidMove(move Move) bool` - Check legality
- `MakeMove(move Move) error` - Apply move and update state
- `GetLegalMoves() []Move` - All valid moves for current state
- `Clone() *Board` - Deep copy for search
- `String() string` - ASCII representation

### 2. AI Engine (`pkg/ai`)

**Core Components:**

```go
type Engine struct {
    MaxDepth int              // Search depth limit
    Evaluator Evaluator       // Position evaluation
    Stats SearchStats         // Educational insights
}

type Evaluator interface {
    Evaluate(board *game.Board) float64  // Score from current player POV
}

type SearchStats struct {
    NodesSearched int
    BranchesPruned int
    MaxDepthReached int
    ThinkingTime time.Duration
}
```

**Algorithm Implementation:**

1. **Minimax with Alpha-Beta Pruning**
   - Recursive game tree search
   - Alpha-beta cutoffs to eliminate inferior branches
   - Track statistics for educational display

2. **Optimization Techniques**
   - **Move Ordering**: Try center moves and threats first for better pruning
   - **Iterative Deepening**: Search incrementally deeper depths for time management
   - **Transposition Table**: Cache position evaluations (board hash → score)

3. **Evaluation Function** (for "strong but practical" play)
   - **Terminal states**: +∞ (win), -∞ (loss), 0 (draw)
   - **Local board control**: Score based on two-in-a-rows, center control
   - **Global position**: Weight moves creating multiple global threats
   - **Active board advantage**: Bonus for sending opponent to bad boards

**Public Interface:**
- `NewEngine(maxDepth int) *Engine`
- `FindBestMove(board *game.Board) (Move, float64, SearchStats)` - Best move with score and stats
- `AnalyzePosition(board *game.Board) AnalysisResult` - Full position breakdown

### 3. CLI Interface (`cmd/cli`)

**Built with Bubbletea for interactive TUI:**

**Features:**
- Real-time board rendering with visual styling (lipgloss)
- Keyboard/cursor navigation for move selection
- Live AI thinking display:
  - Current search depth
  - Nodes evaluated counter
  - Best move score
  - Animated progress indicator
- Split panes:
  - Main board view (all 9 local boards)
  - Move history sidebar
  - AI analysis panel
- Visual highlighting:
  - Active boards where moves are legal
  - Selected cell
  - Last move made

**Game Modes:**
- Human vs AI
- AI vs AI (demonstration mode)
- Analysis mode (load position, get suggestions)

**Move Notation:**
- Simple coordinate system: `"3,5"` = board 3, cell 5
- Or algebraic: `"b3c5"` = board 3, cell 5

### 4. Web Interface (`cmd/web` + `web/`)

**Backend (Go HTTP Server):**

**REST API:**
- `POST /api/new-game` - Start new game, return game ID
- `POST /api/make-move` - Submit move, return updated state
- `GET /api/suggest-move` - Get AI move suggestion with analysis
- `GET /api/game/:id` - Get game state
- `WS /api/game/:id/watch` - WebSocket for real-time AI updates

**Features:**
- Session management for concurrent games
- WebSocket support for live AI search updates
- Game state persistence (in-memory or optional DB)

**Frontend (HTML/CSS/JS):**
- Visual 3×3 grid of 3×3 boards
- Click-to-move interface
- Highlight active boards and valid moves
- Real-time AI thinking display during search
- Move history with undo/redo
- Analysis panel showing position evaluation breakdown
- Save/load games (JSON format)

### 5. Analysis Module (`pkg/analysis`)

**Capabilities:**
- Evaluate current position strength
- Suggest best moves with explanations
- Identify critical moments in game history
- Compare different move options
- Educational explanations of evaluation factors

**Output Format:**
- Move recommendation with score
- Breakdown of evaluation components
- Alternative moves considered
- Search statistics

## Data Flow

### Human vs AI Game Flow

```
1. User makes move → Game validates → Update board state
2. Board sent to AI engine → Minimax search → Best move found
3. AI move applied → Update board → Display to user
4. Repeat until game over
```

### AI Search Flow

```
1. Clone current board
2. Generate legal moves
3. For each move:
   - Make move on clone
   - Recursively evaluate (minimax)
   - Undo move
   - Apply alpha-beta pruning
4. Return best move with score and stats
```

### Web Real-Time Updates

```
1. Client submits move via HTTP POST
2. Server validates and applies move
3. Server starts AI search
4. WebSocket sends incremental updates:
   - Current depth being searched
   - Nodes evaluated so far
   - Current best move and score
5. Final move returned when search completes
```

## Testing Strategy

### Unit Tests
- **`pkg/game`**: All rules, edge cases, win detection
  - Valid/invalid moves
  - Board constraint logic
  - Win condition permutations
  - Full/won board handling
- **`pkg/ai`**: Evaluation correctness, minimax logic
  - Known position evaluations
  - Winning move detection
  - Alpha-beta pruning effectiveness
  - Table-driven tests for various positions

### Integration Tests
- Full AI vs AI games with expected outcomes
- CLI model updates and command handling
- Web API endpoints with various game states
- WebSocket message flow

### Benchmark Tests
- AI search performance at depths 4, 6, 8, 10
- Board clone operations
- Move generation speed
- Evaluation function performance

## Implementation Order

Following TDD approach:

1. **`pkg/game`** - Core game engine
   - Write tests for rules first
   - Implement board representation
   - Add move validation and generation
   - Implement win detection

2. **`pkg/ai`** - AI engine
   - Write evaluation function tests
   - Implement basic evaluation
   - Write minimax tests with simple positions
   - Implement minimax with alpha-beta
   - Add optimizations (move ordering, transposition table)

3. **`cmd/cli`** - Interactive TUI
   - Build basic Bubbletea model
   - Add board rendering
   - Implement human move input
   - Add AI integration
   - Polish with live updates and styling

4. **`cmd/web`** - Web interface
   - Build HTTP API handlers
   - Add WebSocket support
   - Create frontend HTML/JS
   - Integrate with game and AI engines

5. **`pkg/analysis`** - Enhanced analysis
   - Position evaluation breakdown
   - Move explanations
   - Game history analysis

## Performance Targets

- **AI Response Time**: < 1 second for depth 6-8
- **Search Depth**: Support up to depth 10+ with optimizations
- **Concurrent Games**: Handle 100+ simultaneous web games
- **TUI Rendering**: Smooth updates without flicker

## Dependencies

**Core:**
- Go 1.21+ (standard library)

**CLI:**
- `charmbracelet/bubbletea` - TUI framework
- `charmbracelet/lipgloss` - Terminal styling

**Web:**
- `gorilla/websocket` - WebSocket support
- Vanilla HTML/CSS/JS (no frontend framework)

**Minimal external dependencies** - prefer stdlib where possible.

## Success Criteria

1. **Game Engine**: Correctly implements all Ultimate Tic-Tac-Toe rules
2. **AI Strength**: Provides challenging gameplay, hard for humans to beat
3. **Performance**: Fast enough for real-time play (< 1s response)
4. **Usability**: Both CLI and web interfaces are intuitive and responsive
5. **Educational Value**: Exposes AI internals in understandable way
6. **Code Quality**: Clean architecture, well-tested, maintainable

## Future Enhancements (Out of Scope)

- MCTS implementation for comparison
- Adjustable difficulty levels
- Opening book / endgame tablebase
- Online multiplayer matchmaking
- Tournament mode with rankings
- Mobile-responsive web UI
- Game replay with annotation

---

**Approved by:** Doctor Biz
**Ready for implementation planning**
