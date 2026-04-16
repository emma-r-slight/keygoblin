package resolver

import (
	"context"
	"errors"
	"os"
	"testing"
)

func TestOpenAIClientNotConfigured(t *testing.T) {
	old := os.Getenv("OPENAI_API_KEY")
	t.Setenv("OPENAI_API_KEY", "")
	defer os.Setenv("OPENAI_API_KEY", old)

	_, err := NewOpenAIClient("http://127.0.0.1", "test").Resolve(context.Background(), Prompt{})
	if !errors.Is(err, ErrAINotConfigured) {
		t.Fatalf("err = %v, want ErrAINotConfigured", err)
	}
}
