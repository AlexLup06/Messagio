package main

import (
	"log"

	"messaging-app/frontend/backend"
)

func main() {
	if err := backend.RealMain(); err != nil {
		log.Fatal(err)
	}
}
