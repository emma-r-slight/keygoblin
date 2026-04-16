package resolver

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
)

var ErrAINotConfigured = errors.New("ai not configured")

type OpenAIClient struct {
	baseURL string
	model   string
	client  *http.Client
}

func NewOpenAIClient(baseURL, model string) *OpenAIClient {
	return &OpenAIClient{
		baseURL: baseURL,
		model:   model,
		client:  &http.Client{Timeout: 20 * time.Second},
	}
}

func (c *OpenAIClient) Resolve(ctx context.Context, prompt Prompt) (Result, error) {
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		return Result{}, ErrAINotConfigured
	}
	body := chatRequest{
		Model: c.model,
		Messages: []chatMessage{
			{Role: "system", Content: prompt.AgentInstructions},
			{Role: "user", Content: buildPrompt(prompt)},
		},
		Temperature: 0.1,
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return Result{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL, bytes.NewReader(payload))
	if err != nil {
		return Result{}, err
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return Result{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return Result{}, fmt.Errorf("openai status %s", resp.Status)
	}
	var decoded chatResponse
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		return Result{}, err
	}
	if len(decoded.Choices) == 0 {
		return Result{}, errors.New("empty AI response")
	}
	content := strings.TrimSpace(decoded.Choices[0].Message.Content)
	content = strings.TrimPrefix(content, "```json")
	content = strings.TrimPrefix(content, "```")
	content = strings.TrimSuffix(content, "```")
	var result Result
	if err := json.Unmarshal([]byte(strings.TrimSpace(content)), &result); err != nil {
		return Result{}, fmt.Errorf("invalid AI JSON: %w", err)
	}
	if result.Display == "" && result.Title != "" {
		result.Display = result.Title
		if result.Keys != "" {
			result.Display += "\n" + result.Keys
		}
	}
	return result, nil
}

func buildPrompt(prompt Prompt) string {
	snippets, _ := json.MarshalIndent(prompt.CommandSnippets, "", "  ")
	return fmt.Sprintf(`Transcript: %q
Normalized transcript: %q

Learning profile:
%s

Relevant local commands:
%s

Return only the JSON object.`, prompt.Transcript, prompt.Normalized, prompt.LearningProfile, snippets)
}

type chatRequest struct {
	Model       string        `json:"model"`
	Messages    []chatMessage `json:"messages"`
	Temperature float64       `json:"temperature"`
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatResponse struct {
	Choices []struct {
		Message chatMessage `json:"message"`
	} `json:"choices"`
}
