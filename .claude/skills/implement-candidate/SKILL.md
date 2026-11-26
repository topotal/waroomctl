---
name: implement-candidate
description: Implement a waroomctl command (`VERB RESOURCE`) from a `command-candidate` issue created by the client-coverage skill — verb command, resource registry, table/json/yaml output, completion, unit tests and a live check against Waroom — then open a PR. Use when asked to implement a command-candidate issue, "implement #12", "create labels を実装して", or "implement-candidate".
argument-hint: "<issue-number>"
arguments: [issue]
---

# implement-candidate

Implement the command described by issue #$issue, following AGENTS.md ("Command design: follow kubectl") and the patterns in `cmd/get.go` and `internal/resource/`.

Read `${CLAUDE_SKILL_DIR}/../client-coverage/SKILL.md` for the issue marker format. Always refer to skill files through `${CLAUDE_SKILL_DIR}`: the work happens in a worktree checked out from `origin/main`, which may not contain these skill files. Invoking this skill authorizes the commit, push, and PR in step 9; do not do any other outward-facing action (closing the issue, merging) unless asked.

## 0. Preflight

```sh
gh issue view $issue --json number,title,state,labels,body,url
```

- The issue must be open, have the `command-candidate` label, and contain the marker `<!-- client-coverage: verb=<verb> resource=<resource> methods=<...> -->`. Otherwise stop and tell the user.
- From the marker, derive `verb`, `resource` (plural canonical name) and `methods`.
- Check that it is not already implemented: run `"${CLAUDE_SKILL_DIR}/../client-coverage/scripts/list-client-api.sh"` and confirm every method in `methods` is `unused`. If some are `used`, tell the user which and stop.
- Work in a dedicated git worktree so the user's current checkout (its branch, uncommitted changes, `go.work`) is left untouched:
  ```sh
  git fetch origin main
  git worktree list                       # reuse it if .claude/worktrees/<verb>-<resource> already exists
  git worktree add -b feat/<verb>-<resource> .claude/worktrees/<verb>-<resource> origin/main
  cd .claude/worktrees/<verb>-<resource>
  ```
  - If the branch already exists without a worktree, use `git worktree add .claude/worktrees/<verb>-<resource> feat/<verb>-<resource>` instead.
  - Make sure the worktree does not show up as untracked in the main checkout: if `git check-ignore -q .claude/worktrees/x` fails, append `.claude/worktrees/` to `$(git rev-parse --git-common-dir)/info/exclude` (local only; do not edit `.gitignore` in this PR).
  - All later steps run inside the worktree. The worktree is nested in the main checkout, so Go would pick up the main checkout's `go.work` (and fail with "main module does not contain package"). Export `GOWORK=off` for every `go` / `task` command so builds use the client version pinned in go.mod, the same as CI.
- Confirm the client version in the issue's `client:` line matches the version pinned in go.mod. If not, re-check the methods in step 2 and mention the difference to the user.

### Waroom connectivity

The live check (step 6) runs the built CLI against a Waroom. Check it up front so a missing server is found before the implementation, not at the end.

The live check uses a waroomctl context (DEVELOPMENT.md "Checking against a running Waroom"): each context names a base URL and the environment variable or command that provides the API key. List them; the output shows only the variable name or command, never the key:

```sh
GOWORK=off go run . config get-contexts
```

Pick the context (`CTX`): propose the current one and have the user confirm it. Its `BASE URL` must be set; an empty one falls back to `waroom.DefaultBaseURL`, so do not run against the default by accident. If `WAROOM_API_KEY` or `WAROOM_BASE_URL` is set in the environment, it overrides every context: tell the user and run every live-check command with `env -u WAROOM_API_KEY -u WAROOM_BASE_URL` so the context decides. Then check:

```sh
GOWORK=off go run . get users --per-page 1 -o json --context "$CTX" > /dev/null && echo OK || echo NG
```

A 404 on `get users` usually means the context's base URL includes `/api/v0`; tell the user to fix it with `waroomctl config set-context "$CTX" --base-url <host>` (do not edit their config file yourself).

If the context's API key variable is not in the environment, try `direnv exec "$(git rev-parse --path-format=absolute --git-common-dir)/.." <same command>`. If that does not help, ask the user to set it; never ask for or write the key yourself, and never print it.

- `OK` → show the context name and its base URL and ask once, now:
  - whether the live check may run against this context,
  - for a service-scoped resource (`-s/--service`), which service (`SERVICE`) to use (propose the context's service if it has one, but have the user confirm it), and
  - if `verb` changes state (`create`, `delete`, `edit`, ...), whether it may create / change / delete real objects there (test objects are named `waroomctl-test-<random>` and cleaned up).
  Ask here rather than in step 6 so a `/goal` run is not blocked midway. Then continue.
- `NG` → show the message and ask the user to either start Waroom / fix the context or its API key variable and rerun the check, or continue without the live check. Do not start Waroom yourself.

## 1. Print the goal condition

Before implementing, print a `/goal` command tailored to this issue for the user to paste (a skill cannot set a goal itself). The goal covers steps 2–6, ending when the live check passes; docs and the PR (steps 7–9) come after the goal is met. Keep it verifiable from the transcript:

```
/goal `waroomctl <verb> <resource>` from issue #<issue> is implemented: every method in the issue marker is called from internal/resource/ (or cmd/), unit tests for it exist in internal/resource/, `task ci` has been shown exiting 0 after the last code change, and `go run . <verb> <resource> ...` has been shown succeeding with `--context <CTX>` with table and `-o json` output after the last code change. Stop after 40 turns.
```

Print it only when the connectivity check was `OK` and the user agreed to the live check (step 0). Otherwise print the same goal without the live-check clause and say the live check will be skipped.

Then continue without waiting.

## 2. Read the API

- Read the issue's "Client methods", "Usage" and "Implementation notes".
- In the `source` directory printed by the script, read `waroom/<service>.go` and the related types in `waroom/types.go` (request/response structs, params, `Opt*` types) for every method. Follow `gen.*` aliases into `internal/ogen` when field details are needed.
- Decide the command shape: NAME (natural key) and how it is parsed, required scope flags, flags for request fields, and the table columns. Reuse kubectl flag names (AGENTS.md). Keep table columns short and consistent with the other resources; `Raw` holds the full response.
- Decide whether the resource also needs `describe` (AGENTS.md "Adding a resource" → describe: a markdown blob or other long text the table can only preview or leave out). For `get`, it goes with the new `get`. For any other verb on an existing resource that has `get` but lacks a `describe` it needs (the script's registry list shows the resource without `describe`), add the missing `describe` too. Add it in the same PR even when the issue's notes do not ask for it, and say so to the user.
- If there is a real design choice (e.g. flags vs `-f`, which fields go in the table, how a new verb behaves without NAME), state your choice and its reason to the user before writing code. Ask only when the issue's notes, AGENTS.md and the API leave it genuinely open.

## 3. Implement

- **Resource registry**: follow AGENTS.md "Adding a resource". Each resource lives in `internal/resource/<resource>.go` (its `Resource` entry plus its funcs) and is listed in `registry` in `internal/resource/resource.go`, shared by every verb. For a new verb on an existing resource, add the verb's func field to `resource.Resource` (nil when unsupported) instead of creating a second registry.
- **New verb** (not in the script's verb list): add `cmd/<verb>.go` modeled on `newGetCmd` / `newDeleteCmd` — `Use: "<verb> RESOURCE [NAME]"`, `resource.Lookup`, an error naming the available resources, `ValidArgsFunction` that completes only resources supporting the verb, and `rootCmd.AddCommand` in `init`. Scope flags come from `resource.AddScopeFlags`; a verb that takes request fields (like `create`) lets each resource register its own flags instead of growing a shared options struct.
- **get**: write `listXxx` / `getXxx` returning `printer.Table{Headers, Rows, Raw}`. Use `optPage` for paging and `formatTime` / `formatOptTime` for timestamps. Parse UUIDs with `uuid.Parse` and wrap the error like `getIncident`.
- **describe** (when step 2 decided so): write `describeXxx` returning a `printer.Description` and set `Describe` in the registry entry; follow AGENTS.md and the template resources (e.g. `describePostmortemTemplate`).
- **State-changing verbs**: print the result through `printer.Print` (the created / updated object, so `-o json|yaml` works). For `delete`, print a kubectl-style `<resource> "<name>" deleted` line in table mode. Require NAME for `delete` / `edit`; never delete "all".
- Required scope flags error like `--service is required for labels`.
- Errors are returned (cobra prints them to stderr with a non-zero exit); do not `os.Exit` from commands.
- Apply each item in the issue's "Implementation notes".

## 4. Unit tests

Add tests in `internal/resource/<resource>_test.go` against a fake API server, using `newTestClient(t, handler)` (`internal/resource/helpers_test.go`). Verb wiring (a new verb, unsupported resources, flags reaching the funcs) is tested in `cmd/<verb>_test.go` with `useFakeAPI` (`cmd/helpers_test.go`).

- Call the resource funcs directly and assert: the request (method, path under `/api/v0`, query / body), the table headers and rows, and that `Raw` is set.
- Cover argument and flag validation (invalid UUID, missing scope flag, unsupported verb for a resource).
- Response JSON must follow the response schema in `api/openapi.yaml` of the client source; use placeholder values only (no real tenant data — Waroom is multi-tenant).

## 5. Build and test

```sh
task fmt
task ci
```

Fix everything until `task ci` passes.

## 6. Live check

Run only if the user agreed in step 0, and rerun the connectivity check first (it must be `OK`). Never print the API key.

Pass `--context "$CTX"` explicitly to every command, including cleanup, so a `config use-context` elsewhere cannot switch the target midway. For a service-scoped resource, also pass `-s "$SERVICE"` explicitly to every command, including cleanup. Never rely on the context's service: it applies silently and can change between the create and the later get / delete, so test objects could land in, or be looked up in, the wrong service.

- `get`: run the list (and single-item) form with the default table and `-o json`, and check the output looks right.
- State-changing verbs (only if the user allowed it): create a `waroomctl-test-<random>` object, check it with `get`, change / delete it, and confirm the result. Clean up everything you created; if the resource has no delete in waroomctl, use the client method from a throwaway `go run` program in the scratchpad or tell the user exactly what to delete by hand.
- `describe` (whenever it was added, for any verb): run the single-item form and, with `DescribeAll`, the form without NAME, and check the long text is printed in full.
- Use `--debug` only when diagnosing; it dumps requests including headers.

If the check is `NG` or the user declined, say the live check was skipped.

## 7. Docs

- When a verb is added or the usage changes, update the root command's `Long` examples in `cmd/root.go` (the README and AGENTS.md do not list examples) and AGENTS.md (Layout, "Adding a resource to `get`" or an equivalent section for the new verb). Keep examples generic (placeholders, no tenant data).

## 8. Report

Report to the user:

- Files added / changed
- Command usage, flags and table columns
- Decisions made for the issue's implementation notes
- Result of `task ci` and whether the live check ran (with output if it failed)
- Unchecked items in the issue's TODO, if any

## 9. Commit, push, PR

Do this only when `task ci` passes. If it still fails, stop at the report and ask.

- Stage explicit paths only: the files this skill added or changed. Never `git add -A` / `git add .`, and never stage untracked files this skill did not create.
- Commit message (Conventional Commits, as in this repo's history):
  ```
  feat(<verb>): add <verb> <resource>

  Closes #<issue>
  ```
  Add the `Co-Authored-By` trailer if the session asks for one, but never a `Claude-Session:` trailer or any session URL.
- `git push -u origin feat/<verb>-<resource>`
- Open the PR against `main`:
  ```sh
  gh pr create --base main --title 'feat(<verb>): add <verb> <resource>' --body-file <scratchpad>/pr-<verb>-<resource>.md
  ```
  Open it as a draft (`--draft`) when the live check was not run or did not pass; otherwise ready for review.
- PR body: keep it short. Reviewers read the diff; the body only says what the diff cannot.
  ```markdown
  Closes #<issue>

  ## Summary
  <one or two lines: what the command does. Add a line only for non-obvious choices (e.g. how an implementation note was decided)>

  ```sh
  waroomctl <verb> <resource> ... [flags]
  ```

  ## Notes
  <only what a reviewer must pay attention to: the live check was not run or failed (and why), open questions, things that could not be tested>
  ```
  - Always include the usage block: every form the command adds, with its flags (placeholders only, no tenant data).
  - Omit `## Notes` entirely when there is nothing to say.
  - Do not write that `task ci` passes or that the live check passed, and do not list the tests or files that were added; passing is the precondition for opening the PR as ready for review.
  - Write the body in English.
  End the body with the "Generated with Claude Code" attribution line if the session asks for one, but never include the session URL / session ID.

Finally, give the user the PR URL and the worktree path. Leave the issue's checklist and state to the PR (it closes the issue on merge). Keep the worktree for review follow-ups; tell the user it can be removed after merge with `git worktree remove .claude/worktrees/<verb>-<resource>`.
