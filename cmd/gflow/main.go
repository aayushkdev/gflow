package main

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/aayushkdev/gflow/internal/config"
	"github.com/aayushkdev/gflow/internal/routers"
)

func main() {
	config, err := config.LoadConfig("configs/config.example.yaml")
	if err != nil {
		fmt.Println(err)
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		routers.Match(r)
	})

	address := config.Server.Host + ":" + strconv.Itoa(config.Server.Port)
	fmt.Println("Server running at:", address)
	http.ListenAndServe(address, nil)

}
