package resolver

import (
	"context"
	"testing"
)

func TestResolverLocalBeforeAI(t *testing.T) {
	ai := &fakeAI{t: t}
	res := New(Options{
		AIClient:  ai,
		AIEnabled: true,
		Library: CommandLibrary{Commands: []Command{
			{
				ID:            "save-file",
				Title:         "Save file",
				Mode:          "command",
				Keys:          ":w<Enter>",
				SpokenAliases: []string{"save file"},
				Display:       "Command-line mode\nSave file\n:w<Enter>",
			},
		}},
	})

	result, err := res.Resolve(context.Background(), "save file")
	if err != nil {
		t.Fatal(err)
	}
	if result.Keys != ":w<Enter>" {
		t.Fatalf("keys = %q, want :w<Enter>", result.Keys)
	}
	if ai.called {
		t.Fatal("AI should not be called for local match")
	}
}

func TestResolverDestructiveAmbiguity(t *testing.T) {
	res := New(Options{AIEnabled: false})
	result, err := res.Resolve(context.Background(), "delete everything")
	if err != nil {
		t.Fatal(err)
	}
	if result.Type != "clarification" {
		t.Fatalf("type = %q, want clarification", result.Type)
	}
}

type fakeAI struct {
	t      *testing.T
	called bool
}

func (f *fakeAI) Resolve(context.Context, Prompt) (Result, error) {
	f.called = true
	return Result{Type: "command", Title: "AI", Keys: "x", Display: "AI\nx"}, nil
}
