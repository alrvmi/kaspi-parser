package main

import (
	"log"
	"os"

	"kaspi-parser/internal/handlers"
	"kaspi-parser/internal/kaspi"

	"github.com/gin-gonic/gin"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	cityID := os.Getenv("KASPI_CITY_ID")

	var client *kaspi.Client
	if cityID != "" {
		client = kaspi.NewClientWithCity(cityID)
	} else {
		client = kaspi.NewClient()
	}

	h := handlers.NewHandler(client)

	router := gin.Default()

	router.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	router.GET("/health", h.HealthCheck)

	api := router.Group("/api")
	{
		api.POST("/offers", h.GetOffers)
		api.GET("/offers/:id", h.GetOffersByID)
	}

	log.Printf("Starting Kaspi Parser microservice on port %s", port)
	log.Printf("City ID: %s", client.GetCityID())

	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
