package main

import (
	"west-go/third/config"
	"west-go/third/router"

	"github.com/cloudwego/hertz/pkg/app/server"
)

func main() {
	// Load configuration
	config.LoadConfig("config/config.yaml")
	hz := server.Default()
	hz.SetHostPorts(config.AppConfig.App.Port)
	// Initialize routes
	router.InitRouter(hz)
	// Start the server
	hz.Spin()
}
