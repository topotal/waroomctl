# AGENTS.md

Context for AI coding agents working on this repository.

## Project

waroomctl is a kubectl-like CLI for the [Waroom](https://waroom.com/) API, built with
[cobra](https://github.com/spf13/cobra) on top of
[waroom-client-go](https://github.com/topotal/waroom-client-go).

Usage examples live in the root command's help (`Long` in `cmd/root.go`, shown by `waroomctl --help`).

Settings are resolved as flag > environment variable > current context > default:

| Setting | Flag | Environment variable | Context field | Default |
| --- | --- | --- | --- | --- |
| Base URL | `--base-url` | `WAROOM_BASE_URL` | `base-url` | `waroom.DefaultBaseURL` |
| API key | `--api-key` | `WAROOM_API_KEY` | `api-key-env` / `api-key-command` | none |
| Service | `-s/--service` | | `service` | none |

Contexts (kubectl-style, managed with `waroomctl config ...`) live in
`~/.config/waroomctl/config.yaml` (`$XDG_CONFIG_HOME` is honored; override with
`WAROOMCTL_CONFIG`). `--context NAME` picks one for a single command. The config file never holds
an API key: a context names an environment variable (`api-key-env`) or a command whose stdout is
the key (`api-key-command`), and a plain `api-key` field is rejected on load.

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
  the same names. The first alias is the singular name.
- **Write resource names the way kubectl users do**: plural when listing (`get incidents`),
  singular when acting on one item (`get incident <uuid>`, `create label`, `delete label`). Help
  text, examples and completion for single-item verbs (`create`, `delete`, `edit`) show the
  singular name; the registry key and the client-coverage `resource=` marker stay plural.
- **`NAME` identifies one item** by the API's natural key (UUID for incidents and postmortems,
  namespace for runbooks). Omitting it means "all". When the key is a UUID, also accept the item's
  name if it is unique within its scope (e.g. labels within a service; check the backend's uniqueness
  validation), resolving it through List. Ask before doing this when names are not unique or
  uniqueness cannot be confirmed.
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
| [waroom-client-go](https://github.com/topotal/waroom-client-go) | Go SDK. `internal/ogen/` is generated with [ogen](https://ogen.dev/) from `api/openapi.yaml`, which a scheduled workflow syncs from the published spec (`https://static.waroom.com/openapi/v0.yaml`). The `waroom/` package wraps it. |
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
- **Only release jobs on main hold the App key.** The ecosystem GitHub App
  (`WAROOM_ECOSYSTEM_APP_CLIENT_ID` / `WAROOM_ECOSYSTEM_APP_PRIVATE_KEY`) opens the release PR and
  pushes the `v*` tag. Its key is a secret of the `release` environment, which only main can use,
  and the tagpr job runs no repository code. Keep it that way when editing workflows: do not give
  the App token to a job that runs repository code, and do not set `tagpr.command` /
  `tagpr.postVersionCommand`. The one exception is the release job's token for the Homebrew tap
  (see [Release](#release)).

### Reporting bugs and checking API behavior

waroom-client-go is the entry point for bug reports and API behavior questions across the
ecosystem. When a bug or unexpected behavior may come from the API or the client rather than from
this repository's own code (an unexpected status code or error message, a missing or wrong field, a
mismatch with the spec, behavior you need to confirm before implementing):

1. **Search existing issues first** in waroom-client-go and
   [waroom-backend](https://github.com/topotal/waroom-backend), including closed ones:
   `gh search issues --repo topotal/waroom-client-go --repo topotal/waroom-backend "<keywords>"`.
   If one already covers it, link it instead of filing a duplicate. waroom-backend is private; if
   you cannot access it, search waroom-client-go only.
2. **File new issues in waroom-client-go**, not in waroom-backend or
   [waroom](https://github.com/topotal/waroom), even when the cause looks like the backend.
   Include the command you ran, the request and response (`--debug`), expected vs actual
   behavior, and the output of `waroomctl version` (waroomctl and waroom-client-go versions and
   `waroom.APISpecVersion`). Use placeholders for tenant data and never paste API keys.
3. **Leave the upstream decision to waroom-client-go.** Whether a waroom-backend or waroom issue is
   needed is decided from the waroom-client-go issue; do not file there directly from this
   repository.

Bugs that are clearly in this repository's own code (flag handling, output formatting, config) are
filed here as usual, with the same rules: placeholders for tenant data, no API keys.

## Layout

- `main.go` — calls `cmd.Execute()`.
- `cmd/root.go` — root command, global flags (`--api-key`, `--base-url`, `--context`,
  `-o/--output`, `--debug`) bound to the shared `clientutil.Factory`, and version info injected by
  GoReleaser via `-ldflags`.
- `cmd/version.go` — `version`, like `kubectl version`: prints that version info, the
  waroom-client-go version (from the build info) and the OpenAPI spec version it was generated from
  (`waroom.APISpecVersion`); `-o json|yaml` supported.
- `cmd/config/` — `config init|set-context|use-context|get-contexts|current-context|view|delete-context`.
- `internal/clientutil/` — `Factory`: resolves settings (`Settings`), the API key
  (`ResolveAPIKey`, which runs `api-key-command` only when a client is built) and builds the client.
- `internal/config/` — config file load/save and validation.
- `cmd/get.go` — `get RESOURCE [NAME]`. Scope flags (`-s/--service`, `--incident`) are shared by
  every resource, like kubectl's `-n`.
- `cmd/create.go` — `create RESOURCE [NAME]`, built as one subcommand per resource (like
  `kubectl create deployment`) so each shows only the flags its resource registers. NAME is
  required unless the resource sets `CreateWithoutName`. Completion and the error for unsupported
  resources list only resources with a `Create` func.
- `cmd/delete.go` — `delete RESOURCE [NAME]`. NAME is required unless the resource sets
  `Singleton`. Prints `<resource> "<name>" deleted` (`<resource> deleted` for a singleton; the API
  returns no body, so `-o` does not apply). Completion and the error for unsupported resources list only
  resources with a `Delete` func.
- `cmd/edit.go` — `edit RESOURCE [NAME]`, like `kubectl edit`: opens the item's writable fields as
  YAML in the editor (`$WAROOMCTL_EDITOR`, `$EDITOR`, then vi), sends the changed fields, and reopens
  the editor with the error when the update fails. NAME is required unless the resource sets
  `Singleton`. Prints `<resource> "<name>" edited` in table mode and
  the updated object with `-o json|yaml`. Completion and the error for unsupported resources list
  only resources with an `Edit`.
- `cmd/describe.go` — `describe RESOURCE [NAME]`, like `kubectl describe`: prints one item through
  `printer.PrintDescription`, including fields `get` only previews (e.g. a template's full markdown).
  Without NAME it describes every item (`printer.PrintDescriptions`) when the resource has
  `DescribeAll`, like `kubectl describe pods`, and NAME is required otherwise; a `Singleton` takes
  no NAME. Like kubectl, it has no `-o`; `-o json|yaml` is an error pointing to `get`. Completion and the error for unsupported resources list only
  resources with a `Describe` func.
- `internal/editor/` — launches the editor command through the shell.
- `internal/resource/` — the resource registry (`resource.go`: `Resource`, `Lookup`, `All`, shared
  option types and helpers) and one file per resource holding its registry entry and its list /
  get / create / delete / edit / describe funcs (e.g. `actionitems.go`).
- `internal/printer/` — renders a `printer.Table` as `table`, `json` or `yaml`. `Table.Raw` holds the
  full API response, which json/yaml print; the table columns are only for `table` output. YAML goes
  through JSON so the API's json tags decide field names.
  `printer.PrintDescription` prints a `printer.Description` (`Name:  value` lines, plus `Block`
  fields such as a markdown blob as sections printed as is) for `describe`.

### Code layout: follow kubectl, split by resource

The code layout follows kubectl's split between verbs, shared command plumbing and printers, with
one deliberate difference: resource logic lives per resource, not per verb.

- **Verbs**: one file per verb in `cmd/` (`get.go`, `create.go`, ...). A verb with its own
  subcommands gets its own package, like kubectl's `pkg/cmd/config` (e.g. `cmd/config/` for
  `waroomctl config ...`). Verb files hold only command wiring; they do not grow per resource.
- **Shared plumbing** (kubectl's `cmdutil.Factory`): resolving settings (flags > environment
  variables > current context > defaults) and building the `*waroom.Client` happen in one place,
  `internal/clientutil/`. Verbs never read env vars or config files themselves.
- **Printers**: `internal/printer/` (kubectl's cli-runtime printers). Verbs hand it a
  `printer.Table` (or a `printer.Description` for `describe`); they do not format output themselves.
- **Resources**: kubectl's verbs are generic because every Kubernetes resource has the same REST
  shape. Waroom's API differs per resource, so each resource needs its own code. The registry
  (names, aliases, one func per verb, nil when unsupported) and the per-resource funcs live in
  `internal/resource/`, one file per resource. Verbs look resources up through the registry and
  never switch on resource names.
- **Flags**: scope flags are shared by every resource of `get` / `delete` (`resource.AddScopeFlags`).
  Request fields are per resource: a resource's `Create` registers its own flags, so they never
  pile up on a shared options struct.

Verbs get settings and clients from `factory`, and default `-s/--service` to `Settings.Service`
when the flag is empty.

### Adding a resource

Create `internal/resource/<resource>.go` with a `var xxx = Resource{Name: ..., Aliases: ...}`
entry holding the funcs below, and add it to `registry` in `resource.go`. Tests go in
`internal/resource/<resource>_test.go`, calling the funcs directly with `newTestClient`
(`internal/resource/helpers_test.go`) for a fake API.

- **get**: `listXxx(ctx, c, GetOptions)` (and `getXxx(ctx, c, GetOptions, name)` if the API
  supports it) returning a `printer.Table` with `Headers`, `Rows` and `Raw`. Use `optPage` for
  paging params and `formatTime` / `formatOptTime` for timestamps.
- **describe**: add it together with `get` when the `get` table cannot show what a user reads the
  item for: a markdown blob or other long text that `get` only previews (`blobPreview`) or leaves
  out. `describeXxx(ctx, c, Scope, name)` returns a `printer.Description`: the same identifying
  fields as the `get` columns (`formatTime` for timestamps), then the long text in full as a `Block`
  field (`blobField` for a markdown blob). NAME is parsed and validated like `get`'s. For a
  non-singleton, also set `DescribeAll` (`describeAllXxx(ctx, c, Scope)`) so `describe` without NAME
  shows every item; read all pages of List (see `describeAllPostmortemTemplates`).
- **create**: `createXxx(ctx, c, xxxCreateOptions, name)` returning the created object as a
  `printer.Table` (same columns as its `get`, `Raw` set to the response), plus
  `newCreateXxx(fs, s) CreateFunc` that registers the resource's flags (scope flags through
  `addServiceFlag` / `addIncidentFlag`, which bind to `s` so the verb can apply the context's
  service) and returns a closure calling `createXxx`. Validate required flags in `createXxx` before
  calling the API, using the shared helpers such as `requireService` (which gives
  `--service is required for labels (or set a service in the context)`). When the API assigns the
  item's key (e.g. runbook rules get a UUID), set `CreateWithoutName: true`: `create` then takes no
  NAME and passes `""`, and the fields come from flags.
- **Singletons**: when there is one item per scope (per service, like incident document templates,
  or per organization, like the incident description template), set `Singleton: true`. `get` lists
  it without NAME, and `delete` / `edit` / `describe` take no NAME and pass `""`; the scope flags
  identify it.
- **delete**: `deleteXxx(ctx, c, Scope, name) error`. NAME is required (unless `Singleton`) and
  identifies one item; never delete "all". Validate required flags and NAME (e.g. UUID parsing) before calling the API.
- **edit**: an `&Editor{Fetch: fetchXxxEdit, Update: updateXxx}`. `fetchXxxEdit(ctx, c, Scope, name)`
  returns a struct of only the fields the update API takes (`xxxEdit`); the verb opens it as YAML.
  `updateXxx(ctx, c, Scope, name, orig, edited)` gets both documents as JSON, decodes the edited one
  with `decodeEdited` (unknown fields are errors), validates it, sends only the changed fields, and
  returns `ErrNoChanges` when nothing changed. It returns the updated object like `create`.
- A new scope flag goes in `Scope` and `AddScopeFlags` (plus an `addXxxFlag` helper for `create`).

Tests for verb wiring (unsupported resources, flags reaching the funcs, output) go in
`cmd/<verb>_test.go`, using `useFakeAPI` (`cmd/helpers_test.go`).

## Development

The human-facing developer guide is [DEVELOPMENT.md](DEVELOPMENT.md). It lists the test data that
cannot be set up or cleaned up through the API (users, webhook configurations, Slack channels);
read it before a live check against Waroom.

Tasks are defined in `Taskfile.yaml` ([Task](https://taskfile.dev/)):

| Command | What it does |
| --- | --- |
| `task build` | `go build ./...` |
| `task build:bin` | Build `./bin/waroomctl` in this checkout (use in worktrees instead of `task install`) |
| `task test` | `go test -cover ./...` |
| `task fmt` / `task vet` | `gofmt -s -w` / `go vet` |
| `task ci` | Same checks as CI (gofmt, vet, build, test). Run before finishing a change. |
| `task run -- get incidents` | Run the CLI locally |
| `task tidy` | `go mod tidy` with `GOWORK=off` |
| `task release:check` / `task release:snapshot` | Validate / build GoReleaser config locally |

## Release

`release.yaml` runs [tagpr](https://github.com/Songmu/tagpr) on every push to `main`: it keeps a
release pull request open that bumps the version and adds the `CHANGELOG.md` entry (generated from
the merged pull requests, grouped by the labels in `.github/release.yml`). Merging it tags `main`,
and GoReleaser publishes the GitHub release (`.goreleaser.yaml`: linux/darwin/windows × amd64/arm64).
Do not push tags or edit `CHANGELOG.md` by hand; label pull requests (`enhancement`, `bug`, ...) so
they land in the right section. The tagpr job holds the App token, so never set `tagpr.command` /
`tagpr.postVersionCommand` in `.tagpr`.

The release job also runs in the `release` environment, which only main can use and which holds
the macOS signing secrets. It updates `Casks/waroomctl.rb` in
[topotal/homebrew-tap](https://github.com/topotal/homebrew-tap), the org-wide tap
(`brew install topotal/tap/waroomctl`). Pre-release tags skip the tap (`skip_upload: auto`).

- **Completions**: `scripts/completions.sh` runs as a GoReleaser before hook, writes
  `completions/waroomctl.{bash,zsh,fish}` (gitignored), and the archives and cask include them.
  The cask only links these files; it runs no install-time script.
- **Signing**: GoReleaser `notarize` signs the darwin binaries with a Developer ID and notarizes
  them, so Gatekeeper allows them. It is skipped when `MACOS_SIGN_P12` is not set (e.g.
  `task release:snapshot`).
- **Tap token**: the release job mints an ecosystem App token scoped to `homebrew-tap`
  (`contents: write`) and passes it as `HOMEBREW_TAP_GITHUB_TOKEN`. This is an exception to the
  "no App credentials in jobs that run repository code" rule, accepted because waroomctl is the
  only CLI in the tap and the job only runs for tags on main. If other CLIs join the tap, move the
  push to a separate job that builds nothing (`homebrew_casks.skip_upload`).

## Conventions

- Code, comments and commit messages are in English. Match the surrounding comment density.
- Tests use [testify](https://github.com/stretchr/testify): `require` when the test cannot go on
  after a failure (setup, errors before using a result), `assert` for the checks themselves.
- Pin GitHub Actions by commit SHA with a version comment. Dependency updates come from Renovate.
- Do not hard-code API keys or tenant-specific data (incident titles, service names, etc.) in code,
  tests or docs. Waroom is multi-tenant; use placeholders in examples.
