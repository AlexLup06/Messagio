package main

import (
	"log"

	"messaging-app/services/gateway/backend"
)

func main() {
	if err := backend.RealMain(); err != nil {
		log.Fatal(err)
	}
}
