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
Review subagents live in `~/.zcode/agents/` (ZCode) or
`~/.config/opencode/agents/` (OpenCode): `reviewer-deepseek` and
`reviewer-glm` are the main reviewers, one per other model family;
`reviewer-strata` is the second reviewer. Task = the whole user request up to
its report, however many edits or commits it contains. Every such task that
changed code is reviewed once, **before its final commit**, when the diff the
task itself made (added + removed lines, lockfiles and generated files
excluded) is 30 lines or more; build/run config and dependency changes are
reviewed at any size. Launch the main reviewer from the other model family than
this session's model -- GLM session -> `reviewer-deepseek`, otherwise ->
`reviewer-glm` -- and relay its verdict in the report.

Review never blocks delivery. A run that comes back unusable (BLOCKED, empty,
silent, server down) is a broken brief, not a review: restart the same reviewer
with a corrected brief, **at most two retries in total**. After the second
failed retry, commit the finished task without a review and write one line in
the report: "review did not happen". Never stop the task with an error because
a reviewer failed: work went fine without reviews before.

One main reviewer per task, plus the second reviewer spawned in the same
message when its server is healthy. No chase of a slow or silent run beyond
the retry rule above.

Second reviewer: `reviewer-strata` is spawned in the same message as the main
one, only if its server answers healthy within 2 s: `curl -sf -m 2 <health>`,
where `<health>` is the Strata health URL for this machine -- the PC's LAN
address on port 8081, the mac's local relay on port 18081; both are written in
`docs/ai-models.md` (bsv-workspace) and `llm-local/docs/STRATA.md`. `-f`
matters: a 500/503 from a loading server must count as no answer. Otherwise
skip it silently. It is never a blocker: a spawn that
answers BLOCKED or hangs is noted in one line and not retried. It is free and
sees differently, so its findings are not dropped just because the main
reviewer missed them. Each of its findings is either fixed with a check or
assessed in the report with a reason (not a defect, disputed).

No review for docs-only diffs: markdown, CHANGELOG, docs/ and journal files,
comments inside configs. A config counts only when a value that affects
behaviour changed, not a comment. Throwaway scripts are skipped too; say why in
one line. When in doubt whether a change is docs-only, ask me once instead of
spawning.

### Calling a reviewer
The brief is yours to write; the reviewer only reads and judges.
1. Run the commands yourself: the task diff (added+removed lines; lockfiles and
   generated files excluded) and every search the review needs. In ZCode a
   reviewer has no shell; in OpenCode it has read-only git only. A brief that
   asks it to run or find something costs a wasted run and comes back BLOCKED.
2. The brief holds: the task in one paragraph, the acceptance criteria, the
   diff, and the list of files it may open. Nothing else -- no "run git diff",
   no "find the callers": that is your job. Do not put your own working notes,
   to-do items or author instructions into the brief: the reviewer cannot tell
   them from the rule text and reports them as defects.
3. A diff under ~400 lines goes into the brief as text. A larger diff goes to
   one file `/tmp/<project>-review.diff`, reused through the retry round and
   deleted when the task closes. One file per session, not one per review.
4. The verdict is `REVIEW: APPROVE | CHANGES_REQUESTED | BLOCKED` with findings
   as file:line.

### Waiting for the review
Spawn both reviewers in one message, write one line naming them, end the turn.
The completion notification resumes the session; polling of any kind is
forbidden -- see Background work. No notification after 30 minutes: check
once, stop the reviewer and read its output; empty output counts as a failed
review and follows the retry rule above.

### Delta
If the main reviewer requests changes: fix and send it the follow-up diff since
its last reply -- a continuation of the same review, not a new event; at most
one such round. After that one round the task closes on the reviewer's last
verdict: each remaining finding is fixed with a check or assessed in the
report with a reason (not a defect, disputed).

A task without review (below threshold, exempt, or retries exhausted) says why
in one line and closes on it. The next task starts after the current one
closed. The verdict is the text of the reviewer's last reply: a finished
background task is not an approval, and "review is pending" closes nothing.
For a task with acceptance metrics, tell the reviewer the criteria and ask it
to hunt for gaps (missing cases, missed findings), not to confirm quality.

## Delivery
A task with a written spec, or with more than three separate requirements,
gets a numbered checklist before work starts; where a spec exists and the
`spec-rules` profile is installed in this project, that profile governs the
checklist — otherwise build it from the spec itself. Each requirement closes
with proof — a command, a test, a grep result, a number. "Implemented and it
looks right" is not proof. A small task (a few lines, one requirement) gets no
checklist: the usual report is enough.
Done means every line closed, not the build being green. The only valid stop
is a named hard blocker plus what was tried.
Report by requirement, not by process: one line per requirement saying what
was done and what proves it.

## Verification in code
Size the check to the change: run the narrowest check that covers it (the
affected test, module, or target; build/typecheck for wiring changes) — that
counts as verified, not skipped. Full suite only when shared or core code
changed, or I ask. Expected run over ~5 minutes → say so and ask first.
Verify on the target platform/device/OS and name it.
Branch switch: re-run the gate before judging its result — shared build
artifacts (build/, DerivedData, target/) carry stale outputs and errors from
the previous branch, giving false red and false green.
Even without that gate, spot-check the boundaries, fallbacks and arguments
passed onward in whatever code the task touched.

## Scripting
Bulk or repetitive work: write a throwaway script instead of walking items
through tool calls. Check `tools/`, `scripts/`, and project CLI first. Reusable
→ project `tools/`, else scratchpad. Stdlib only; match the host shell. Print
the answer, not intermediate data. For checks that repeat or would otherwise
need screenshots or large raw output, write a script that prints a number or
pass/fail; for a one-off small read, read directly. Writes to project files:
dry run, show plan, then apply.

## Proof of wiring
A new class, layer, module, screen or endpoint is handed over only with proof
the production code calls it: grep by name outside tests and outside its own
folder, plus the path from an entry point (screen, endpoint, command). Tests
of an isolated class the app never calls prove nothing.

## Dead ends
"Impossible" is a hypothesis to test. After the third failed attempt at the
same approach, stop and ask.
