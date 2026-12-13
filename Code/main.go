package main

import (
	"log"

	"github.com/choice369/Chat-P2P/backend/bootstrap"
)

func main() {
	if err := bootstrap.Run(); err != nil {
		log.Fatal(err)
	}
}
