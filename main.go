package main

import (
	"Memo/config"
	"Memo/mux"

	"github.com/cloudwego/hertz/pkg/app/server"
)

func main() {
	// Load configuration
	config.LoadConfig("config/config.yaml")
	hz := server.Default(server.WithHostPorts("127.0.0.1:8080"))

	// Initialize routes
	mux.InitRouter(hz)
	// Start the server
	hz.Spin()
}
