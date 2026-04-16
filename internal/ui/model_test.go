package ui

import (
	"strings"
	"testing"
)

func TestIntroTransitionsToReady(t *testing.T) {
	model := New(Options{})

	for range len(introFrames) + 1 {
		updated, _ := model.Update(introStepMsg{})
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
	for range len(introFrames) {
		updated, _ := model.Update(introStepMsg{})
		var ok bool
		model, ok = updated.(Model)
		if !ok {
			t.Fatalf("Update returned %T, want Model", updated)
		}
	}

	view := model.View()
	if !strings.Contains(view, "Space/r listen") {
		t.Fatalf("intro instructions missing from view: %q", view)
	}
}
