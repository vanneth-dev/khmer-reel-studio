package main

import (
	"khmer-reel-studio/go/frontend"
	"khmer-reel-studio/go/internal/server"
)

func main() {
	server.Run(frontend.DistFS())
}
