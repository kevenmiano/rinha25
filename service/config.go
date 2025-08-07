package service

import (
	"github.com/caarlos0/env/v11"
	_ "github.com/joho/godotenv/autoload"
)

// Config defines the service configuration
type Config struct {
	Host         string `env:"HOST" envDefault:"0.0.0.0"`
	Port         int    `env:"PORT" envDefault:"50051"`
	ServiceName  string `env:"SERVICE_NAME" envDefault:"PaymentSystem"`
	GossipPort   int    `env:"GOSSIP_PORT" envDefault:"3322"`
	PeersPort    int    `env:"PEERS_PORT" envDefault:"3320"`
	RemotingPort int    `env:"REMOTING_PORT" envDefault:"50052"`
}

// GetConfig returns the configuration
func GetConfig() (*Config, error) {
	// load the host node configuration
	cfg := &Config{}
	opts := env.Options{RequiredIfNoDef: true, UseFieldNameByDefault: false}
	if err := env.ParseWithOptions(cfg, opts); err != nil {
		return nil, err
	}

	return cfg, nil
}
