package resolver

import (
	"context"
	"errors"
	"strings"

	"keygoblin/internal/state"
)

type AIClient interface {
	Resolve(ctx context.Context, prompt Prompt) (Result, error)
}

type Prompt struct {
	Transcript        string
	Normalized        string
	AgentInstructions string
	LearningProfile   string
	CommandSnippets   []Command
}

type Options struct {
	Library           CommandLibrary
	AIClient          AIClient
	AIEnabled         bool
	AgentInstructions string
	LearningProfile   string
	Store             *state.Store
}

type Resolver struct {
	options Options
}

func New(options Options) *Resolver {
	return &Resolver{options: options}
}

func (r *Resolver) Resolve(ctx context.Context, transcript string) (Result, error) {
	normalized := Normalize(transcript)
	if normalized == "" {
		return unknown("I could not hear a command."), nil
	}

	if isCloseCommand(normalized) {
		return Result{Type: "close", Title: "Close", Display: "Closing"}, nil
	}
	if isRepeatCommand(normalized) {
		if r.options.Store == nil {
			return unknown("No previous command is stored."), nil
		}
		stored, err := r.options.Store.LoadLastResult()
		if err != nil {
			return unknown("No previous command is stored."), nil
		}
		result := Result{
			Type:         stored.Type,
			Title:        stored.Title,
			Mode:         stored.Mode,
			Keys:         stored.Keys,
			Display:      stored.Display,
			Explanation:  stored.Explanation,
			Alternatives: stored.Alternatives,
			Danger:       stored.Danger,
			Help:         stored.Help,
		}
		result.Type = "repeat"
		return result, nil
	}
	if isClearCommand(normalized) {
		return Result{Type: "clear", Title: "Clear", Display: "Ready"}, nil
	}
	if destructiveAmbiguous(normalized) {
		return Result{
			Type:        "clarification",
			Title:       "Clarify delete target",
			Mode:        "any",
			Display:     "Delete what: current line, word, selection, to end, or whole file?",
			Explanation: "The delete target is unclear.",
			Danger:      "caution",
			Help:        ":help deleting",
		}, nil
	}

	if command, ok := r.options.Library.Match(normalized); ok {
		result := ResultFromCommand(command)
		r.persist(transcript, normalized, result, command)
		return result, nil
	}

	if !r.options.AIEnabled || r.options.AIClient == nil {
		return unknown("No local command matched, and AI fallback is disabled."), nil
	}

	result, err := r.options.AIClient.Resolve(ctx, Prompt{
		Transcript:        transcript,
		Normalized:        normalized,
		AgentInstructions: r.options.AgentInstructions,
		LearningProfile:   r.options.LearningProfile,
		CommandSnippets:   r.options.Library.Snippets(16),
	})
	if err != nil {
		if errors.Is(err, ErrAINotConfigured) {
			return unknown("AI fallback is not configured. Set OPENAI_API_KEY or use a local command."), nil
		}
		return unknown("AI fallback failed: " + err.Error()), nil
	}
	if result.Type == "" {
		result.Type = "command"
	}
	r.persist(transcript, normalized, result, Command{})
	return result, nil
}

func (r *Resolver) persist(transcript, normalized string, result Result, command Command) {
	if r.options.Store == nil || result.Type == "clarification" || result.Type == "unknown" {
		return
	}
	_ = r.options.Store.SaveLastResult(result)
	_ = r.options.Store.AppendHistory(state.Event{
		Spoken:     transcript,
		Normalized: normalized,
		MatchedID:  command.ID,
		Category:   command.Category,
		Keys:       result.Keys,
		Outcome:    result.Type,
		Concepts:   command.Concepts,
	})
	_ = r.options.Store.UpdateProfile(command.Concepts)
}

func unknown(message string) Result {
	return Result{
		Type:        "unknown",
		Title:       "Unknown command",
		Display:     message,
		Explanation: message,
		Danger:      "safe",
	}
}

func isRepeatCommand(input string) bool {
	return input == "repeat" || input == "again" || input == "show that again" || input == "last command"
}

func isClearCommand(input string) bool {
	return input == "clear" || input == "cancel"
}

func isCloseCommand(input string) bool {
	return input == "done" || input == "close" || input == "quit helper"
}

func destructiveAmbiguous(input string) bool {
	return strings.Contains(input, "delete everything") ||
		strings.Contains(input, "remove everything") ||
		strings.Contains(input, "delete all") ||
		strings.Contains(input, "replace all")
}
