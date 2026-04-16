package ui

import (
	"strings"
	"testing"
)

func TestNewStartsReady(t *testing.T) {
	model := New(Options{})

	if model.status != statusReady {
		t.Fatalf("status = %q, want %q", model.status, statusReady)
	}
}

func TestViewShowsGoblinHeader(t *testing.T) {
	model := New(Options{})

	view := model.View()
	if !strings.Contains(view, "oo") {
		t.Fatalf("goblin art missing from view: %q", view)
	}
	if !strings.Contains(view, "I find the Vim keys") {
		t.Fatalf("goblin message missing from view: %q", view)
	}
}
