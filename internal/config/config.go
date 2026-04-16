package config

import (
	"bufio"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type Paths struct {
	ConfigDir  string
	ConfigFile string
	DataDir    string
}

type Config struct {
	DisplayTimeout    time.Duration
	AutoClose         bool
	RecordCommand     string
	TranscribeCommand string
	OpenAIModel       string
	OpenAIBaseURL     string
	AIEnabled         bool
	CommandLibrary    string
	AgentInstructions string
	LearningModel     string
	UserProfile       string
	DataDir           string
}

func DefaultPaths() (Paths, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return Paths{}, err
	}
	configDir := filepath.Join(home, ".config", "keygoblin")
	return Paths{
		ConfigDir:  configDir,
		ConfigFile: filepath.Join(configDir, "config.toml"),
		DataDir:    filepath.Join(home, ".local", "share", "keygoblin"),
	}, nil
}

func Defaults() Config {
	return Config{
		DisplayTimeout: 7 * time.Second,
		AutoClose:      true,
		OpenAIModel:    "gpt-4.1-mini",
		OpenAIBaseURL:  "https://api.openai.com/v1/chat/completions",
		AIEnabled:      true,
	}
}

func Load(path string) (Config, error) {
	cfg := Defaults()
	file, err := os.Open(path)
	if err != nil {
		return cfg, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "[") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.Trim(strings.TrimSpace(value), `"`)
		switch key {
		case "display_timeout_ms":
			if n, err := strconv.Atoi(value); err == nil {
				cfg.DisplayTimeout = time.Duration(n) * time.Millisecond
			}
		case "auto_close_after_result":
			cfg.AutoClose = value != "false"
		case "record_command":
			cfg.RecordCommand = value
		case "transcribe_command":
			cfg.TranscribeCommand = value
		case "openai_model":
			cfg.OpenAIModel = value
		case "openai_base_url":
			cfg.OpenAIBaseURL = value
		case "ai_enabled":
			cfg.AIEnabled = value != "false"
		case "command_library":
			cfg.CommandLibrary = expandHome(value)
		case "agent_instructions":
			cfg.AgentInstructions = expandHome(value)
		case "learning_model":
			cfg.LearningModel = expandHome(value)
		case "user_profile":
			cfg.UserProfile = expandHome(value)
		case "data_dir":
			cfg.DataDir = expandHome(value)
		}
	}
	return cfg, scanner.Err()
}

func (c *Config) ApplyPaths(paths Paths) {
	if c.CommandLibrary == "" {
		c.CommandLibrary = filepath.Join(paths.ConfigDir, "nvim_commands.json")
	}
	if c.AgentInstructions == "" {
		c.AgentInstructions = filepath.Join(paths.ConfigDir, "agent_instructions.md")
	}
	if c.LearningModel == "" {
		c.LearningModel = filepath.Join(paths.ConfigDir, "learning_model.json")
	}
	if c.UserProfile == "" {
		c.UserProfile = filepath.Join(paths.DataDir, "user_profile.json")
	}
	if c.DataDir == "" {
		c.DataDir = paths.DataDir
	}
}

func expandHome(path string) string {
	if path == "" || path[0] != '~' {
		return path
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return path
	}
	if path == "~" {
		return home
	}
	if strings.HasPrefix(path, "~/") {
		return filepath.Join(home, path[2:])
	}
	return path
}
