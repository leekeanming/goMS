package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// HomePage renders the main calendar page.
func HomePage(c *gin.Context) {
	// Define a fixed list of moods (Name and Emoji) for the dropdown
	moods := []struct{ Name, Emoji string }{
		{"Happy", "😀"},
		{"Sad", "😢"},
		{"Angry", "😠"},
		{"Stressed", "😫"},
		{"Neutral", "😐"},
	}
	// Render the template "index.tmpl", passing the moods list to use in the HTML
	c.HTML(http.StatusOK, "index.tmpl", gin.H{
		"Moods": moods,
	})
}
