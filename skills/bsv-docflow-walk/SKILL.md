---
name: "bsv-docflow-walk"
description: "Walks a docflow plan to completion inside the chat: activates a draft plan when asked to run it, runs each unit in a fresh subagent through bsv-docflow-run, runs the chosen reviewer subagents on the uncommitted diff before docflow finish, and auto-replans a needs plan block or a stale Read link. Use in a project with a docs/docflow.md file when the user explicitly asks to run or walk a whole plan in this chat. Not for composing a plan, not for a single unit, and not for closing a plan."
---

# Walking a docflow plan in the chat

One fresh subagent per unit and the docflow cycle on disk keep the
coordinator's context small and the result verified. The coordinator owns
the plan-level commands — `prompt`, `finish`, block handling, replan
commits — and never reads the code or the diff itself. Unit work follows
`bsv-docflow-run`; a plan edit follows `bsv-docflow-plan`.

The harness must spawn subagents and choose their agent or model; when it
cannot, say so and stop — run one unit at a time with `bsv-docflow-run`
or the whole plan in a terminal with `docflow run`.

## Start

1. Take the plan the user named, or the current plan from `docflow
   status`. Require a clean working tree, or only the uncommitted work of
   an in-progress `[~]` unit being resumed; show any other changes and
   stop. A `frozen` plan is thawed only by a separate request — stop and
   ask.
2. A `draft` plan: the request to walk it is the activation request. Run
   `docflow activate <id>`, then commit the plan and `docs/docflow.md`
   with `Pxxx: activate plan`. An `activate` error is shown and stops the
   walk.
3. Ask one block of questions, once:
   - reviewers: how many (one or two) and which — reviewer subagents
     available in this harness, with their models; prefer read-only
     reviewers on another model family than the unit author;
   - stop boundary: the whole plan to `ready to close`, a phase, or a
     number of units.
   Auto-replan is on (see "Blocks"); do not ask about it.
4. An explicit "stop after this unit" from the user at any point: finish
   the current unit through `finish`, then stop and report.

## Walk loop

1. Unit id: `docflow next`; an in-progress `[~]` unit is resumed, not
   skipped. No unit: report `ready to close` (or the stop boundary) and
   stop. Status `[!]` goes to "Blocks".
2. Set the unit in progress and save its prompt outside the repository:
   `tmp=$(mktemp -d)`; `docflow prompt <id> > "$tmp/<id>.prompt.md"`.
   Keep only the exit code in context; code 2 is a stale `Read:` (a
   replan, see "Blocks"), code 5 is handled by its stderr. Never paste
   the prompt into your context.
3. Spawn the unit subagent: a fresh subagent on the coordinator's current
   model unless the user chose another. Tell it the working directory,
   plan path, unit id and prompt file path, and: "Follow
   `bsv-docflow-run` in walker mode: work from the prompt file, run the
   full `docflow verify <id>`, do not run `finish`, `done` or `commit`;
   return the compact block Status / Handoff / Decisions / Unverified."
   It may block the unit with `docflow block` as the skill says.
4. Review when the tree has changes outside the plan file (a `Role:
   review` unit often has none — skip the reviewers then). Build a diff
   file per repository outside the repository, including untracked files
   and excluding the plan file (its `[~]` marker is not work):

   ```sh
   plan_path=docs/plans/Pxxx-slug.md   # relative to the repository root
   GIT_INDEX_FILE="$tmp/index" git read-tree HEAD
   GIT_INDEX_FILE="$tmp/index" git add -A
   GIT_INDEX_FILE="$tmp/index" git diff --cached HEAD -- . ":(exclude)$plan_path" > "$tmp/<id>.diff"
   ```

   With `repos:`, repeat in each repository from its root and in the root;
   exclude the plan file only in the root. Launch the chosen reviewers —
   two of them in parallel — each with the unit id, prompt file, plan
   path, diff file paths and the instruction to review the uncommitted
   changes against the unit's `Do:` and the plan's Goal, Constraints and
   Decisions, edit nothing, and return its verdict (`REVIEW: APPROVE`,
   `CHANGES_REQUESTED` with findings, or `BLOCKED`). The brief carries the
   paths, not the diff text.
5. Any `CHANGES_REQUESTED`: send the findings to the same unit subagent
   (a new one with the prompt file, diff and findings if the session is
   gone). It answers every finding — fix or why not. For code, test or
   config changes it re-runs the full `verify`; for a docs-only delta
   (only markdown docs: `CHANGELOG.md`, `README.md`, `docs/**` except plan
   files and `docs/docflow.md`, `*.md` outside code, tests, configs,
   scripts and fixtures) after the last green verify it does not run
   `docflow verify` and reports the changed files; when in doubt, verify. Rebuild the diff and send the fix round to the
   same reviewers as a delta re-review of their findings and the new diff.
   All selected reviewers must approve. `BLOCKED` — fix the brief and retry
   once; a second one stops the walk. After two fix-and-re-review rounds
   without unanimous approval, stop and ask the user.
6. Approved (or reviewers skipped because the tree had no changes):
   `docflow finish <id> --handoff
   "…" --decision "…"` with the subagent's Handoff and Decisions items,
   one flag per item; check the printed file list. If the last fix round
   was docs-only after a green verify, add
   `--skip "docs-only: <files changed>; verify was green before"` so the
   reason lands in Handoff (`Verify skipped: …`). A failing `finish` follows
   `bsv-docflow-run`:
   repair in the subagent, verify, and send any new change through review
   again; no progress after three tries is a block. Then report one line to
   the user — unit, commit, verdict — and take the next unit.

## Blocks

- `needs human`: stop the walk. Report the block reason and what exactly
  the person must do — for a missing or unapproved mockup, the screen,
  state and mockup needed. After the user says it is done, check the
  condition when it is checkable, run `docflow unblock <id> --note "…"` and
  resume the same unit.
- `needs plan`, or `prompt` code 2 (stale `Read:`): a fresh replan
  subagent follows the `Replan` procedure of `bsv-docflow-plan` and edits
  only the plan file; it does not commit. Require that the replanner
  changed no path except the plan file (the unit's own uncommitted work
  may still stand; stop and show any other change, do not reset it) and
  run `docflow lint`; a bad edit goes back to the replanner. Commit the
  plan alone as `Pxxx: replan Pxxx.N.M` (stage only the plan file), then
  resume the unit. Limits: two replans on one unit and three on a phase;
  past them, or a human blocker from the replanner, stop and report.
- Dirty tree from someone else, a missing harness tool, or an unreachable
  subagent: stop and report; do not reset, stash or rewrite anyone's work.

## End

Stop when the boundary is reached, the plan is `ready to close`, a block
needs a person, or a limit above is hit. Remove the temporary directory
with prompts and diffs (they never live inside the repository). Report:
units closed with their commits, stop reason, blockers and open items,
the next unit and whether the plan is ready to close. Closing the plan is
`bsv-docflow-close` only on a separate explicit request.

## What not to do

- Do not compose the plan or edit it yourself; only the replan subagent
  edits it, and only for a `needs plan` block.
- Do not finish a unit without the selected reviewers' approval when the
  tree has changes; do not let a reviewer edit files.
- Do not run units in parallel, and do not take the next unit after a
  stop request.
- Do not commit by hand except the activation and replan plan commits;
  unit commits are `docflow finish`'s.
- Do not read the prompt or the diff in the coordinator's context; pass
  the files to subagents.
