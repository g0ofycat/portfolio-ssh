package main

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func press(text string) tea.KeyMsg {
	return tea.KeyPressMsg{Text: text, Code: rune(text[0])}
}

func special(code rune) tea.KeyMsg {
	return tea.KeyPressMsg{Code: code}
}

func update(m model, msg tea.Msg) model {
	next, _ := m.Update(msg)
	return next.(model)
}

func TestHomeView(t *testing.T) {
	m := newModel(120, 40, "visitor")
	view := m.View().Content
	for _, want := range []string{"recreational programmer", "biotechnology", "connected as visitor"} {
		if !strings.Contains(view, want) {
			t.Errorf("home view missing %q", want)
		}
	}
}

func TestNavigationAndProjectDetail(t *testing.T) {
	m := newModel(120, 40, "visitor")
	m = update(m, press("3")) // work
	if m.current != work {
		t.Fatalf("expected work screen, got %v", m.current)
	}

	view := m.View().Content
	if !strings.Contains(view, "Okin") || !strings.Contains(view, "Match") {
		t.Error("project list missing projects")
	}

	m = update(m, special(tea.KeyDown))
	if m.selected != 1 {
		t.Fatalf("expected second project selected, got %d", m.selected)
	}

	m = update(m, special(tea.KeyEnter))
	if !m.detail {
		t.Fatal("expected detail view")
	}
	view = m.View().Content
	if !strings.Contains(view, "x64-mlp") || !strings.Contains(view, "assembly") {
		t.Error("detail view missing project info")
	}
	if !strings.Contains(view, githubURL) {
		t.Error("detail view missing hyperlink")
	}
}

func TestQuitAndBack(t *testing.T) {
	m := newModel(120, 40, "visitor")
	m = update(m, press("4"))
	m = update(m, special(tea.KeyEsc))
	if m.current != home {
		t.Fatalf("expected esc to return home, got %v", m.current)
	}

	_, cmd := m.Update(press("q"))
	if cmd == nil {
		t.Fatal("expected q to quit")
	}
	msg := cmd()
	if _, ok := msg.(tea.QuitMsg); !ok {
		t.Fatalf("expected QuitMsg, got %T", msg)
	}
}

func TestNarrowTerminal(t *testing.T) {
	m := newModel(10, 5, "v")
	if m.width != 40 || m.height != 12 {
		t.Fatalf("expected clamped dimensions, got %dx%d", m.width, m.height)
	}
	view := m.View().Content
	if !strings.Contains(view, "recreational programmer") {
		t.Error("narrow terminal view missing content")
	}
}
