package main

import (
	"fmt"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"scoul.com/scoul-scheduler/config"
	"scoul.com/scoul-scheduler/internal/routes"
)

func main() {
	mainRouter := gin.Default()
	mainRouter.Use(cors.New(config.CorsConfig))

	// Api routes
	routes.ApiRouter(mainRouter)

	mainRouter.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "Welcome to " + config.HTTPConfig.Name})
	})

	fmt.Println("Attempting to start server on port: " + config.HTTPConfig.Port)
	if err := mainRouter.Run(":" + config.HTTPConfig.Port); err != nil {
		fmt.Println("Failed to start server: " + err.Error())
	}
	fmt.Printf("Server started on host: %s and port %s\n", config.HTTPConfig.Name, config.HTTPConfig.Port)
}
