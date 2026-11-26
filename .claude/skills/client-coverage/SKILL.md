---
name: client-coverage
description: Compare the waroom-client-go API (the version pinned in go.mod) against the commands implemented in waroomctl, and list what is unimplemented, not planned, and implemented. After confirmation, create one GitHub issue per unimplemented `VERB RESOURCE` candidate. Use when asked to find unimplemented commands, check client-go coverage, turn the diff into issues after bumping the client, or "client-coverage".
---

# client-coverage

Find the client methods provided by waroomctl's pinned waroom-client-go that no waroomctl command uses yet, group them into kubectl-style `VERB RESOURCE` candidates, and file an issue per candidate.

## Source of truth

Coverage is tracked **per client method** (`<Service>.<Method>`); issues group methods by `VERB RESOURCE`.

| Status | How it is determined |
| --- | --- |
| Implemented | The method is called from `cmd/*.go` or `internal/resource/*.go` (script status `used`) |
| Unimplemented (has issue) | The method is listed in the marker of an **open** issue |
| Not planned | The method is listed in the marker of an issue **closed as not_planned** |
| Unimplemented (no issue) | None of the above (script status `unused`) → candidate for a new issue |

Methods with status `alias-of <Field.Method>` only delegate to another method (e.g. `IncidentService.ListActionItems` → `ActionItems.List`). Do not make candidates for them; they share the status of their target.

The marker is an HTML comment embedded in the issue body, so matching still works if the title changes:

```
<!-- client-coverage: verb=create resource=labels methods=LabelService.Create -->
```

- `verb` is the waroomctl verb (`get`, `create`, `delete`, ...)
- `resource` is the plural canonical resource name in the resource registry (`internal/resource/`), existing or to be added
- `methods` is the comma-separated list of `<Service>.<Method>` the command will call. **Matching is per method**, so a method added to the client later becomes a new candidate even if an issue for the same `VERB RESOURCE` exists

To decide not to support something, comment the reason and then **Close as not planned**. The skill excludes its methods from new-issue candidates, but **always lists them with the reason in every report** (the section is shown even when empty). If an issue is closed as completed but some of its methods are still `unused`, report it as an inconsistency.

## Steps

### 1. Collect the client API and waroomctl's usage

```sh
"${CLAUDE_SKILL_DIR}/scripts/list-client-api.sh"
```

- `go.work` may point to `../waroom-client-go` (a local checkout), so the script uses `GOWORK=off` to read **the version pinned in go.mod**. Unreleased APIs in the local checkout are out of scope.
- It prints each client method with its status, the existing verbs (top-level commands), and the resource registry with the verb funcs each resource has.
- For signatures and type details, read `waroom/*.go` and `waroom/types.go` under the `source` directory printed by the script.

### 2. Map methods to `VERB RESOURCE` candidates

Follow the kubectl rules in AGENTS.md ("Command design: follow kubectl"). This cannot be done mechanically; use the following as guidelines.

| Client method | Command | Notes |
| --- | --- | --- |
| `List` | `get RESOURCE` | |
| `Get` | `get RESOURCE NAME` | NAME is the API's natural key (UUID, namespace, ...) |
| `Create` | `create RESOURCE` | Fields as flags; `-f/--filename` when the body is large (templates, markdown) |
| `Delete` | `delete RESOURCE NAME` | |
| `Update` / `Put` (whole object) | `edit RESOURCE NAME` | Needs a way to read the current object (Get, or List + filter). Otherwise Needs decision |
| Single-field updates (`UpdateSeverity`, `UpdateStatus`, `UpdateCommander`, `UpdateResponders`, `UpdateIncidentService`, `UpdateIncidentLabels`, ...) | Needs decision | Candidates: `label`, `set <field>`, `patch`. A verb that does not exist in waroomctl yet must be agreed with the user first (AGENTS.md) |
| Actions that are not CRUD (`CreateMetrics`, ...) | Needs decision | |

- **One issue per `VERB RESOURCE`.** Group all methods the command calls (e.g. `get runbookrules` → `RunbookRuleService.List`). If a resource already has `get` via List but not Get, the candidate is `get RESOURCE` with only the Get method.
- **Resource naming**: plural canonical name plus singular and short aliases (`incidents` / `incident` / `inc`). Reflect parent/child relationships in the name, following existing names. Settings attached once per parent, such as `*NotificationSlackChannel` / `*IncidentDocumentTemplate` / `*ArchitectureContext` on `ServiceService`, become their own resource scoped by `-s/--service`. Children of an incident (action items, postmortem template of a postmortem) are scoped by a parent flag in the same way.
- **Record API constraints in notes**: no `Get` (single item must come from List), required parent scope, singleton shape, paging params, fields the table should show. These go into the report's notes column and the issue's "Implementation notes".
- **`describe` goes with `get`.** `describe` calls the same `List` / `Get` methods as `get`, so it never becomes a candidate of its own. When the response has a markdown blob or other long text that a `get` table can only preview or leave out (AGENTS.md "Adding a resource" → describe), add "Also add `describe <resource>`" to the `get` candidate's notes. For a resource that already has `get` and such text but no `describe` in the registry, list it under Inconsistencies as "`describe <resource>` missing" instead of filing an issue; implement-candidate adds it in the next PR that touches the resource.
- **New verbs**: if the candidate's verb is not in the script's verb list yet, note "introduces the `<verb>` verb" — that issue also adds the top-level command.
- Unlike Terraform, operational data (incidents, postmortems, action items) is a good fit for a CLI; do not treat it as Needs decision just for being operational.

### 3. Match against existing issues

```sh
gh issue list --state all --limit 200 --search 'in:body "client-coverage:"' \
  --json number,title,state,stateReason,closedAt,url,body
```

The search also returns the tracking issue (marker `client-coverage: tracking`); exclude it from matching. Match each method against the `methods=` lists in the markers and classify it according to the "Source of truth" table. The marker, not the label, is authoritative; if a marked issue lacks the `command-candidate` label, list it under Inconsistencies.

For each issue classified as not planned, check its reason and whether it needs reconsideration:

```sh
gh issue view <number> --json closedAt,comments \
  -q '.closedAt as $c | [.comments[] | select(.createdAt <= $c)] | last | .body'
```

- **Reason**: summarize the last comment up to the close time in one line. If there is no comment, write "No reason given" (a not-planned close without a reason should be revisited)
- **Reconsider flag**: if the version in the issue body's `client:` line differs from the currently pinned version, and the listed methods' signatures changed in between, mark it "Reconsider". Get both versions' sources with `GOWORK=off go mod download -json <mod>@<ver>` and compare

Also look for the tracking issue (the open issue whose body contains `<!-- client-coverage: tracking -->`, titled "Planned commands"). If there is none, propose creating it in step 5.

### 4. Report

Present the following to the user.

```
client: github.com/topotal/waroom-client-go@<version>
To create N / Needs decision N / Has issue N / Not planned N (Reconsider N, No reason N) / Implemented N
(counts are per VERB RESOURCE candidate; Implemented counts methods)

## Unimplemented (no issue) — candidates
| command | methods | notes |

## Needs decision
| proposed command | methods | why / options |

## Unimplemented (has issue)
| command | methods | issue |

## Not planned (always shown)
| command | methods | issue | closed | reason | reconsider |

## Implemented
| method | command |

## Inconsistencies
(closed as completed but methods still unused, marker without label, marker method that no longer exists in the client, etc.)
```

### 5. Create issues

After showing the report, **ask the user which candidates to file before creating anything** (Needs decision items only when explicitly selected, with the command shape the user chose). Even when creating in bulk, present the list of titles and get approval first. In the same question, ask to create the `command-candidate` label and the tracking issue if they do not exist yet.

Title: `[<verb>] <resource>` (e.g. `[create] labels`, `[get] runbookrules`)

Labels: `command-candidate` (marks issues managed by this skill) and `enhancement`. If `command-candidate` is missing and the user approved, create it:

```sh
gh label create command-candidate --description "waroomctl command candidate from client-coverage" --color 1d76db
```

Body template:

```markdown
<!-- client-coverage: verb=<verb> resource=<resource> methods=<Service.Method>,... -->

## Summary

Implement `waroomctl <verb> <resource>`.

- client: `github.com/topotal/waroom-client-go@<version>`
- Client methods: `<Service>.<Method>`, ...
- Usage: `waroomctl <verb> <resource> [NAME] [flags]`
- Aliases: `<singular>`, `<short>` (only when the resource is new)

## Implementation notes

<API constraints and design decisions the implementer must handle, taken from the report's notes column. Omit this section if there are none. Examples:>
- Introduces the `<verb>` verb: add `cmd/<verb>.go` and a `<Verb>` func field on `resource.Resource` in the shared registry.
- No `Get` API: `get <resource> NAME` must find the item via `List`; "not found in List" is a not-found error.
- Scoped by a parent: required `-s/--service` (or `--incident`) flag, like `get labels`.
- Singleton per parent: NAME is not used; the parent flag identifies the object.
- Also add `describe <resource>`: the response has a markdown blob / long text the `get` table only previews.

## TODO

- [ ] Add the verb command if it does not exist yet
- [ ] Register / extend the resource in the resource registry (`internal/resource/`: aliases, verb func)
- [ ] Implement with table columns for humans and `Raw` for `-o json|yaml`
- [ ] `get` only: add `describe` too when the notes ask for it
- [ ] Shell completion (resource names; item names where cheap)
- [ ] Unit tests against a fake API server
- [ ] Verify against a running Waroom
- [ ] Update the `cmd/root.go` help examples (and README / AGENTS.md if the verb changes)

## If we decide not to support this

Comment the reason and **Close as not planned**. The client-coverage skill treats its methods as "Not planned", stops proposing them, and keeps listing them with the reason in every report.
```

Create:

```sh
gh issue create --title '<title>' --body-file <scratchpad>/<verb>-<resource>.md \
  --label command-candidate --label enhancement
```

If the user approved creating the tracking issue, create it with the body `<!-- client-coverage: tracking -->` followed by a one-line description ("Issues created by the client-coverage skill are linked here as sub-issues.").

### 6. Link as sub-issues of the tracking issue

Only when the tracking issue exists. `sub_issue_id` is the REST `id`, not the issue number.

```sh
child_id=$(gh api repos/{owner}/{repo}/issues/<child-number> -q .id)
gh api -X POST repos/{owner}/{repo}/issues/<parent-number>/sub_issues -F sub_issue_id="$child_id"
```

Finally, report the URLs of the created issues.
