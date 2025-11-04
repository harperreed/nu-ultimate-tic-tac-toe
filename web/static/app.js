// ABOUTME: Client-side JavaScript for Ultimate Tic-Tac-Toe game interaction
// ABOUTME: Handles game state, API calls, board rendering, and user input processing
let gameId = null;
let currentBoard = null;
let isProcessing = false;

document.getElementById('new-game').addEventListener('click', startNewGame);
document.getElementById('ai-move').addEventListener('click', makeAIMove);

async function startNewGame() {
    if (isProcessing) return;

    isProcessing = true;
    document.getElementById('status').textContent = 'Starting new game...';

    try {
        const response = await fetch('/api/new-game', { method: 'POST' });

        if (!response.ok) {
            throw new Error(`Failed to start game: ${response.statusText}`);
        }

        const data = await response.json();
        gameId = data.gameId;
        currentBoard = data.board;

        renderBoard();
        updateInfo();
        document.getElementById('status').textContent = 'Your turn! (X)';
    } catch (error) {
        console.error('Error starting new game:', error);
        document.getElementById('status').textContent = `Error: ${error.message}`;
    } finally {
        isProcessing = false;
    }
}

function renderBoard() {
    const boardContainer = document.getElementById('game-board');
    boardContainer.innerHTML = '';

    if (!currentBoard) return;

    for (let i = 0; i < 9; i++) {
        const localBoard = document.createElement('div');
        localBoard.className = 'local-board';
        localBoard.dataset.boardIndex = i;

        // Check if this board is active
        const isActive = currentBoard.ActiveBoard === -1 || currentBoard.ActiveBoard === i;
        const isWon = currentBoard.LocalBoards[i].Winner !== 0;

        if (isActive && !isWon) {
            localBoard.classList.add('active');
        }
        if (isWon) {
            localBoard.classList.add('won');
        }

        for (let j = 0; j < 9; j++) {
            const cell = document.createElement('div');
            cell.className = 'cell';
            cell.dataset.boardIndex = i;
            cell.dataset.cellIndex = j;

            const cellValue = currentBoard.LocalBoards[i].Cells[j];
            if (cellValue === 1) {
                cell.textContent = 'X';
                cell.classList.add('x', 'occupied');
            } else if (cellValue === 2) {
                cell.textContent = 'O';
                cell.classList.add('o', 'occupied');
            }

            if (cellValue === 0 && isActive && !isWon) {
                cell.addEventListener('click', handleCellClick);
            }

            localBoard.appendChild(cell);
        }

        boardContainer.appendChild(localBoard);
    }
}

async function handleCellClick(event) {
    if (isProcessing) return;

    isProcessing = true;
    const boardIndex = parseInt(event.target.dataset.boardIndex);
    const cellIndex = parseInt(event.target.dataset.cellIndex);

    document.getElementById('status').textContent = 'Processing...';

    try {
        const response = await fetch('/api/make-move', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({
                gameId: gameId,
                localBoard: boardIndex,
                cell: cellIndex
            })
        });

        if (!response.ok) {
            throw new Error(`Failed to make move: ${response.statusText}`);
        }

        const data = await response.json();
        currentBoard = data.board;

        renderBoard();
        updateInfo();

        if (currentBoard.GameState !== 0) {
            document.getElementById('status').textContent = getGameStateText();
            return;
        }

        document.getElementById('status').textContent = 'AI thinking...';
        await makeAIMove();
    } catch (error) {
        console.error('Error making move:', error);
        document.getElementById('status').textContent = `Error: ${error.message}`;
    } finally {
        isProcessing = false;
    }
}

async function makeAIMove() {
    if (isProcessing) return;

    isProcessing = true;
    document.getElementById('status').textContent = 'AI thinking...';

    try {
        const response = await fetch('/api/suggest-move', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ gameId: gameId })
        });

        if (!response.ok) {
            throw new Error(`Failed to get AI move: ${response.statusText}`);
        }

        const data = await response.json();
        const move = data.move;

        const moveResponse = await fetch('/api/make-move', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({
                gameId: gameId,
                localBoard: move.LocalBoard,
                cell: move.Cell
            })
        });

        if (!moveResponse.ok) {
            throw new Error(`Failed to execute AI move: ${moveResponse.statusText}`);
        }

        const moveData = await moveResponse.json();
        currentBoard = moveData.board;

        renderBoard();
        updateInfo();

        if (currentBoard.GameState !== 0) {
            document.getElementById('status').textContent = getGameStateText();
        } else {
            document.getElementById('status').textContent = 'Your turn! (X)';
        }
    } catch (error) {
        console.error('Error making AI move:', error);
        document.getElementById('status').textContent = `Error: ${error.message}`;
    } finally {
        isProcessing = false;
    }
}

function updateInfo() {
    if (!currentBoard) return;

    const playerText = currentBoard.CurrentPlayer === 1 ? 'X' : 'O';
    document.getElementById('current-player').textContent = playerText;
    document.getElementById('game-state').textContent = getGameStateText();

    const activeBoard = currentBoard.ActiveBoard === -1 ? 'Any' : currentBoard.ActiveBoard;
    document.getElementById('active-board').textContent = activeBoard;
}

function getGameStateText() {
    if (!currentBoard) return '-';

    switch (currentBoard.GameState) {
        case 0: return 'In Progress';
        case 1: return 'X Won!';
        case 2: return 'O Won!';
        case 3: return 'Draw';
        default: return 'Unknown';
    }
}
