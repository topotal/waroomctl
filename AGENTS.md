# AGENTS.md

Context for AI coding agents working on this repository.

## Project

waroomctl is a kubectl-like CLI for the [Waroom](https://waroom.com/) API, built with
[cobra](https://github.com/spf13/cobra) on top of
[waroom-client-go](https://github.com/topotal/waroom-client-go).

```sh
waroomctl get incidents
waroomctl get incident <uuid> -o yaml
waroomctl get labels --service my-service
```

The API key comes from `--api-key` or `WAROOM_API_KEY`; the base URL from `--base-url` or
`WAROOM_BASE_URL` (default: `waroom.DefaultBaseURL`).

## Command design: follow kubectl

The command structure follows kubectl: `waroomctl VERB RESOURCE [NAME] [flags]`. When adding or
changing commands, mirror kubectl's verbs, resource naming and flags instead of inventing new ones.

- **Verbs are top-level commands; resources are arguments.** Add operations as verbs that take a
  resource (`get`, and later e.g. `describe`, `create`, `apply`, `edit`, `delete`), not as
  resource-first subcommands like `waroomctl incident list`.
- **Use kubectl's verb semantics.** `get` lists or shows resources in a compact form; `describe`
  shows a detailed human-readable view of one; `create` / `delete` / `apply` change state. If no
  kubectl verb fits, ask before introducing a new one.
- **Resources have a plural canonical name plus singular and short aliases**
  (`incidents` / `incident` / `inc`), resolved through the shared registry so every verb accepts
  the same names.
- **`NAME` identifies one item** by the API's natural key (UUID for incidents and postmortems,
  namespace for runbooks). Omitting it means "all".
- **Use kubectl flag names and meanings** when an equivalent exists: `-o/--output`
  (`table|json|yaml`), `-f/--filename`, `-l/--selector`, `-w/--watch`, `--dry-run`. Scoping flags
  play the role of `-n/--namespace` (e.g. `-s/--service` for labels).
- **Output:** the default table is for humans; `-o json|yaml` prints the full API response so
  output can be piped to `jq` / `yq`. Errors go to stderr with a non-zero exit code.
- **Shell completion** should suggest resource names (and, where cheap, item names) like kubectl.

## Waroom ecosystem

waroomctl is one of the repositories built around the Waroom public API (`/api/v0`):

| Repository | Role |
| --- | --- |
| [waroom-client-go](https://github.com/topotal/waroom-client-go) | Go SDK. `internal/ogen/` is generated with [ogen](https://ogen.dev/) from `api/openapi.yaml`, which a scheduled workflow syncs from the published spec (`https://static.waroom.com/openapi/v0.yaml`). The `waroom/` package wraps it. **Private.** |
| [terraform-provider-waroom](https://github.com/topotal/terraform-provider-waroom) | Terraform provider, also built on waroom-client-go. |
| waroomctl (this repo) | CLI, built on waroom-client-go. |

Implications for work here:

- **The API surface comes from waroom-client-go.** If an endpoint or field is missing, add it
  there (spec sync + regenerate) rather than calling the API by hand from waroomctl. waroom-client-go
  is not stable yet, so its types and method signatures can change between versions.
- **Local cross-repo development uses `go.work`.** Check out the repositories side by side
  (`../waroom-client-go`) and use a `go.work` with `use (. ../waroom-client-go)`. `go.work` and
  `go.work.sum` are gitignored; never commit them. `go.mod` must keep pointing at a released
  waroom-client-go version, which is why `task tidy` and `task release:snapshot` run with `GOWORK=off`.
- **waroom-client-go is private.** Locally, `GOPRIVATE=github.com/topotal/*` (set in `Taskfile.yaml`)
  makes Go fetch it directly with your git credentials. In CI, the ecosystem repositories share a
  GitHub App (`WAROOM_ECOSYSTEM_APP_CLIENT_ID` / `WAROOM_ECOSYSTEM_APP_PRIVATE_KEY`):
  - `.github/workflows/download-modules.yaml` mints an App token with `contents: read` on
    waroom-client-go only, runs `go mod download` without executing any repository code, and uploads
    the module cache as the `goproxy` artifact.
  - `test.yaml` and `release.yaml` download that artifact and set `GOPROXY=file://...`, so the jobs
    that build PR code never hold the App key. Keep this split when editing workflows: do not give
    the App token to a job that runs repository code. The one exception is the release job's
    token for the Homebrew tap (see [Release](#release)).
  - Fork PRs cannot use the App secrets, so the test job is skipped for them.
  - Once waroom-client-go becomes public, `download-modules.yaml` can be dropped.

## Layout

- `main.go` — calls `cmd.Execute()`.
- `cmd/root.go` — root command, global flags (`--api-key`, `--base-url`, `-o/--output`, `--debug`),
  version info injected by GoReleaser via `-ldflags`, and `newClient`.
- `cmd/get.go` — `get RESOURCE [NAME]`. Resources are registered in the `resources` map with
  aliases, a `list` func and an optional `get` func (nil when the API has no single-item endpoint).
- `internal/printer/` — renders a `printer.Table` as `table`, `json` or `yaml`. `Table.Raw` holds the
  full API response, which json/yaml print; the table columns are only for `table` output. YAML goes
  through JSON so the API's json tags decide field names.

### Code layout: follow kubectl, split by resource

The code layout follows kubectl's split between verbs, shared command plumbing and printers, with
one deliberate difference: resource logic lives per resource, not per verb.

- **Verbs**: one file per verb in `cmd/` (`get.go`, `create.go`, ...). A verb with its own
  subcommands gets its own package, like kubectl's `pkg/cmd/config` (e.g. `cmd/config/` for
  `waroomctl config ...`).
- **Shared plumbing** (kubectl's `cmdutil.Factory`): resolving settings (flags > environment
  variables > current context > defaults) and building the `*waroom.Client` happen in one place,
  `internal/clientutil/`. Verbs never read env vars or config files themselves.
- **Printers**: `internal/printer/` (kubectl's cli-runtime printers). Verbs hand it a
  `printer.Table`; they do not format output themselves.
- **Resources**: kubectl's verbs are generic because every Kubernetes resource has the same REST
  shape. Waroom's API differs per resource, so each resource needs its own code. Keep the shared
  registry (names, aliases, one func per verb, nil when unsupported) and the per-resource funcs in
  `internal/resource/`, one file per resource (e.g. `runbookrules.go` holding its list / get /
  create / delete funcs). Verbs look resources up through the registry and never switch on
  resource names.

The current code predates this split (the registry and every resource's funcs are in
`cmd/get.go`, `newClient` is in `cmd/root.go`). Move toward the layout above when touching that
code, e.g. when adding a new verb or contexts, rather than adding more to `cmd/get.go`.

### Adding a resource to `get`

1. Write `listXxx` (and `getXxx` if the API supports it) returning a `printer.Table` with
   `Headers`, `Rows` and `Raw` — in `internal/resource/<resource>.go` once that package exists,
   in `cmd/get.go` until then.
2. Register it in `resources` with plural name and aliases.
3. Use `optPage` for paging params and `formatTime` / `formatOptTime` for timestamps.

## Development

Tasks are defined in `Taskfile.yaml` ([Task](https://taskfile.dev/)):

| Command | What it does |
| --- | --- |
| `task build` | `go build ./...` |
| `task test` | `go test -cover ./...` |
| `task fmt` / `task vet` | `gofmt -s -w` / `go vet` |
| `task ci` | Same checks as CI (gofmt, vet, build, test). Run before finishing a change. |
| `task run -- get incidents` | Run the CLI locally |
| `task tidy` | `go mod tidy` with `GOWORK=off` |
| `task release:check` / `task release:snapshot` | Validate / build GoReleaser config locally |

## Release

Pushing a `v*` tag runs `release.yaml`, which publishes a GitHub release with GoReleaser
(`.goreleaser.yaml`: linux/darwin/windows × amd64/arm64).

GoReleaser also updates `Casks/waroomctl.rb` in
[topotal/homebrew-tap](https://github.com/topotal/homebrew-tap), the org-wide tap
(`brew install topotal/tap/waroomctl`). Pre-release tags skip the tap (`skip_upload: auto`).

- **Completions**: `scripts/completions.sh` runs as a GoReleaser before hook, writes
  `completions/waroomctl.{bash,zsh,fish}` (gitignored), and the archives and cask include them.
- **Gatekeeper**: the binary is not signed, so the cask's postflight removes the quarantine
  attribute with `xattr`. Replace this with GoReleaser `notarize` once we sign with a Developer ID.
- **Tap token**: the release job mints an ecosystem App token scoped to `homebrew-tap`
  (`contents: write`) and passes it as `HOMEBREW_TAP_GITHUB_TOKEN`. This is an exception to the
  "no App credentials in jobs that run repository code" rule, accepted because waroomctl is the
  only CLI in the tap and `v*` tags are restricted by a ruleset. If other CLIs join the tap, move
  the push to a separate job that builds nothing (`homebrew_casks.skip_upload`).

## Conventions

- Code, comments and commit messages are in English. Match the surrounding comment density.
- Pin GitHub Actions by commit SHA with a version comment. Dependency updates come from Renovate.
- Do not hard-code API keys or tenant-specific data (incident titles, service names, etc.) in code,
  tests or docs. Waroom is multi-tenant; use placeholders in examples.
