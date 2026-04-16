package app

import (
	"context"
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"keygoblin/internal/config"
	"keygoblin/internal/defaults"
	"keygoblin/internal/resolver"
	"keygoblin/internal/state"
	"keygoblin/internal/transcribe"
	"keygoblin/internal/ui"
)

func Run(args []string) error {
	paths, err := config.DefaultPaths()
	if err != nil {
		return err
	}
	if err := defaults.Ensure(paths.ConfigDir); err != nil {
		return fmt.Errorf("setup defaults: %w", err)
	}

	cfg, err := config.Load(paths.ConfigFile)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	cfg.ApplyPaths(paths)

	store, err := state.NewStore(cfg.DataDir)
	if err != nil {
		return fmt.Errorf("open state: %w", err)
	}

	library, err := resolver.LoadLibrary(cfg.CommandLibrary)
	if err != nil {
		return fmt.Errorf("load command library: %w", err)
	}

	agentInstructions, _ := defaults.ReadTextFile(cfg.AgentInstructions)
	learningProfile, _ := defaults.ReadTextFile(cfg.UserProfile)

	res := resolver.New(resolver.Options{
		Library:           library,
		AIClient:          resolver.NewOpenAIClient(cfg.OpenAIBaseURL, cfg.OpenAIModel),
		AIEnabled:         cfg.AIEnabled,
		AgentInstructions: agentInstructions,
		LearningProfile:   learningProfile,
		Store:             store,
	})

	if len(args) > 0 && args[0] == "--query" {
		query := strings.TrimSpace(strings.Join(args[1:], " "))
		if query == "" {
			return fmt.Errorf("usage: keygoblin --query <neovim task>")
		}
		result, err := res.Resolve(context.Background(), query)
		if err != nil {
			return err
		}
		fmt.Println(result.Display)
		if result.Keys != "" && !strings.Contains(result.Display, result.Keys) {
			fmt.Println(result.Keys)
		}
		if result.Explanation != "" {
			fmt.Println(result.Explanation)
		}
		return nil
	}

	model := ui.New(ui.Options{
		Resolver:       res,
		Transcriber:    transcribe.NewExternal(cfg.RecordCommand, cfg.TranscribeCommand),
		Store:          store,
		DisplayTimeout: cfg.DisplayTimeout,
		AutoClose:      cfg.AutoClose,
	})

	_, err = tea.NewProgram(model, tea.WithAltScreen()).Run()
	return err
}
