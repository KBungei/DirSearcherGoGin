package main

import (
	"dirpathsearcher/db"
	"dirpathsearcher/handlers"
	"dirpathsearcher/watcher"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	// Initialize database
	db.InitDB()

	// Start directory watcher
	go watcher.StartWatching()

	// Set up Gin router
	r := gin.Default()

	// Serve static files
	r.Static("/static", "./static")

	// API routes
	r.POST("/add-path", handlers.AddPath)
	r.GET("/paths", handlers.GetPaths)
	r.POST("/search", handlers.SearchPaths)
	r.GET("/status", handlers.GetStatus)

	// Serve index.html
	r.GET("/", func(c *gin.Context) {
		c.File("./static/index.html")
	})

	log.Println("Server starting on :8080")
	r.Run(":8080")
}
