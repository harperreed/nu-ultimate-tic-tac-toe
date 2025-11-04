// ABOUTME: Entry point for Ultimate Tic-Tac-Toe web server
// ABOUTME: Starts HTTP server for web-based gameplay
package main

import (
	"fmt"
	"log"

	"github.com/harper/ultimate-ttt-bot/web/server"
)

func main() {
	srv := server.NewServer(":8080")

	fmt.Println("Starting Ultimate Tic-Tac-Toe server on http://localhost:8080")

	if err := srv.Start(); err != nil {
		log.Fatal(err)
	}
}
