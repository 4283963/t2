package main

import (
	"fmt"
	"os"

	"crawler-manager/internal/db"
	"crawler-manager/internal/handlers"

	"github.com/gin-gonic/gin"
)

func main() {
	db.Init()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	r := gin.Default()

	api := r.Group("/api")
	{
		api.POST("/heartbeat", handlers.HandleHeartbeat)
		api.GET("/nodes", handlers.HandleNodeList)
		api.GET("/nodes/lost", handlers.HandleLostNodes)
		api.GET("/nodes/:id", handlers.HandleNodeDetail)
		api.GET("/anomalies", handlers.HandleAnomalyList)
		api.PUT("/anomalies/:id/resolve", handlers.HandleAnomalyResolve)
	}

	fmt.Printf("Crawler Manager API running on port %s\n", port)
	if err := r.Run(":" + port); err != nil {
		panic(fmt.Errorf("failed to start server: %w", err))
	}
}
