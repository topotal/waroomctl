# Developing waroomctl

This document describes how to build, test, and develop waroomctl.
For usage, see the [README](README.md). Command design and code layout rules are in
[AGENTS.md](AGENTS.md).

## Requirements

- [Go](https://golang.org/doc/install) (version in `go.mod`)
- [Task](https://taskfile.dev/)

## Dependency on `waroom-client-go`

waroomctl calls the Waroom API through
[`waroom-client-go`](https://github.com/topotal/waroom-client-go), pinned to a tagged version in
`go.mod`. To update the pinned version:

```shell
GOWORK=off go get github.com/topotal/waroom-client-go@<version>
task tidy
```

## Using a Local `waroom-client-go`

To develop against unreleased changes in `waroom-client-go`, clone it next to this repository and
create a [Go workspace](https://go.dev/doc/tutorial/workspaces):

```text
.
├── waroomctl
└── waroom-client-go
```

```shell
go work init . ../waroom-client-go
```

- `go.work` and `go.work.sum` are listed in `.gitignore`. They must not be committed.
- Before opening a pull request, release the change in `waroom-client-go` and bump the pinned
  version in `go.mod`. CI builds against the version in `go.mod`, not your local checkout.

## Building and Running

```shell
task build                    # go build ./...
task install                  # install to $GOPATH/bin
task build:bin                # build ./bin/waroomctl in this checkout
task run -- get incidents     # run the CLI from source
```

To try a branch checked out in a worktree (e.g. under `.claude/worktrees/`), use
`task build:bin` there and run `./bin/waroomctl`, so worktrees don't overwrite each other's
binary in `$GOPATH/bin`. Tasks only use the checkout's own `go.work`; without one they build
against the waroom-client-go version pinned in `go.mod`.

## Testing

```shell
task test   # unit tests (fake API server, no Waroom needed)
task ci     # same checks as CI: gofmt, vet, build, test
```

### Checking against a running Waroom

Unit tests do not talk to Waroom. To check a command against a real one (a local Waroom, a staging
environment, or a test organization of your own), keep one [context](README.md#contexts) per
environment and set `base-url` explicitly so you do not hit the default endpoint by accident. For
example, `~/.config/waroomctl/config.yaml`:

```yaml
current-context: local
contexts:
  - name: local
    base-url: http://localhost:3001
    api-key-env: LOCAL_WAROOM_API_KEY
    service: <service>
  - name: staging
    base-url: https://<staging-host>
    api-key-env: STAGING_WAROOM_API_KEY
```

```shell
task run -- config get-contexts                       # check which endpoint the current context uses
task run -- get users --per-page 1                    # current context (local)
task run -- get users --per-page 1 --context staging  # one command against staging
```

`base-url` is the host only; the client adds `/api/v0`. Leave `WAROOM_API_KEY` and
`WAROOM_BASE_URL` unset while using contexts, since they override every context.

> [!WARNING]
> State-changing commands (`create`, `delete`, `edit`) change real data in the target
> organization. Name test objects with a `waroomctl-test-` prefix and clean them up afterwards.

To check `edit` without an interactive editor, point `WAROOMCTL_EDITOR` at a script that rewrites
the file it gets as `$1`:

```shell
printf '#!/bin/sh\nperl -pi -e "s/^color: .*/color: 00ff00/" "$1"\n' > /tmp/edit.sh && chmod +x /tmp/edit.sh
WAROOMCTL_EDITOR=/tmp/edit.sh task run -- edit label <uuid> -s <service>
```

There is no automated E2E suite yet.

### Test data that cannot be cleaned up or set up through the API

Most resources can be created and deleted by waroomctl itself during a check. The following
cannot, so prepare them once per Waroom environment (or test organization) and reuse them:

| Resource | Why | How to prepare |
| --- | --- | --- |
| User | Users can only be added by invitation, which sends real emails and gives the admin role. | Use an existing user from `waroomctl get users`. Do not invite real addresses for testing. |
| Service | The public API can create services but not delete them. | Create a `waroomctl-test-` service once and reuse it; `create service` with its name again checks the "already taken" error. |
| Webhook configuration | The public API is read-only. | Create one for the test service in the Waroom UI. |
| Notification Slack channel | Needs a Slack integration and a real channel, which a local Waroom usually does not have. | Skip the live check unless the environment has Slack connected. |

## Release

Releases are automated by [tagpr](https://github.com/Songmu/tagpr) (`.github/workflows/release.yaml`):
every push to `main` opens or updates a release pull request (`tagpr` label) that bumps the version
and adds the entry to `CHANGELOG.md`, generated from the merged pull requests and grouped by the
labels in `.github/release.yml`. Merging it tags `main`, and GoReleaser publishes the GitHub release
(`.goreleaser.yaml`). The next version is a patch bump unless the release pull request has the
`tagpr:minor` or `tagpr:major` label. Do not push tags or edit `CHANGELOG.md` by hand.

To check the GoReleaser configuration locally:

```shell
task release:check      # validate .goreleaser.yaml
task release:snapshot   # build artifacts into dist/ without publishing
```

## Other Tasks

```shell
task fmt   # gofmt -s -w
task vet   # go vet
task --list
```
