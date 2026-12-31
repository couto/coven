# Contributing to coven

coven is a small project with one maintainer, built to learn how AI coding harnesses work. Bug reports, questions and pull requests are welcome. [ROADMAP.md](ROADMAP.md) shows where the project is heading; for anything bigger than a small fix, open an issue first so we can agree on the approach before you write the code.

## Getting coven

Download a binary from the [Releases](https://github.com/couto/coven/releases) page, or build it from source with Go (`go install github.com/couto/coven/cmd/coven@latest`). [docs/releasing.md](docs/releasing.md#verifying-downloaded-files) shows how to verify a download.

## Reporting bugs and giving feedback

Use [GitHub issues](https://github.com/couto/coven/issues) for bugs, questions and ideas. For a bug, include:

- the release or commit you used, and your operating system
- the steps that reproduce it
- what you expected, and what happened instead, with any error output

Don't report security vulnerabilities in issues. [SECURITY.md](SECURITY.md) explains how to report them privately.

## Making a change

1. Fork the repository and create a branch from `main`.
2. Install [mise](https://mise.jdx.dev), then run `mise install` in the repository. It installs the pinned tools and the git hooks. The hooks check and fix the files you commit with the same tools CI uses (gofumpt and goimports, go vet, golangci-lint, shellcheck, shfmt, zizmor, arbitre) and scan them for secrets, check the commit message with `cog verify`, and run the unit tests and `govulncheck` before each push.
3. Make the change, with tests (see below).
4. Run the checks for what you changed:
   - Any change: `mise run check` (Go checks, unit tests and build, mise config and task scripts, release config)
   - Code that talks to a model: `mise run go:test:integration` (starts Ollama and downloads the small test model on the first run)
   - Workflows: `mise run workflows:check`. It verifies the pinned mise binary with `gh`, so log in with `gh auth login` first. `mise run workflows:fix` applies the safe fixes.
   - Renovate config: `mise run renovate:check` (needs docker)
5. Open a pull request against `main`. Its title must be a [Conventional Commit](https://www.conventionalcommits.org), such as `fix: handle an empty config file`. Pull requests are squash-merged, so the title becomes the commit message on `main`, and release-please reads it to choose the next version. [docs/releasing.md](docs/releasing.md#step-1--use-conventional-commit-messages) lists the prefixes and what each one releases.

Keep each pull request to one change. Write idiomatic Go: [Effective Go](https://go.dev/doc/effective_go) and [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments) are the reference, and golangci-lint (configured in `.golangci.yml`, with gofumpt and goimports for formatting) checks what it can. Task scripts follow shellcheck and shfmt. CI runs all of them. If you use a coding agent, [AGENTS.md](AGENTS.md) has the instructions it should follow.

## Before a pull request can merge

- The **CI** and **PR title** checks pass. CI runs only the checks that the changed files affect.
- CodeQL reports no high or critical security alert.
- The branch is up to date with `main`. Use **Update branch** on the pull request if it isn't.
- Review conversations are resolved.
- You have agreed to the [Contributor License Agreement](#contributor-license-agreement) (the **license/cla** check).

Workflows on pull requests from forks wait until the maintainer approves the run. Fork runs never receive the repository's secrets.

## Tests

Every new feature and every bug fix comes with automated tests in the same pull request. A bug fix includes a test that fails without the fix.

- Unit tests live next to the code (`foo_test.go` beside `foo.go`) and run with `mise run go:test` (`go test -race ./...`). They must not need the network or a model.
- Tests that need a real model go in `test/integration/`, behind the `integration` build tag (`//go:build integration`). They run against the small model that `COVEN_TEST_MODEL` in `mise.toml` names, served by Ollama.

Changes to documentation, CI or tooling don't need Go tests; their linters check them instead.

## Licence

coven is licensed under [AGPL-3.0-only](LICENSE), and contributions are accepted under the same licence. Start new Go files with an SPDX line naming it:

```go
// SPDX-License-Identifier: AGPL-3.0-only
```

### Contributor License Agreement

Before your first pull request can merge, you agree to the [coven Contributor License Agreement](CLA.md). It's based on the Apache Software Foundation's individual CLA. You keep the copyright to your contribution, and grant the maintainer a licence to use it, including the right to release it under other licences, such as a commercial one alongside the AGPL. That keeps coven able to offer commercial licences without asking every past contributor.

When you open a pull request, CLA Assistant comments with a link. Sign in with the GitHub account you contribute from and accept the agreement. You only do this once, unless the agreement changes. If your employer has rights to what you write, check with them first; section 4 of the agreement covers this.

