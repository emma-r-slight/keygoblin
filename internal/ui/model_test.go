package ui

import (
	"strings"
	"testing"

	"keygoblin/internal/state"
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

func TestIntroOnlyShowsOnce(t *testing.T) {
	store, err := state.NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	model := New(Options{Store: store})
	if model.status != statusIntro {
		t.Fatalf("first launch status = %q, want %q", model.status, statusIntro)
	}

	for range len(introFrames) + 1 {
		updated, _ := model.Update(introStepMsg{})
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
