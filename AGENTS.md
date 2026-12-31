# Instructions for coding agents

coven is a small coding-agent harness in Go. The maintainer is learning Go through this project, so the code also serves as an example of how Go should be written. Write idiomatic Go, and when a change relies on an idiom, name it in your explanation.

## Writing Go

Follow [Effective Go](https://go.dev/doc/effective_go), [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments) and the [Google Go Style Guide](https://google.github.io/styleguide/go/). In this repository that means:

- **Formatting:** run `mise run go:fmt` (gofumpt and goimports). Don't format by hand.
- **Names:** short `mixedCaps` names, and initialisms in one case (`URL`, `ID`, `HTTP`). Don't repeat the package name (`config.Load`, not `config.LoadConfig`). Getters have no `Get` prefix. Receiver names are one or two letters and the same on every method of a type.
- **Packages:** name a package for what it provides, never `util`, `common` or `helpers`. Keep `main` small. Put code that other modules shouldn't import under `internal/`.
- **Interfaces:** define an interface in the package that uses it, keep it small, and don't add one until there are two implementations or a test needs it. Functions accept interfaces and return concrete types.
- **Errors:**
  - Return errors; panic only for programmer mistakes.
  - Add context when wrapping: `fmt.Errorf("load config: %w", err)`.
  - Error strings are lowercase and end without punctuation.
  - Compare with `errors.Is` and `errors.As`.
  - Name sentinel errors `ErrX` and error types `XError`.
  - Handle each error once: either log it or return it, never both.
- **Context:** take `ctx context.Context` as the first parameter of anything that does I/O or can block. Pass it on, and don't store it in a struct.
- **Concurrency:** every goroutine needs a clear owner and a way to stop, such as a cancelled context or a closed channel. Wait for goroutines with `sync.WaitGroup` or `errgroup`. A mutex is fine when it's simpler than a channel.
- **Zero values:** make the zero value of a type useful where you can, instead of requiring a constructor.
- **Dependencies:** use the standard library first. Ask before adding a module, and say why it's needed.
- **Doc comments:** every exported identifier and every package has one. They are full sentences that start with the identifier's name.
- **Generics:** use them only when they remove real duplication.
- **Tests:**
  - Use the standard `testing` package. Don't add assertion libraries.
  - Write table-driven tests with `t.Run`, and call `t.Helper()` in helpers.
  - Use `t.Context()` for contexts.
  - Failure messages follow the form `Func(%v) = %v, want %v`.

## Checking your work

A change is not done until these pass:

- `mise run check`: formatting, `go mod tidy`, `go vet`, golangci-lint, govulncheck, unit tests and build, plus the mise and release config checks.
- `mise run go:test:integration`, if the change touches code that calls a model.
- `mise run workflows:check`, if the change touches `.github/workflows/`.

Don't make a check pass by weakening `.golangci.yml`, skipping a hook or adding a `//nolint` comment. Fix the code. If a linter is wrong, say so and ask.

New features and bug fixes need tests in the same change; see the test policy in [CONTRIBUTING.md](CONTRIBUTING.md#tests).

## Repository conventions

- New Go files start with `// SPDX-License-Identifier: AGPL-3.0-only`.
- Tasks live in `mise-tasks/` as bash scripts with `set -euo pipefail` and a `main` function. Call them by their full name, such as `mise run go:test`. `mise tasks ls` lists them all.
- Commit messages and pull request titles are [Conventional Commits](https://www.conventionalcommits.org).
- Never commit secrets, API keys or tokens.
