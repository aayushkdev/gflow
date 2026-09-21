package main

import (
	"fmt"
	"github.com/aayushkdev/gflow/internal/config"
)

func main() {
	config, err := config.LoadConfig("configs/config.example.yaml")
	if err != nil {
		fmt.Println(err)
	}

	fmt.Println(config)
}
