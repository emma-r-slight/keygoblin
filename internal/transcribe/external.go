package transcribe

import (
	"context"
	"errors"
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
	return strings.TrimSpace(output), nil
}

func withAudioPath(command, audioPath string) string {
	if strings.Contains(command, "{audio}") {
		return strings.ReplaceAll(command, "{audio}", audioPath)
	}
	return command + " " + audioPath
}

func run(ctx context.Context, command string) error {
	cmd := exec.CommandContext(ctx, "/bin/sh", "-lc", command)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func output(ctx context.Context, command string) (string, error) {
	cmd := exec.CommandContext(ctx, "/bin/sh", "-lc", command)
	content, err := cmd.Output()
	return string(content), err
}
