package transcribe

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type External struct {
	recordCommand     string
	transcribeCommand string
}

func NewExternal(recordCommand, transcribeCommand string) *External {
	return &External{recordCommand: recordCommand, transcribeCommand: transcribeCommand}
}

func (e *External) Listen(ctx context.Context) (string, error) {
	if e.recordCommand == "" || e.transcribeCommand == "" {
		return "", errors.New("voice is not configured; use / for text query or set record_command and transcribe_command")
	}
	dir, err := os.MkdirTemp("", "keygoblin-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(dir)
	audioPath := filepath.Join(dir, "query.wav")
	if err := run(ctx, withAudioPath(e.recordCommand, audioPath)); err != nil {
		return "", err
	}
	output, err := output(ctx, withAudioPath(e.transcribeCommand, audioPath))
	if err != nil {
		return "", err
	}
	transcript := strings.TrimSpace(output)
	if transcript == "" {
		return "", errors.New("no speech detected; try again or use / for text query")
	}
	return transcript, nil
}

func withAudioPath(command, audioPath string) string {
	if strings.Contains(command, "{audio}") {
		return strings.ReplaceAll(command, "{audio}", audioPath)
	}
	return command + " " + audioPath
}

func run(ctx context.Context, command string) error {
	cmd := exec.CommandContext(ctx, "/bin/sh", "-lc", command)
	cmd.Stdout = io.Discard
	cmd.Stderr = io.Discard
	return cmd.Run()
}

func output(ctx context.Context, command string) (string, error) {
	cmd := exec.CommandContext(ctx, "/bin/sh", "-lc", command)
	cmd.Stderr = io.Discard
	content, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return cleanTranscript(string(content)), nil
}

func cleanTranscript(output string) string {
	lines := strings.Split(output, "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimSpace(lines[i])
		if line == "" || isBackendLogLine(line) {
			continue
		}
		return line
	}
	return ""
}

func isBackendLogLine(line string) bool {
	lower := strings.ToLower(line)
	prefixes := []string{
		"ffmpeg version",
		"built with",
		"configuration:",
		"libav",
		"input #",
		"output #",
		"stream #",
		"size=",
		"whisper_",
		"main:",
		"system_info:",
		"ggml_",
	}
	for _, prefix := range prefixes {
		if strings.HasPrefix(lower, prefix) {
			return true
		}
	}
	return false
}
