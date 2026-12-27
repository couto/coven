# How to Make a Release

This project releases automatically. You do not create tags or GitHub
Releases by hand. You write normal commits, open a pull request, and merge
it. Everything else is handled by GitHub Actions.

There are two tools working together:

- **release-please** — reads your commit messages, picks the next version
  number, opens a "release PR", and creates the GitHub Release and git tag.
- **GoReleaser** — builds the `coven` binary for Linux, macOS, and Windows
  and uploads the archives to that release.

## The flow at a glance

```mermaid
flowchart TD
    A[Write commits using Conventional Commits] --> B[Open a PR and merge it into main]
    B --> C[Release workflow runs on main]
    C --> D[release-please opens or updates a release PR]
    D --> E[You review and merge the release PR]
    E --> F[release-please creates tag and GitHub Release]
    F --> G[GoReleaser builds and uploads binaries]
    G --> H[Release is published]
```

## Before you start

- You need permission to push to `main` (or to merge pull requests).
- Forking contributors do not need to do anything special. Their commits
  are included in the next release once merged.
- Make sure your local tools are installed: run `mise install`.

## Step 1 — Use Conventional Commit messages

The version number comes from your commit messages. Use this format:

| Commit message starts with | Example | Version bump |
| -------------------------- | ------- | ------------ |
| `fix:`                     | `fix: handle empty config file` | Patch (`0.1.0` → `0.1.1`) |
| `feat:`                    | `feat: add retry support` | Minor (`0.1.0` → `0.2.0`) |
| `feat!:` or `BREAKING CHANGE:` | `feat!: remove old flag` | Major (`0.1.0` → `1.0.0`) |
| `docs:`, `chore:`, `refactor:`, `test:`, `ci:` | `docs: explain releases` | No release |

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
   mise run mise:check
   ```

   `mise run check` formats, vets, lints, scans for vulnerabilities, tests,
   and builds. `mise run workflows:check` runs zizmor and jactionlint on the
   GitHub Actions workflows; set `GH_TOKEN` so zizmor can run its online
   audits. `mise run mise:check` validates the task definitions, checks that
   `mise.toml` is formatted, and runs shellcheck and shfmt on `mise-tasks/`. Run `mise tasks ls` to see every task,
   and `mise run <task> --help` for its flags.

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

1. release-please creates the git tag (for example `v0.1.0`) and the GitHub
   Release with the changelog as release notes.
2. GoReleaser builds the binary for Linux, macOS, and Windows (`amd64`,
   `arm64`, and `386`).
3. GoReleaser uploads the archives to the existing GitHub Release, keeping
   release-please's notes.

## Step 5 — Verify the release

1. Open the repository's **Releases** page on GitHub.
2. Check that the new tag exists, for example `v0.1.0`.
3. Check that the release notes are present.
4. Check that the download archives are attached, such as
   `coven_Linux_x86_64.tar.gz` and `coven_Windows_x86_64.zip`.
5. Download one archive and confirm the binary runs:

   ```sh
   ./coven
   ```

   It should print `Ba dum, tss!`.

## Testing a release locally

You can test the build and packaging without publishing anything. This
creates files in `dist/`, which is ignored by git.

```sh
mise exec -- goreleaser check
mise exec -- goreleaser release --snapshot --clean --skip=publish
```

`goreleaser check` validates `.goreleaser.yaml`. The snapshot command builds
all targets and archives without contacting GitHub.

## When something goes wrong

- **The release workflow failed.** Open the failed run under the repository's
  **Actions** tab and read the log. If the failure was transient, use
  **Re-run jobs** on that run; the workflow re-resolves the release tag and
  runs GoReleaser again. If the workflow itself needs a fix, merge the fix
  into `main`, then rebuild the affected tag manually as described below.
- **A release PR was not opened.** Make sure the merged commits use
  `fix:` or `feat:` (or a breaking change). Commits like `docs:` and
  `chore:` do not trigger a release.
- **Wrong version number.** Edit the release PR (or the release pull request
  title/manifest) before merging. Once merged, fix forward with a new
  release rather than moving a published tag.
- **Binaries are missing from a release.** release-please created the tag
  and GitHub Release, but GoReleaser failed or was skipped. Rerun the failed
  run from **Actions**, or trigger a build manually: open **Actions** →
  **Release** → **Run workflow**, select `main`, enter the existing tag (for
  example `v0.1.0`), and start the run. The workflow checks out that tag and
  uploads the archives to the existing GitHub Release without changing its
  release notes. You can also run GoReleaser locally with a token if you
  have permission.
- **A workflow uses a new action version.** Update
  `.github/workflows/actions.lock` so the workflow lockfile stays in sync.
  Checks in `hk` and CI will tell you if it is out of date.

## Which files control releases?

| File | What it does |
| ---- | ------------ |
| `.github/workflows/release.yml` | Runs release-please on pushes to `main`, then GoReleaser for the released tag; can be dispatched manually to rebuild binaries for an existing tag |
| `release-please-config.json` | Tells release-please this is a Go project |
| `.release-please-manifest.json` | Stores the current released version |
| `.github/workflows/actions.lock` | Records the actions used by the release workflow |
| `.goreleaser.yaml` | Controls build targets, archive names, and release notes behavior |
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

