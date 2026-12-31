# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.31.0] - 2026-12-31

### Added
- `bsv-docflow-plan` asks in the Survey block about mockups for
  user-visible visual changes (screens, states, form, approver): approved
  mockups go to `Prerequisites`/`Context` and the unit's `Do:`, a refusal
  to `Decisions`; a missing or unapproved mockup blocks the unit with
  `--needs human`. Acceptance runs the full suite once, phase units use
  narrow checks, and a failing full run is repaired through
  `bsv-test-runner` with targeted tests.

### Changed
- `docflow finish` reuses a saved successful verify when the tree is
  unchanged, like `docflow run`: verify and gate do not run again and the
  output says `<id>: verify reused (tree unchanged since the last verify)`;
  a `--skip` record is never reused, format and frozen checks still apply.
- Docs-only changes after a unit's green verify (markdown only — no code,
  tests, configs, scripts, fixtures or plan edits) no longer trigger a full
  verify:
  `bsv-docflow-run` and `bsv-docflow-walk` report them as documentation
  changes and the walker commits with `docflow finish --skip "<reason>"`,
  recording `Verify skipped: …` in Handoff. The run skill now uses
  `bsv-test-runner` with narrow selectors for red checks and exit code 4.

## [0.30.0] - 2026-12-25

### Added
- The `bsv-docflow-walk` skill walks a plan in the chat: it activates a
  draft plan, runs each unit in a fresh subagent through `bsv-docflow-run`,
  reviews the uncommitted diff with the chosen reviewer subagents before
  `docflow finish`, and auto-replans `needs plan` blocks and stale `Read:`
  links. `bsv-docflow-run`
  gains a walker mode, and `bsv-docflow-plan` leaves a walker replan commit
  to the coordinator.
- `docflow status --hook claude` guards interactive unit commits through
  Claude Code PreToolUse hooks for Bash and PowerShell.
- The benchmark replays closed plans from local Git snapshots with hidden
  closing-commit tests; `--backlog` also measures planning from the original
  task, and `--oracle-command` supports other project test commands.
- `tools/pilot-summary.py` aggregates private pilot ZIPs across projects,
  reports measurement coverage and preserves missing data as unknown.
  Optional local Pi logs and stats add model/tool durations and context
  versus proxy, deduplicating resumed messages; missing gate time stays unknown.
- The OpenCode smoke also checks `stats` tokens and `stats --runs` outcomes,
  time and cost against raw agent output, serving as a cheap-route canary.

### Fixed
- The OpenCode smoke captures native Windows agent calls through Git Bash
  instead of bypassing its evidence wrapper.

### Changed
- `## Handoff from Depends` in the unit prompt is transitive: after the
  Handoff of the direct `Depends` units, in full, it adds the Handoff of
  the units they depend on in turn, nearest first, each once, marked
  `### <id> (via <unit>)`, while they fit in ~2000 tokens; the rest are
  named on an `Omitted for size:` line. In a chain A → B → C the prompt
  of C now carries what A passed on. The runner also drops a result's
  `unverified` item that repeats one open on such a unit.
- `docflow commit` also refuses a new file that holds the unit prompt: a
  transcript or export of an agent session (a pilot unit committed an HTML
  session export through `git add -A`). It is listed with the other refused
  files; delete it, add it to `.gitignore`, or set `DOCFLOW_ALLOW_STAGED=1`.
- The `bsv-docflow-plan` skill is shorter (about 2.6k tokens instead of
  3.1k) with the same rules, so planning sessions spend less context on it.

## [0.29.0] - 2026-11-09

### Added
- dsh (DeepSeek Harness) agent support: `docflow run` drives units
  through `dsh headless` with the built-in `[agents.dsh]` block and the
  `dsh` event stream parser. A dsh route passes its model and effort as
  a `--patch` overlay of the dsh profile; the model is
  `PROVIDER/MODEL` (`dsh | deepseek-account/deepseek-v4-pro | high`).
- The roster reaches dsh: `agents = ["dsh"]` is accepted, and the
  built-in catalog has the dsh providers `deepseek-account` (DeepSeek
  subscription) and `deepseek-official` (API key) with `deepseek-flash`
  and `deepseek-v4-pro`.
- `docflow install-skills`, `doctor` and `init` accept `--agent dsh`
  (`.dsh/skills` in the project, `~/.dsh/skills` personally); `docflow
  install` and `update` link the skills for dsh when it is on PATH.

### Removed
- `docflow tui`, the full-screen terminal workspace. The roster is edited
  in `roster web`; the queue, plans and runs stay on the CLI
  (`status`, `run`, `roster ...`).

## [0.28.1] - 2026-11-08

### Fixed
- `roster scan` treats an OpenCode provider with `activation: auto` (a
  stored OpenCode Go login) as ready; only `disabled` is off.
- A roster route no longer always runs through the first agent of the
  access: it takes the first channel that lists the model and has a
  login, and skips the cell with a reason when none does. Before, an
  access ready through `opencode` sent its routes to `pi` without a key.

### Changed
- `roster scan` records the auth of every agent channel and which
  channels list each model, and sets the kind of the accesses it knows:
  `opencode` is OpenCode Zen (metered), `opencode-go` is OpenCode Go
  (subscription), `zai`, `codex` and `claude` are subscriptions (Codex
  with an API key is metered), a `models.json` provider on the local
  network is local. `kind` in the roster overrides the scan.
- `roster scan` and `roster status` print a `kind` column and name a
  channel whose auth differs, e.g. `ready(pi:not_ready)`.
- The roster brief warns about a filled cell the resolver skips (a model
  missing from the catalog, no logged-in channel) instead of dropping it
  silently.
- `roster web` starts a roster from scratch: without `roster.toml` it
  opens an empty table, and the first access added from the catalog
  creates the file.
- `roster web` shows each access with its provider name and payment kind
  ("auto" from the scan or an explicit override), its agent channels with
  their login state and a "via" picker for the first channel, prices of
  pay-per-token models, and marks cells and chain routes that cannot run.
- `docflow roster migrate` writes the migrated roster by default, keeping
  every old file as `FILE.bak`, like `roster apply` writes the plan;
  `--dry-run` only prints the new files. `--write` is still accepted and
  changes nothing. Errors about a roster in a previous format say
  `docflow roster migrate`.

## [0.28.0] - 2026-11-08

### Changed
- The roster policy is version 4: one table of accesses × plan roles.
  Every access names the model and effort it serves each role with
  (`[access.NAME.roles]`, `role = "MODEL@EFFORT"`), and the file order of
  the accesses is the priority — the chain of a role is its column read
  top to bottom. Named policies in the variants files switch accesses off,
  reorder them and override single cells; the default policy is
  roster.toml itself. `docflow roster migrate` converts a v1, v2 or v3
  roster, its variants files and its conditions, resolving the v3 classes
  and budgets once against the scanned catalog; `roster scan` runs on an
  older roster so the catalog can come first, and a migration without a
  catalog says so.
- `docflow roster web` edits that table directly: a cell is a model picker
  from the catalog with a reasoning-effort picker below it, the tabs are
  the default and the named policies, and the chains below the table are
  read from it. A cell shows its place in the chain of its role, the
  column header the number of routes, and the role columns are grouped
  into execution and judges; the access column stays in view when the
  table scrolls sideways and sets the access kind.
- The read budget of a unit no longer scales by a model class.

### Fixed
- `docflow roster web` offers reasoning levels for a reasoning model whose
  catalog source lists none (a local Pi model): the levels its agents
  accept, instead of only the bare model without an effort.
- `docflow roster --help` no longer lists the removed `budget`, `allow`
  and `deny` subcommands and the `--lean`, `--minimal`, `--prefer` and
  `--only` flags, and describes the version 4 policy and its migration.

### Removed
- Model classes (`[route]`), class requirements (`[role]`), access
  budgets (`prefer/normal/lean/minimal/off`), `trusted`, the model
  allowlist and `exclude`, with the conditions and commands built on them:
  `docflow roster budget|allow|deny` and the `--lean`, `--minimal`,
  `--prefer` and `--only` flags of `roster brief` and `roster apply`.
- The budget keys and the allow/deny editing of the TUI roster screen; its
  model list now shows the roles each model serves.

## [0.27.0] - 2026-11-07

### Added
- The roster policy is version 3: the class of a model belongs to the pair
  of a model and a reasoning effort, so one key
  `[route."ACCESS/MODEL"]` with `effort = class` pairs replaces the
  `[model]` classes and the `[effort]` pins of version 2. A v1 roster and
  a v2 policy are converted by `docflow roster migrate`; every other
  roster command refuses an older file with that hint. Chains of the brief
  and the plan header name the route as `access/model@effort`.
- `docflow roster web` serves a browser editor for the roster on
  127.0.0.1: access cards with their routes, the role matrix, the model
  and access pickers from the scan catalog, variants with budgets, order
  and model narrowing, and a file panel. It writes roster.toml (atomic
  full rewrite, hand comments are not preserved) and the variants files;
  conditions stay with `roster off/on/...`, and `docflow tui` keeps
  reading the same files.

### Fixed
- `docflow run` and `docflow prompt` no longer stop the first unit on the
  uncommitted traces of `docflow activate` (the plan's `status: active`
  and its Queue line): while the tree is dirty with exactly those traces,
  they are committed as `Pxxx: activate plan` and the unit starts.
- A unit commit no longer fails when another Git process, such as an
  editor polling `git status`, holds `index.lock` for a moment: `git add`
  and `git commit` are repeated for about three seconds before the run
  stops on `commit-pending`.

## [0.26.0] - 2026-11-07

### Added
- `docflow tui` lists past runs with outcome, retries, route changes and
  token summaries. Enter replays their agent streams without a live plan;
  missing call logs leave an unavailable block and run controls are refused.
- `docflow tui` edits multiline Backlog tasks with `b`, `+`, `Enter` and
  `D`; `P` opens the roster's planning agent in its interactive CLI and
  reloads the workspace on return. An unavailable CLI leaves a copyable
  planning prompt.
- The Проект screen of `docflow tui` creates a plan with `N`, opens the
  selected plan in `$VISUAL`/`$EDITOR` with `e`, commits only the docflow
  files with `c`, and edits the project, plan and next-session parameters
  with `o`; a disk change is linted and rolled back on refusal, and the
  session limits apply to the next start only.
- The Прогон screen of `docflow tui` shows the reasoning of an agent in
  full and dimmed, merges the streaming deltas of one message into one
  block and pages a large block from the call log; `t` folds every
  reasoning block to its first line.
- The Ростер screen of `docflow tui` shows the roster workspace of the
  project and edits it without the CLI: the variants of the three preset
  layers with the active one marked, the accesses with their switch,
  budget, allowlist, `check`/`trusted` and dates, and the role chains with
  their read budget and warnings. `Space`, `←/→`, `Enter`, `n` and `D`
  write `roster.state.toml` or a variants file and reload the workspace; a
  refused condition keeps the file and shows its reason. `u` scans the
  catalog in the background and shows the access summary with the source
  warnings; a version 1 roster is previewed and migrated to version 2 with
  its `.bak` from the screen.
  `docflow tui --roster PATH` names the roster file, `roster.DefaultPath()`
  otherwise.
- The variants created on the Ростер screen live in machine-owned files:
  the global `roster.variants.toml` next to `roster.toml` and the committed
  project `docs/roster.variants.toml`. A name is unique across the three
  preset layers, `A` writes the selected plan header through
  `roster apply` after showing the difference, and `roster.toml` stays
  hand-edited.

### Changed
- `docflow tui` is a four-screen workspace: `1`–`4` switch Проект (the tree
  and the unit card), Ростер (the roster workspace), Прогон (the live
  stream of the selected unit) and История (past runs and replay); the footer
  names the keys of the current screen and `?` opens the help of that
  screen with the shared keys in their own block.

### Removed
- The per-run route overlay of the terminal workspace: the `m` editor and
  `<git-dir>/docflow/tui/configuration.json` no longer exist, and run
  assignments come from the plan header only — the Ростер screen's apply
  key or a plan edit change them. A leftover old configuration file is
  ignored without an error; the `config` event of the run journal keeps
  form `v: 1` without the `configured_*` fields.

### Fixed
- Pasting into the Backlog editor of `docflow tui` drops control
  characters: a Windows console pastes a character missing from the active
  keyboard layout as NUL, which was written into `docs/docflow.md`.
- The `c` commit dialog of `docflow tui` proposes the hint of the last
  write (`Pxxx: set KEY` after `o`, `docflow: update Backlog` after a
  Backlog edit) or `Pxxx: update plan`, instead of reusing the Commit
  subject of the plan's last unit.
- Repeating Enter on a refused roster apply no longer stacks copies of
  the refusal in the dialog.
- The История screen of `docflow tui` shows `чтение журналов…` while it
  reads the run journals instead of an empty list, and a revisit reuses
  the summaries of unchanged journals instead of parsing every call log
  again.
- `docflow tui` planning with `P` on Windows passes a multi-line Backlog
  task whole to an agent installed as a `.cmd` launcher: line breaks
  become spaces instead of cutting the prompt at its first line, and a
  task with `%` or `"` falls back to the copyable prompt.
- Editing a parameter with `o` in `docflow tui` is no longer refused when
  another plan already has a lint error; only errors the edit introduces
  roll it back.
- `docflow tui` opens editors whose configured executable path or arguments
  contain quoted spaces, including paths under Windows Program Files.
- `docflow tui` project commits use the suggested message and handle renamed
  files and paths with non-ASCII characters; unrelated staged changes stay
  outside the commit.
- `docflow tui` refreshes the plan card and parameter values after saving
  a plan setting, so reopening the editor shows the saved value.
- A fresh run in `docflow tui` clears the previous run's activity and
  usage instead of mixing two runs in the stream and summary.
- `docflow tui` keeps Claude's streamed reasoning in one block when the
  final message supplies its ID after the first delta, avoiding an empty
  duplicate in the live stream and history replay.
- `docflow roster on` refuses an access the roster does not declare instead
  of reporting a switch it never made; every condition command now checks
  the name before it writes `roster.state.toml`.
- `docflow stats --runs` counts rework in the nested repositories of a plan
  with `repos:`, not only in the root repository, where such units change
  little more than the plan.

## [0.25.0] - 2026-11-06

### Added
- `docflow stats --runs [PLAN]` summarises the run event streams per unit:
  docflow version, attempts, verify failures, replans, blocked ends, test
  changes, the unit's own unverified items, time, cost and rework — the
  commits outside docflow (no `Pxxx` subject) that change or delete the
  unit's lines within seven days of its commit; `--json` prints
  the same report as JSON. `run_start` events now record the docflow
  `version`.
- `docflow stats` prints a `review-blocks:` line for each review unit that
  ended blocked three or more times in the run event streams, so a review
  that does not converge is visible before it eats more rounds.

### Changed
- The review-unit template in `bsv-docflow-plan` blocks only on a violation
  of Goal, Constraints or Decisions, or a regression of an earlier fix; other
  findings go to the Handoff for acceptance, and a repeated review checks the
  closed findings and the fix units' diff instead of the whole phase.
- The `bsv-docflow-plan` skill is cut from ~7.1k to ~2.9k tokens: the flag
  and roster reference moves to `docflow <command> --help`, and
  `tools/context-audit.py --check` now fails when the skill body passes
  3000 tokens.

### Fixed
- `docflow commit` checks added lines for tokens in files whose names hold
  non-ASCII characters or spaces too; before, a token in such a file was
  missed or listed with a stray tab.
- A notification tool that is slow and hits its timeout no longer rings the
  terminal bell as if it had failed: a killed tool reported its exit code
  instead of the deadline.
- `docflow update` prints the `downloaded` summary in a log also when the
  server announces no archive size.
- `run_start` records the docflow version for runs started from
  `docflow tui` too, and `docflow stats -h` lists `--json`.

## [0.24.0] - 2026-11-05

### Added
- `docflow commit` refuses commits that add files that look like secrets (`.env`, keys,
  certificates), exceed 5 MiB, or add a line with a well-known token (AWS,
  GitHub, Slack, Google, `sk-` keys, private keys), exits with code 5 and
  lists them; set `DOCFLOW_ALLOW_STAGED=1` to commit anyway.
- `docflow run` prints an `outside Do:` warning under a finished unit for
  committed files that the unit's `Read`, `Do`, `Traps` and `Verify` do not
  name (the plan file excluded). It is a hint and never fails the unit.

### Fixed
- The end-of-run notification now falls back to the terminal bell when the 
  notification tool starts but fails (non-zero exit), not only when it is 
  missing, and sends only the first sentence of a multi-paragraph reason.

### Changed
- `docflow update` narrates what it does on stderr instead of staying silent
  until the end: the installed version, the release check against GitHub,
  the latest version, the archive download with a live progress bar (size,
  percent, speed; one summary line when stderr is not a terminal), the
  checksum check, extraction, activation and skill linking. The result lines
  on stdout are unchanged.

## [0.23.0] - 2026-11-04

### Added
- `docflow run` checks the plan's `gate:` once before the first unit when
  that unit is `[ ]` and the tree is clean: a red gate stops the run with
  code 2 before any agent starts, printing the failure tail and the full log
  path `.git/docflow/run/baseline.<n>.out`; a green one prints
  `baseline: gate passed`. A `[~]` unit, a pending commit or a dirty tree
  skips the check with one line.

### Changed
- Auto-replan is on by default in executor mode: a plan-class block or a
  stale `Read:` link is replanned even without a `replan:` key, on the
  header `executor:` followed by `fallback:`. `replan:` now only picks the
  route; `docflow run --replans 0` turns replan off for a run. `--dry-run
  --all` prints the default chain as `replan: … (default)`.
- The replan prompt and the planning skill require reproducing a failure
  the trigger names: run it at HEAD before editing the plan and record the
  result; a green run at replan time no longer lifts the block as a flake.
- The runner cycle and the run skill allow a bounded repair of a check that
  fails on a real defect outside `Do:` (an expired fixture, an outdated
  test): a minimal fix named in the Handoff, never a weakened check; an
  environment failure still blocks.
- A review or acceptance unit that blocks for the plan a third time stops
  `docflow run` for a human (`blocked 3 times, review budget spent; decide by
  hand`, code 3) instead of another replan; the count comes from the unit's
  Handoff, so it survives restarts.
- `tools/install-dev.sh` links the development CLI as `docflow-dev`
  (`~/.local/bin/docflow-dev`) and no longer installs skills: the
  `docflow` on PATH and the installed skill links stay on the release.
  New `tools/switch-skills.sh [dev|release|status]` switches the personal
  skill links between the release copy and the checkout.

## [0.22.0] - 2026-11-02

### Added
- `docflow tui` opens a full-screen terminal workspace for the queue and
  plans: the phase and unit tree, a live history of agent messages, tools,
  file changes and checks, model and executor reassignment for the next run,
  Pause, Stop after unit, Stop now, Continue after a human block and
  recovery of a saved run. Assignments are saved under the git directory and
  never rewrite the plan or the personal roster; the command ships in the
  same binary and requires an interactive terminal.
- Model roster v2: `roster scan` builds a catalog of models, context
  windows, prices and reasoning levels from the Pi and OpenCode CLIs plus
  known Codex/Claude metadata (`--online` adds the optional models.dev
  data), and `roster models` and `roster status` show it from the cache.
  A stable policy (`roster.toml`) declares accesses, allowlists, trust and
  presets; temporary conditions live in `roster.state.toml` (`roster off`,
  `on`, `budget`, `expire`, `allow`, `deny`, `reset`) and reach a new plan
  or an explicit `roster apply`, never a running one.
- `roster brief` (`roster show` is its alias) resolves the conditions
  into a chain per role, the unit read budget and why-lines, plus the
  `review:` matrix; `roster explain PLAN` shows what `roster apply` would
  change without writing.
- `roster migrate` converts a v1 roster (`spend`, `[provider]`, `[route]`,
  `[profile]`) into a v2 policy, keeping efforts as `[effort]` pins and
  profiles as presets.

### Changed
- Building from source requires Go 1.26 or newer (the terminal workspace uses
  Bubble Tea v2); released binaries stay self-contained with `CGO=0`.
- `roster apply` writes only the plan header, takes `--preset` or one-off
  condition flags instead of hand-picked models, warns about a unit outside
  the current conditions or over the read budget, and restores the file
  when `lint` fails. `--profile` is replaced by `--preset`.
- The v1 roster format and its commands are removed: a v1 file exits 2 and
  points at `docflow roster migrate`, which keeps the old file as
  `roster.toml.bak`. `roster status`, `scan` and `models` read the policy
  too, so they refuse the old file instead of listing its spend order.

### Fixed
- `roster apply` refuses before writing when an open unit needs an executor
  or role chain the current conditions leave empty: removing the key sent
  `run` back to a legacy tier instead of honoring the condition.
- `docflow update` applies the skills mode through the freshly activated
  release instead of the running binary, so a new release's agent list takes
  effect on the update that ships it (0.20.0 updating to 0.21.0 left
  OpenCode without skill links; `docflow install-skills --agent opencode`
  repairs an existing installation).
- An auto-replan call that does not finish (Ctrl-C, a signal, a failed
  start) restores the plan to its text before the replan agent ran instead
  of leaving the agent's partial edit in the working tree.
- On Windows, a run log under a short (8.3) temporary path is recorded in
  the pause checkpoint relative to the checkout, not as a `..\` ladder.

## [0.21.0] - 2026-10-31

### Added
- Built-in OpenCode executor: an `opencode run --format json` profile with
  its own stream decoder, session resume, refusal handling, and skills via
  `docflow install-skills --agent opencode`; routes carry the model variant
  (`opencode | opencode-go/deepseek-v4.1-flash | high`) for the OpenCode go
  subscription. OpenCode has no sandbox: `auto` and `full` both pass
  `--auto`.
- OpenCode go subscription quota: the runner probes the local
  `opencode api get /api/experimental/usage/limits` endpoint, shows the
  `rolling`, `weekly` and `monthly` windows, skips a route whose window is
  exhausted until the reset and takes a limit refusal's reset from the
  allowance.

### Changed
- `bsv-docflow-plan`: the "make a plan or do it now?" question now carries
  routing grounded in the reference benchmark — one-session tasks lean
  one-shot, routine flow leans docflow on a cheap stack, and no quality
  claims for the cycle on easy tasks.
- Benchmark executor route switched to `pi | glm-5.3-flash | high`: a cheap
  executor with a known price. The `zai` access is declared first, so
  review, acceptance and replan resolve to `pi | glm-5.3 | max` with
  `codex | gpt-6.1-sol | high` as the fallback; the `single` route is
  unchanged.
- Switching executor after a provider refusal now hands the next model the
  refused call's reasoning: `## Previous attempt` gains `### Last reasoning`
  (the last three thinking blocks, flattened and clipped to 800 characters
  each) and `### Transcript` (the call's log path, relative to the
  repository). A unit interrupted after the model reasoned and before it
  touched a file no longer reaches the next model as an empty working tree.

### Fixed
- Schema-less codex calls failed at startup: the codex profile always passed
  `--output-schema`, and an empty value makes the CLI exit with code 2. The
  flag now lives in a `schema_args` group that is added only when a schema
  file is set. Found by the first live bench run: the `single` arm errored
  before starting a session.

## [0.20.0] - 2026-10-30

### Added
- Reference benchmark `go run ./tools/bench`: a fixed small/medium/large task
  corpus with hidden oracles compares single, docflow and docflow-one runs;
  each run is recorded and committed under `bench/results/`, and `validate`
  gates corpus changes.

## [0.19.0] - 2026-10-29

### Added
- Unit commits mark weakened tests: a `Test changes:` block in the commit
  body, `test change: …` lines in `docflow commit` output, a count in the
  run summary, and a `## Test changes` section in the review and
  acceptance prompts. The items name a test file that lost lines, a
  deleted test file, and an added skip marker.

### Changed
- Replan no longer touches the checks of the reference units: the
  `Verify:`, `Do:`, `Role:` of a `Role: review` or `Role: acceptance`
  unit and their move into `[-]` are rejected, and an open unit cannot
  be marked `[x]`. The `Verify:` changes replan makes on ordinary units
  are recorded in the plan's `## Decisions` as `Replan changed check: …`
  and counted in the run summary.

### Fixed
- The Z.ai and Local quota badges draw their text in true black; terminals
  that render bold black as dark grey no longer wash it out.

## [0.18.0] - 2026-10-28

### Added
- Windows PowerShell installer `install.ps1`
  (`irm https://raw.githubusercontent.com/sboko83/docflow/main/install.ps1 | iex`):
  the same download, checksum, and unpack flow as install.sh without Git
  Bash. Covered by CI on the Windows runner in both entry forms.

### Fixed
- Windows: run frames, quota resets, and the spinner follow the console's
  actual width; ANSI processing is enabled for console hosts that start
  without it.
- Windows: stopping a timed-out or stalled agent no longer leaks its
  shell descendants, including children spawned immediately or through
  Git Bash. Leaked processes kept pipes open and delayed forced stops.
- Windows: the closing prompt hands the agent the absolute path of the
  running CLI, so a foreign `docflow` on PATH can no longer answer the
  close call. The invocation uses PowerShell syntax on Windows, including
  paths with spaces or apostrophes.
- Log paths of call attempts (event stream and the progress line) use
  forward slashes on every OS.

## [0.17.0] - 2026-10-27

### Added
- Optional `whole_read_limit` key of `docs/docflow.md` (positive integer,
  tokens, default 4000): `lint` warns when a whole-file `Read:` item of an
  open unit or a `## Context` item of a plan with open units exceeds it,
  counting the archive gotchas the file pulls, and suggests a range or
  `#anchor` reference. `docs/design/runner.md` is split into H2 sections so
  such references can name a single topic.

### Fixed
- The read audit measures a `grep` run with `grep -l`/`-L`, `-c` or `-q` by
  its output - a file name, a count or nothing - instead of the full text of
  every file it names, which overstated extra reads (one 326-file `grep -l`
  added about 12k extra tokens).

## [0.16.1] - 2026-10-27

### Fixed
- `docflow install` and `docflow update` ask the skills question only when
  stderr is a terminal; with stderr redirected they take the `global`
  fallback instead of waiting for an answer, which hung `curl | sh` on the
  Windows CI runner.

## [0.16.0] - 2026-10-27

### Added
- The standalone install asks once how skills are installed: `global` links
  them into the personal agent directories, `project` keeps those directories
  clean and leaves the skills to project copies. The answer is stored in
  `~/.docflow/skills-mode` and `docflow update` follows it; `docflow update
  --skills global|project` switches the mode and applies it to the links even
  when the release is up to date, and `DOCFLOW_SKILLS=global|project` answers
  the question for `install.sh`. Without a terminal `global` applies and
  nothing is stored, so scripted installs keep today's behavior.

### Fixed
- On a Windows console the installed CLI now shows the new-release notice;
  terminal detection there always reported no terminal before.
- Quota windows line up in columns across agents in the `docflow run`
  frame: a window without a reset time no longer shifts the next one left.

## [0.15.1] - 2026-10-27

### Changed
- The `docflow run` start frame shows the plan title on the `run:` line,
  labels its timestamp `Start at`, ends with `Go! Go! Go!`, and separates
  quota reset icons from times.

### Fixed
- The `docflow run` spinner's age now counts from the last agent turn instead
  of resetting on every stream event.

## [0.15.0] - 2026-10-27

### Added
- `docflow run` tells a working agent from a hung one: an agent silent for
  the profile's new `idle_timeout` seconds (built-in profiles 1200; 0 turns
  the check off, range 5–86400) with no tool running is stopped as stalled
  and the attempt is retried on the same session with a note about the stall.
- A time cap reached while the agent is active (its last event is under 60 s
  old, or a tool is running) is not a failure: the run prints
  `↻ attempt N: time cap <cap> reached while active (<turns> turns); resuming
  the session`, names the tool in flight where there is one, and the run
  summary adds `hint: <id> needs more than <cap> on <route>: split the unit
  or set timeout: in the plan header`. A closing call that reaches the cap
  while active reads the same way — `↻ close attempt N: …` — and resumes the
  session, names its running tool and suggests setting the plan's timeout;
  a silent closing call keeps the `close agent timed out` problem line.
- The TTY spinner shows what the agent is doing:
  `<id> <elapsed> · turn <n> · <age> ago`, plus `· tool <duration>` while a
  tool runs. The call log `<git-dir>/docflow/run/<unit>.<attempt>.out` is
  written while the call runs, so `tail -f` follows the agent.
- The quota display is configurable through the new `[display]` table of the
  agents config: `quota = "used" | "left"` — `left` shows the remainder of the
  window (percent, bar, delta and colours all mirror) — and
  `resets = true | false`, which hides the window reset time. An unknown key
  or value is a config error (exit 2).

### Fixed
- The spinner and cap report count agent turns per Claude message, not per
  stream event, so `turn <n>` no longer runs ahead of the real turn count.
- A call the runner stopped is not a provider failure: an attempt killed for
  silence, whose output quotes a limit or a login error, no longer marks the
  route unavailable, does not send the run to a fallback route and does not
  stop the run for a login — it is retried as a stalled attempt on the same
  route.
- `docflow init` replaces the legacy AGENTS.md plan marker instead of
  appending a second one; when both versions exist, it removes the old one.

### Changed
- The built-in `claude`, `codex` and `pi` profiles raise the per-call cap from
  3600 to 7200 seconds: a unit that works the whole hour is cut off while it
  is still making progress. The plan header's `timeout:` keeps overriding it.
- A unit and replan block names its own span: the header starts with the
  block's start time (`┌─ HH:MM · <id>: <title>`), the quota rows sit inside
  the frame, and the block ends with `└─ HH:MM · <duration>` in place of the
  `Time: <duration>` row. Text output prints
  `<id> time: <duration> (HH:MM:SS–HH:MM:SS)` after the per-unit `quota:` row.
- Quota rows colour by 50% and 80% of the shown share (was 75% and 90%), and
  the window reset time sits inline after the percent (`↻HH:MM`, `↻Mon HH:MM`)
  instead of a separate row that only `--verbose` showed.
- The call log ends with `--- exit N` carrying a ` (timed out)` or
  ` (stalled)` suffix instead of starting with that line: `$ argv`,
  `--- stdout` streamed line by line, `--- stderr`, exit. The file is
  complete only when the call is.
- `docflow init` writes the AGENTS.md marker as
  `Plans: docflow (run docflow status), only on an explicit request; not
  the bsv-docs PLAN genre`.
- `bsv-docflow-plan` asks one question — "make a plan or do it now?" —
  before any plan file, `docflow note`, `activate` or `close`, whatever the
  task's size; `docflow note` is written only on a request, and after work
  without a plan the reply offers it when a design decision changed. A
  unit's `Verify:` must cover its `Do:`: behavior a command cannot observe
  (a screen, an animation, a device flow) adds a UI/e2e test to `Verify:`
  or a live-check unit right after the first such unit of the phase; a
  phase run by a `check` provider holds at most 4 units before its review
  unit.
- `bsv-docflow-close` triages every open `Unverified:` item at closing:
  verify it now, accept it in the entry as
  `Accepted: <item> — <why it is not a risk>` like `Waits:`, or move it to
  the Backlog only when it is a Goal gap or a risk with a concrete failing
  scenario; unfinished Goal work always goes to the Backlog. Acceptance
  ends each inherited item the same three ways.
- Review observations without a defect are plain Handoff items, not
  `Unverified:`: the reviewer changes no code.
- A unit's `unverified` names a risk of the unit's own change that its
  `Verify` does not cover: not an item already open in a `Depends` unit's
  Handoff, not an idea to improve tests, not a check of code the unit did not
  change; an unfinished `Do:` step is finished or blocked, never listed
  there. The runner prompt and the `bsv-docflow-run` skill say so, and a
  prompt with `## Handoff from Depends` adds that those items stay open on
  their own units.
- `docflow run` drops a result `unverified` item that repeats an
  `Unverified:` item in the Handoff of a direct `Depends` unit; the
  comparison ignores case, spacing and trailing punctuation, and cuts one
  trailing `( … )` tail only when it marks inheritance — it starts with
  `inherited` or names a unit id, so a tail with the item's own detail
  (`layout on iPhone (small)` vs `(large)`) keeps the items distinct. The
  plan Handoff, the unit's count and the run summary carry only the kept
  items, and `--verbose` prints
  `unverified: N repeated from Depends dropped`.

## [0.14.0] - 2026-10-26

### Added
- `docflow unblock <id> --note "…"` resumes a unit blocked for a human:
  the unit goes back to `[~]` and the note becomes an `Unblocked:` Handoff
  item. A block raised with `--needs plan` is refused with a hint to
  replan; the command does not commit. The block is read only from the
  exact Handoff forms `Blocked (human): …`, `Blocked (plan): …` and the
  legacy `Blocked: …`, so a lookalike item cannot hide a `plan` block.
- `docflow run` prints `unblock: docflow unblock <id> --note "…", then
  docflow run` wherever it stops on a human block. When a run starts on such
  a unit in a terminal without `--yes`, it prints the reason and asks
  `done? [y/N] `, then takes a one-line note: `y` lifts the block and the run
  continues with the usual start; any other answer, `--yes` or no terminal
  stop the run with code 3 and the command. A Windows console counts as a
  terminal; redirected input does not. Ctrl-C at either prompt ends the run
  with code 130 and leaves the unit blocked.
- Pi routes on `strata/…` display a light-grey `Local` badge with dark
  text. Local runs skip subscription quota probes and quota display.
- Live smoke and demo scripts accept `--dry-run` to inspect their plans
  without model calls.

### Changed
- The cycle text in every unit prompt — `## Cycle` and `## Cycle (runner
  mode)` — tells the agent how to treat a resumed unit: when its Handoff has
  `Unblocked:` after the latest `Blocked (human)` — a legacy `Blocked:` item
  without a class counts as human — it checks that condition
  with a command before the rest of `Do:`; not met — block again with
  `human`, naming what is still missing. The `bsv-docflow-run` skill names
  the command that lifts each block; `bsv-docflow-plan` puts a human-only
  step at the head of the unit it gates.
- `docflow status` names who lifts a block: the `blocked:` line ends with
  `(needs human)` and is followed by a line with the
  `docflow unblock <id> --note "…"` command, or ends with `(needs plan)`.
- Live planning, smoke and demo scripts use Pi/GLM Flash and Codex,
  preserving Claude quota. The planning check accepts `--model` for
  Z.ai and Strata routes.
- The `bsv-docflow-plan` skill ends every plan that changes a UI, CLI or
  API with an acceptance unit, a one-unit plan included; a review unit no
  longer stands in for it.

### Fixed
- The live planning check rejects failed or timed-out agent calls,
  cleans up its watchdog, and checks the requested default roster routes
  against the snapshot saved for that call.

## [0.13.0] - 2026-10-25

### Added
- Windows amd64 and arm64 release archives include `docflow.exe`.
  Release activation and personal skill links use directory junctions
  without requiring Developer Mode or administrator rights.
- Windows installation from Git Bash configures the user `Path`;
  `docflow update` and `docflow uninstall` work from the installed executable.

### Changed
- On Windows, plan commands (`Verify:`, `gate:`, `preflight:`, runner
  prerequisites) run through Git for Windows `bash -c` instead of `cmd.exe`,
  so plans written in POSIX sh work on every OS; without Git Bash they fall
  back to `cmd.exe`.

### Fixed
- On Windows, `docflow run` kills the whole agent process tree on a timeout
  or stop (`taskkill /T /F`), not only the agent process.
- `docflow run` reads the Claude result even when Claude Code writes events
  after it (`task_summary`); the unit no longer spends attempts on "no
  result JSON in the reply".
- `tools/smoke-run.sh` uses the plan format 3, portable `sed` and
  `docflow.exe` on Windows.
- On Windows, `install-skills` no longer fails with `user "/.docflow" does not
  exist`: `~/` paths split on `/` as well as ``.
- On Windows, `tools/install-dev.sh` builds and links `docflow.exe`, so
  `doctor` finds it on `PATH`; without symlink rights it fails instead of
  silently copying the binary.

## [0.12.0] - 2026-10-25

### Added
- `docflow run --close` asks an agent to archive a ready plan, checks the
  documentation changes and lint, and commits the closure. Dry runs show
  the close route; call logs and a `close` event record the operation.
- `docflow run` writes a versioned JSONL event stream beside its call logs,
  covering attempts, quota, route switches, replans, verification and commits;
  stream failures warn once without stopping the run.

### Changed
- `docflow prompt` and `docflow run` give review units the phase's commit
  subjects, diff base, and command to inspect the diff.
- `docflow install-skills` relinks personal skill links that still point
  into `~/.docflow/` when installing from another source; foreign paths remain conflicts.
- `docflow run` gives a fallback executor the previous attempt's diff
  summary, untracked paths, and recent assistant messages, excluding the refusal.

## [0.11.0] - 2026-10-25

### Changed
- `docflow run --replans N` limits auto-replans per plan phase instead of
  per run (default 3, still at most 2 per unit): phase review rounds no
  longer exhaust the budget of a long plan.
- `docflow run` spells the Pi agent as `Pi` and paints its badge in the
  pi.dev logo colours; the documentation follows the same spelling.
- `docflow run` displays the quota provider name as `Z.ai` in terminal output.
- `docflow run` follows the role chain of a unit's `Role:` field on route
  refusals instead of the shared `fallback:`, and uses the `replan:` chain
  as is, without appending `fallback:`. `run --dry-run --all` marks role
  units with `role <name>` and prints the `fallback:`, role, and `replan:`
  chains after the unit routes.
- The missing-skill warning of `docflow run` covers the agents of every
  route in a unit's chain, including fallback routes and the whole
  `replan:` chain, not only the primary routes.

### Added
- Format 3: role route chains in the plan header (`cheap:`, `heavy:`,
  `review:`, `acceptance:`) and the unit field `Role:` that routes a unit
  through its role chain instead of the shared `fallback:`; `replan:` is a
  full route chain. `docflow migrate` moves a format 2 project to 3 and
  folds `fallback:` routes into the `replan:` chain of open plans.
- `lint` warns about single-route chains (`no fallback for <role>`) and
  about role keys that no unit uses.
- `docflow roster show` prints the route chains per plan role picked from
  the personal roster (`~/.config/docflow/roster.toml`): a spend summary
  line plus the plan-header `executor:`, `fallback:` and role-key lines;
  `--profile NAME` applies a `[profile.NAME]` override of the spend list
  and provider flags; a profile may drop a provider, whose routes are then
  skipped. The runner never reads the roster.
- `docflow roster apply PLAN [--profile NAME] [--roster PATH]` writes the
  picked chains into a plan header in `docs/plans/` (`executor:`,
  `fallback:`, `replan:` and the role keys of the unit `Role:` fields;
  role keys without units are removed, other keys keep their place),
  lints the plan and restores it on lint errors; refuses while a run is
  in progress.
- The `bsv-docflow-plan` skill plans with the roster: the survey starts
  from `docflow roster show` (roster / profile / manual triples, with a
  fallback route per role on a manual choice), units get `Role:` by the
  cheap/heavy/review/acceptance criteria, a phase whose units run on a
  `check` provider ends with a review unit, and `docflow roster apply`
  runs after the units, before `lint` and the dry run.
- The `bsv-docflow-run` skill: a `Role: review` unit edits no files and
  blocks with `--needs plan` on a defect; in a manual session the agent
  fits when it is in the unit's route chain (its `Role:` chain, else
  `Executor:` or the header `executor:` with `fallback:`).

### Fixed
- `docflow run` shows the quota delta for a window that was at 0% before
  the unit: the first use opens the window with a new reset time, which
  used to hide the `(+N)`.

## [0.10.0] - 2026-10-24

### Added
- `docflow run` reports z.ai subscription quota for pi routes using `zai/...`
  models, skips exhausted routes, and uses available reset times for limit
  refusals.

### Fixed
- `docflow run` ignores blank strings in the agent's `handoff`,
  `decisions` and `unverified` lists instead of retrying the unit.
- The run skill no longer blocks a unit because the agent misreports its
  own model: in runner mode the assignment is trusted, and a manual
  session checks only the agent, not the model or effort.

## [0.9.0] - 2026-10-24

### Added
- Prerequisites can use `(once)` to run only before a plan starts.

## [0.8.1] - 2026-10-24

### Changed
- `docflow install` and `docflow update` print one line per personal skill
  directory instead of a line per skill, and suggest updating project skill
  copies only when the current project has stale ones.

### Fixed
- `docflow update` after a manual rollback to the previous version installs
  the latest release instead of failing with `release X already exists`.

## [0.8.0] - 2026-10-24

### Added
- `docflow run` distinguishes subscription limits, request throttles, and
  provider outages, and retries each class on its own delay.
- `docflow run` switches to the next `fallback:` executor on provider limits or
  outages, and waits only when every route is unavailable; plans can also set
  a `timeout:` override for agent calls.
- `docflow run` skips fallback and replan routes whose quota window is full
  until reset, and sends replan through the same fallback chain.

### Changed
- `docflow verify` keeps the complete output of each check in a per-unit log
  and prints its path on failure; `docflow run` reuses a successful agent
  verify while the tree is unchanged.

### Fixed
- pi's z.ai usage-limit errors retain their reset time instead of falling
  back to the generic profile wait.
- `docflow run` in a terminal keeps the output of a failed `prompt`,
  `verify` or `commit`, such as a stale `Read:` link, inside the unit's
  frame instead of printing it flush left.
- `docflow run` shows the starting quota of the plan's `replan:` agent too,
  not only of the agents assigned to the remaining units.
- `docflow run` stops detached agent descendants on timeout or interruption
  and keeps earlier call logs when a unit is run again.
- `docflow run` no longer hangs after an agent exits or is stopped while a
  detached background process it left behind keeps the agent's output open.

## [0.7.0] - 2026-10-23

First public release.

### Added
- `docflow` CLI, a single Go binary without dependencies: a queue and
  backlog in `docs/docflow.md`, plans of phases and one-session units in
  `docs/plans/`, and a decision archive in `docs/archive/` (document
  format `docflow: 2`; `docflow migrate` converts format 1).
- The unit cycle `prompt → work → finish` (verify → done → commit):
  `verify` fingerprints the working tree and `commit` commits exactly that
  tree; `lint` checks plan structure and the per-session read budget.
- `docflow run` drives a plan unattended through Claude Code, Codex CLI or
  pi, with a per-unit executor, model and effort, retries, usage-limit
  waits, timeouts, prerequisites, replanning of blocked units and a
  desktop notification at the end.
- Plans across nested repositories (`repos:`), frozen plans
  (`freeze`/`thaw`), and token statistics per unit (`stats`).
- Skills `bsv-docs`, `bsv-changelog`, `bsv-docflow-plan`, `bsv-docflow-run`
  and `bsv-docflow-close`; `docflow install-skills` links them for Claude
  Code, Codex and pi, and `docflow doctor` reports stale copies.
- One-line installer for macOS and Linux (amd64, arm64) from GitHub
  Releases with sha256 verification; `docflow update` and
  `docflow uninstall`.

[Unreleased]: https://github.com/sboko83/docflow/compare/v0.31.0...HEAD
[0.31.0]: https://github.com/sboko83/docflow/compare/v0.30.0...v0.31.0
[0.30.0]: https://github.com/sboko83/docflow/compare/v0.29.0...v0.30.0
[0.29.0]: https://github.com/sboko83/docflow/compare/v0.28.1...v0.29.0
[0.28.1]: https://github.com/sboko83/docflow/compare/v0.28.0...v0.28.1
[0.28.0]: https://github.com/sboko83/docflow/compare/v0.27.0...v0.28.0
[0.27.0]: https://github.com/sboko83/docflow/compare/v0.26.0...v0.27.0
[0.26.0]: https://github.com/sboko83/docflow/compare/v0.25.0...v0.26.0
[0.25.0]: https://github.com/sboko83/docflow/compare/v0.24.0...v0.25.0
[0.24.0]: https://github.com/sboko83/docflow/compare/v0.23.0...v0.24.0
[0.23.0]: https://github.com/sboko83/docflow/compare/v0.22.0...v0.23.0
[0.22.0]: https://github.com/sboko83/docflow/compare/v0.21.0...v0.22.0
[0.21.0]: https://github.com/sboko83/docflow/compare/v0.20.0...v0.21.0
[0.20.0]: https://github.com/sboko83/docflow/compare/v0.19.0...v0.20.0
[0.19.0]: https://github.com/sboko83/docflow/compare/v0.18.0...v0.19.0
[0.18.0]: https://github.com/sboko83/docflow/compare/v0.17.0...v0.18.0
[0.17.0]: https://github.com/sboko83/docflow/compare/v0.16.1...v0.17.0
[0.16.1]: https://github.com/sboko83/docflow/compare/v0.16.0...v0.16.1
[0.16.0]: https://github.com/sboko83/docflow/compare/v0.15.1...v0.16.0
[0.15.1]: https://github.com/sboko83/docflow/compare/v0.15.0...v0.15.1
[0.15.0]: https://github.com/sboko83/docflow/compare/v0.14.0...v0.15.0
[0.14.0]: https://github.com/sboko83/docflow/compare/v0.13.0...v0.14.0
[0.13.0]: https://github.com/sboko83/docflow/compare/v0.12.0...v0.13.0
[0.12.0]: https://github.com/sboko83/docflow/compare/v0.11.0...v0.12.0
[0.11.0]: https://github.com/sboko83/docflow/compare/v0.10.0...v0.11.0
[0.10.0]: https://github.com/sboko83/docflow/compare/v0.9.0...v0.10.0
[0.9.0]: https://github.com/sboko83/docflow/compare/v0.8.1...v0.9.0
[0.8.1]: https://github.com/sboko83/docflow/compare/v0.8.0...v0.8.1
[0.8.0]: https://github.com/sboko83/docflow/compare/v0.7.0...v0.8.0
[0.7.0]: https://github.com/sboko83/docflow/releases/tag/v0.7.0
