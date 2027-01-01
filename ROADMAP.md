# Coven — Roadmap to a Coding-Agent Harness

**Goal:** learn how AI coding harnesses work by building a small one from
scratch in Go (`coven`), using OpenCode V2 as the reference architecture we
study along the way.

Go is already pinned in `mise.toml` (1.27.5), needs no new toolchain, and is a
good fit for a streaming loop with timeouts and subprocesses. OpenCode itself
is mostly TypeScript/Bun with some Rust — we study its *design*, not its
syntax.

**North-star demo (end of Stage 6):**

```sh
coven "Find where request timeouts are configured, change the default to 30s, and run the relevant tests"
```

It streams output, calls `grep`/`read`/`edit`/`shell`, asks before running
commands, recovers from a failed edit, compacts when context fills, and
resumes after a crash.

---

## Ground rules

1. **Every stage ends with something runnable.** No stage is "just
   refactoring".
2. **Log everything from Stage 1.** One JSONL file per run with the exact
   request/response/tool events. It is your debugger.
3. **No abstractions early.** One provider, one model, one UI until Stage 6.
   Abstract only after the third duplication.
4. **The model is untrusted.** Every filesystem or shell action goes through
   path checks and permissions.
5. **Behavior lives in prompts, tools stay primitive.** If you're adding a
   tool per feature, stop and fix the prompt instead.
6. **Study OpenCode just-in-time.** Read the docs/source for the stage you're
   on, not the whole repo.

---

## Where coven keeps files

coven follows the [XDG Base Directory
Specification](https://specifications.freedesktop.org/basedir-spec/latest/)
on every platform, macOS included. Each base directory comes from its
environment variable when that is set to an absolute path; otherwise it uses
the default under `$HOME`. A relative value is ignored, as the specification
requires.

| Kind | Variable | Default | Holds | From stage |
|---|---|---|---|---|
| Config | `XDG_CONFIG_HOME` | `~/.config/coven` | User settings, global instructions, default permissions | 4–5 |
| State | `XDG_STATE_HOME` | `~/.local/state/coven` | Traces, sessions, saved tool output, undo history | 1 |
| Data | `XDG_DATA_HOME` | `~/.local/share/coven` | Skills, commands and agents the user installs | 7 |
| Cache | `XDG_CACHE_HOME` | `~/.cache/coven` | Files coven can download or rebuild at any time | as needed |

- **Traces** go in `<state>/traces/<project>/<timestamp>.jsonl`, one file
  per run. `<project>` is derived from the absolute path of the repository
  coven runs in, so runs in different projects stay apart.
- **Permissions:** traces and sessions record file contents and command
  output, which can include secrets. coven creates its directories with mode
  `0700` and its files with `0600`.
- **Project settings** that belong in version control (instructions and
  permission rules for one repository) live in `.coven/` at the repository
  root. coven never writes traces or other run output there.
- Go's `os.UserConfigDir` and `os.UserCacheDir` return `~/Library/...` on
  macOS and have no equivalent for state or data, so coven resolves these
  paths itself.

---

## Track A — Build stages

| Stage | Theme | Est. | Output |
|---|---|---|---|
| 0 | Setup | 1h | Go module, local model, `coven-scratch` repo |
| 1 | Raw model call | 0.5–1d | `probe` streams text + parses one tool call |
| 2 | Minimal loop | 1–2d | `coven` with `read_file`, `write_file`, `shell` |
| 3 | Real tools | 2–3d | `edit`, `glob`, `grep`, robust `shell` |
| 4 | Safety | 2–3d | Permissions, approvals, plan mode, cancellation |
| 5 | Context | 3–5d | Instructions, token budget, compaction, undo |
| 6 | Sessions & UI | 3–5d | Event stream, persistence, resume, minimal TUI |
| 7 | Agents & extensibility | 1w+ | Subagents, skills/commands, MCP, hooks |
| 8 | Stretch / capstone | — | Code Mode, worktrees, LSP, eval suite |

### Stage 0 — Setup (≤ 1 hour)

**Build**

- `git init` if desired; Go module (`go mod init ...`); directories `cmd/`,
  `internal/`.
- Pick **one** provider. **Decided: the OpenAI chat completions API**,
  served locally by Ollama (`mise run ollama:start`, model
  `COVEN_TEST_MODEL` in `mise.toml`), so no API key is needed. Local
  servers such as Ollama implement this API, and a hosted OpenAI-compatible
  provider works by changing the base URL and setting `OPENAI_API_KEY`.
  Anthropic's Messages API comes after Stage 6 (ground rule 3: one
  provider until then). Never commit or paste keys into chat.
- Create a git repo for testing the harness on toy tasks. **Done:**
  `coven-scratch`, a separate local repository next to `coven` (no remote)
  with a small Go package and its test, so coven's mistakes never touch
  its own code.
- Decide the trace log location. **Decided:** XDG state directory; see
  [Where coven keeps files](#where-coven-keeps-files).

**Done when:** `go run ./cmd/probe "hello"` gets a streaming reply.

**OpenCode reading:** `docs/build/ai`, `packages/ai` README.

### Stage 1 — Raw model call (0.5–1 day)

**Build**

- HTTP client with streaming (SSE), retries for 429/5xx, token usage reporting.
- Tool schema in the request; parse tool-call name, arguments, and call ID
  from the response.
- Normalize provider events into your own types (`text-delta`, `tool-call`,
  `finish`, `usage`).

**Done when:** the probe streams text, and given one toy tool
(`get_weather`) correctly extracts the call name/args/ID.

**Concepts:** message roles, pairing each tool call with its result (in the
OpenAI API: `tool_calls` on the assistant message, answered by `role: tool`
messages with the same `tool_call_id`), finish reasons, streaming event
shapes.

**OpenCode reading:** `@opencode/ai` (`ai.stream`, `ai.loop`),
`packages/ai-rs` (kept in sync with `packages/ai`).

### Stage 2 — Minimal agent loop (1–2 days)

**Build**

- `coven "<prompt>"` single-shot mode with a loop: call model → execute tool
  calls → append results → repeat.
- Tools: `read_file`, `write_file`, `shell` (2-minute timeout, output cap).
- System prompt in a text file. Max steps (~20). Tool errors returned as text
  results, never crashing.
- JSONL trace of every model call and tool result.

**Done when:** `coven "create hello.txt with 'hi' and print it"` works
end-to-end; a plain-text reply ends the loop; the step cap stops runaway
loops.

**OpenCode reading:** `docs/tools`; tool definitions and the session/agent
loop in `packages/core`.

### Stage 3 — Real editing & search tools (2–3 days)

**Build**

- `edit`: replaces `old_string` with `new_string`; must match exactly once;
  on failure return match count + nearby lines.
- `glob`, `grep` (shell out to `rg`), file line-numbered reads with
  offset/limit.
- `shell`: `workdir` parameter, timeout, truncated output with full output
  saved to a file.
- Prompt guidance: prefer `grep`/`read` over shell; read before editing;
  don't guess paths.

**Done when:** `coven` implements a small feature + test in `coven-scratch`
and runs the tests itself; a bad edit produces an error the model can recover
from.

**OpenCode reading:** tool implementations and schemas in `packages/core`
(`read`, `edit`, `glob`, `grep`, `shell`); truncation/managed output.

### Stage 4 — Safety & permissions (2–3 days)

**Build**

- Resolve paths against the workspace root; deny reads/writes outside it.
- Permission rules: `{action, resource, effect: allow|ask|deny}`, wildcards,
  last matching rule wins.
- Interactive approval prompt + "always allow" for the session; read-only
  `--plan` mode.
- `Ctrl+C` cancellation that aborts the current call/tool and leaves the
  session intact.
- Simple scanner for dangerous shell commands (`rm -rf /`, `git push`, etc.).

**Done when:** writes outside the workspace are denied; `shell` asks before
running; a denied command is reported back to the model as a tool result;
cancel works mid-tool.

**OpenCode reading:** `docs/permissions`, `docs/agents`; permission evaluation
path and the built-in `plan` agent.

### Stage 5 — Context engineering (3–5 days)

**Build**

- Load `AGENTS.md` walking from filesystem root to cwd; include in system
  prompt.
- Token estimation; cap tool output size; track usage per turn and total cost.
- Compaction: when over ~75% of the window, summarize older messages via a
  hidden model call, keep system prompt + recent turns.
- Snapshots/undo: checkpoint workspace state before a run (git stash/branch
  or file backups) and a way to restore.

**Done when:** a deliberately long session triggers compaction and keeps
working; a run can be undone after edits; `coven` shows token usage.

**OpenCode reading:** `docs/instructions`, `docs/compaction`, `docs/snapshots`;
hidden `compaction` / `title` / `summary` agents; context assembly in
`packages/core`.

### Stage 6 — Sessions, events & interface (3–5 days)

**Build**

- Refactor core to emit events (`text-delta`, `tool-start`, `tool-result`,
  `permission-request`, `turn-end`).
- Persist sessions (SQLite or JSONL); `--resume`, list, fork.
- Minimal TUI (Bubble Tea) or a polished REPL rendering streaming text, tool
  calls, diffs.
- Optional: expose an HTTP API so other clients can attach.

**Done when:** kill the process mid-run and `coven --resume` continues the
session; UI stays responsive while a tool runs; diffs render readably.

**OpenCode reading:** `CONTRIBUTING.md` package map; `packages/schema`,
`protocol`, `server`, `client`, `tui`, `cli`; `docs/build/api`,
`docs/cli/tui`.

### Stage 7 — Agents & extensibility (1 week+)

**Build**

- `subagent` tool: child session with fresh context; read-only `explore` and
  `reviewer` agents defined as config/prompt files.
- Markdown skills and custom commands loaded on demand.
- MCP client (stdio + HTTP) exposing external tools, with permissions.
- Hooks/plugin points around tool execution and session events.

**Done when:** main agent delegates research to a read-only subagent; an MCP
server's tools are callable; dropping a markdown skill/command changes
behavior with no code change.

**OpenCode reading:** `docs/agents`, `docs/skills`, `docs/commands`,
`docs/mcp-servers`, `docs/build/plugins`; `packages/plugin`,
`packages/codemode`.

### Stage 8 — Stretch & capstone

**Build (pick what interests you)**

- Code Mode: JS sandbox to compose/parallelize tool calls.
- Worktrees per session; LSP diagnostics after edits; auto-formatting.
- Multi-provider layer; reasoning-effort/model variants; headless JSON output.
- Eval suite: 10 small tasks in `coven-scratch`, automated pass/fail and cost
  per task.

**Done when:** you can run your task suite and quote a pass rate; you've
tried the same tasks in OpenCode and compared behavior.

**OpenCode reading:** `packages/codemode`, `packages/cli-rs`, `packages/ai`,
`packages/httpapi-codegen`.

---

## Track B — OpenCode study sessions

Do these alongside the matching build stage. For each: read the docs, trace
one code path in the source, write notes, map it to what `coven` does.

| Session | Topic | OpenCode material | Maps to |
|---|---|---|---|
| S1 | Repo & architecture map | `CONTRIBUTING.md`, docs index, package layout | Stage 0–2 |
| S2 | Model layer | `packages/ai`, `packages/ai-rs`, `docs/build/ai` | Stage 1 |
| S3 | Agent loop & tools | `packages/core`, `docs/tools`, `docs/build/plugins/server` | Stage 2–3 |
| S4 | Permissions & safety | `docs/permissions`, permission code, `docs/snapshots` | Stage 4 |
| S5 | Context, compaction & subagents | `docs/instructions`, `docs/compaction`, `docs/agents`, `docs/skills` | Stage 5, 7 |
| S6 | Server, clients & plugins | `packages/server`, `protocol`, `client`, `tui`, `docs/build/api`, `docs/build/plugins` | Stage 6–7 |

For every session, produce a half-page note answering:

1. What problem does this piece solve, and what breaks without it?
2. What is its interface/boundary (what goes in, what comes out)?
3. What would the minimal version look like in `coven`?

---

## Reading list

- OpenCode V2 docs index: <https://opencode.ai/docs/llms.txt>
- OpenCode source (branch `dev`): <https://github.com/anomalyco/opencode>
- `CONTRIBUTING.md` package map and dependency rules
- Compare with: Aider (small Python harness), Crush (Go), Codex CLI, pi
- MCP spec: <https://modelcontextprotocol.io>
- Optional concepts: Anthropic "Building effective agents"

## Progress

- [ ] Stage 0 — Setup
- [ ] Stage 1 — Raw model call
- [ ] Stage 2 — Minimal agent loop
- [ ] Stage 3 — Real editing & search tools
- [ ] Stage 4 — Safety & permissions
- [ ] Stage 5 — Context engineering
- [ ] Stage 6 — Sessions, events & interface
- [ ] Stage 7 — Agents & extensibility
- [ ] Stage 8 — Stretch / capstone
- [ ] S1 — Architecture map
- [ ] S2 — Model layer
- [ ] S3 — Agent loop & tools
- [ ] S4 — Permissions & safety
- [ ] S5 — Context, compaction & subagents
- [ ] S6 — Server, clients & plugins
