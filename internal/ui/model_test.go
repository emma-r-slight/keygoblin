package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"keygoblin/internal/state"
)

func TestIntroTransitionsToReady(t *testing.T) {
	model := New(Options{})

	for range len(introPages) {
		updated, _ := model.Update(nextKey())
		var ok bool
		model, ok = updated.(Model)
		if !ok {
			t.Fatalf("Update returned %T, want Model", updated)
		}
	}

	if model.status != statusReady {
		t.Fatalf("status = %q, want %q", model.status, statusReady)
	}
}

func TestIntroViewShowsInstructionsAfterAnimation(t *testing.T) {
	model := New(Options{})

	view := model.View()
	if !strings.Contains(view, "n next") {
		t.Fatalf("intro next control missing from view: %q", view)
	}
	if !strings.Contains(view, "q close") {
		t.Fatalf("intro close control missing from view: %q", view)
	}
}

func TestIntroOnlyShowsOnce(t *testing.T) {
	store, err := state.NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	model := New(Options{Store: store})
	if model.status != statusIntro {
		t.Fatalf("first launch status = %q, want %q", model.status, statusIntro)
	}

	for range len(introPages) {
		updated, _ := model.Update(nextKey())
		var ok bool
		model, ok = updated.(Model)
		if !ok {
			t.Fatalf("Update returned %T, want Model", updated)
		}
	}

	next := New(Options{Store: store})
	if next.status != statusReady {
		t.Fatalf("second launch status = %q, want %q", next.status, statusReady)
	}
}

func TestIntroCloseBeforeCompletionDoesNotMarkSeen(t *testing.T) {
	store, err := state.NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	model := New(Options{Store: store})
	_, cmd := model.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if cmd == nil {
		t.Fatal("expected quit command")
	}

	next := New(Options{Store: store})
	if next.status != statusIntro {
		t.Fatalf("launch after closing intro status = %q, want %q", next.status, statusIntro)
	}
}

func nextKey() tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'n'}}
}
