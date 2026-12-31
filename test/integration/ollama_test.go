// Copyright (C) 2026 Luís Couto
// SPDX-License-Identifier: AGPL-3.0-only

//go:build integration

// Package integration holds tests that call services outside the test
// process. They only build with the integration tag; run them with
// `mise run go:test:integration`, which starts Ollama and pulls the model.
package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

const defaultOllamaURL = "http://127.0.0.1:11434"

// TestModelSaysHelloWorld checks that the test model answers a plain prompt
// through Ollama's OpenAI-compatible chat endpoint.
func TestModelSaysHelloWorld(t *testing.T) {
	model := requireEnv(t, "COVEN_TEST_MODEL")
	baseURL := envOr("OLLAMA_BASE_URL", defaultOllamaURL)

	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()

	reply, err := chat(ctx, baseURL, chatRequest{
		Model: model,
		Messages: []chatMessage{
			{Role: "user", Content: "Reply with exactly two words: hello world"},
		},
		Temperature:     0,
		Seed:            1,
		ReasoningEffort: "none",
	})
	if err != nil {
		t.Fatalf("chat with %s at %s: %v", model, baseURL, err)
	}

	const want = "hello world"
	if !strings.Contains(strings.ToLower(reply), want) {
		t.Errorf("reply = %q, want it to contain %q", reply, want)
	}
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatRequest struct {
	Model           string        `json:"model"`
	Messages        []chatMessage `json:"messages"`
	Temperature     float64       `json:"temperature"`
	Seed            int           `json:"seed"`
	ReasoningEffort string        `json:"reasoning_effort"`
}

type chatResponse struct {
	Choices []struct {
		Message chatMessage `json:"message"`
	} `json:"choices"`
}

// chat sends a non-streaming chat completion and returns the first choice's
// text.
func chat(ctx context.Context, baseURL string, req chatRequest) (string, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return "", fmt.Errorf("encode request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/v1/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("build request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(httpReq)
	if err != nil {
		return "", fmt.Errorf("send request (is Ollama running? try `mise run ollama:start`): %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		detail, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return "", fmt.Errorf("unexpected status %s: %s", resp.Status, bytes.TrimSpace(detail))
	}

	var decoded chatResponse
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		return "", fmt.Errorf("decode response: %w", err)
	}
	if len(decoded.Choices) == 0 {
		return "", fmt.Errorf("response has no choices")
	}
	return decoded.Choices[0].Message.Content, nil
}

func requireEnv(t *testing.T, key string) string {
	t.Helper()
	value, ok := os.LookupEnv(key)
	if !ok || value == "" {
		t.Fatalf("%s is not set; run the tests with `mise run go:test:integration`, which sets it from mise.toml", key)
	}
	return value
}

func envOr(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		return value
	}
	return fallback
}
