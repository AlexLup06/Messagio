package main

import (
	"log"

	"messaging-app/services/messaging/backend"
)

func main() {
	if err := backend.RealMain(); err != nil {
		log.Fatal(err)
	}
}
