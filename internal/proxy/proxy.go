package proxy

import (
	"net/http"
	"net/http/httputil"
	"net/url"

	"github.com/aayushkdev/gflow/internal/config"
)

func NewReverseProxy(w http.ResponseWriter, r *http.Request, routes []config.UpstreamConfig) (*httputil.ReverseProxy, error) {
	route := routes[0]
	target, err := url.Parse(route.URL)

	if err != nil {
		return nil, err
	}

	proxy := httputil.NewSingleHostReverseProxy(target)

	return proxy, nil

}
