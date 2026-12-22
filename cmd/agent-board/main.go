package main

import (
	"log"

	"github.com/IrishBruse/agent-board/internal/app"
)

func main() {
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
