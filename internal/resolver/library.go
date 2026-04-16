package resolver

import (
	"encoding/json"
	"os"
	"sort"
	"strings"
)

func LoadLibrary(path string) (CommandLibrary, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return CommandLibrary{}, err
	}
	var library CommandLibrary
	if err := json.Unmarshal(content, &library); err != nil {
		return CommandLibrary{}, err
	}
	return library, nil
}

func (l CommandLibrary) Match(input string) (Command, bool) {
	query := searchKey(input)
	if query == "" {
		return Command{}, false
	}

	type scored struct {
		command Command
		score   int
	}
	var matches []scored
	for _, command := range l.Commands {
		score := scoreCommand(query, command)
		if score > 0 {
			matches = append(matches, scored{command: command, score: score})
		}
	}
	sort.SliceStable(matches, func(i, j int) bool {
		return matches[i].score > matches[j].score
	})
	if len(matches) == 0 {
		return Command{}, false
	}
	return matches[0].command, matches[0].score >= 45
}

func (l CommandLibrary) Snippets(limit int) []Command {
	if limit <= 0 || limit > len(l.Commands) {
		limit = len(l.Commands)
	}
	return l.Commands[:limit]
}

func scoreCommand(query string, command Command) int {
	candidates := append([]string{command.Title, command.Keys, command.Category}, command.SpokenAliases...)
	candidates = append(candidates, command.Concepts...)
	best := 0
	for _, candidate := range candidates {
		key := searchKey(candidate)
		switch {
		case query == key:
			best = max(best, 100)
		case strings.Contains(key, query):
			best = max(best, 70)
		case strings.Contains(query, key) && len(key) > 2:
			best = max(best, 65)
		default:
			best = max(best, tokenScore(query, key))
		}
	}
	return best
}

func tokenScore(query, candidate string) int {
	queryTokens := strings.Fields(query)
	candidateTokens := strings.Fields(candidate)
	if len(queryTokens) == 0 || len(candidateTokens) == 0 {
		return 0
	}
	hits := 0
	for _, q := range queryTokens {
		for _, c := range candidateTokens {
			if q == c {
				hits++
				break
			}
		}
	}
	return hits * 100 / len(queryTokens)
}
