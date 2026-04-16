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

func TestReadyFooterDoesNotMentionAutoClose(t *testing.T) {
	model := New(Options{AutoClose: true})

	footer := renderFooter(model)
	if strings.Contains(footer, "auto-close") || strings.Contains(footer, "auto-closes") {
		t.Fatalf("ready footer should not mention result auto-close: %q", footer)
	}
	if !strings.Contains(footer, "Space/r listen   / type") {
		t.Fatalf("ready controls missing from footer: %q", footer)
	}
}

func TestResultFooterExplainsAutoClose(t *testing.T) {
	model := New(Options{AutoClose: true})
	model.status = statusResult

	footer := renderFooter(model)
	if !strings.Contains(footer, "Result auto-closes unless pinned") {
		t.Fatalf("result auto-close message missing from footer: %q", footer)
	}
}
