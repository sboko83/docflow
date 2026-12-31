---
name: "bsv-docflow-run"
description: "Runs a docflow plan unit — the next one in order or by id — through the cycle prompt → work → finish (verify → done → commit): what to write in Handoff and Decisions, when to block a unit, what to do on each docflow exit code. Use in a project with a docs/docflow.md file, when asked to continue the work, do the next unit, or do unit Pxxx.N.M. Not for composing or replanning a plan and not for closing it."
---

# Running a docflow unit

A unit is one session. Everything needed is in the unit's prompt and in
the files of its `Context` and `Read:`. The mechanics (statuses, the
fingerprint, the commit) are handled by `docflow`; the agent's part is the
work within `Do:` and the judgment: what to pass on and when to stop.

The general documentation and CHANGELOG rules live in the standalone
`bsv-docs` and `bsv-changelog`; use them when a unit touches those topics.
This skill covers only running a docflow unit.

## Procedure

1. `docflow prompt` — the next unit, or `docflow prompt <id>`. It sets
   `[~]`. The unit is already `[~]` (an interrupted session) — the same
   prompt again; the work continues from the current state of the tree.
   The Handoff has `Unblocked:` after the latest `Blocked (human)` — the
   person claims their step is done (a legacy `Blocked:` item counts as
   human): check that condition with a command before the `Do:` work, see
   "When to block".
   Right after the output — one line to the user, before reading any
   files: `Taking up <id> <title> — plan <plan id> <plan title>`
   (from the prompt's first two lines); when the stderr line of
   `docflow prompt` contains `(resumed)` — add that this continues an
   interrupted session.
2. Read the files from the plan's `## Context` and the unit's `Read:` —
   only those, only the named ranges; do not read the architecture in
   full. Any other code — only when a specific `Do:` item cannot be done
   without it.
3. Do exactly what `Do:` says: no less and no more. Respect `Traps`,
   `Constraints`, and `## Decisions` from the prompt. The
   `## Archive gotchas` section holds traps from the archive — treat them
   as `Traps`.
4. For iterations, use `bsv-test-runner`: when a check is red, pass the
   failing test's selector and rerun only that test until green; never rerun
   the unit's full `Verify:` or smoke as an iteration loop. Before replying,
   run one full `docflow verify <id>`; it runs `preflight:` and the plan's
   `gate:` when configured. Do not pipe long checks through `tail` or `grep`.
   On failure, inspect the complete stdout and stderr at the path printed as
   `log:`. The runner and `docflow finish` reuse a successful full verify
   while the tree is unchanged; a `--skip` record is never reused. If only
   markdown docs changed since the last green verify, do not rerun the full
   verify (see the `--skip` rule under "When to block").
   A bounded repair is the one exception to "only what `Do:` says": when
   `Verify:` or `gate:` fails on a real defect outside `Do:` — an expired
   fixture, a wrong expectation, an outdated test — make the minimal
   repair and name it in the Handoff. Never weaken the check (no skip, no
   deleted test, no looser assertion): the edit shows up in `Test changes`
   and in review, and a weakened check is a defect. An environment failure
   (sandbox, permissions, a missing tool) or a large repair stays a block.
5. `docflow finish <id> --handoff "…"` — `verify`, `done`, and `commit` in
   one call; one `--handoff` per item, a decision made along the way —
   `--decision "…"`. Check the printed file list against `Do:`.

A prompt with a `## Cycle (runner mode)` section — the unit is driven by
the `docflow run` runner. Then follow that section: do run `verify`, but
do not run `finish`, `done`, `commit`, or `block` (they refuse with code
5), do not commit into this repository yourself, and do not touch the
plan file; commits of the tool that a `Do:` step orders (a release,
pinned versions) are allowed. End the reply with the result JSON — the
runner parses it. In a `blocked` reply set `blocker`: `"plan"` when
`Do:` contradicts reality and the plan needs a new step, a new unit or a
fix; `"human"` when only a person can unblock it — a login, access, a
secret, a device or a decision — with `reason` saying what exactly to
do. A reply without the field counts as `human`. In a plan with
executors a `"plan"` block is replanned automatically — on the `replan:`
route, or on the plan's executor chain without the key — and the unit is
re-prompted; `"human"`, `--replans 0` or a plan without executors stops
the run and notifies. On a resumed unit — Handoff `Unblocked:` after the latest
`Blocked (human)` (a legacy `Blocked:` item counts as human) — check that
condition with a command first; a `blocked` reply for a step the person
claimed as done is the answer too: name in `reason` what is still missing.

## Walker mode

In walker mode the chat coordinator (`bsv-docflow-walk`) has already run
`docflow prompt` and saved the prompt to a file: read that file instead
of running `prompt` again. The Step 1 resumed-unit check still applies
when the prompt carries `Unblocked:`. Follow steps 2–4 of the Procedure;
do not run `finish`, `done`, `commit` or edit the plan file by hand — the
coordinator finishes the unit after review. Return a compact block:
`Status: done | blocked`, Handoff items, Decisions, Unverified items; no
diff, logs or retelling of the work. Answer every review finding from
the coordinator — fix it or say why not — and return the updated block;
for code, test or config changes re-run the full `verify`, for a docs-only
change report the changed files without running `docflow verify` so the
coordinator commits with `finish --skip`. A missing or unapproved mockup
is a `human` block naming the screen, state and mockup needed. Blocking
stays `docflow block <id> --needs human|plan --reason "…"`, as below.

## Executor

The runner assigns the executor before the call, from the plan's
`executor:`/`Executor:` (the format is in `docs/design/format.md`). The
current agent cannot switch itself by reading `Constraints`: "run on
Codex" in text does not switch the process.

In runner mode the runner has already launched the assigned agent, model,
and effort: do not check them and do not block over them. A model's own
idea of its name or version is unreliable.

In a manual session check only the agent (Claude, Codex, Pi), never the
model or effort. The agent fits when it is in the unit's route chain:
the chain of the unit's `Role:` role from the plan header, and for a
unit without `Role:` — its `Executor:` triple or the header
`executor:`, either one together with `fallback:`. When the agent is in none of
them, block the unit with that reason (`block`); fixing the assignment
is a replan. Do not create an auxiliary config and do not edit the plan
yourself.

## Handoff

What the next unit needs to know and cannot be seen from the code and the
plan: non-obvious behavior, workarounds, deferrals, a trap found.

- Not a diff retold: "added function X to Y" is visible from the commit.
- Nothing to pass on — one item stating the essence of the result, not
  emptiness.
- What was changed but not verified — as a separate item
  `Unverified: <what> — <which check is missing>`: a risk of what this unit
  changed that its `Verify` does not cover, each naming the missing check
  (layout on a device, a flow `Verify` does not run, a case without a
  test). Not: items already listed under `## Handoff from Depends` — they
  stay open on their own unit; ideas to improve tests; checks of code this
  unit did not change. A `Do:` step or Goal requirement left undone is not
  unverified: finish it, or block with `--needs plan`. An empty list claims
  every risk of this change is covered by `Verify`. In runner mode — the
  `unverified` field of the result JSON; the runner adds the prefix and
  drops a repeat of a `Depends` item.
- Good: `parse_ref cuts the anchor at the first '#': anchors containing
  '#' are not supported`. Bad: `updated the parser, added tests`.

## Decision

A choice made along the way that the plan did not contain and that will
outlive the unit: `decision — why — the rejected alternative`. It goes to
the plan's `## Decisions`, and at closing — to the archive. An
implementation trifle the next unit will not dispute is not a decision.

## When to block

`docflow block <id> --needs human|plan --reason "…"` (default `human`)
and stop, when:

- `Do:` contradicts the code: a named file is missing, the API is
  different, the premise is wrong;
- `Do:` cannot be done without changing files or behavior outside the
  unit's frame;
- three `verify` runs in a row without progress (the same error, the same
  number of failures);
- `Verify:` cannot be checked honestly: it passes without the work, or it
  will not pass with the work done right;
- `Do:` implements visual UI from a mockup, and the mockup is missing or
  not approved: block with `--needs human`, naming the screen, state and
  mockup needed; do not invent the visual.

The reason is concrete: what the plan expected, what is real. Pick
`--needs`: `plan` when the fix is a plan edit — a stale path, a wrong
premise, a missing step or unit; under the runner this triggers the
auto-replan. `human` when the unblock is not a plan edit — a login, a
secret, a device or simulator step, a decision. In runner mode the
`blocker` field of the result JSON replaces `docflow block`.

Who lifts each block: `human` — the person, with
`docflow unblock <id> --note "…"`: the unit goes back to `[~]`, the note
becomes an `Unblocked:` Handoff item, the command does not commit; the
run asks about such a block at its start in a terminal and stops with the
command everywhere else. `plan` — `bsv-docflow-plan` in replan mode. A
resumed unit — Handoff `Unblocked:` after the latest `Blocked (human)`,
and a legacy `Blocked:` item counts as human — checks that condition
with a command first (does the file exist, is the session logged in, is
the device attached) before it does any more of `Do:`: the note is a
claim, not evidence. Met — continue; not met — block again with `human`,
naming what is still missing, and do not spend the unit on the rest of
`Do:`.

A unit with `Role: review` reviews and fixes nothing: it edits no
files. A defect it finds is a block with `--needs plan` — the plan's
`replan:` schedules the fix; observations without a defect go to the
Handoff as plain items, not `Unverified:` — the reviewer changed no code,
so its observations are not unverified risks. The prompt's `## Phase diff` section names
the base, commits, and diff command to review.

Outside the runner — `bsv-docflow-plan` in replan mode next, not this
skill.

`verify --skip "<reason>"` and `finish --skip "<reason>"` — only when the
check cannot run in this environment (no device, no network) and the user
agrees, or when only markdown docs (`CHANGELOG.md`, `README.md`, `docs/**`,
except plan files and `docs/docflow.md`, `*.md` outside code, tests,
configs, scripts and fixtures) changed since the last green verify: the
reason names the files changed and that verify was green before. A failing
`Verify` is not a reason; when in doubt, run verify.

## Exit codes

| Code | Means | What to do |
|---|---|---|
| 0 | success | the next step of the cycle |
| 1 | nothing to do | report to the user; a plan `ready to close` is closed by `bsv-docflow-close` |
| 2 | format error | read stderr, `docflow lint`; do not edit the plan — report. An old format version — the `docflow migrate` hint; run it with the user's consent |
| 3 | unit `[!]` | stop; replan is `bsv-docflow-plan` |
| 4 | `Verify` failed | repair the failing test alone through `bsv-test-runner` (narrow selector); repeat the full `Verify` only when ready; see "When to block" |
| 5 | order violated | read stderr, below |

Code 5:
- `working tree is dirty` on `prompt` — someone else's changes; show them
  to the user; do not stash or roll back on your own.
- `… is in progress` — another unit is `[~]`: continue that one
  (`docflow prompt` without an id).
- `depends on unfinished …` — the dependencies first.
- `done`/`commit` after tree changes — run `verify` again.
- `commit` before `done` — `done` first (`finish` does all of it in
  order).
- `the agent rewrote history` from `docflow run` — show the rewritten
  commits to the user; with the user's consent, `docflow finish <id>`.

## Nested repositories

In a project with several git repositories (`repos:` in the plan
frontmatter), `docflow finish` commits into every repo from `repos:` and
into the root. The agent does not commit on its own — neither to the root
nor to the nested repos — `docflow commit` does all of it.

## What not to do

- Do not edit the plan file by hand: statuses, Handoff, and Decisions are
  written by `docflow`.
- Do not commit outside `docflow finish`/`commit` and make no commits
  inside a unit. Do not rewrite history (`rebase`, `amend`, `reset`), even
  when a `Do:` asks for it: that is a plan error — block the unit with
  that reason.
- Do not delete existing tests, do not weaken them (drop an assertion,
  narrow a check), and do not add a skip marker (`t.Skip(`, `it.skip(`,
  `@skip`, `@Ignore`, `@Disabled`) to make `Verify:` pass. A test that is
  wrong — fix it and say why in the Handoff, or block with
  `--needs plan`. Editing tests is not forbidden: a legit refactor
  changes them. `docflow commit` marks every such edit — a test file that
  lost lines, a deleted test file, an added skip marker — in the commit
  body under `Test changes:` and in its output as `test change: …` lines;
  the review and acceptance prompts carry them as `## Test changes`, so a
  weakening with no explanation shows up in front of a reviewer.
- Do not widen the unit: something found along the way is a Handoff item
  or a question to the user, not a "while I'm here" fix.
- Do not take up the next unit without the user's request.
