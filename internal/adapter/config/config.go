package config

import "github.com/TlexCypher/my-tmux-sessionizer/internal/types"

type Config struct {
	// Registered holds the normalized root directories listed in the config
	// file, while Projects holds their immediate subdirectories. Duplicate
	// registration must be checked against Registered, not Projects.
	Registered []types.String
	Projects   []types.String
}

func NewConfig() *Config {
	return &Config{
		Registered: []types.String{},
		Projects:   []types.String{},
	}
}
