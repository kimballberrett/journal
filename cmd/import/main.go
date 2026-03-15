// Command import parses a Day One JSON export and creates .md files in the
// journal directory. Entries are keyed by local date (America/Denver).
// If multiple entries exist for the same day they are merged with a separator.
//
// Usage:
//
//	go run ./cmd/import <path-to-Journal.json> [--dry-run]
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/kimballberrett/journal/internal/entries"
)

type dayOneEntry struct {
	CreationDate string `json:"creationDate"`
	TimeZone     string `json:"timeZone"`
	Text         string `json:"text"`
}

type dayOneExport struct {
	Entries []dayOneEntry `json:"entries"`
}

func main() {
	dryRun := flag.Bool("dry-run", false, "Preview what would be imported without writing files")
	flag.Parse()

	args := flag.Args()
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "Usage: go run ./cmd/import <path-to-Journal.json> [--dry-run]")
		os.Exit(1)
	}

	jsonPath := args[0]
	raw, err := os.ReadFile(jsonPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error reading file: %v\n", err)
		os.Exit(1)
	}

	var export dayOneExport
	if err := json.Unmarshal(raw, &export); err != nil {
		fmt.Fprintf(os.Stderr, "error parsing JSON: %v\n", err)
		os.Exit(1)
	}

	loc, err := time.LoadLocation("America/Denver")
	if err != nil {
		fmt.Fprintf(os.Stderr, "error loading timezone: %v\n", err)
		os.Exit(1)
	}

	// Group entries by local date
	type dayEntry struct {
		date  time.Time
		texts []string
	}
	grouped := map[string]*dayEntry{}

	for _, e := range export.Entries {
		t, err := time.Parse(time.RFC3339, e.CreationDate)
		if err != nil {
			fmt.Fprintf(os.Stderr, "skipping entry with unparseable date %q: %v\n", e.CreationDate, err)
			continue
		}
		local := t.In(loc)
		key := local.Format("2006-01-02")

		text := unescapeDayOne(e.Text)
		if _, ok := grouped[key]; !ok {
			grouped[key] = &dayEntry{date: local}
		}
		grouped[key].texts = append(grouped[key].texts, text)
	}

	// Sort dates oldest to newest
	keys := make([]string, 0, len(grouped))
	for k := range grouped {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	fmt.Printf("Found %d entries across %d days (date range: %s → %s)\n\n",
		len(export.Entries), len(keys), keys[0], keys[len(keys)-1])

	skipped, written, merged := 0, 0, 0

	for _, key := range keys {
		day := grouped[key]
		path := entries.EntryPath(day.date)
		dateHeader := day.date.Format("Monday, January 2 2006")

		// Check if file already exists
		exists := false
		if _, err := os.Stat(path); err == nil {
			exists = true
		}

		// Build file content: plain date header + body
		body := strings.Join(day.texts, "\n\n---\n\n")
		content := fmt.Sprintf("%s\n\n%s", dateHeader, body)

		if len(day.texts) > 1 {
			merged++
			fmt.Printf("  MERGE  %s  (%d entries combined)\n", key, len(day.texts))
		} else {
			fmt.Printf("  WRITE  %s\n", key)
		}

		if exists {
			skipped++
			fmt.Printf("         ↳ skipped — file already exists: %s\n", filepath.Base(path))
			continue
		}

		if *dryRun {
			written++
			continue
		}

		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			fmt.Fprintf(os.Stderr, "  ERROR  could not create directory: %v\n", err)
			continue
		}
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			fmt.Fprintf(os.Stderr, "  ERROR  could not write %s: %v\n", path, err)
			continue
		}
		written++
	}

	fmt.Printf("\n--- Summary ---\n")
	fmt.Printf("  Total days imported : %d\n", len(keys))
	fmt.Printf("  Files written       : %d\n", written)
	fmt.Printf("  Merged (multi-entry): %d\n", merged)
	fmt.Printf("  Skipped (existing)  : %d\n", skipped)
	if *dryRun {
		fmt.Println("\n  [dry-run] No files were written.")
	}
}

// unescapeDayOne removes the backslash escapes Day One adds to markdown chars.
var dayOneEscape = regexp.MustCompile(`\\([\\` + "`" + `*_{}\[\]()#+\-.!])`)

func unescapeDayOne(s string) string {
	return dayOneEscape.ReplaceAllString(s, "$1")
}
