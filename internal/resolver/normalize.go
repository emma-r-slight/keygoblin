package resolver

import (
	"regexp"
	"strings"
)

var replacements = []struct {
	from string
	to   string
}{
	{"young", "yank"},
	{"yanked", "yank"},
	{"paced", "paste"},
	{"visible mode", "visual mode"},
	{"escape", "<Esc>"},
	{"leader", "<leader>"},
	{"control r", "Ctrl-r"},
	{"control b", "Ctrl-b"},
	{"control f", "Ctrl-f"},
	{"colon write", ":w"},
	{"colon quit", ":q"},
}

var spaceRE = regexp.MustCompile(`\s+`)

func Normalize(input string) string {
	out := strings.TrimSpace(strings.ToLower(input))
	out = strings.Trim(out, ".?!")
	for _, replacement := range replacements {
		out = strings.ReplaceAll(out, replacement.from, replacement.to)
	}
	out = spaceRE.ReplaceAllString(out, " ")
	return strings.TrimSpace(out)
}

func searchKey(input string) string {
	input = Normalize(input)
	input = strings.NewReplacer(
		"<", "",
		">", "",
		":", "",
		"-", " ",
		"\"", "",
		"'", "",
	).Replace(input)
	input = spaceRE.ReplaceAllString(input, " ")
	return strings.TrimSpace(input)
}
