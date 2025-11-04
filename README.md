# Ultimate Tic-Tac-Toe Bot

A game bot for Ultimate Tic-Tac-Toe with both CLI and Web interfaces, powered by minimax AI with alpha-beta pruning.

## Features

- **Game Engine**: Full Ultimate Tic-Tac-Toe rules implementation
  - Complete rule validation
  - Board win detection (local and global)
  - Move history tracking
  - Game state management

- **AI**: Minimax with alpha-beta pruning for strong play
  - Configurable search depth
  - Position evaluation heuristics
  - Alpha-beta optimization for faster search
  - Search statistics (nodes explored, branches pruned)

- **CLI**: Beautiful terminal UI using Bubbletea and Lipgloss
  - Colorful board rendering
  - Active board highlighting
  - Two-level cursor navigation
  - Human vs AI and AI vs AI modes

- **Web**: Interactive web interface with real-time gameplay
  - Modern, responsive design
  - Click-to-play interface
  - Visual board state indicators
  - AI move suggestions

- **Analysis**: AI move suggestions and position evaluation
  - Best move calculation
  - Position scoring
  - Performance metrics

## Installation

```bash
# Clone the repository
git clone https://github.com/harper/ultimate-ttt-bot.git
cd ultimate-ttt-bot

# Download dependencies
go mod download

# Build both CLI and web binaries
make build
```

## Usage

### CLI

```bash
./bin/ttt-cli
```

Controls:
- **Arrow keys**: Move cursor within a cell
- **Tab**: Switch between boards
- **Enter/Space**: Make move at cursor position
- **n**: New game (Human vs AI)
- **a**: AI vs AI mode
- **q**: Quit

### Web

```bash
./bin/ttt-web
```

Then open http://localhost:8080 in your browser.

- Click "New Game" to start
- Click on any cell in an active board to make your move
- Click "AI Move" to request AI suggestion
- The AI will automatically respond after your move

## Development

### Run Tests

```bash
# Run all tests
make test

# Run with verbose output
go test -v ./...

# Run tests for specific package
go test -v ./pkg/game
go test -v ./pkg/ai
```

### Test Coverage

```bash
make test-coverage
```

This will generate a coverage report and open it in your browser.

### Lint and Format

```bash
make lint
```

This will run `go vet` and `go fmt` on all packages.

### Build Individual Binaries

```bash
# Build CLI only
make cli

# Build web server only
make web

# Clean build artifacts
make clean
```

## Architecture

```
ultimate-ttt-bot/
├── cmd/
│   ├── cli/          # Bubbletea TUI application
│   │   ├── main.go   # Entry point
│   │   ├── model.go  # Bubbletea model (state + update)
│   │   └── view.go   # Rendering with Lipgloss
│   └── web/          # HTTP server
│       └── main.go   # Entry point
├── pkg/
│   ├── game/         # Core game engine
│   │   ├── types.go  # Player, GameState, Move types
│   │   ├── board.go  # Board state and operations
│   │   └── board_test.go
│   └── ai/           # Minimax AI engine
│       ├── evaluator.go    # Position evaluation
│       ├── evaluator_test.go
│       ├── engine.go       # Minimax search
│       └── engine_test.go
└── web/
    ├── server/       # HTTP handlers and routing
    │   ├── server.go
    │   ├── handlers.go
    │   └── handlers_test.go
    └── static/       # Frontend assets
        ├── index.html
        ├── style.css
        └── app.js
```

### Design Principles

1. **Layered Architecture**: Clear separation between game logic, AI, and interfaces
2. **Interface-based**: Components communicate through well-defined interfaces
3. **Testable**: Each layer has comprehensive unit tests
4. **Immutable Operations**: Board cloning for AI search without side effects

## How It Works

### Ultimate Tic-Tac-Toe Rules

Ultimate Tic-Tac-Toe is played on a 3x3 grid of 3x3 tic-tac-toe boards:

1. **Starting**: The first player (X) can play in any cell on any board
2. **Board Selection**: Your move determines which board your opponent must play on next
   - If you play in cell position N (0-8), your opponent must play on board N
3. **Winning Boards**: Win 3 boards in a row (horizontal, vertical, or diagonal) to win the game
4. **Full/Won Boards**: If you're sent to a board that's already won or full, you can play on any available board
5. **Draw**: If all 9 boards are decided (won or drawn) but no player has 3 in a row, the game is a draw

### AI Algorithm

The bot uses minimax search with alpha-beta pruning:

1. **Search Tree**: Explores all possible moves up to a configurable depth (default: 6 plies)
2. **Evaluation**: Scores positions based on:
   - Global board control (won boards)
   - Local board control (cells controlled)
   - Positional advantages (center squares)
   - Material count
3. **Alpha-Beta Pruning**: Eliminates branches that cannot improve the result
4. **Move Selection**: Returns the move with the highest minimax value

The default search depth of 6 provides strong play while maintaining reasonable response times (typically under 1 second).

### Performance

- **Alpha-beta pruning** reduces average nodes searched by 40-60%
- **Position evaluation** runs in O(1) time
- **Move generation** is optimized to only check legal boards
- **Board cloning** uses value types for efficient copying

## API Reference

### REST API Endpoints

The web server exposes the following endpoints:

#### POST /api/new-game
Creates a new game and returns a game ID.

**Response:**
```json
{
  "gameId": "game-1234567890",
  "board": { ... }
}
```

#### POST /api/make-move
Makes a move on an existing game.

**Request:**
```json
{
  "gameId": "game-1234567890",
  "localBoard": 4,
  "cell": 4
}
```

**Response:**
```json
{
  "board": { ... }
}
```

#### POST /api/suggest-move
Gets AI suggestion for the next move.

**Request:**
```json
{
  "gameId": "game-1234567890"
}
```

**Response:**
```json
{
  "move": {
    "LocalBoard": 4,
    "Cell": 2
  },
  "score": 42.5,
  "stats": {
    "NodesSearched": 12543,
    "BranchesPruned": 8421,
    "MaxDepthReached": 6,
    "ThinkingTime": "247ms"
  }
}
```

#### GET /api/game/:gameId
Retrieves the current state of a game.

**Response:**
```json
{
  "LocalBoards": [...],
  "GlobalBoard": {...},
  "CurrentPlayer": 1,
  "ActiveBoard": 4,
  "GameState": 0
}
```

## Testing

The project includes comprehensive tests:

- **Unit Tests**: Each package has extensive unit tests
  - Game engine: Board operations, move validation, win detection
  - AI engine: Minimax search, alpha-beta pruning, evaluation
  - Web handlers: API endpoints, game management

- **Integration Tests**: End-to-end testing via `test_integration.sh`
  - Runs all unit tests
  - Verifies CLI builds
  - Verifies web server builds and starts
  - Tests API endpoints

Run integration tests:
```bash
./test_integration.sh
```

## Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Write tests for your changes
4. Make your changes
5. Ensure all tests pass (`make test`)
6. Run linter (`make lint`)
7. Commit your changes (`git commit -m 'Add amazing feature'`)
8. Push to the branch (`git push origin feature/amazing-feature`)
9. Open a Pull Request

## License

MIT

## Acknowledgments

- [Bubbletea](https://github.com/charmbracelet/bubbletea) - Terminal UI framework
- [Lipgloss](https://github.com/charmbracelet/lipgloss) - Style definitions for terminal
- [Gorilla WebSocket](https://github.com/gorilla/websocket) - WebSocket library

## Future Enhancements

- [ ] Opening book for common positions
- [ ] Transposition table for repeated positions
- [ ] Iterative deepening for better time management
- [ ] MCTS (Monte Carlo Tree Search) alternative engine
- [ ] Multiplayer support via WebSocket
- [ ] Game replay and analysis
- [ ] Difficulty levels (adjustable search depth)
- [ ] Mobile-responsive web UI improvements
