package proxy

import (
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"
	"sync/atomic"

	"github.com/aayushkdev/gflow/internal/config"
)

type roundRobinProxy struct {
	proxies []*httputil.ReverseProxy
	next    atomic.Uint64
}

func NewReverseProxy(upstreams []config.UpstreamConfig) (http.Handler, error) {
	proxies := make([]*httputil.ReverseProxy, 0, len(upstreams))
	for i, upstream := range upstreams {
		target, err := url.Parse(upstream.URL)
		if err != nil {
			return nil, fmt.Errorf("upstream %d: %w", i+1, err)
		}
		proxies = append(proxies, httputil.NewSingleHostReverseProxy(target))
	}

	return &roundRobinProxy{proxies: proxies}, nil
}

func (p *roundRobinProxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	index := (p.next.Add(1) - 1) % uint64(len(p.proxies))
	p.proxies[index].ServeHTTP(w, r)
}
