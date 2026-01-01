package main

import (
	"moodsnapshot/handlers"
	"moodsnapshot/storage"
	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()
	// Load HTML templates and static file directory
	router.LoadHTMLGlob("templates/*")   // Load all template files:contentReference[oaicite:0]{index=0}
	router.Static("/static", "./static") // Serve static files from "./static" path:contentReference[oaicite:1]{index=1}

	// Initialize data store (load existing JSON data if present)
	if err := storage.LoadEntries(); err != nil {
		panic("Failed to load data: " + err.Error())
	}

	// Set up routes
	router.GET("/", handlers.HomePage)                      // GET homepage (calendar view)
	router.GET("/api/entries", handlers.ListEntries)        // GET all entries as JSON (FullCalendar will call this)
	router.POST("/api/entry", handlers.SaveEntry)           // POST to add or update a mood entry
	router.DELETE("/api/entry/:date", handlers.DeleteEntry) // DELETE to remove a mood entry by date

	router.Run(":8080") // Start server on http://localhost:8080/
}
