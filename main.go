package main

import (
	"demo-gin/handlers"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	users := r.Group("/users")
	{
		users.GET("", handlers.ListUsers)
		users.POST("", handlers.CreateUser)
		users.GET(":id", handlers.GetUser)
	}

	r.Run(":8080")
}
