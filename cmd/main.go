package main

import (
	"fmt"
	"log"

	"github.com/sobczykm/goque/server"
)

func main() {
	fmt.Println("this is a go queue")
	s := server.New()

	err := s.Start(":8080")
	if err != nil {
		log.Fatal("Damn it's gone...")
	}
}
