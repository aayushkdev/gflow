package config

import (
	"gopkg.in/yaml.v3"
	"os"
)

type Config struct {
	Server ServerConfig
	Routes []Routes
}

type ServerConfig struct {
	Host string
	Port int
}

type Routes struct {
	Name      string
	Match     MatchConfig
	Upstreams []UpstreamsConfig
}

type MatchConfig struct {
	Path string
}

type UpstreamsConfig struct {
	Url string
}

func LoadConfig(path string) (*Config, error) {
	f, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var c Config

	if err := yaml.Unmarshal(f, &c); err != nil {
		return nil, err
	}

	return &c, nil
}
