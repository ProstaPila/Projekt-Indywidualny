package main

import (
	"api-handler/controllers"
	"api-handler/initializers"
	"api-handler/middleware"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func init() {
	initializers.LoadEnvVariables()
	initializers.ConnectToDb()
	initializers.SyncDatabase()
}

func main() {

	router := gin.Default()
	router.Use(cors.New(cors.Config{
		AllowOrigins: []string{"http://localhost:5173"},
		AllowMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders: []string{"Origin", "Content-Type"},

		AllowCredentials: true,
	}))
	router.POST("/register", controllers.Signup)
	router.POST("/login", controllers.Login)

	router.GET("/validate", middleware.RequireAuth, controllers.Validate)

	router.GET("/testConnection", controllers.TestConnection)

	router.Run("localhost:8080")

}
