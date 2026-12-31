# How to Make a Release

This project releases automatically. You do not create tags or GitHub
Releases by hand. You write normal commits, open a pull request, and merge
it. Everything else is handled by GitHub Actions.

There are two tools working together:

- **release-please** — reads your commit messages, picks the next version
  number, opens a "release PR", and creates the git tag and a draft GitHub
  Release.
- **GoReleaser** — builds the `coven` binary for Linux, macOS, and Windows,
  writes an SBOM for each archive, signs the checksums file with cosign, and
  uploads everything to the draft release.

The workflow then records build provenance attestations for every file and
publishes the release. Releases are immutable: once published, their tag and
files cannot be changed or replaced.

## The flow at a glance

```mermaid
flowchart TD
    A[Write commits using Conventional Commits] --> B[Open a PR and merge it into main]
    B --> C[Release workflow runs on main]
    C --> D[release-please opens or updates a release PR]
    D --> E[You review and merge the release PR]
    E --> F[release-please creates the tag and a draft release]
    F --> G[GoReleaser uploads archives, SBOMs and the signed checksums]
    G --> H[Workflow attests the files and publishes the release]
    H --> I[Release is immutable]
```

## Before you start

- You need permission to merge pull requests. Nobody pushes to `main`
  directly; every change goes through a pull request.
- Forking contributors do not need to do anything special. Their commits
  are included in the next release once merged.
- Make sure your local tools are installed and the git hooks are active:
  run `mise install`, which also installs the git hooks. The hooks check
  and fix the files you commit with the same tools CI uses and scan them
  for secrets, check the commit message with `cog verify`, and run the unit
  tests and `govulncheck` before each push.

## Step 1 — Use Conventional Commit messages

The version number comes from your commit messages. Use this format:

| Commit message starts with | Example | Bump before 1.0 | Bump from 1.0 |
| -------------------------- | ------- | --------------- | ------------- |
| `fix:`                     | `fix: handle empty config file` | Patch (`0.1.0` → `0.1.1`) | Patch |
| `feat:`                    | `feat: add retry support` | Patch (`0.1.0` → `0.1.1`) | Minor |
| `feat!:` or `BREAKING CHANGE:` | `feat!: remove old flag` | Minor (`0.1.0` → `0.2.0`) | Major |
| `docs:`, `chore:`, `refactor:`, `test:`, `ci:` | `docs: explain releases` | No release | No release |

Before 1.0, `release-please-config.json` shifts each bump down one level
(`bump-minor-pre-major` and `bump-patch-for-minor-pre-major`), so a breaking
change doesn't jump to 1.0.0. To release 1.0.0, put a `Release-As: 1.0.0`
footer in the body of the pull request that should cut it.

Good commit messages:

```text
feat: stream model responses to stdout
fix: avoid crash when config file is missing
docs: add release guide
```

The `hk` commit-msg hook checks your commit message with `cog verify`, the
same check the **PR title** workflow runs. If your message is rejected, edit
it and commit again.

## Step 2 — Open and merge a normal pull request

1. Create a branch.
2. Make your change.
3. Run the checks locally:

   ```sh
   mise run check
   mise run workflows:check
   ```

   `mise run check` runs `go:check` (formatting and tidiness checks, vet,
   lint, vulnerability scan, unit tests, build), `mise:check` (task
   definitions, `hk.pkl`, formatting, shellcheck and the lockfile) and
   `release:check` (the GoReleaser and release-please config).
   `mise run workflows:check` runs zizmor and arbitre on the GitHub Actions
   workflows and verifies the attestation of the pinned mise binary; log in
   with `gh auth login`, or set `GH_TOKEN`, so zizmor can run its online
   audits and `gh` can verify the attestation. Run `mise tasks ls` to see
   every task, and `mise run <task> --help` for its flags.

4. Commit with a Conventional Commit message.
5. Push the branch and open a pull request. Give the pull request a
   Conventional Commit title: pull requests are squash-merged, the squash
   commit takes the PR title, and release-please reads only that title.
   The **PR title** check runs `cog verify` on it.
6. Wait for the **CI** and **PR title** checks to pass and merge the pull
   request into `main`. CI skips the Go, workflow and mise jobs whose files
   did not change; the **CI** job reports the combined result.

Do this as many times as you need. No release happens yet.

## Step 3 — Review the release PR

Every time something is merged into `main`, the **Release** workflow runs.
release-please looks at commits since the last release and opens (or
updates) a pull request titled something like:

```text
chore(main): release 0.1.0
```

That PR contains:

- the new version number in `.release-please-manifest.json`
- an updated `CHANGELOG.md` with the release notes

Review the PR. Check that:

- the version number looks right (patch, minor, or major)
- the changelog lists the changes you expect
- CI checks pass

If you want a different version, commit a `feat:` or breaking change, or
update the PR as needed. If you have nothing to release, just leave the PR
open or close it.

## Step 4 — Merge the release PR

Merging the release PR is the act of releasing. When it lands on `main`,
the **Release** workflow runs again and:

1. release-please creates the git tag (for example `v0.2.0`) and a draft
   GitHub Release with the changelog as release notes.
2. GoReleaser builds the binary for Linux, macOS, and Windows (`amd64`,
   `arm64`, and `386`), writes an SPDX SBOM for each archive, and lists every
   file in `checksums.txt`.
3. cosign signs `checksums.txt` with the workflow's identity (keyless
   Sigstore signing) and writes `checksums.txt.sigstore.json`.
4. GoReleaser uploads all of it to the draft release, keeping
   release-please's notes.
5. The workflow creates a build provenance attestation for every file in
   `checksums.txt`, then publishes the release. Publishing makes it
   immutable, and GitHub adds a release attestation.

## Step 5 — Verify the release

1. Open the repository's **Releases** page on GitHub.
2. Check that the new tag exists, for example `v0.1.0`.
3. Check that the release notes are present.
4. Check that the download archives are attached, such as
   `coven_Linux_x86_64.tar.gz` and `coven_Windows_x86_64.zip`.
5. Check that each archive has a `.sbom.json` next to it, and that
   `checksums.txt` and `checksums.txt.sigstore.json` are attached.
6. Download one archive and confirm the binary runs:

   ```sh
   ./coven
   ```

   It should print `Ba dum, tss!`.

## Verifying downloaded files

Anyone can check that a file came from this repository's Release workflow and
was not changed. Replace the tag and file names with the ones you downloaded.

With the GitHub CLI:

```sh
# The file was built by this repository's Release workflow.
gh attestation verify coven_Linux_x86_64.tar.gz --repo couto/coven

# The file belongs to the published, immutable v0.2.0 release.
gh release verify-asset v0.2.0 coven_Linux_x86_64.tar.gz --repo couto/coven
```

With cosign and the checksums file:

```sh
cosign verify-blob checksums.txt \
  --bundle checksums.txt.sigstore.json \
  --certificate-identity "https://github.com/couto/coven/.github/workflows/release.yml@refs/heads/main" \
  --certificate-oidc-issuer "https://token.actions.githubusercontent.com"
sha256sum --ignore-missing -c checksums.txt
```

The first command proves `checksums.txt` was signed by the Release workflow
on `main`; the second checks your downloads against it.

## Testing a release locally

You can test the build and packaging without publishing anything. This
creates files in `dist/`, which is ignored by git.

```sh
mise run release:check
mise run release:snapshot
```

`release:check` validates `.goreleaser.yaml` and the release-please files.
`release:snapshot` builds all
targets, archives and SBOMs without contacting GitHub or signing anything.

## When something goes wrong

- **The release workflow failed.** Open the failed run under the repository's
  **Actions** tab and read the log. If the failure was transient, use
  **Re-run jobs** on that run; the workflow re-resolves the release tag and
  runs GoReleaser again. If the workflow itself needs a fix, merge the fix
  into `main`, then finish the draft release manually as described below.
- **A release PR was not opened.** Make sure the merged commits use
  `fix:` or `feat:` (or a breaking change). Commits like `docs:` and
  `chore:` do not trigger a release.
- **Wrong version number.** Edit the release PR (or the release pull request
  title/manifest) before merging. Once merged, fix forward with a new
  release rather than moving a published tag.
- **A release is stuck as a draft.** release-please created the tag and the
  draft release, but GoReleaser, the attestation or the publish step failed.
  Rerun the failed run from **Actions**, or finish it manually: open
  **Actions** → **Release** → **Run workflow**, select `main`, enter the tag
  (for example `v0.2.0`), and start the run. The workflow checks out that
  tag, uploads the files to the draft (replacing any partial uploads),
  attests them and publishes the release. Do not publish a draft by hand:
  it would become immutable without its files.
- **A published release is wrong.** Published releases are immutable, and
  the tag ruleset blocks moving or deleting `v*` tags. Fix forward with a
  new release.
- **A workflow uses a new action version.** Update
  `.github/workflows/actions.lock` so the workflow lockfile stays in sync.
  Checks in `hk` and CI will tell you if it is out of date.

## Which files control releases?

| File | What it does |
| ---- | ------------ |
| `.github/workflows/release.yml` | Runs release-please on pushes to `main`, then GoReleaser, attestation and publishing for the released tag; can be dispatched manually to finish a draft release |
| `release-please-config.json` | Versioning rules, and draft releases with the tag created up front |
| `.release-please-manifest.json` | Stores the current released version |
| `.github/workflows/actions.lock` | Records the actions used by the release workflow |
| `.goreleaser.yaml` | Controls build targets, archive names, SBOMs, checksum signing, and uploading to the draft release |
| `CHANGELOG.md` | Created and updated by release-please |

## One-time setup: the release GitHub App

Pull requests that release-please opens with the workflow's built-in
`GITHUB_TOKEN` do not trigger other workflows, so the release PR would never
get the required checks. The Release workflow uses a GitHub App token
instead, and falls back to `GITHUB_TOKEN` until the App is configured.

1. In your GitHub account settings, open **Developer settings → GitHub Apps →
   New GitHub App**. Give it any name, untick **Webhook → Active**, and grant
   these repository permissions: **Contents**, **Issues** and **Pull
   requests**, all read and write. Choose **Only on this account**.
2. Create the App, note its **Client ID**, and generate a private key.
3. Install the App on this repository only.
4. In the repository, open **Settings → Environments → release** and add:
   - variable `RELEASE_APP_CLIENT_ID` with the Client ID
   - secret `RELEASE_APP_PRIVATE_KEY` with the contents of the private key
     file
5. Delete the downloaded private key file.

The `release` environment only accepts deployments from `main`, so other
branches cannot read the key.

