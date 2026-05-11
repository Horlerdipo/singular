package config

import (
	"flag"
)

type Config struct {
	Port int
	Host string
}

var config = Config{}

func ConfigureFlags() {
	flag.IntVar(&config.Port, "port", 65432, "Port to listen on")
	flag.StringVar(&config.Host, "host", "localhost", "Host to listen on")
	flag.Parse()
}

func GetConfig() *Config {
	return &config
}