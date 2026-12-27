package main

import (
	"gemini-tts-studio/go/frontend"
	"gemini-tts-studio/go/internal/server"
)

func main() {
	server.Run(frontend.DistFS())
}
