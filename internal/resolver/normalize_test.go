package resolver

import "testing"

func TestNormalizeVimTerms(t *testing.T) {
	tests := map[string]string{
		"young this line":    "yank this line",
		"paced below":        "paste below",
		"visible mode":       "visual mode",
		"escape":             "<Esc>",
		"leader find files":  "<leader> find files",
		"control r":          "Ctrl-r",
		"colon write":        ":w",
		"colon quit":         ":q",
		"Delete this line?!": "delete this line",
	}
	for input, want := range tests {
		if got := Normalize(input); got != want {
			t.Fatalf("Normalize(%q) = %q, want %q", input, got, want)
		}
	}
}
