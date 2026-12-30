package fzf

import (
	"errors"
	"os"
	"strings"
)

// History struct represents input history
type History struct {
	path     string
	lines    []string
	modified map[int]string
	maxSize  int
	cursor   int
}

// readHistoryLines reads the entries stored in the history file at path,
// without the trailing empty slot kept in History.lines.
func readHistoryLines(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	trimmed := strings.Trim(string(data), "\n")
	if len(trimmed) == 0 {
		return nil, nil
	}
	return strings.Split(trimmed, "\n"), nil
}

func equalLines(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// NewHistory returns the pointer to a new History struct
func NewHistory(path string, maxSize int) (*History, error) {
	fmtError := func(e error) error {
		if os.IsPermission(e) {
			return errors.New("permission denied: " + path)
		}
		return errors.New("invalid history file: " + e.Error())
	}

	entries, err := readHistoryLines(path)
	if err != nil {
		// If it doesn't exist, check if we can create a file with the name
		if os.IsNotExist(err) {
			if err := os.WriteFile(path, []byte{}, 0600); err != nil {
				return nil, fmtError(err)
			}
			entries = nil
		} else {
			return nil, fmtError(err)
		}
	}
	lines := append(entries, "")
	return &History{
		path:     path,
		maxSize:  maxSize,
		lines:    lines,
		modified: make(map[int]string),
		cursor:   len(lines) - 1}, nil
}

func (h *History) append(line string) error {
	// We don't append empty lines
	if len(line) == 0 {
		return nil
	}

	// Re-read the file before writing. Our in-memory lines were loaded when
	// the session started, so writing them back verbatim would erase entries
	// appended by other sessions in the meantime (#5008). Entries other
	// sessions added are kept; ours are appended after them. If the file
	// cannot be read (e.g. it was deleted), fall back to the in-memory
	// lines so it gets recreated below.
	entries := h.lines[:len(h.lines)-1]
	if fresh, err := readHistoryLines(h.path); err == nil && !equalLines(fresh, entries) {
		delta := len(fresh) - len(entries)
		modified := make(map[int]string, len(h.modified))
		for idx, str := range h.modified {
			if shifted := idx + delta; shifted >= 0 && shifted < len(fresh) {
				modified[shifted] = str
			}
		}
		h.modified = modified
		if shifted := h.cursor + delta; shifted >= 0 && shifted <= len(fresh) {
			h.cursor = shifted
		} else if h.cursor > len(fresh) {
			h.cursor = len(fresh)
		} else {
			h.cursor = 0
		}
		entries = fresh
	}

	lines := append(entries, line)
	if len(lines) > h.maxSize {
		lines = lines[len(lines)-h.maxSize:]
	}
	h.lines = append(lines, "")
	return os.WriteFile(h.path, []byte(strings.Join(h.lines, "\n")), 0600)
}

func (h *History) override(str string) {
	// You can update the history, but they're not written to the file
	if h.cursor == len(h.lines)-1 {
		h.lines[h.cursor] = str
	} else if h.cursor < len(h.lines)-1 {
		h.modified[h.cursor] = str
	}
}

func (h *History) current() string {
	if str, prs := h.modified[h.cursor]; prs {
		return str
	}
	return h.lines[h.cursor]
}

func (h *History) previous() string {
	if h.cursor > 0 {
		h.cursor--
	}
	return h.current()
}

func (h *History) next() string {
	if h.cursor < len(h.lines)-1 {
		h.cursor++
	}
	return h.current()
}
