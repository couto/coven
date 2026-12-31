// Copyright (C) 2026 Luís Couto
// SPDX-License-Identifier: AGPL-3.0-only

package openai_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/couto/coven/internal/openai"
)

// sse joins events into a server-sent event body.
func sse(events ...string) string {
	var b strings.Builder
	for _, e := range events {
		fmt.Fprintf(&b, "data: %s\n\n", e)
	}
	return b.String()
}

// delta is one streamed chunk that carries text.
func delta(text string) string {
	return fmt.Sprintf(`{"choices":[{"index":0,"delta":{"content":%q}}]}`, text)
}

func TestStreamChat(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		want    string
		wantErr string
	}{
		{
			name: "joins text pieces",
			body: sse(
				`{"choices":[{"index":0,"delta":{"role":"assistant"}}]}`,
				delta("Hel"),
				delta("lo"),
				`{"choices":[{"index":0,"delta":{},"finish_reason":"stop"}]}`,
				"[DONE]",
			),
			want: "Hello",
		},
		{
			name: "ignores comments and other fields",
			body: ": keep-alive\n\nevent: message\n" + sse(delta("hi"), "[DONE]"),
			want: "hi",
		},
		{
			name:    "reports a stream cut short",
			body:    sse(delta("Hel")),
			want:    "Hel",
			wantErr: "stream ended before [DONE]",
		},
		{
			name:    "reports a malformed event",
			body:    sse(delta("Hel"), "{not json"),
			want:    "Hel",
			wantErr: "decode event",
		},
		{
			name:    "reports an error event",
			body:    sse(`{"error":{"message":"model unloaded"}}`),
			wantErr: "server error: model unloaded",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "text/event-stream")
				_, _ = w.Write([]byte(tt.body))
			}))
			t.Cleanup(srv.Close)

			client := &openai.Client{BaseURL: srv.URL + "/v1"}
			stream, err := client.StreamChat(t.Context(), openai.ChatRequest{Model: "m"})
			if err != nil {
				t.Fatalf("StreamChat() error = %v", err)
			}
			t.Cleanup(func() { _ = stream.Close() })

			var got strings.Builder
			for stream.Next() {
				got.WriteString(stream.Text())
			}
			if got.String() != tt.want {
				t.Errorf("streamed text = %q, want %q", got.String(), tt.want)
			}

			err = stream.Err()
			switch {
			case tt.wantErr == "" && err != nil:
				t.Errorf("Err() = %v, want nil", err)
			case tt.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tt.wantErr)):
				t.Errorf("Err() = %v, want it to contain %q", err, tt.wantErr)
			}
		})
	}
}

func TestStreamChatSendsRequest(t *testing.T) {
	type sentRequest struct {
		Model       string           `json:"model"`
		Messages    []openai.Message `json:"messages"`
		Stream      bool             `json:"stream"`
		Temperature *float64         `json:"temperature"`
	}

	var (
		got     sentRequest
		path    string
		method  string
		authHdr string
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method, path, authHdr = r.Method, r.URL.Path, r.Header.Get("Authorization")
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Errorf("decode request body: %v", err)
		}
		_, _ = w.Write([]byte(sse("[DONE]")))
	}))
	t.Cleanup(srv.Close)

	client := &openai.Client{BaseURL: srv.URL + "/v1/", APIKey: "secret"}
	messages := []openai.Message{{Role: "user", Content: "hello"}}
	stream, err := client.StreamChat(t.Context(), openai.ChatRequest{Model: "m", Messages: messages})
	if err != nil {
		t.Fatalf("StreamChat() error = %v", err)
	}
	for stream.Next() {
	}
	_ = stream.Close()

	if method != http.MethodPost || path != "/v1/chat/completions" {
		t.Errorf("request = %s %s, want POST /v1/chat/completions", method, path)
	}
	if authHdr != "Bearer secret" {
		t.Errorf("Authorization = %q, want %q", authHdr, "Bearer secret")
	}
	if !got.Stream {
		t.Error("request did not set stream to true")
	}
	if got.Model != "m" || len(got.Messages) != 1 || got.Messages[0] != messages[0] {
		t.Errorf("request model and messages = %q %v, want %q %v", got.Model, got.Messages, "m", messages)
	}
	if got.Temperature != nil {
		t.Errorf("temperature = %v, want it left out", *got.Temperature)
	}
}

func TestStreamChatStatusError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, `{"error":"model not found"}`, http.StatusNotFound)
	}))
	t.Cleanup(srv.Close)

	client := &openai.Client{BaseURL: srv.URL}
	_, err := client.StreamChat(t.Context(), openai.ChatRequest{Model: "missing"})

	var statusErr *openai.StatusError
	if !errors.As(err, &statusErr) {
		t.Fatalf("StreamChat() error = %v, want a *StatusError", err)
	}
	if statusErr.StatusCode != http.StatusNotFound || !strings.Contains(statusErr.Body, "model not found") {
		t.Errorf("StatusError = %d %q, want 404 with the body", statusErr.StatusCode, statusErr.Body)
	}
}

func TestStreamChatNeedsBaseURL(t *testing.T) {
	var client openai.Client
	if _, err := client.StreamChat(t.Context(), openai.ChatRequest{Model: "m"}); err == nil {
		t.Error("StreamChat() with no base URL succeeded, want an error")
	}
}
