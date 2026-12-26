package config

type Config struct {
	Policer PeerConfig `envconfig:"POLICER" required:"true"`
	Notary  PeerConfig `envconfig:"NOTARY" required:"true"`
}

type PeerConfig struct {
	Addr string `envconfig:"ADDR" required:"true"`
}
