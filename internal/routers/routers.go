package routers

import (
	"net/http"
	"strings"

	"github.com/aayushkdev/gflow/internal/config"
)

func MatchRoute(r *http.Request, routescfg []config.RouteConfig) (config.RouteConfig, bool) {

	var bestRt config.RouteConfig
	url := r.URL.Path
	bestLength := 0
	found := false

	for _, rt := range routescfg {
		route := rt.Match.Path

		if strings.HasSuffix(route, "/*") {
			prefix := strings.TrimSuffix(route, "/*")

			if prefix == "" {
				return rt, true
			}

			if url == prefix || strings.HasPrefix(url, prefix+"/") {
				if len(prefix) > bestLength {
					found = true
					bestLength = len(prefix)
					bestRt = rt
				}
			}

		} else {
			if url == route {
				return rt, true
			}
		}
	}

	return bestRt, found

}
