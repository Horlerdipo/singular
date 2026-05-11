package main

import (
	"log"

	"github.com/horlerdipo/singular/config"
	"github.com/horlerdipo/singular/server"
)

func main() {
	config.ConfigureFlags()
	configuration := config.GetConfig()
	log.Printf("starting singular server on %s:%d", configuration.Host, configuration.Port)

	server.TcpEchoServer(configuration.Host, configuration.Port)
}