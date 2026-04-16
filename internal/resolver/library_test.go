package resolver

import "testing"

func TestLibraryMatch(t *testing.T) {
	library := CommandLibrary{Commands: []Command{
		{
			ID:            "delete-current-line",
			Title:         "Delete current line",
			Keys:          "dd",
			SpokenAliases: []string{"delete this line", "delete current line"},
		},
		{
			ID:            "yank-current-line",
			Title:         "Yank current line",
			Keys:          "yy",
			SpokenAliases: []string{"yank this line", "copy this line"},
		},
	}}

	command, ok := library.Match("young this line")
	if !ok {
		t.Fatal("expected match")
	}
	if command.ID != "yank-current-line" {
		t.Fatalf("matched %q, want yank-current-line", command.ID)
	}
}
