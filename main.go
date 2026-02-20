package main

import (
	"log"
	"mes-festa-v2/internal/handler"
	"mes-festa-v2/internal/repository"
	"mes-festa-v2/pkg/database"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found, using system environment variables")
	}

	// Initialize Database
	database.InitDB()

	// Setup repositories and handlers
	orgRepo := repository.NewOrganizationRepository(database.DB)
	orgHandler := handler.NewOrganizationHandler(orgRepo)

	router := gin.Default()
	router.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})

	// Organization routes
	router.POST("/organization", orgHandler.Create)
	router.GET("/organization", orgHandler.GetAll)

	router.Run()
}
