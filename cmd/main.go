package main

import (
	"find-me-a-job/internal/config"
	"fmt"
	"log"
)

func main() {
	config, err := config.New()
	if err != nil {
		log.Fatalf("Error loading environment variables: %v", err)
	}

	fmt.Println(config)
}
