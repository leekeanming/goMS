package storage

import (
	"encoding/json"
	"errors"
	"os"
	"sync"
	"io/fs"
)

type MoodEntry struct {
	Date string `json:"date"`           // e.g. "2025-10-26"
	Mood string `json:"mood"`           // e.g. "Happy"
	Note string `json:"note,omitempty"` // optional note
}

var (
	entries []MoodEntry    // in-memory cache of all entries
	mu      sync.Mutex     // mutex to protect access to entries
)
var dataFilePath = "storage/data.json"  // path of the JSON file on disk

// LoadEntries reads the JSON file into memory at startup.
func LoadEntries() error {
	file, err := os.Open(dataFilePath)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			entries = []MoodEntry{}   // file not found: start with empty slice
			return nil
		}
		return err  // other errors (permission, etc.)
	}
	defer file.Close()
	// Decode JSON array into entries slice
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&entries); err != nil {
		entries = []MoodEntry{}  // if file is empty or corrupted, reset to empty
		// (could also return error here, but we choose to continue with empty data)
	}
	return nil
}

// GetAllEntries returns a copy of all entries (thread-safe).
func GetAllEntries() []MoodEntry {
	mu.Lock()
	defer mu.Unlock()
	result := make([]MoodEntry, len(entries))
	copy(result, entries)  // or use copy() built-in
	return result
}

// SaveMood adds a new entry or updates an existing one (upsert), then saves to file.
func SaveMood(newEntry MoodEntry) error {
	mu.Lock()
	defer mu.Unlock()
	for i, e := range entries {
		if e.Date == newEntry.Date {
			// Update existing entry for this date
			entries[i].Mood = newEntry.Mood
			entries[i].Note = newEntry.Note
			return saveToFile()
		}
	}
	// If not found, append as new entry
	entries = append(entries, newEntry)
	return saveToFile()
}

// DeleteMood removes the entry for the given date (if exists), then saves to file.
func DeleteMood(date string) error {
	mu.Lock()
	defer mu.Unlock()
	for i, e := range entries {
		if e.Date == date {
			// Remove element at index i
			entries = append(entries[:i], entries[i+1:]...)
			return saveToFile()
		}
	}
	return errors.New("entry not found")
}

// saveToFile writes the in-memory entries slice to the JSON data file.
func saveToFile() error {
	// Marshal entries slice to pretty JSON
	data, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		return err
	}
	// Write JSON bytes to the file (create/truncate)
	return os.WriteFile(dataFilePath, data, 0644)
}

// GetMoodEmoji returns the emoji character for a given mood name.
func GetMoodEmoji(moodName string) string {
	switch moodName {
	case "Happy":   return "😀"
	case "Sad":     return "😢"
	case "Angry":   return "😠"
	case "Stressed":return "😫"
	case "Neutral": return "😐"
	default:        return moodName  // fallback: return the name itself if no emoji found
	}
}
