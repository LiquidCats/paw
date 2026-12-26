package config

type Config struct {
	Port  string     `envconfig:"PORT" default:"8080"`
	Tower PeerConfig `envconfig:"TOWER" required:"true"`
	Rater PeerConfig `envconfig:"RATER" required:"true"`
}

type PeerConfig struct {
	Addr         string `envconfig:"ADDR" default:"localhost:50051" required:"true"`
	MaxBodyBytes int64  `envconfig:"MAX_BODY_BYTES" default:"1048576" required:"true"`
}
