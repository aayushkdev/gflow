package config

import (
	"fmt"
	"net/url"
	"strings"
)

func (c Config) Validate() error {
	if strings.TrimSpace(c.Server.Host) == "" {
		return fmt.Errorf("server host is required")
	}
	if c.Server.Port < 1 || c.Server.Port > 65535 {
		return fmt.Errorf("server port must be between 1 and 65535")
	}
	if len(c.Routes) == 0 {
		return fmt.Errorf("at least one route is required")
	}

	routeNames := make(map[string]struct{}, len(c.Routes))
	for i, route := range c.Routes {
		label := fmt.Sprintf("route %d", i+1)
		if route.Name != "" {
			label = fmt.Sprintf("route %q", route.Name)
		}
		if strings.TrimSpace(route.Name) == "" {
			return fmt.Errorf("%s: name is required", label)
		}
		if _, exists := routeNames[route.Name]; exists {
			return fmt.Errorf("route %q: name is duplicated", route.Name)
		}
		routeNames[route.Name] = struct{}{}

		if route.Match.Path == "" || !strings.HasPrefix(route.Match.Path, "/") {
			return fmt.Errorf("%s: match path must start with /", label)
		}
		if strings.Contains(route.Match.Path, "*") && !strings.HasSuffix(route.Match.Path, "/*") {
			return fmt.Errorf("%s: wildcard is only supported at the end as /*", label)
		}
		if len(route.Upstreams) == 0 {
			return fmt.Errorf("%s: at least one upstream is required", label)
		}

		for j, upstream := range route.Upstreams {
			target, err := url.Parse(upstream.URL)
			if err != nil {
				return fmt.Errorf("%s upstream %d: invalid URL: %w", label, j+1, err)
			}
			if (target.Scheme != "http" && target.Scheme != "https") || target.Host == "" {
				return fmt.Errorf("%s upstream %d: URL must have an http or https scheme and a host", label, j+1)
			}
		}
	}

	return nil
}
