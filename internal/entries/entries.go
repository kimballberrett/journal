package entries

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Day represents a calendar day and whether a journal entry exists for it.
type Day struct {
	Date     time.Time
	HasEntry bool
	Preview  string // first non-header line of the entry, or empty
}

// entriesDir returns the journal storage directory.
// Defaults to ~/Documents/Journal. Override with the JOURNAL_DIR env var.
func entriesDir() string {
	if dir := os.Getenv("JOURNAL_DIR"); dir != "" {
		return dir
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "entries"
	}
	return filepath.Join(home, "Documents", "Journal")
}

// EntryPath returns the file path for a given date.
func EntryPath(date time.Time) string {
	return filepath.Join(entriesDir(), date.Format("2006-01-02")+".md")
}

// LoadDays returns a slice of Day structs starting from `from` and going
// backwards `count` days. Index 0 is the most recent day.
func LoadDays(from time.Time, count int) []Day {
	days := make([]Day, count)
	for i := 0; i < count; i++ {
		d := from.AddDate(0, 0, -i)
		day := Day{Date: d}
		path := EntryPath(d)
		if data, err := os.ReadFile(path); err == nil {
			day.HasEntry = true
			day.Preview = extractPreview(string(data))
		}
		days[i] = day
	}
	return days
}

// ReadEntry returns the full content of an entry, or empty string if not found.
func ReadEntry(date time.Time) string {
	data, err := os.ReadFile(EntryPath(date))
	if err != nil {
		return ""
	}
	return string(data)
}

// CreateEntry creates the .md file for a date if it doesn't exist, writing a
// plain-text date header on line 1. Returns the file path.
func CreateEntry(date time.Time) (string, error) {
	path := EntryPath(date)
	if _, err := os.Stat(path); os.IsNotExist(err) {
		if err := os.MkdirAll(entriesDir(), 0755); err != nil {
			return "", err
		}
		header := fmt.Sprintf("%s\n\n", date.Format("Monday, January 2 2006"))
		if err := os.WriteFile(path, []byte(header), 0644); err != nil {
			return "", err
		}
	}
	return path, nil
}

// extractPreview returns the first non-empty, non-header line from entry content.
func extractPreview(content string) string {
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if len(line) > 60 {
			return line[:57] + "..."
		}
		return line
	}
	return ""
}
