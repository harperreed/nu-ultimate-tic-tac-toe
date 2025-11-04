# Ultimate Tic-Tac-Toe Bot Architecture

This document describes the system architecture of the Ultimate Tic-Tac-Toe Bot project.

## Architecture Diagram

The complete system architecture is visualized in the following diagram:

- **Source**: `architecture.dot` (GraphViz DOT format)
- **PNG**: `architecture.png` (High-resolution raster image)
- **SVG**: `architecture.svg` (Scalable vector graphics)

### Viewing the Diagram

**PNG (Quick View):**
```bash
open docs/architecture.png  # macOS
xdg-open docs/architecture.png  # Linux
```

**SVG (Scalable):**
```bash
open docs/architecture.svg  # macOS
xdg-open docs/architecture.svg  # Linux
```

### Regenerating the Diagram

After modifying `architecture.dot`:

```bash
# Generate PNG
dot -Tpng docs/architecture.dot -o docs/architecture.png

# Generate SVG
dot -Tsvg docs/architecture.dot -o docs/architecture.svg

# Generate PDF (optional)
dot -Tpdf docs/architecture.dot -o docs/architecture.pdf
```

## System Overview

The Ultimate Tic-Tac-Toe Bot is built with a clean layered architecture:

### Layer 0: External Actors
- **Human Player**: Interacts via CLI or Web Browser
- **Web Browser**: HTTP/WebSocket client

### Layer 1: Presentation Layer
Two independent user interfaces sharing the same core:

#### CLI Interface (`cmd/cli`)
- **main.go**: Entry point, initializes Bubbletea
- **model.go**: Game state management, event handling
- **view.go**: Terminal rendering with Lipgloss styling

#### Web Interface (`cmd/web` + `web/server`)
- **main.go**: HTTP server entry point
- **server.go**: Session management, routing
- **handlers.go**: REST API endpoints
- **web/static/**: HTML/CSS/JavaScript frontend

### Layer 2: Business Logic (`pkg/ai`)
AI Engine implements game intelligence:

- **engine.go**: Minimax search with alpha-beta pruning
- **evaluator.go**: Position evaluation heuristics
- **SearchStats**: Search metrics for educational display

**Key Features:**
- Configurable search depth (default: 6-8)
- Alpha-beta pruning for efficiency
- Move ordering optimization
- Educational statistics tracking

### Layer 3: Core Domain (`pkg/game`)
Game Engine handles all Ultimate Tic-Tac-Toe rules:

- **board.go**: Board state, move validation, win detection
- **types.go**: Core data structures (Player, Move, Board, etc.)

**Key Features:**
- Complete rule implementation
- Move validation and generation
- Win/draw detection (local and global)
- Board cloning for search
- Active board constraint enforcement

### Layer 4: Data Structures
Core types representing game state:

- **Board**: Complete game state (9 local boards, global board, current player, active board)
- **Move**: Represents a single move (local board index + cell index)
- **LocalBoard**: Single 3×3 tic-tac-toe board
- **Player**: X, O, or Empty
- **GameState**: InProgress, XWon, OWon, Draw

### Layer 5: External Dependencies
Minimal external dependencies:

- **charmbracelet/bubbletea**: TUI framework for CLI
- **charmbracelet/lipgloss**: Terminal styling
- **net/http**: HTTP server (stdlib)
- **gorilla/websocket**: Real-time updates (planned)

## Design Principles

### 1. Game Engine is AI-Agnostic
The `pkg/game` package has **NO** dependency on `pkg/ai`. This ensures:
- Game rules can be tested independently
- Alternative AI implementations can be swapped in
- Clean separation of concerns

### 2. Layered Architecture
Dependencies flow downward only:
```
Presentation (CLI/Web) → AI → Game → Types
```

No upward or circular dependencies exist.

### 3. Shared Core
Both CLI and Web interfaces use the **same** game engine and AI:
- Consistent gameplay across interfaces
- Single source of truth for rules
- DRY (Don't Repeat Yourself)

## Data Flow

### Human vs AI Game Flow

1. **Human Move**:
   - User selects board + cell (CLI cursor or web click)
   - Interface validates move with `IsValidMove()`
   - Board state updated with `MakeMove()`
   - Check for win/draw

2. **AI Response**:
   - Board passed to `FindBestMove()`
   - Minimax searches game tree with alpha-beta pruning
   - Evaluation function scores positions
   - Best move selected and applied
   - Check for win/draw

3. **Repeat** until game over

### AI Search Algorithm Flow

1. **Initialize**: Receive current board state
2. **Generate Moves**: Get all legal moves with `GetLegalMoves()`
3. **Tree Search**: Recursively explore move sequences
4. **Evaluate**: Score leaf nodes using heuristics
5. **Prune**: Alpha-beta cutoffs eliminate inferior branches
6. **Select**: Return move with highest score

## API Endpoints (Web Interface)

| Endpoint | Method | Purpose |
|----------|--------|---------|
| `/api/new-game` | POST | Create new game, return game ID |
| `/api/make-move` | POST | Apply move, return updated board |
| `/api/suggest-move` | POST | Get AI move suggestion with analysis |
| `/api/game/:id` | GET | Retrieve game state |
| `/*` | GET | Serve static files (HTML/CSS/JS) |

## Testing Strategy

### Unit Tests
- **pkg/game**: All rule permutations, edge cases, win conditions
- **pkg/ai**: Evaluation correctness, minimax logic, pruning effectiveness

### Integration Tests
- Full AI vs AI games with expected outcomes
- CLI model update flows
- Web API endpoint behavior
- WebSocket message flow (planned)

### Benchmark Tests
- AI search performance at various depths
- Board cloning efficiency
- Move generation speed

## Performance Targets

- **AI Response Time**: < 1 second at depth 6-8
- **Search Depth**: Support up to depth 10 with optimizations
- **Concurrent Games**: Handle 100+ simultaneous web games
- **TUI Rendering**: Smooth, flicker-free updates

## Future Enhancements

See `2025-11-04-ultimate-ttt-bot-design.md` for planned features:
- WebSocket real-time updates
- Monte Carlo Tree Search (MCTS) implementation
- Adjustable difficulty levels
- Opening book / endgame tablebase
- Game replay with annotation
- Analysis module (`pkg/analysis`)

---

**Last Updated**: 2025-11-04
**Architecture Version**: 1.0
**Diagram Format**: GraphViz DOT
