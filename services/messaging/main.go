package main

import (
	"log"

	"messaging-app/messaging/backend"
)

func main() {
	if err := backend.RealMain(); err != nil {
		log.Fatal(err)
	}
}
