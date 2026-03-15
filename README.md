# journal

A minimal terminal journaling app. Split-panel TUI with a day list on the left and entry preview on the right. Entries are plain `.md` files stored in a directory you control — no database, no lock-in.

Built with [Bubbletea](https://github.com/charmbracelet/bubbletea) and [Lipgloss](https://github.com/charmbracelet/lipgloss). Styled with Catppuccin Frappe.

---

## Install

Requires Go 1.21 or later.

```sh
go install github.com/kimballberrett/journal/cmd/journal@latest
```

Then add `~/go/bin` to your PATH if it isn't already:

```sh
# in ~/.zshrc or ~/.bashrc
export PATH="$HOME/go/bin:$PATH"
```

Run with:

```sh
journal
```

---

## Storage

By default, entries are stored in `~/Documents/Journal/` as `YYYY-MM-DD.md` files. Each file starts with a plain-text date header on line 1, followed by your content.

To use a different directory, set the `JOURNAL_DIR` environment variable:

```sh
export JOURNAL_DIR="$HOME/path/to/your/journal"
```

For iCloud sync, point it at your iCloud Drive folder:

```sh
export JOURNAL_DIR="$HOME/Library/Mobile Documents/com~apple~CloudDocs/Journal"
```

Add the export to your shell config to make it permanent.

---

## Keys

| Key | Action |
|-----|--------|
| `j` / `↓` | Move to older day |
| `k` / `↑` | Move to newer day |
| `enter` / `e` | Open entry in `$EDITOR` (defaults to nvim) |
| `g` | Jump to today |
| `G` | Jump to oldest loaded day |
| `q` / `ctrl+c` | Quit |

The list starts at today and scrolls downward into older days. Missing days are shown in red, existing entries in green. The right panel shows a preview of the selected day's content, clipped to the window height.

---

## Importing from Day One

If you have existing entries in Day One, export them as JSON (File → Export → JSON) and run the import command:

```sh
# dry run — preview what would be imported
go run github.com/kimballberrett/journal/cmd/import@latest --dry-run Journal.json

# write the files
go run github.com/kimballberrett/journal/cmd/import@latest Journal.json
```

The importer reads each entry's date and timezone, creates a correctly named `.md` file, and skips any days that already have an entry. If multiple Day One entries exist for the same day, they are merged with a `---` separator.
