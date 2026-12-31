// Copyright (C) 2026 Luís Couto
// SPDX-License-Identifier: AGPL-3.0-only

// Package openai is a minimal client for the OpenAI chat completions API,
// which Ollama and other local model servers also implement.
package openai

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// maxLineSize is the longest server-sent event line a Stream accepts.
const maxLineSize = 1 << 20

// Message is one message in a chat.
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ChatRequest is a chat completion request. Pointer fields are optional and
// left out of the request when nil, so the server's defaults apply.
type ChatRequest struct {
	Model           string    `json:"model"`
	Messages        []Message `json:"messages"`
	Temperature     *float64  `json:"temperature,omitempty"`
	Seed            *int      `json:"seed,omitempty"`
	ReasoningEffort string    `json:"reasoning_effort,omitempty"`
}

// Client calls an OpenAI-compatible chat completions API.
type Client struct {
	// BaseURL is the API root, including the version path, such as
	// "http://127.0.0.1:11434/v1" for Ollama. It is required.
	BaseURL string
	// APIKey is sent as a bearer token when set. Ollama ignores it.
	APIKey string
	// HTTPClient sends the requests. When nil, http.DefaultClient is used.
	HTTPClient *http.Client
}

// StatusError reports a response whose HTTP status was not 200 OK.
type StatusError struct {
	StatusCode int
	// Body is the start of the response body, which usually explains the
	// error.
	Body string
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("unexpected status %d %s: %s", e.StatusCode, http.StatusText(e.StatusCode), e.Body)
}

// StreamChat sends req with streaming turned on and returns the stream of
// the reply. The caller must close the stream.
func (c *Client) StreamChat(ctx context.Context, req ChatRequest) (*Stream, error) {
	if c.BaseURL == "" {
		return nil, errors.New("openai: client has no base URL")
	}

	body, err := json.Marshal(struct {
		ChatRequest
		Stream bool `json:"stream"`
	}{req, true})
	if err != nil {
		return nil, fmt.Errorf("encode request: %w", err)
	}

	url := strings.TrimSuffix(c.BaseURL, "/") + "/chat/completions"
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "text/event-stream")
	if c.APIKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+c.APIKey)
	}

	httpClient := c.HTTPClient
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	resp, err := httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("send request: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		defer func() { _ = resp.Body.Close() }()
		detail, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return nil, &StatusError{StatusCode: resp.StatusCode, Body: string(bytes.TrimSpace(detail))}
	}

	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 0, 64*1024), maxLineSize)
	return &Stream{body: resp.Body, scanner: scanner}, nil
}

// Stream reads the text of a streamed chat completion, one piece at a time:
//
//	for stream.Next() {
//		fmt.Print(stream.Text())
//	}
//	if err := stream.Err(); err != nil {
//		// handle the error
//	}
type Stream struct {
	body    io.ReadCloser
	scanner *bufio.Scanner
	text    string
	err     error
	done    bool
}

// chunk is one server-sent event of a streamed completion.
type chunk struct {
	Choices []struct {
		Delta struct {
			Content string `json:"content"`
		} `json:"delta"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

// Next advances to the next piece of text. It returns false when the reply
// is complete or an error occurred; Err tells the two apart.
func (s *Stream) Next() bool {
	if s.done || s.err != nil {
		return false
	}
	// OpenAI-compatible servers send one "data:" line per event, separated
	// by blank lines, and end the stream with "data: [DONE]".
	for s.scanner.Scan() {
		data, ok := strings.CutPrefix(s.scanner.Text(), "data:")
		if !ok {
			continue
		}
		data = strings.TrimSpace(data)
		if data == "[DONE]" {
			s.done = true
			return false
		}

		var c chunk
		if err := json.Unmarshal([]byte(data), &c); err != nil {
			s.err = fmt.Errorf("decode event: %w", err)
			return false
		}
		if c.Error != nil {
			s.err = fmt.Errorf("server error: %s", c.Error.Message)
			return false
		}
		// The first event often carries only the role, and the last only the
		// finish reason.
		if len(c.Choices) == 0 || c.Choices[0].Delta.Content == "" {
			continue
		}
		s.text = c.Choices[0].Delta.Content
		return true
	}

	if err := s.scanner.Err(); err != nil {
		s.err = fmt.Errorf("read stream: %w", err)
	} else {
		s.err = errors.New("stream ended before [DONE]")
	}
	return false
}

// Text returns the piece of text that the last call to Next read.
func (s *Stream) Text() string {
	return s.text
}

// Err returns the error that stopped the stream, or nil if the reply was
// complete.
func (s *Stream) Err() error {
	return s.err
}

// Close releases the connection. It is safe to call before the stream ends.
func (s *Stream) Close() error {
	return s.body.Close()
}
