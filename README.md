<p align="center">
  <img src="docs/assets/logo.svg" alt="coven logo: a witch's hat in front of an orange crescent moon" width="160">
</p>

<h1 align="center">coven</h1>

<p align="center">A small coding-agent harness in Go, built to learn how AI coding harnesses work.</p>

## Status

Early. The current binary only prints a test line. [ROADMAP.md](ROADMAP.md) lays out the stages, and [GO-RAMPUP.md](GO-RAMPUP.md) covers the Go needed to build them.

## Development

Tools are pinned to exact versions in `mise.toml`, and `mise.lock` records each download's URL and SHA-256.

```sh
mise install                    # install the pinned tools and the git hooks
mise run check                  # format, vet, lint, vulnerability scan, unit tests, build
mise run go:test:integration    # start Ollama, pull the test model, run integration tests
```

Unit tests need no model. Integration tests use the `integration` build tag and run against a small local model (`COVEN_TEST_MODEL` in `mise.toml`) served by Ollama.

### Updating tools

Change the version in `mise.toml`; mise updates `mise.lock` on the next command. Commit both. CI installs with `MISE_LOCKED=1`, so a tool missing from the lockfile fails the job, and `mise run mise:lock:check` catches a stale lockfile. Releases younger than seven days are skipped when versions are re-resolved (`minimum_release_age`).

mise itself is pinned in each workflow's `env` (`PINNED_MISE_VERSION` and `PINNED_MISE_SHA256`). The hash is of the extracted `mise` binary for linux-x64, not the archive. To update it, download `mise-v<version>-linux-x64.tar.gz` from the mise release, check it with `gh attestation verify <file> -R jdx/mise` and against the release's `SHASUMS256.txt`, then take `shasum -a 256` of `mise/bin/mise` inside it.

## Releases

Binaries for Linux, macOS and Windows are on the [Releases](https://github.com/couto/coven/releases) page. Releases after v0.1.0 are immutable and ship SBOMs, a cosign-signed checksums file and build provenance attestations. [docs/releasing.md](docs/releasing.md#verifying-downloaded-files) explains how to verify a download and how releases are made.
