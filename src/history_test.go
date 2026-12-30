package fzf

import (
	"os"
	"runtime"
	"testing"
)

func TestHistory(t *testing.T) {
	maxHistory := 50

	// Invalid arguments
	var paths []string
	if runtime.GOOS == "windows" {
		// GOPATH should exist, so we shouldn't be able to override it
		paths = []string{os.Getenv("GOPATH")}
	} else {
		paths = []string{"/etc", "/proc"}
	}

	for _, path := range paths {
		if _, e := NewHistory(path, maxHistory); e == nil {
			t.Error("Error expected for: " + path)
		}
	}

	f, _ := os.CreateTemp("", "fzf-history")
	f.Close()

	{ // Append lines
		h, _ := NewHistory(f.Name(), maxHistory)
		for i := 0; i < maxHistory+10; i++ {
			h.append("foobar")
		}
	}
	{ // Read lines
		h, _ := NewHistory(f.Name(), maxHistory)
		if len(h.lines) != maxHistory+1 {
			t.Errorf("Expected: %d, actual: %d\n", maxHistory+1, len(h.lines))
		}
		for i := range maxHistory {
			if h.lines[i] != "foobar" {
				t.Error("Expected: foobar, actual: " + h.lines[i])
			}
		}
	}
	{ // Append lines
		h, _ := NewHistory(f.Name(), maxHistory)
		h.append("barfoo")
		h.append("")
		h.append("foobarbaz")
	}
	{ // Read lines again
		h, _ := NewHistory(f.Name(), maxHistory)
		if len(h.lines) != maxHistory+1 {
			t.Errorf("Expected: %d, actual: %d\n", maxHistory+1, len(h.lines))
		}
		compare := func(idx int, exp string) {
			if h.lines[idx] != exp {
				t.Errorf("Expected: %s, actual: %s\n", exp, h.lines[idx])
			}
		}
		compare(maxHistory-3, "foobar")
		compare(maxHistory-2, "barfoo")
		compare(maxHistory-1, "foobarbaz")
	}
}

func TestHistoryConcurrentAppend(t *testing.T) {
	f, _ := os.CreateTemp("", "fzf-history-concurrent")
	f.Close()
	defer os.Remove(f.Name())

	// Session A starts first and stays open.
	old, err := NewHistory(f.Name(), 50)
	if err != nil {
		t.Fatal(err)
	}
	// Other sessions accept queries while A is still open.
	for _, q := range []string{"one", "two"} {
		s, err := NewHistory(f.Name(), 50)
		if err != nil {
			t.Fatal(err)
		}
		if err := s.append(q); err != nil {
			t.Fatal(err)
		}
	}
	// A exits last; its query must not erase "one" and "two" (#5008).
	if err := old.append("three"); err != nil {
		t.Fatal(err)
	}

	h, err := NewHistory(f.Name(), 50)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"one", "two", "three", ""}
	if len(h.lines) != len(want) {
		t.Fatalf("Expected lines %q, actual %q", want, h.lines)
	}
	for i := range want {
		if h.lines[i] != want[i] {
			t.Errorf("lines[%d]: expected %q, actual %q", i, want[i], h.lines[i])
		}
	}

	// If the file was deleted while the session was open, appending
	// recreates it from the in-memory entries.
	if err := os.Remove(f.Name()); err != nil {
		t.Fatal(err)
	}
	if err := old.append("four"); err != nil {
		t.Fatal(err)
	}
	h, err = NewHistory(f.Name(), 50)
	if err != nil {
		t.Fatal(err)
	}
	if len(h.lines) != 5 || h.lines[3] != "four" {
		t.Errorf("Expected recreated history ending in %q, actual %q", "four", h.lines)
	}
}
