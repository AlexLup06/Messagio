package main

import (
	"log"

	"messaging-app/services/frontend/backend"
)

func main() {
	if err := backend.RealMain(); err != nil {
		log.Fatal(err)
	}
}
