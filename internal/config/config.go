package config

type Config struct {
	Server ServerConfig  `yaml:"server"`
	Routes []RouteConfig `yaml:"routes"`
}

type ServerConfig struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
}

type RouteConfig struct {
	Name      string           `yaml:"name"`
	Match     MatchConfig      `yaml:"match"`
	Upstreams []UpstreamConfig `yaml:"upstreams"`
}

type MatchConfig struct {
	Path string `yaml:"path"`
}

type UpstreamConfig struct {
	URL string `yaml:"url"`
}