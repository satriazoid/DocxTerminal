package main

import (
	"os"
	"strings"
	"testing"
)

func TestRenderMarkdown(t *testing.T) {
	src := "# Title\n\n- item\n"
	out := renderMarkdown(src, 60)
	if out == src {
		t.Fatal("expected glamour transform")
	}
	if !strings.Contains(out, "Title") {
		t.Fatal("missing Title")
	}
	if !strings.Contains(out, "item") {
		t.Fatal("missing item")
	}
	_ = renderMarkdown("", 60)
}

func TestFilteredDocs(t *testing.T) {
	m := tui{docs: []string{"git", "npm-cli", "pnpm", "docker"}}
	for _, q := range []string{"", "pnpm", "P", "docker"} {
		m.searchQuery = q
		if len(m.filteredDocs()) == 0 {
			t.Fatalf("%q: expected matches", q)
		}
	}
	m.searchQuery = "zzz"
	if got := m.filteredDocs(); len(got) != 0 {
		t.Fatalf("zzz: expected none, got %v", got)
	}
}

func TestClamp(t *testing.T) {
	m := tui{cursor: 9}
	if got := m.clamp([]string{"a", "b"}); got != 1 {
		t.Fatalf("clamp high: %d", got)
	}
	m.cursor = -3
	if got := m.clamp([]string{"a", "b"}); got != 0 {
		t.Fatalf("clamp low: %d", got)
	}
	m.cursor = 1
	if got := m.clamp([]string{"a", "b"}); got != 1 {
		t.Fatalf("clamp ok: %d", got)
	}
}

func TestShortDir(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("no home dir")
	}
	got := shortDir(home + string(os.PathSeparator) + ".docxterminal")
	if !strings.HasPrefix(got, "~") {
		t.Fatalf("got %q", got)
	}
}

func TestViewRenders(t *testing.T) {
	s := testStore(t)
	if err := s.Create("git"); err != nil {
		t.Fatal(err)
	}
	m := newTUI(s)
	m.w, m.h = 80, 24
	if out := m.View(); !strings.Contains(out, "markdown cheat sheets") {
		t.Fatalf("menu view: %q", out)
	}
	m.screen = screenList
	m = m.refresh()
	if out := m.View(); !strings.Contains(out, "git") {
		t.Fatalf("list view: %q", out)
	}
	m.w = 40
	if out := m.View(); !strings.Contains(out, "DocxTerminal") {
		t.Fatalf("narrow view: %q", out)
	}
}
