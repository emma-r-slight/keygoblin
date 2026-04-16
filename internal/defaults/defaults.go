package defaults

import (
	"embed"
	"os"
	"path/filepath"
)

//go:embed files/*
var files embed.FS

var defaultFiles = []string{
	"config.toml",
	"agent_instructions.md",
	"nvim_commands.json",
	"learning_model.json",
	"tmux.conf",
	"nvim.lua",
}

func Ensure(configDir string) error {
	if err := os.MkdirAll(configDir, 0o755); err != nil {
		return err
	}
	for _, name := range defaultFiles {
		target := filepath.Join(configDir, name)
		if _, err := os.Stat(target); err == nil {
			continue
		}
		content, err := files.ReadFile(filepath.Join("files", name))
		if err != nil {
			return err
		}
		if err := os.WriteFile(target, content, 0o644); err != nil {
			return err
		}
	}
	return nil
}

func ReadTextFile(path string) (string, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(content), nil
}
