package main

import (
	"game-engine/api/server"
	"game-engine/engine"
	"log"
)

func main() {
	processor := engine.NewProcessor(5, 1000)
	server := server.NewServer(processor)

	go func() {
		processor.WaitAndPrintMetrics()
	}()

	log.Println("Server running on :3000")
	log.Fatal(server.Start())
}
