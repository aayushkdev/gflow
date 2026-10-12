package main

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/aayushkdev/gflow/internal/config"
	"github.com/aayushkdev/gflow/internal/proxy"
	"github.com/aayushkdev/gflow/internal/routers"
)

func main() {
	config, err := config.LoadConfig("configs/config.example.yaml")
	if err != nil {
		fmt.Println(err)
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		matchedRoutes, found := routers.MatchRoute(r, config.Routes)
		fmt.Println(matchedRoutes)

		if !found {
			http.Error(w, "Not Found", http.StatusNotFound)
			return
		}

		if len(matchedRoutes.Upstreams) == 0 {
			http.Error(w, "No upstream configured", http.StatusBadGateway)
			return
		}

		rp, err := proxy.NewReverseProxy(w, r, matchedRoutes.Upstreams)

		if err != nil {
			http.Error(w, "Bad upstream url configured", http.StatusBadGateway)
			return
		}

		rp.ServeHTTP(w, r)

	})

	address := config.Server.Host + ":" + strconv.Itoa(config.Server.Port)
	fmt.Println("Server running at:", address)
	http.ListenAndServe(address, nil)

}
