// Copyright (C) 2026 Luís Couto
// SPDX-License-Identifier: AGPL-3.0-only

//go:build integration

// Package integration holds tests that call services outside the test
// process. They only build with the integration tag; run them with
// `mise run go:test:integration`, which starts Ollama and pulls the model.
package integration

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/couto/coven/internal/openai"
)

const defaultOllamaURL = "http://127.0.0.1:11434"

// TestModelStreamsHelloWorld checks that the test model streams an answer
// to a plain prompt through Ollama's OpenAI-compatible chat endpoint.
func TestModelStreamsHelloWorld(t *testing.T) {
	model := requireEnv(t, "COVEN_TEST_MODEL")
	baseURL := envOr("OLLAMA_BASE_URL", defaultOllamaURL) + "/v1"

	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()

	temperature, seed := 0.0, 1
	client := &openai.Client{BaseURL: baseURL}
	stream, err := client.StreamChat(ctx, openai.ChatRequest{
		Model: model,
		Messages: []openai.Message{
			{Role: "user", Content: "Reply with exactly two words: hello world"},
		},
		Temperature:     &temperature,
		Seed:            &seed,
		ReasoningEffort: "none",
	})
	if err != nil {
		t.Fatalf("chat with %s at %s (is Ollama running? try `mise run ollama:start`): %v", model, baseURL, err)
	}
	defer func() { _ = stream.Close() }()

	var reply strings.Builder
	pieces := 0
	for stream.Next() {
		reply.WriteString(stream.Text())
		pieces++
	}
	if err := stream.Err(); err != nil {
		t.Fatalf("stream from %s: %v", model, err)
	}

	const want = "hello world"
	if !strings.Contains(strings.ToLower(reply.String()), want) {
		t.Errorf("reply = %q, want it to contain %q", reply.String(), want)
	}
	if pieces < 2 {
		t.Errorf("reply arrived in %d piece(s), want it streamed in several", pieces)
	}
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
