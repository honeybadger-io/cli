# AGENTS.md

Guidance for AI agents working in this repository.

## Project overview

`hb` is Honeybadger's command-line tool, written in Go with
[cobra](https://github.com/spf13/cobra) and
[viper](https://github.com/spf13/viper). It talks to two APIs:

- **Reporting API** (`deploy`, `agent`, `run`, `check-in`): sends data to
  Honeybadger. Authenticates with an Ingestion Key (`--api-key`,
  `HONEYBADGER_API_KEY`).
- **Data API** (everything else: `faults`, `projects`, `insights`, `alarms`
  and so on): reads and manages data through Honeybadger's v3 Data API, using
  the [api-go](https://github.com/honeybadger-io/api-go) client (`apiv3`
  package). Authenticates with an API Token (`--api-token`,
  `HONEYBADGER_API_TOKEN`).

## Layout

- `cmd/hb/main.go`: entry point. It calls `cmd.Execute()`, prints any error
  to stderr and exits with status 1.
- `cmd/root.go`: root command, global flags, config loading, command groups
  (`GroupReportingAPI`, `GroupDataAPI`).
- `cmd/<resource>.go`: one file per top-level command (`faults.go`,
  `alarms.go`, ...) with its subcommands and flags, registered in that file's
  `init()`.
- `cmd/dataapi.go`: shared Data API helpers. Use these instead of writing new
  ones:
  - `newDataAPIClient()` builds the client and refuses a missing or wrong
    kind of token.
  - `resolveDataAPIProjectID()` fills `--project-id` from the config default.
  - `dataAPIError()` wraps API errors and adds a hint for 401s.
  - `decodeInput[T]()` reads `--cli-input-json` strictly, refusing unknown
    fields.
  - `v3Reference()` makes the "Reference:" line at the end of help text.
- `cmd/warnings.go`: `printWarnings()` prints API response warnings to stderr.

## Build, test and lint

Tool versions are pinned in `mise.toml` (Go 1.27, golangci-lint).

```bash
go build -o ./hb ./cmd/hb
go test ./...
golangci-lint run ./...
```

Run lint and tests before every push. CI runs `go test -v -race ./...` on
Linux, macOS and Windows, so don't assume Unix paths or line endings, and it
lints with the latest golangci-lint. A lefthook pre-commit hook runs lint and
tests (without `-race`) when Go files are staged.

`golangci-lint` also checks formatting (`gofumpt`, `gci`, `golines`). Fix what
it reports instead of disabling the rule.

### Working with a local api-go

To change api-go and the CLI together, put both repos in a Go workspace (see
the README's Development section). This repo has no `.gitignore`, so don't
commit `go.work`. Run commands that
must match CI with `GOWORK=off`, for example `GOWORK=off go mod tidy` and
`GOWORK=off go test ./...`, so `go.sum` keeps the published module's
checksums.

## Conventions for Data API commands

- **Help text** (`Long`) explains the command in plain words, has an
  `Examples:` block, and ends with `v3Reference("<group>/<page>")`.
  `TestEveryDataAPICommandLinksItsV3Reference` fails if a command has no entry
  in `v3ReferencePages` (in `cmd/reference_v3_test.go`), or if its help has
  other reference pages than that entry lists. Add the entry when you add a
  command.
- **IDs are strings**, as v3 returns them. Fault IDs are v2 numbers stored as
  strings.
- **Check input before sending a request.** Refuse missing or invalid flags
  with a clear error that names the flag and the allowed values. Use cobra's
  `MarkFlagRequired`, `MarkFlagsOneRequired` and `MarkFlagsMutuallyExclusive`
  where they fit.
- **Output**: list commands default to `table`, get commands to `text`, and
  both support `--output json`, which prints v3's resource JSON unchanged.
- **stdout is for the result only.** Warnings, hints and pagination cursors go
  to stderr, so scripts can parse stdout.
- **`--cli-input-json`** takes v3's request body as is (no wrapper object),
  inline or as `file://path`. Updates send only the fields given.

## Tests

- Data API tests use a fake v3 server in `cmd/v3_harness_test.go`:
  `newV3Server(t, ok(body))` answers requests, and `runCLI` or
  `runCLIWithStderr` with `v3Env(s)` runs a command against it.
  `s.only(t)` returns the single request it got, and `assertJSONBody` compares
  request bodies.
- Check the request (method, path, query, body) and the exact output. For a
  refused input, check that no request was sent.
- Put new tests in `cmd/<resource>_<topic>_v3_test.go`, next to the existing
  ones.

## Changelog and docs

- Add user-facing changes to `CHANGELOG.md` under `## [Unreleased]`, in
  [Keep a Changelog](https://keepachangelog.com/) form (`Added`, `Changed`,
  `Fixed`, `Removed`).
- The user docs live in the
  [honeybadger-io/docs](https://github.com/honeybadger-io/docs) repo, in
  `src/content/docs/tools/cli/`. There is one page per resource (`faults.mdx`,
  `alarms.mdx`, ...). `index.mdx` covers the Reporting API commands and the
  behavior shared by all commands (authentication, output formats, JSON
  input).

### Before merging a pull request

Check whether the docs need a change. A docs PR is needed when the change adds,
removes or renames a command or flag, or changes what users see (output,
errors, defaults). It is not needed for internal changes or tests. Check
dependency bumps too: an api-go bump can change output (api-go 0.14.0 added a
`warnings` key to some JSON).

If a docs PR is needed, open it in the docs repo, link the CLI PR in its
description, and merge it after the CLI release that includes the change.

## Pull requests and releases

- Squash-merge PRs into `main`, unless a PR says it needs a merge commit.
- To release:
  1. Open a PR that moves the `[Unreleased]` entries in `CHANGELOG.md` under a
     new `## [x.y.z] - YYYY-MM-DD` heading. Merge it.
  2. Tag that commit on `main` and push the tag:
     `git tag -a vx.y.z -m vx.y.z && git push origin vx.y.z`.
  3. The `release` workflow runs GoReleaser, which builds the binaries,
     publishes the GitHub release and updates the Homebrew tap.
- The CLI is below 1.0. A breaking change bumps the minor version, and so does
  a new feature. A release with only fixes bumps the patch version.
