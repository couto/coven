// Copyright (C) 2026 Luís Couto
// SPDX-License-Identifier: AGPL-3.0-only

// Probe sends one prompt to an OpenAI-compatible chat API and prints the
// reply as it streams in. It is the Stage 0 check from ROADMAP.md that the
// model server is reachable.
//
// Usage:
//
//	go run ./cmd/probe [-base-url URL] [-model NAME] PROMPT...
//
// By default it talks to Ollama at http://127.0.0.1:11434/v1 and uses the
// model named by COVEN_TEST_MODEL, which mise sets from mise.toml.
// OPENAI_BASE_URL and OPENAI_API_KEY point it at another server.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"

	"github.com/couto/coven/internal/openai"
)

const defaultBaseURL = "http://127.0.0.1:11434/v1"

// errUsage reports a command line that run can't use; flag has already
// printed why.
var errUsage = errors.New("usage error")

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	err := run(ctx, os.Args[1:], os.Getenv, os.Stdout, os.Stderr)
	// Not deferred: os.Exit below skips deferred calls.
	stop()

	switch {
	case errors.Is(err, errUsage):
		os.Exit(2)
	case err != nil:
		fmt.Fprintln(os.Stderr, "probe:", err)
		os.Exit(1)
	}
}

// run is main without the process: it takes the arguments, environment and
// output streams as parameters so tests can call it.
func run(ctx context.Context, args []string, getenv func(string) string, stdout, stderr io.Writer) error {
	flags := flag.NewFlagSet("probe", flag.ContinueOnError)
	flags.SetOutput(stderr)
	baseURL := flags.String("base-url", envOr(getenv, "OPENAI_BASE_URL", defaultBaseURL), "chat API root, including /v1")
	model := flags.String("model", getenv("COVEN_TEST_MODEL"), "model name")
	flags.Usage = func() {
		// Like flag's own usage output, a failed write to stderr is ignored.
		_, _ = fmt.Fprintln(flags.Output(), "usage: probe [-base-url URL] [-model NAME] PROMPT...")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		return errUsage
	}

	prompt := strings.Join(flags.Args(), " ")
	if prompt == "" {
		flags.Usage()
		return errUsage
	}
	if *model == "" {
		return errors.New("no model: pass -model or set COVEN_TEST_MODEL")
	}

	client := &openai.Client{BaseURL: *baseURL, APIKey: getenv("OPENAI_API_KEY")}
	stream, err := client.StreamChat(ctx, openai.ChatRequest{
		Model:    *model,
		Messages: []openai.Message{{Role: "user", Content: prompt}},
	})
	if err != nil {
		return fmt.Errorf("chat with %s at %s: %w", *model, *baseURL, err)
	}
	defer func() { _ = stream.Close() }()

	for stream.Next() {
		if _, err := io.WriteString(stdout, stream.Text()); err != nil {
			return fmt.Errorf("write reply: %w", err)
		}
	}
	if err := stream.Err(); err != nil {
		return fmt.Errorf("read reply: %w", err)
	}
	_, err = fmt.Fprintln(stdout)
	return err
}

// envOr returns the value of the environment variable key, or fallback when
// it is unset or empty.
func envOr(getenv func(string) string, key, fallback string) string {
	if v := getenv(key); v != "" {
		return v
	}
	return fallback
}
