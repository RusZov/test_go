package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"../controllers"
	"../models"
	"../routers"
	"../utils"
)

var (
	db *gorm.DB
)

func init() {
	var err error
	db, err = gorm.Open(sqlite.Open("users.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Migrate the schema
	db.AutoMigrate(&models.User{})
}

func main() {
	r := gin.Default()

	// Initialize controllers with database
	userController := controllers.NewUserController(db)
	healthController := controllers.NewHealthController()
	metricsController := controllers.NewMetricsController()

	// Setup routes
	routers.SetupUserRoutes(r, userController)
	routers.SetupHealthRoutes(r, healthController)
	routers.SetupMetricsRoutes(r, metricsController)

	// Initialize metrics utils
	utils.InitMetrics()

	// Get port from environment variable or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}