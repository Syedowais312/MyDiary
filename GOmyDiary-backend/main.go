package main

import (
	"diary-backend/config"
	"diary-backend/handlers"
	"diary-backend/middleware"

	"github.com/gin-gonic/gin"
)

func main() {
	config.ConnectDB()
	r := gin.Default()

	r.POST("/signup", handlers.Signup)
	r.POST("/login", handlers.Login)

	auth := r.Group("/api")
	auth.Use(middleware.AuthMiddleware())
	{
		auth.POST("/notes", handlers.CreateNote)
		auth.GET("/notes", handlers.GetNotes)
		auth.PUT("/notes/:id", handlers.UpdateNote) // update note
		auth.DELETE("/notes/:id", handlers.DeleteNote)
		auth.GET("/profile", func(c *gin.Context) {
			userID := c.MustGet("user_id")
			c.JSON(200, gin.H{"message": "Welcome!", "user_id": userID})
		})
	}

	r.Run(":8000")
}
