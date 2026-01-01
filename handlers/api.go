package handlers

import (
	"moodsnapshot/storage"
	"net/http"

	"github.com/gin-gonic/gin"
)

func truncateRunes(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max]) + "…"
}

// ListEntries returns all mood entries in FullCalendar event format.
func ListEntries(c *gin.Context) {
	entries := storage.GetAllEntries()
	// Convert each MoodEntry to FullCalendar event object
	events := make([]gin.H, 0, len(entries))
	for _, entry := range entries {
		emoji := storage.GetMoodEmoji(entry.Mood)

		shortNote := ""
		if entry.Note != "" {
			shortNote = truncateRunes(entry.Note, 12) // adjust length if you want
		}
		title := emoji + " " + entry.Mood
		if shortNote != "" {
			title += " - " + shortNote
		}

		events = append(events, gin.H{
			"id":     entry.Date,
			"title":  emoji,
			"start":  entry.Date,
			"allDay": true,
			"extendedProps": gin.H{
				"mood": entry.Mood,
				"note": entry.Note,
			},
		})
	}
	c.IndentedJSON(http.StatusOK, events)
}

// SaveEntry creates a new entry or updates an existing one.
func SaveEntry(c *gin.Context) {
	var entry storage.MoodEntry
	if err := c.ShouldBindJSON(&entry); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON"})
		return
	}
	if entry.Date == "" || entry.Mood == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Date and mood are required"})
		return
	}
	// Use storage package to save (upsert) the entry
	if err := storage.SaveMood(entry); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusOK) // success (200 OK with no body)
}

// DeleteEntry removes the mood entry for a given date (if it exists).
func DeleteEntry(c *gin.Context) {
	date := c.Param("date")
	if date == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Date parameter required"})
		return
	}
	if err := storage.DeleteMood(date); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusOK)
}
