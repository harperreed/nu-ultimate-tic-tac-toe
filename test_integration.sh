#!/bin/bash

# Integration test script for Ultimate Tic-Tac-Toe Bot
# Tests all components: game engine, AI, CLI, and web server

set -e  # Exit on error

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

echo -e "${BLUE}========================================${NC}"
echo -e "${BLUE}Ultimate Tic-Tac-Toe Integration Tests${NC}"
echo -e "${BLUE}========================================${NC}"
echo ""

# Track test results
TESTS_PASSED=0
TESTS_FAILED=0

# Test 1: Game Engine
echo -e "${YELLOW}[1/8] Testing game engine...${NC}"
if go test -v ./pkg/game 2>&1 | tee /tmp/test-game.log; then
    echo -e "${GREEN}✓ Game engine tests passed${NC}"
    TESTS_PASSED=$((TESTS_PASSED + 1))
else
    echo -e "${RED}✗ Game engine tests failed${NC}"
    TESTS_FAILED=$((TESTS_FAILED + 1))
fi
echo ""

# Test 2: AI Engine
echo -e "${YELLOW}[2/8] Testing AI engine...${NC}"
if go test -v ./pkg/ai 2>&1 | tee /tmp/test-ai.log; then
    echo -e "${GREEN}✓ AI engine tests passed${NC}"
    TESTS_PASSED=$((TESTS_PASSED + 1))
else
    echo -e "${RED}✗ AI engine tests failed${NC}"
    TESTS_FAILED=$((TESTS_FAILED + 1))
fi
echo ""

# Test 3: Web Server Handlers
echo -e "${YELLOW}[3/8] Testing web server handlers...${NC}"
if go test -v ./web/server 2>&1 | tee /tmp/test-web.log; then
    echo -e "${GREEN}✓ Web server tests passed${NC}"
    TESTS_PASSED=$((TESTS_PASSED + 1))
else
    echo -e "${RED}✗ Web server tests failed${NC}"
    TESTS_FAILED=$((TESTS_FAILED + 1))
fi
echo ""

# Test 4: CLI View Tests
echo -e "${YELLOW}[4/8] Testing CLI view functions...${NC}"
if go test -v ./cmd/cli 2>&1 | tee /tmp/test-cli.log; then
    echo -e "${GREEN}✓ CLI tests passed${NC}"
    TESTS_PASSED=$((TESTS_PASSED + 1))
else
    echo -e "${RED}✗ CLI tests failed${NC}"
    TESTS_FAILED=$((TESTS_FAILED + 1))
fi
echo ""

# Test 5: CLI Binary Build
echo -e "${YELLOW}[5/8] Building CLI binary...${NC}"
if go build -o /tmp/ttt-cli ./cmd/cli 2>&1 | tee /tmp/build-cli.log; then
    echo -e "${GREEN}✓ CLI binary built successfully${NC}"
    TESTS_PASSED=$((TESTS_PASSED + 1))

    # Check binary size
    CLI_SIZE=$(du -h /tmp/ttt-cli | cut -f1)
    echo -e "  Binary size: ${CLI_SIZE}"
else
    echo -e "${RED}✗ CLI binary build failed${NC}"
    TESTS_FAILED=$((TESTS_FAILED + 1))
fi
echo ""

# Test 6: Web Server Binary Build
echo -e "${YELLOW}[6/8] Building web server binary...${NC}"
if go build -o /tmp/ttt-web ./cmd/web 2>&1 | tee /tmp/build-web.log; then
    echo -e "${GREEN}✓ Web server binary built successfully${NC}"
    TESTS_PASSED=$((TESTS_PASSED + 1))

    # Check binary size
    WEB_SIZE=$(du -h /tmp/ttt-web | cut -f1)
    echo -e "  Binary size: ${WEB_SIZE}"
else
    echo -e "${RED}✗ Web server binary build failed${NC}"
    TESTS_FAILED=$((TESTS_FAILED + 1))
fi
echo ""

# Test 7: Web Server Start and Health Check
echo -e "${YELLOW}[7/8] Testing web server starts and responds...${NC}"
/tmp/ttt-web &
SERVER_PID=$!
echo -e "  Started server with PID: ${SERVER_PID}"

# Wait for server to start
sleep 2

# Test that server is responding
if curl -f -s http://localhost:8080/ > /dev/null 2>&1; then
    echo -e "${GREEN}✓ Web server started and responding${NC}"
    TESTS_PASSED=$((TESTS_PASSED + 1))
else
    echo -e "${RED}✗ Web server failed to respond${NC}"
    TESTS_FAILED=$((TESTS_FAILED + 1))
fi

# Cleanup: Kill server
kill $SERVER_PID 2>/dev/null || true
wait $SERVER_PID 2>/dev/null || true
echo ""

# Test 8: API Endpoints
echo -e "${YELLOW}[8/8] Testing API endpoints...${NC}"
/tmp/ttt-web &
SERVER_PID=$!
sleep 2

API_TESTS_PASSED=true

# Test new game endpoint
echo -e "  Testing POST /api/new-game..."
NEW_GAME_RESPONSE=$(curl -s -X POST http://localhost:8080/api/new-game)
if echo "$NEW_GAME_RESPONSE" | grep -q "gameId"; then
    echo -e "${GREEN}    ✓ New game endpoint works${NC}"
else
    echo -e "${RED}    ✗ New game endpoint failed${NC}"
    API_TESTS_PASSED=false
fi

# Extract game ID for further tests
GAME_ID=$(echo "$NEW_GAME_RESPONSE" | grep -o '"gameId":"[^"]*"' | cut -d'"' -f4)
echo -e "    Created game: ${GAME_ID}"

# Test make move endpoint
echo -e "  Testing POST /api/make-move..."
MOVE_RESPONSE=$(curl -s -X POST http://localhost:8080/api/make-move \
    -H "Content-Type: application/json" \
    -d "{\"gameId\":\"$GAME_ID\",\"localBoard\":4,\"cell\":4}")
if echo "$MOVE_RESPONSE" | grep -q "board"; then
    echo -e "${GREEN}    ✓ Make move endpoint works${NC}"
else
    echo -e "${RED}    ✗ Make move endpoint failed${NC}"
    API_TESTS_PASSED=false
fi

# Test suggest move endpoint
echo -e "  Testing POST /api/suggest-move..."
SUGGEST_RESPONSE=$(curl -s -X POST http://localhost:8080/api/suggest-move \
    -H "Content-Type: application/json" \
    -d "{\"gameId\":\"$GAME_ID\"}")
if echo "$SUGGEST_RESPONSE" | grep -q "move"; then
    echo -e "${GREEN}    ✓ Suggest move endpoint works${NC}"
else
    echo -e "${RED}    ✗ Suggest move endpoint failed${NC}"
    API_TESTS_PASSED=false
fi

# Test get game endpoint
echo -e "  Testing GET /api/game/:gameId..."
GAME_RESPONSE=$(curl -s http://localhost:8080/api/game/$GAME_ID)
if echo "$GAME_RESPONSE" | grep -q "LocalBoards"; then
    echo -e "${GREEN}    ✓ Get game endpoint works${NC}"
else
    echo -e "${RED}    ✗ Get game endpoint failed${NC}"
    API_TESTS_PASSED=false
fi

if $API_TESTS_PASSED; then
    echo -e "${GREEN}✓ All API endpoint tests passed${NC}"
    TESTS_PASSED=$((TESTS_PASSED + 1))
else
    echo -e "${RED}✗ Some API endpoint tests failed${NC}"
    TESTS_FAILED=$((TESTS_FAILED + 1))
fi

# Cleanup: Kill server
kill $SERVER_PID 2>/dev/null || true
wait $SERVER_PID 2>/dev/null || true
echo ""

# Summary
echo -e "${BLUE}========================================${NC}"
echo -e "${BLUE}Test Summary${NC}"
echo -e "${BLUE}========================================${NC}"
TOTAL_TESTS=$((TESTS_PASSED + TESTS_FAILED))
echo -e "Total tests: ${TOTAL_TESTS}"
echo -e "${GREEN}Passed: ${TESTS_PASSED}${NC}"
echo -e "${RED}Failed: ${TESTS_FAILED}${NC}"
echo ""

if [ $TESTS_FAILED -eq 0 ]; then
    echo -e "${GREEN}========================================${NC}"
    echo -e "${GREEN}🎉 ALL INTEGRATION TESTS PASSED! 🎉${NC}"
    echo -e "${GREEN}========================================${NC}"
    echo ""
    echo -e "${BLUE}Project is ready for deployment!${NC}"
    echo ""
    echo -e "Quick start commands:"
    echo -e "  ${YELLOW}./bin/ttt-cli${NC}  - Play in terminal"
    echo -e "  ${YELLOW}./bin/ttt-web${NC}  - Start web server (http://localhost:8080)"
    echo ""
    exit 0
else
    echo -e "${RED}========================================${NC}"
    echo -e "${RED}❌ SOME TESTS FAILED${NC}"
    echo -e "${RED}========================================${NC}"
    echo ""
    echo "Check the logs in /tmp/ for details:"
    echo "  - /tmp/test-game.log"
    echo "  - /tmp/test-ai.log"
    echo "  - /tmp/test-web.log"
    echo "  - /tmp/test-cli.log"
    echo "  - /tmp/build-cli.log"
    echo "  - /tmp/build-web.log"
    echo ""
    exit 1
fi
