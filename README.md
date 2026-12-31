<p align="center">
  <img src="docs/assets/logo.svg" alt="coven logo: a witch's hat in front of an orange crescent moon" width="160">
</p>

<h1 align="center">coven</h1>

<p align="center">A small coding-agent harness in Go, built to learn how AI coding harnesses work.</p>

## Status

Early. `coven` itself (`cmd/coven`) only prints a test line. `cmd/probe` sends one prompt to a local model and streams the reply, which is the Stage 0 check in [ROADMAP.md](ROADMAP.md):

```sh
mise run ollama:pull                   # start Ollama and download the test model
go run ./cmd/probe "say hello"         # stream a reply from it
```

coven talks to models through the OpenAI chat completions API. Ollama serves it locally, so no API key is needed.

## Development

Tools are pinned to exact versions in `mise.toml`, and `mise.lock` records each download's URL and SHA-256.

```sh
mise install                    # install the pinned tools and the git hooks
mise run check                  # Go, mise and release config checks
mise run go:test:integration    # start Ollama, pull the test model, run integration tests
mise run workflows:check        # lint the workflows (needs gh logged in)
```

`mise run check` checks Go formatting and tidiness, then vets, lints, scans for vulnerabilities, runs the unit tests and builds; it also lints the mise config and task scripts and validates the release config. `mise tasks ls` lists every task, and `mise run <task> --help` shows its flags.

Unit tests need no model. Integration tests use the `integration` build tag and run against a small local model (`COVEN_TEST_MODEL` in `mise.toml`) served by Ollama.

### Updating tools

[Renovate](.github/workflows/renovate.yml) runs every six hours and opens a PR for each update to the tools in `mise.toml`, the actions in the workflows, the Go toolchain and mise itself. It skips releases younger than seven days, the same cooldown as `minimum_release_age` in `mise.toml`. Fixes for Dependabot security alerts skip that wait. Its config is in [.github/renovate.json5](.github/renovate.json5), and `mise run renovate:check` validates it with the same Renovate image the workflow runs (needs docker). The pinned Dependency Dashboard issue lists what is pending.

To update a tool by hand, change the version in `mise.toml` and run `mise run mise:lock`. Commit both files. CI installs with `MISE_LOCKED=1`, so a tool missing from the lockfile fails the job, and `mise run mise:lock:check` catches a stale lockfile.

mise itself is pinned in each workflow's `env` (`PINNED_MISE_VERSION` and `PINNED_MISE_SHA256`, the SHA-256 of the linux-x64 binary). `mise run mise:pin:update <version>` sets both in every workflow, taking the hash from the release's `SHASUMS256.txt`. `mise run mise:pin:check` checks that the pinned binary has a build attestation from mise's release workflow; CI runs it whenever a workflow changes.

## Contributing

Bug reports, questions and pull requests are welcome; [CONTRIBUTING.md](CONTRIBUTING.md) explains how. Pull requests need a one-time agreement to the [Contributor License Agreement](CLA.md). Report security issues privately, as [SECURITY.md](SECURITY.md) describes.

## Releases

Binaries for Linux, macOS and Windows are on the [Releases](https://github.com/couto/coven/releases) page. Releases after v0.1.0 are immutable and ship SBOMs, a cosign-signed checksums file and build provenance attestations. [docs/releasing.md](docs/releasing.md#verifying-downloaded-files) explains how to verify a download and how releases are made.

## License

Copyright (C) 2026 Luís Couto.

coven is free software, licensed under the GNU Affero General Public License, version 3 only ([AGPL-3.0-only](LICENSE)). You can use, change and share it under those terms. If you distribute a modified version, or let others use one over a network, you must make its source code available to them under the same licence.
