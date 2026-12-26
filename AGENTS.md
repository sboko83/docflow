Task and documentation workflow for AI agents: plans split into one-session
units, handoff between sessions, decision archive, `docflow` CLI.

## Dev CLI
The CLI under development lives in this repo. Sessions working here call it
as `docflow-dev` (a symlink to `bin/docflow`; rebuild with
`bash tools/install-dev.sh` or `go build -o bin/docflow ./cmd/docflow`).
The `docflow` on PATH is the installed release — do not use it for plan
operations here.

The installed skills (`bsv-docs`, `bsv-docflow-*`) are release-owned. When
`skills/` in this checkout matters to the task, read the checkout copy
`skills/<name>/SKILL.md`, or switch the installed links with
`bash tools/switch-skills.sh dev` (and back with `release`; no-arg prints
the current mode).

## Start of session
Run `docflow-dev status` (prints `start:`), then read `README.md` (state) and
`docs/design/README.md` (index of decisions and formats). Read a topic file
when a unit's `Read:` links it or when planning. Plans are docflow plans,
not the bsv-docs PLAN genre.
Do not re-decide what the design topics already settle; challenge it
explicitly instead.

## Docs
- `docs/design/` — current decisions and format spec (architecture role),
  one file per topic, `README.md` is the index. A changed decision is edited
  in its topic in the same change; the "why" of a new decision goes to the
  plan's `## Decisions`, then to `docs/archive/`, and the topic links to the
  archive entry.
- `README.md` — current state only; next steps live in `docs/docflow.md`
  and `docs/plans/`.
- Language: `README.md`, code, comments, commits and `CHANGELOG.md` are in
  English; `docs/` is in Russian. `README.md` and `README.ru.md` change
  together.
- `CHANGELOG.md` follows the bsv-changelog skill: user-visible changes go
  under `## [Unreleased]`; a release turns it into `## [X.Y.Z] - date`.

## Code
- Go module `bsv-docflow`: CLI entry point `cmd/docflow`, implementation in
  `internal/`. Third-party Go libraries are allowed where the standard
  library falls short; add one deliberately — each is permanent maintenance.
  The build stays a self-contained binary: the user installs nothing beyond
  it.
- Tests live with their Go packages. While working, run `go test -short
  -timeout 20m ./...` (~100 s on Windows): `skipSlow(t)` in
  `internal/runner` skips the integration tests that take over 2 s. The full
  `go test -timeout 20m ./...` is what CI and acceptance run and is the
  plans' `gate:`. The runner integration tests alone take over
  ten minutes on Windows, so Go's default timeout kills the package with a
  panic that looks like a hang. CI also runs `bash tools/test-install.sh` (installer and
  update against a local release layout) and the e2e scenarios
  `bash tools/parity/run.sh bin/docflow bin/docflow` after
  `go build -o bin/docflow ./cmd/docflow`.
- Format spec, `templates/` and `lint` change together. Bumping `docflow: N`
  requires a migration path.
- Format growth freeze: a new format key, section, status or CLI command
  lands only together with removing or generalizing an existing one; the
  plan's `## Decisions` names what it replaces. Otherwise it is a design
  question for the user, not a unit.
- The benchmark runs with `go run ./tools/bench`; every run is committed in
  `bench/results/`. Change benchmark tasks only with `go run
  ./tools/bench validate` passing.

## Release
- The version is `var version` in `cmd/docflow/main.go`; the tag `vX.Y.Z`
  must match it (`tools/check-release-tag.sh`). Pushing the tag runs
  `.github/workflows/release.yml`, which publishes the GitHub Release and
  smoke-tests the installed release.
- Cut a release with `tools/cut-release.sh`, only on a human request:
  `prepare patch|minor|major|X.Y.Z` runs the gates, bumps the version,
  moves `[Unreleased]`, commits and tags locally (without an argument it
  suggests a bump); the human picks the version. `publish` pushes main to
  `origin` (GitHub; another remote holds the old private history), pushes
  the tag after CI is green and checks the release — run it only on an
  explicit request to publish.
- Before a push to GitHub run `bash tools/audit-public.sh` (`prepare` runs
  it); every new allowance in `tools/audit-public.allow` is reviewed by a
  human.

## Skills
- Sources live only in `skills/`. Never edit installed skill directories.
- The installed CLI is the GitHub release (`install.sh`):
  `~/.docflow/bin/docflow` -> `~/.docflow/current`. `tools/install-dev.sh`
  is only for developing docflow itself; it links `~/.local/bin/docflow-dev`
  and leaves the installed skills alone.
- `bash tools/switch-skills.sh dev` points the personal skill links at this
  checkout, `release` points them back at `~/.docflow/current/skills`,
  no-arg prints the mode. Direct installation for other agents uses
  `docflow install-skills --agent claude|codex|pi` or
  `docflow install-skills --target ~/.zcode/skills`. Working-tree edits,
  uncommitted ones included, are live at once; run the installer again for
  a new skill.

# Code rules

## Cross-review
After changing code, before the final commit, load and follow the `cross-review`
skill. Trigger: the task diff is 30+ lines (added + removed lines, lockfiles and
generated files excluded), or build/run config or dependencies changed at any
size. Docs-only diffs (markdown, CHANGELOG, docs/ and journal files, comments
inside configs) and throwaway scripts are exempt; when in doubt, ask me once.

## Delivery
A task with a written spec or more than three separate requirements gets a
numbered checklist before work; `spec-rules`, when installed for a spec, governs
the checklist. Close each line with proof — a command, a test, a grep result, a
number; "implemented and it looks right" is not proof. A small task (a few
lines, one requirement) gets the usual report, no checklist. Done means every
line closed, not a green build; only a named hard blocker justifies stopping.
Report by requirement: one line each, done + proof.

## Verification in code
Run checks at slice boundaries: a slice is the whole user request — finish all
its edits, then one targeted check. Exception: a bugfix's regression test runs
red once before the fix and green once after the slice's edits. Do not test
between edits, and never re-run a suite after a one-value, spacing, colour or
text tweak; cosmetic or layout-only edits need a build or one measurement, not
a test suite, unless I asked for a test. Tests are not an observation tool: do
not run them for screenshots or to look at UI.
Run the narrowest check that covers the change (affected test, module, target;
build/typecheck for wiring) — that counts as verified, not skipped. Full suite
only when shared or core code changed, or I ask; a run expected over ~5 minutes
→ say so and ask first. Verify on the target platform/device/OS and name it.
After a branch switch re-run the gate before judging: stale build artifacts
(build/, DerivedData, target/) give false red and false green. Spot-check
boundaries, fallbacks and arguments passed onward in the touched code.

## Scripting
Bulk or repetitive work, or checks needing screenshots/large raw output: write a
throwaway script instead of walking items through tool calls. Check `tools/`,
`scripts/` and project CLI first; reusable → project `tools/`, else scratchpad;
stdlib only; match the host shell. Print the answer (a number or pass/fail), not
intermediate data; a one-off small read goes directly. Writes to project files:
dry run, show plan, then apply.

## Proof of wiring
A new class, layer, module, screen or endpoint is handed over only with proof
the production code calls it: grep by name outside tests and outside its own
folder, plus the path from an entry point (screen, endpoint, command). Tests
of an isolated class the app never calls prove nothing.

## Dead ends
"Impossible" is a hypothesis to test. After the third failed attempt at the
same approach, stop and ask.
