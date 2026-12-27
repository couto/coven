<p align="center">
  <img src="docs/assets/logo.svg" alt="coven logo: a witch's hat in front of an orange crescent moon" width="160">
</p>

<h1 align="center">coven</h1>

<p align="center">A small coding-agent harness in Go, built to learn how AI coding harnesses work.</p>

## Status

Early. The current binary only prints a test line. [ROADMAP.md](ROADMAP.md) lays out the stages, and [GO-RAMPUP.md](GO-RAMPUP.md) covers the Go needed to build them.

## Development

Tools are pinned in `mise.toml`.

```sh
mise install                    # install the pinned tools
hk install                      # enable the git hooks
mise run check                  # format, vet, lint, vulnerability scan, unit tests, build
mise run go:test:integration    # start Ollama, pull the test model, run integration tests
```

Unit tests need no model. Integration tests use the `integration` build tag and run against a small local model (`COVEN_TEST_MODEL` in `mise.toml`) served by Ollama.

## Releases

Binaries for Linux, macOS and Windows are on the [Releases](https://github.com/couto/coven/releases) page. Releases after v0.1.0 are immutable and ship SBOMs, a cosign-signed checksums file and build provenance attestations. [docs/releasing.md](docs/releasing.md#verifying-downloaded-files) explains how to verify a download and how releases are made.
