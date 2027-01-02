# Changelog

## [v0.1.1](https://github.com/topotal/waroomctl/compare/v0.1.0...v0.1.1) - 2027-01-02

### Features
- feat(get): add get webhookconfigurations by @Sho2010 in https://github.com/topotal/waroomctl/pull/73
### Other Changes
- chore: inline the Renovate config by @Sho2010 in https://github.com/topotal/waroomctl/pull/143
- chore: automerge non-major updates of official GitHub actions by @Sho2010 in https://github.com/topotal/waroomctl/pull/144
- fix: bump Go to 1.27.5 and golang.org/x/net to v0.64.0 for govulncheck by @Sho2010 in https://github.com/topotal/waroomctl/pull/145
- fix: capitalize the Homebrew cask description by @Sho2010 in https://github.com/topotal/waroomctl/pull/141
- ci: authenticate as the release App without a private key by @rrreeeyyy in https://github.com/topotal/waroomctl/pull/151
### Dependency Updates
- chore(deps): update dependency goreleaser/goreleaser to v2.20.7 by @renovate[bot] in https://github.com/topotal/waroomctl/pull/146
- chore(deps): update songmu/tagpr action to v1.22.1 by @renovate[bot] in https://github.com/topotal/waroomctl/pull/147
- chore(deps): update dependency aquaproj/aqua-renovate-config to v2.16.0 by @renovate[bot] in https://github.com/topotal/waroomctl/pull/149
- chore(deps): update actions/create-github-app-token action to v3.5.0 by @renovate[bot] in https://github.com/topotal/waroomctl/pull/148
- fix(deps): update module github.com/spf13/pflag to v1.1.0 by @renovate[bot] in https://github.com/topotal/waroomctl/pull/150

## [v0.1.0](https://github.com/topotal/waroomctl/compare/v0.0.2...v0.1.0) - 2026-11-30

### Features
- feat: publish a signed Homebrew cask to topotal/homebrew-tap by @Sho2010 in https://github.com/topotal/waroomctl/pull/82
### Documentation
- docs: add a getting started section to README by @Sho2010 in https://github.com/topotal/waroomctl/pull/129
- docs: file API and client bugs in waroom-client-go first by @Sho2010 in https://github.com/topotal/waroomctl/pull/131
- docs: update docs for the public repository by @Sho2010 in https://github.com/topotal/waroomctl/pull/133
### Other Changes
- ci: pin the GoReleaser version by @Sho2010 in https://github.com/topotal/waroomctl/pull/132
- chore: add CODEOWNERS and gate release PRs on a VERSION file by @Sho2010 in https://github.com/topotal/waroomctl/pull/135
- docs: add a security policy by @Sho2010 in https://github.com/topotal/waroomctl/pull/134
- chore: drop the default code owner for now by @Sho2010 in https://github.com/topotal/waroomctl/pull/137
- ci: drop download-modules now that waroom-client-go is public by @Sho2010 in https://github.com/topotal/waroomctl/pull/136
- chore: require a releaser for everything under .github/ by @Sho2010 in https://github.com/topotal/waroomctl/pull/139
- ci: run govulncheck on changes and weekly by @Sho2010 in https://github.com/topotal/waroomctl/pull/138
- chore(deps):bump waroom-client-go from v0.0.6 to v0.1.0 by @Sho2010 in https://github.com/topotal/waroomctl/pull/140

## [v0.0.2](https://github.com/topotal/waroomctl/compare/v0.0.1...v0.0.2) - 2026-11-24

### Features
- feat: add get, create and delete actionitems by @Sho2010 in https://github.com/topotal/waroomctl/pull/63
- feat(get): add get postmortemtemplates by @Sho2010 in https://github.com/topotal/waroomctl/pull/68
- feat(get): add get users by @Sho2010 in https://github.com/topotal/waroomctl/pull/72
- feat(get): add get runbookrules by @Sho2010 in https://github.com/topotal/waroomctl/pull/74
- feat(get): add get notificationslackchannels by @Sho2010 in https://github.com/topotal/waroomctl/pull/69
- feat(get): add get incidentdocumenttemplates by @Sho2010 in https://github.com/topotal/waroomctl/pull/71
- feat(get): add get incidentdescriptiontemplates by @Sho2010 in https://github.com/topotal/waroomctl/pull/65
- refactor!: rename template aliases to *tmpl by @Sho2010 in https://github.com/topotal/waroomctl/pull/80
- feat(get): add get postmortemdefaulttemplates by @Sho2010 in https://github.com/topotal/waroomctl/pull/67
- feat(get): add get architecturecontexts by @Sho2010 in https://github.com/topotal/waroomctl/pull/70
- feat: add edit verb, edit labels and delete labels by @Sho2010 in https://github.com/topotal/waroomctl/pull/84
- feat(create): pick a random color when create label has no --color by @Sho2010 in https://github.com/topotal/waroomctl/pull/86
- feat: add create and delete runbooks by @Sho2010 in https://github.com/topotal/waroomctl/pull/89
- feat: add create and delete runbookrules by @Sho2010 in https://github.com/topotal/waroomctl/pull/90
- feat: add create and delete postmortemtemplates by @Sho2010 in https://github.com/topotal/waroomctl/pull/92
- refactor: unify the blank blob error of template edit commands by @Sho2010 in https://github.com/topotal/waroomctl/pull/100
- feat(describe): add describe for template resources by @Sho2010 in https://github.com/topotal/waroomctl/pull/101
- feat(describe): add describe postmortems by @Sho2010 in https://github.com/topotal/waroomctl/pull/105
- feat(version): add waroomctl version by @Sho2010 in https://github.com/topotal/waroomctl/pull/106
### Fixes
- fix(renovate): fix the extends list by @Sho2010 in https://github.com/topotal/waroomctl/pull/108
### Documentation
- docs: add edit and describe architecturecontext examples by @Sho2010 in https://github.com/topotal/waroomctl/pull/104
- docs: drop the command examples list from README and AGENTS.md by @Sho2010 in https://github.com/topotal/waroomctl/pull/107
- docs: trim the root command's examples to one per verb by @Sho2010 in https://github.com/topotal/waroomctl/pull/109
### Other Changes
- refactor: move resources to internal/resource by @Sho2010 in https://github.com/topotal/waroomctl/pull/64
- chore(task): build from worktrees nested in the checkout by @Sho2010 in https://github.com/topotal/waroomctl/pull/81
- ci: drop GoReleaser snapshot build from the test workflow by @Sho2010 in https://github.com/topotal/waroomctl/pull/87
- refactor(resource): share the --service required check and help text by @Sho2010 in https://github.com/topotal/waroomctl/pull/88
- chore: pass the service explicitly in the implement-candidate live check by @Sho2010 in https://github.com/topotal/waroomctl/pull/91
- feat: let delete and edit take no NAME for singleton resources by @Sho2010 in https://github.com/topotal/waroomctl/pull/93
- feat(edit): add edit postmortemdefaulttemplates by @Sho2010 in https://github.com/topotal/waroomctl/pull/96
- feat: add delete and edit incidentdescriptiontemplates by @Sho2010 in https://github.com/topotal/waroomctl/pull/95
- feat: add delete and edit incidentdocumenttemplates by @Sho2010 in https://github.com/topotal/waroomctl/pull/94
- ci: cache the Go build cache in the test job by @Sho2010 in https://github.com/topotal/waroomctl/pull/98
- feat(edit): add edit postmortemtemplates by @Sho2010 in https://github.com/topotal/waroomctl/pull/99
- feat(edit): add edit runbooks by @Sho2010 in https://github.com/topotal/waroomctl/pull/102
- feat(edit): add edit and describe architecturecontexts by @Sho2010 in https://github.com/topotal/waroomctl/pull/103

## [v0.0.1](https://github.com/topotal/waroomctl/commits/v0.0.1) - 2026-11-20

### Other Changes
- Ci/setup ci and goreleaser by @Sho2010 in https://github.com/topotal/waroomctl/pull/2
- chore: add client-coverage and implement-candidate skills by @Sho2010 in https://github.com/topotal/waroomctl/pull/11
- docs: describe the kubectl-based code layout in AGENTS.md by @Sho2010 in https://github.com/topotal/waroomctl/pull/12
- feat: add kubectl-style contexts by @Sho2010 in https://github.com/topotal/waroomctl/pull/13
- chore: keep implement-candidate PR bodies short by @Sho2010 in https://github.com/topotal/waroomctl/pull/17
- test: adopt testify and rewrite existing tests by @Sho2010 in https://github.com/topotal/waroomctl/pull/16
- feat(create): add create labels by @Sho2010 in https://github.com/topotal/waroomctl/pull/15
- test: switch create tests to testify by @Sho2010 in https://github.com/topotal/waroomctl/pull/18
- bump sdk by @Sho2010 in https://github.com/topotal/waroomctl/pull/52
- feat(create): show singular resource names like kubectl by @Sho2010 in https://github.com/topotal/waroomctl/pull/56
- docs: add DEVELOPMENT.md by @Sho2010 in https://github.com/topotal/waroomctl/pull/57
- feat(config): add config init by @Sho2010 in https://github.com/topotal/waroomctl/pull/59
- feat(create): add create services by @Sho2010 in https://github.com/topotal/waroomctl/pull/58
- ci: release with tagpr by @Sho2010 in https://github.com/topotal/waroomctl/pull/60
### Dependency Updates
- Configure Renovate by @renovate[bot] in https://github.com/topotal/waroomctl/pull/1
- Update module github.com/spf13/cobra to v1.10.2 by @renovate[bot] in https://github.com/topotal/waroomctl/pull/3
