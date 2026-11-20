# waroomctl

A kubectl-like CLI for the [Waroom](https://waroom.com/) API.

Run `waroomctl --help` for usage examples, and `waroomctl VERB --help` for each command.

## Installation

With [Homebrew](https://brew.sh/) (macOS / Linux), which also installs shell completions for bash,
zsh and fish:

```sh
brew install topotal/tap/waroomctl
```

Or download the archive for your OS and architecture (linux / darwin / windows, amd64 / arm64) from
[GitHub Releases](https://github.com/topotal/waroomctl/releases), extract it, and put `waroomctl`
on your `PATH`. The macOS binaries are signed and notarized.

Or build it from source with Go (version in `go.mod`):

```sh
go install github.com/topotal/waroomctl@latest
```

## Getting started

All you need is a Waroom API key in `WAROOM_API_KEY`:

```sh
export WAROOM_API_KEY=<your-api-key>
waroomctl get incidents
waroomctl get labels -s my-service
```

### Using contexts

To save a default service, or to switch between several Waroom organizations or API keys, use
[contexts](#contexts). Write a starter config file and set its default service:

```sh
waroomctl config init                 # writes a "default" context reading $WAROOM_API_KEY
waroomctl config set-context --current --service my-service
waroomctl get labels                  # uses the context's service
```

Add another context and switch to it:

```sh
waroomctl config set-context other --api-key-env OTHER_WAROOM_API_KEY --service other-service
waroomctl config use-context other
```

The `WAROOM_API_KEY` and `WAROOM_BASE_URL` environment variables take precedence over the context,
so while they are set every context uses them. To switch between API keys, have each context read
its own variable (or use `--api-key-command`) and leave `WAROOM_API_KEY` unset:

```sh
waroomctl config set-context default --api-key-env DEFAULT_WAROOM_API_KEY
```

## Contexts

Like kubeconfig contexts, a context bundles which Waroom to talk to (base URL), where to get the
API key from and the default service for `-s/--service`.

`config init` refuses to overwrite an existing config file; pass `--force` to start over. The
starter file is:

```yaml
contexts:
- api-key-env: WAROOM_API_KEY
  name: default
current-context: default
```

Manage more contexts with the other `config` subcommands:

```sh
waroomctl config set-context org-a --api-key-env ORG_A_WAROOM_API_KEY --service my-service
waroomctl config set-context org-b --api-key-command "op read op://<vault>/<item>/api-key"
waroomctl config use-context org-a
waroomctl config set-context --current --service other-service
waroomctl config get-contexts
waroomctl config current-context
waroomctl config view
waroomctl config delete-context org-b

waroomctl get labels                  # uses the current context's service
waroomctl get incidents --context org-b
```

The config file is `~/.config/waroomctl/config.yaml` (`$XDG_CONFIG_HOME/waroomctl/config.yaml`
when set; override with `WAROOMCTL_CONFIG`):

```yaml
current-context: org-a
contexts:
  - name: org-a
    api-key-env: ORG_A_WAROOM_API_KEY
    service: my-service
  - name: org-b
    api-key-command: op read op://<vault>/<item>/api-key
```

| Field | Description |
| --- | --- |
| `current-context` | Context used when `--context` is not given. |
| `contexts[].name` | Context name, unique within the file. |
| `contexts[].base-url` | Waroom API base URL, scheme and host only (the client adds `/api/v0`). Omit for the default. |
| `contexts[].api-key-env` | Environment variable to read the API key from. |
| `contexts[].api-key-command` | Shell command whose stdout is the API key, e.g. a password manager CLI. Exclusive with `api-key-env`. |
| `contexts[].service` | Default for `-s/--service`. |

API keys are never stored in the file. Each context reads its key from an environment variable
(`api-key-env`) or from the stdout of a shell command (`api-key-command`); a plain `api-key` field
is rejected. `api-key-command` runs only when a command calls the API.

You can edit the file by hand, but like `kubectl config`, the `waroomctl config` commands rewrite
the whole file: comments are dropped and keys are sorted.

Settings are resolved as flag > environment variable > current context > default:

| Setting | Flag | Environment variable | Context field |
| --- | --- | --- | --- |
| Base URL | `--base-url` | `WAROOM_BASE_URL` | `base-url` |
| API key | `--api-key` | `WAROOM_API_KEY` | `api-key-env` / `api-key-command` |
| Service | `-s/--service` | | `service` |

## Editing resources

`waroomctl edit RESOURCE [NAME]` works like `kubectl edit`: it opens the writable fields of the item
as YAML in your editor and, when you save and close it, sends the fields you changed. The editor is
`$WAROOMCTL_EDITOR`, then `$EDITOR`, then `vi`; it may include arguments (e.g. `code --wait`).
Saving the file unchanged or empty cancels the edit. If the update fails, the editor reopens with
the error at the top; save it unchanged to give up (a copy of your changes is kept).

## Describing resources

`waroomctl describe RESOURCE [NAME]` works like `kubectl describe`: it shows one item in a
human-readable form, including what `get` only previews, such as the full markdown of a template.
Without NAME, it describes every item (e.g. `waroomctl describe postmortemtemplates`). Like `kubectl describe`, it has no `-o`; use `get -o json|yaml` for machine-readable output.

## Development

See [DEVELOPMENT.md](DEVELOPMENT.md) for building, testing and checking against a running Waroom.
