package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	// Initialize Gin router
	r := gin.Default()

	// Serve static files
	r.Static("/static", "./static")
	r.LoadHTMLGlob("templates/*")

	// Routes
	r.GET("/", func(c *gin.Context) {
		c.HTML(200, "index.html", gin.H{
			"title": "Structural Engineering Assistant",
		})
	})

	// API routes
	api := r.Group("/api")
	{
		api.POST("/calculate", handleCalculation)
		api.POST("/verify", handleVerification)
		api.GET("/materials", getMaterials)
		api.POST("/beam-analysis", handleBeamAnalysis)
		api.POST("/load-calculation", handleLoadCalculation)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	r.Run(":" + port)
}
