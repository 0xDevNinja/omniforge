# omniforge

[![Go Reference](https://pkg.go.dev/badge/github.com/0xDevNinja/omniforge.svg)](https://pkg.go.dev/github.com/0xDevNinja/omniforge)
[![Go Report Card](https://goreportcard.com/badge/github.com/0xDevNinja/omniforge)](https://goreportcard.com/report/github.com/0xDevNinja/omniforge)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

One Go API and one CLI for every git forge.

`omniforge` speaks GitHub, GitLab, Gitea / Forgejo, and Bitbucket Cloud through a single typed interface. Switch hosts without rewriting your tooling. Hit github.com, gitlab.com, your self-hosted Forgejo, or a private GitLab from the same code path.

## Why

Each forge ships its own SDK, its own naming, its own pagination quirks. Multi-host scripts and migration tools end up wrapping three or four clients with three or four sets of types. `omniforge` collapses that into one `Forge` interface with one set of types — `Repository`, `Issue`, `PullRequest`, `Release`, `CIRun` — and routes calls to the right backend based on the host.

## Features

- **Unified API surface** — repos, issues, pull/merge requests, reviews, releases, CI runs, branches, labels, milestones, deploy keys, secrets, notifications, reactions, file contents, collaborators, commit statuses, rate limits.
- **Auto-detection** — `RegisterDomain` probes an unknown host and picks the right backend (handy for self-hosted Forgejo or GitLab on a custom domain).
- **CLI bundled** — `omniforge` binary covers the day-to-day flow: view repo, list issues, open PR, request reviewers, watch CI, browse files, manage labels.
- **Per-project config** — drop a `.omniforge` file in the repo root so contributors don't all need `--forge-type` flags.
- **PURL support** — fetch repo metadata from a `pkg:` URL via the `repository_url` qualifier.
- **Single static binary** — zero runtime deps, signed release checksums via cosign.

## Install

### CLI

Homebrew:

```sh
brew install 0xDevNinja/tap/omniforge
```

Go:

```sh
go install github.com/0xDevNinja/omniforge/cmd/omniforge@latest
```

Or grab a signed binary from the [releases page](https://github.com/0xDevNinja/omniforge/releases).

### Library

```sh
go get github.com/0xDevNinja/omniforge
```

## CLI quickstart

```sh
omniforge auth login                                       # interactive
omniforge auth login --domain github.com --token ghp_xxx
omniforge auth login --domain gitea.example.com --token xxx --type gitea
omniforge auth status

omniforge repo view
omniforge issue list --state open
omniforge pr create --title "fix: token refresh" --head fix-branch
omniforge pr review approve 42
omniforge pr reviewer request 42 alice bob
omniforge release list
omniforge ci list
omniforge ci log 12345 --job 67890
omniforge branch list
omniforge label list
omniforge notification list --unread
omniforge api repos/{owner}/{repo}
```

`omniforge --help` lists every command.

### Token resolution

Order, highest to lowest:

1. CLI flag (`--token`)
2. Env: `OMNIFORGE_TOKEN`, then host-specific (`GITHUB_TOKEN` / `GH_TOKEN`, `GITLAB_TOKEN`, `GITEA_TOKEN`, `BITBUCKET_TOKEN`)
3. `~/.config/omniforge/config`

### Config files

`~/.config/omniforge/config` — personal, holds tokens (respects `XDG_CONFIG_HOME`):

```ini
[default]
output = json

[github.com]
token = ghp_xxx

[gitea.example.com]
type = gitea
token = xxx
```

`.omniforge` — per-repo, committed, no tokens:

```ini
[default]
forge-type = gitlab

[gitlab.internal.dev]
type = gitlab
```

Precedence top-down: CLI flag → env → `.omniforge` → `~/.config/omniforge/config` → built-in defaults.

## Library quickstart

```go
import (
    "context"
    "os"

    forges "github.com/0xDevNinja/omniforge"
)

ctx := context.Background()

client := forges.NewClient(
    forges.WithToken("github.com", os.Getenv("GITHUB_TOKEN")),
    forges.WithToken("gitlab.com", os.Getenv("GITLAB_TOKEN")),
)

repo, err := client.FetchRepository(ctx, "https://github.com/octocat/hello-world")
```

Reach into a specific service:

```go
f, _ := client.ForgeFor("github.com")

issues, _ := f.Issues().List(ctx, "octocat", "hello-world",
    forges.ListIssueOpts{State: "open"})

pr, _ := f.PullRequests().Get(ctx, "octocat", "hello-world", 42)

runs, _ := f.CI().ListRuns(ctx, "octocat", "hello-world",
    forges.ListCIRunOpts{Branch: "main"})
```

### Self-hosted

Register explicitly:

```go
client := forges.NewClient(
    forges.WithToken("gitea.example.com", token),
    forges.WithToken("gitlab.internal.dev", token),
)
```

Or auto-detect the forge type from the host:

```go
err := client.RegisterDomain(ctx, "git.example.com", token, builders)
```

### PURL

```go
import "github.com/git-pkgs/purl"

p, _ := purl.Parse("pkg:npm/lodash?repository_url=https://github.com/lodash/lodash")
repo, err := client.FetchRepositoryFromPURL(ctx, p)
```

## Supported services

| Service          | GitHub | GitLab | Gitea / Forgejo | Bitbucket Cloud |
|------------------|:------:|:------:|:---------------:|:---------------:|
| Repos            |   ✓    |   ✓    |        ✓        |        ✓        |
| Issues           |   ✓    |   ✓    |        ✓        |        ✓        |
| Pull / merge req |   ✓    |   ✓    |        ✓        |        ✓        |
| Reviews          |   ✓    |   ✓    |        ✓        |        ✓        |
| Releases         |   ✓    |   ✓    |        ✓        |        ✓        |
| CI runs          |   ✓    |   ✓    |        ✓        |        ✓        |
| Branches         |   ✓    |   ✓    |        ✓        |        ✓        |
| Labels           |   ✓    |   ✓    |        ✓        |        ✓        |
| Milestones       |   ✓    |   ✓    |        ✓        |        ✓        |
| Deploy keys      |   ✓    |   ✓    |        ✓        |        ✓        |
| Secrets          |   ✓    |   ✓    |        ✓        |        ✓        |
| Notifications    |   ✓    |   ✓    |        ✓        |        ✓        |
| File contents    |   ✓    |   ✓    |        ✓        |        ✓        |
| Collaborators    |   ✓    |   ✓    |        ✓        |        ✓        |
| Commit statuses  |   ✓    |   ✓    |        ✓        |        ✓        |
| Rate limit       |   ✓    |   ✓    |        ✓        |        ✓        |

Calls that a backend genuinely cannot fulfil return `forges.ErrNotSupported` rather than failing silently.

## Project layout

```
.
├── cmd/omniforge/   # CLI entrypoint
├── github/          # GitHub backend
├── gitlab/          # GitLab backend
├── gitea/           # Gitea / Forgejo backend
├── bitbucket/       # Bitbucket Cloud backend
├── internal/cli/    # Cobra commands
├── internal/resolve # Host + token resolution
├── forge.go         # Client routing
├── services.go      # Service interfaces
├── types.go         # Shared types
└── detect.go        # Forge auto-detection
```

## Development

Requires Go 1.26+.

```sh
go test ./...
go build ./cmd/omniforge
golangci-lint run
```

Releases are cut by [GoReleaser](https://goreleaser.com) (see `.goreleaser.yml`); checksums are signed with [cosign](https://github.com/sigstore/cosign).

## License

MIT — see [LICENSE](LICENSE).
