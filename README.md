# waroomctl

A kubectl-like CLI for the [Waroom](https://waroom.com/) API.

```sh
waroomctl get incidents
waroomctl get incident <uuid> -o yaml
waroomctl describe postmortem <uuid>
waroomctl get labels --service my-service
waroomctl create service my-service
waroomctl create label my-label --service my-service --color "#ff0000"
waroomctl edit label my-label --service my-service
waroomctl edit postmortemdefaulttemplate
waroomctl describe postmortemdefaulttemplate
waroomctl delete label my-label --service my-service
waroomctl create runbookrule --service my-service --pattern "^DB" --priority 10 --runbook my-runbook
waroomctl delete runbookrule <uuid> --service my-service
waroomctl get actionitems --incident <incident-uuid>
waroomctl create actionitem "Fix the alert threshold" --incident <incident-uuid>
waroomctl delete actionitem <uuid> --incident <incident-uuid>
waroomctl create runbook my-runbook -f runbook.md
waroomctl edit runbook my-runbook
waroomctl describe runbook my-runbook
waroomctl delete runbook my-runbook
waroomctl create postmortemtemplate --title "Default" -f template.md
waroomctl describe postmortemtemplate <uuid>
waroomctl edit postmortemtemplate <uuid>
waroomctl delete postmortemtemplate <uuid>
waroomctl edit incidentdescriptiontemplate
waroomctl delete incidentdescriptiontemplate
waroomctl edit architecturecontext --service my-service
waroomctl describe architecturecontext --service my-service
```

## Contexts

Like kubeconfig contexts, a context bundles which Waroom to talk to (base URL), where to get the
API key from and the default service for `-s/--service`.

To get started, write a starter config file and point it at your Waroom:

```sh
waroomctl config init                 # writes a "default" context reading $WAROOM_API_KEY
waroomctl config set-context --current --service my-service
export WAROOM_API_KEY=<your-api-key>
waroomctl get incidents
```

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
waroomctl config set-context local --base-url http://localhost:3001 --api-key-env WAROOM_API_KEY_LOCAL --service my-service
waroomctl config set-context prod --api-key-command "op read op://<vault>/<item>/api-key"
waroomctl config use-context local
waroomctl config set-context --current --service other-service
waroomctl config get-contexts
waroomctl config current-context
waroomctl config view
waroomctl config delete-context prod

waroomctl get labels                  # uses the current context's service
waroomctl get incidents --context prod
```

The config file is `~/.config/waroomctl/config.yaml` (`$XDG_CONFIG_HOME/waroomctl/config.yaml`
when set; override with `WAROOMCTL_CONFIG`):

```yaml
current-context: local
contexts:
  - name: local
    base-url: http://localhost:3001
    api-key-env: WAROOM_API_KEY_LOCAL
    service: my-service
  - name: prod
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

Note that `WAROOM_API_KEY` / `WAROOM_BASE_URL` override the context, so unset them when you
switch between tenants with contexts.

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
