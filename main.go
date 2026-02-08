package main

import (
	"log"
	"myapp/controllers"
	"myapp/database"

	"github.com/gin-gonic/gin"
)

func main() {
	// Initialize database
	if err := database.InitDB(); err != nil {
		log.Fatal("Failed to initialize database:", err)
	}
	defer database.GetDB().Close()

	// Create Gin router
	router := gin.Default()

	// Define routes
	router.POST("/user", controllers.CreateUserHandler)
	router.GET("/users", controllers.GetAllUsersHandler)
	router.GET("/users/:id", controllers.GetUserByIDHandler)
	router.GET("/users/name/:name", controllers.GetUserByNameHandler)
	router.PUT("/users/:id", controllers.UpdateUserHandler)
	router.DELETE("/users/:id", controllers.DeleteUserHandler)

	// Start server
	log.Println("Server starting on :8080")
	if err := router.Run(":8080"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
