# waroomctl

A kubectl-like CLI for the [Waroom](https://waroom.com/) API.

## Installation

### Homebrew (macOS / Linux)

```sh
brew install topotal/tap/waroomctl
```

Shell completions for bash, zsh and fish are installed with it.

### Binary

Download an archive for your platform from the
[releases page](https://github.com/topotal/waroomctl/releases) and put `waroomctl` on your `PATH`.

## Usage

```sh
export WAROOM_API_KEY=<your API key>

waroomctl get incidents
waroomctl get incident <uuid> -o yaml
```

Run `waroomctl --help` for all commands and flags.
