// Copyright (C) 2026 Luís Couto
// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// fakeServer streams "Hello" as two pieces and records the requested model.
func fakeServer(t *testing.T, gotModel *string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Model string `json:"model"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Errorf("decode request: %v", err)
		}
		*gotModel = req.Model
		_, _ = w.Write([]byte("data: {\"choices\":[{\"delta\":{\"content\":\"Hel\"}}]}\n\n" +
			"data: {\"choices\":[{\"delta\":{\"content\":\"lo\"}}]}\n\n" +
			"data: [DONE]\n\n"))
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestRun(t *testing.T) {
	var gotModel string
	srv := fakeServer(t, &gotModel)

	tests := []struct {
		name      string
		args      []string
		env       map[string]string
		wantModel string
	}{
		{
			name:      "flags",
			args:      []string{"-base-url", srv.URL + "/v1", "-model", "flag-model", "say", "hello"},
			wantModel: "flag-model",
		},
		{
			name:      "environment",
			args:      []string{"hello"},
			env:       map[string]string{"OPENAI_BASE_URL": srv.URL + "/v1", "COVEN_TEST_MODEL": "env-model"},
			wantModel: "env-model",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr strings.Builder
			getenv := func(key string) string { return tt.env[key] }

			if err := run(t.Context(), tt.args, getenv, &stdout, &stderr); err != nil {
				t.Fatalf("run() error = %v, stderr = %q", err, stderr.String())
			}
			if stdout.String() != "Hello\n" {
				t.Errorf("stdout = %q, want %q", stdout.String(), "Hello\n")
			}
			if gotModel != tt.wantModel {
				t.Errorf("requested model = %q, want %q", gotModel, tt.wantModel)
			}
		})
	}
}

func TestRunErrors(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		wantErr error
		wantMsg string
	}{
		{name: "no prompt", args: []string{"-model", "m"}, wantErr: errUsage},
		{name: "unknown flag", args: []string{"-nope", "hi"}, wantErr: errUsage},
		{name: "no model", args: []string{"hi"}, wantMsg: "no model"},
		{name: "server down", args: []string{"-base-url", "http://127.0.0.1:1/v1", "-model", "m", "hi"}, wantMsg: "chat with m"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr strings.Builder
			err := run(t.Context(), tt.args, func(string) string { return "" }, &stdout, &stderr)

			switch {
			case err == nil:
				t.Fatal("run() succeeded, want an error")
			case tt.wantErr != nil && !errors.Is(err, tt.wantErr):
				t.Errorf("run() error = %v, want %v", err, tt.wantErr)
			case tt.wantMsg != "" && !strings.Contains(err.Error(), tt.wantMsg):
				t.Errorf("run() error = %v, want it to contain %q", err, tt.wantMsg)
			}
		})
	}
}
