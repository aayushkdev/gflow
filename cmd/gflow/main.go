package main

import (
	"log"
	"net/http"
	"strconv"

	"github.com/aayushkdev/gflow/internal/config"
	"github.com/aayushkdev/gflow/internal/proxy"
	"github.com/aayushkdev/gflow/internal/routers"
)

func main() {
	config, err := config.LoadConfig("configs/config.example.yaml")
	if err != nil {
		log.Fatal(err)
	}

	proxies := make(map[string]http.Handler)

	for _, route := range config.Routes {
		rp, err := proxy.NewReverseProxy(route.Upstreams)
		if err != nil {
			log.Fatalf("invalid upstream for route %q: %v", route.Name, err)
		}

		proxies[route.Name] = rp
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		matchedRoutes, found := routers.MatchRoute(r, config.Routes)
		log.Print(matchedRoutes)

		if !found {
			http.Error(w, "Not Found", http.StatusNotFound)
			return
		}

		rp := proxies[matchedRoutes.Name]

		rp.ServeHTTP(w, r)

	})

	address := config.Server.Host + ":" + strconv.Itoa(config.Server.Port)
	log.Print("Server running at:", address)
	http.ListenAndServe(address, nil)

}
