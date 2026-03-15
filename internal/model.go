package internal

import (
	"fmt"
	"github.com/kimballberrett/journal/internal/entries"
	"github.com/kimballberrett/journal/internal/styles"
	"os"
	"os/exec"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const batchSize = 30

type editorFinishedMsg struct{ err error }

// Model is the root Bubbletea model.
type Model struct {
	days   []entries.Day
	cursor int
	width  int
	height int
}

// NewModel initialises the model with the last 60 days, today at the top.
func NewModel() Model {
	days := entries.LoadDays(time.Now(), batchSize*2)
	return Model{days: days}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit

		case "j", "down":
			m.cursor++
			// Always keep a 30-day buffer loaded beyond the cursor
			if len(m.days)-m.cursor < batchSize {
				oldest := m.days[len(m.days)-1].Date
				more := entries.LoadDays(oldest.AddDate(0, 0, -1), batchSize)
				m.days = append(m.days, more...)
			}

		case "k", "up":
			if m.cursor > 0 {
				m.cursor--
			}

		case "g":
			m.cursor = 0

		case "G":
			m.cursor = len(m.days) - 1

		case "enter", "e":
			day := m.days[m.cursor]
			path, err := entries.CreateEntry(day.Date)
			if err != nil {
				return m, nil
			}
			return m, openInEditor(path)
		}

	case editorFinishedMsg:
		// Reload the entry that was just edited
		day := &m.days[m.cursor]
		day.HasEntry = true
		content := entries.ReadEntry(day.Date)
		day.Preview = previewFromContent(content)
	}

	return m, nil
}

func (m Model) View() string {
	if m.width == 0 {
		return ""
	}

	// Layout: left panel ~24 cols, rest goes to right panel
	leftWidth := 24
	rightWidth := m.width - leftWidth - 4 // 4 for borders + gap
	if rightWidth < 20 {
		rightWidth = 20
	}
	listHeight := m.height - 4 // 2 border rows top+bottom + 2 for statusbar

	// --- Left panel ---
	var listLines []string
	// Determine visible window
	start := m.cursor - listHeight/2
	if start < 0 {
		start = 0
	}
	end := start + listHeight
	if end > len(m.days) {
		end = len(m.days)
		start = end - listHeight
		if start < 0 {
			start = 0
		}
	}

	for i := start; i < end; i++ {
		day := m.days[i]
		var mark, dateStr string

		if day.HasEntry {
			mark = styles.PresentMark.Render("✓")
		} else {
			mark = styles.MissingMark.Render("✗")
		}

		dateStr = day.Date.Format("Jan 02 Mon")

		row := fmt.Sprintf("%s %s", mark, dateStr)
		if i == m.cursor {
			row = styles.ListItemSelected.Render("▶ " + row)
		} else {
			row = styles.ListItem.Render("  " + row)
		}
		listLines = append(listLines, row)
	}

	leftContent := strings.Join(listLines, "\n")
	leftPanel := styles.LeftPanel.
		Width(leftWidth).
		Height(listHeight).
		Render(leftContent)

	// --- Right panel ---
	var rightContent string
	if len(m.days) > 0 {
		day := m.days[m.cursor]
		header := day.Date.Format("Monday, January 2 2006")

		content := entries.ReadEntry(day.Date)
		if content == "" {
			body := styles.Placeholder.Render("no entry yet — press enter to write")
			rightContent = styles.PanelHeader.Render(header) + "\n" + body
		} else {
			// Render then clip to available height (panel height minus header line and its margin)
			bodyMaxLines := listHeight - 3 // 1 header + 1 margin + 1 border padding
			body := styles.EntryText.
				Width(rightWidth - 2).
				Render(stripHeader(content))
			body = clipLines(body, bodyMaxLines)
			rightContent = styles.PanelHeader.Render(header) + "\n" + body
		}
	}

	rightPanel := styles.RightPanel.
		Width(rightWidth).
		Height(listHeight).
		Render(rightContent)

	// --- Status bar ---
	status := styles.StatusBar.Render("  j/k navigate   enter open in editor   q quit")

	row := lipgloss.JoinHorizontal(lipgloss.Top, leftPanel, rightPanel)
	return lipgloss.JoinVertical(lipgloss.Left, row, status)
}

// openInEditor suspends the TUI and opens path in $EDITOR, then resumes.
func openInEditor(path string) tea.Cmd {
	editor := os.Getenv("EDITOR")
	if editor == "" {
		editor = "nvim"
	}
	c := exec.Command(editor, "+3", path)
	return tea.ExecProcess(c, func(err error) tea.Msg {
		return editorFinishedMsg{err}
	})
}

// clipLines truncates s to at most n lines, discarding the rest.
func clipLines(s string, n int) string {
	lines := strings.Split(s, "\n")
	if len(lines) <= n {
		return s
	}
	return strings.Join(lines[:n], "\n")
}

// stripHeader removes the first non-empty line (the date header) from content for TUI display.
func stripHeader(content string) string {
	lines := strings.Split(content, "\n")
	for i, line := range lines {
		if strings.TrimSpace(line) != "" {
			rest := strings.Join(lines[i+1:], "\n")
			return strings.TrimSpace(rest)
		}
	}
	return content
}

func previewFromContent(content string) string {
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
