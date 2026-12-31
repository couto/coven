# Security policy

## Reporting a vulnerability

Report vulnerabilities privately through GitHub: open the repository's [Security tab](https://github.com/couto/coven/security) and click **Report a vulnerability**, or go straight to the [advisory form](https://github.com/couto/coven/security/advisories/new). Please don't open a public issue or pull request for a vulnerability.

Include what is affected (a release, a commit, or a workflow), how to reproduce it, and what an attacker could do with it.

coven is a one-person project, so replies are best effort. Once a fix is released, the advisory is published with credit to the reporter, unless you'd rather stay anonymous.

## Supported versions

Only the latest release gets fixes. coven is pre-1.0 and has no long-lived release branches.

## Verifying releases

Release archives are signed with cosign and have build provenance attestations. [docs/releasing.md](docs/releasing.md#verifying-downloaded-files) explains how to check a download before using it.
