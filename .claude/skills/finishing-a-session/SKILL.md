---
name: finishing-a-session
description: What to run before calling a session done — gazelle, the gate, the lint, the task's exit, the map, and the commit and push that follow a green gate. Use at the end of any working session, and whenever a unit of work becomes logically finished.
---

# Finishing a session

A session ends when the tree says what the session did, in the places that
outlive the session — and the tree only says it in the repository. A unit of
work that is **logically finished** (its step below is done, the gate is
green) is committed and pushed **at once, without waiting to be asked**: this
is the owner's standing instruction, not a step a session may skip. Small,
honest commits — one per finished unit, message in the project's voice, the
task or RFC named in the body — are how the history stays reviewable.
In order:

## 1. `bazel run //:gazelle` — if a Go package was added

Gazelle writes the BUILD file beside every Go package under `tools/rx/`. If it
wrote a new one, add the licence line as its first line; it keeps the line
after that. A Go package without a BUILD file is invisible to
`bazel test //...`, which is why this is first and not last.

## 2. `bazel test //...` — the gate, and everything

The one command a session runs. Read every red: a red that is *right* is a
finding to fix; a red that is *wrong* is a bug in a check, and it is fixed in
the check, in the same change, with the case that shows it failing. What the
green covers today — and what it deliberately does not — is
`docs/TESTING-STATUS.md`.

## 3. `bazel run //tools/rx/cmd/rx -- lint` — the checks, with their rows

Same checks as the gate, listed verbosely: the owed rows name the tasks that
owe them, the superseded rows say why. If a check was added to the registry,
run `bazel run //tools/rx/cmd/rx -- lint -build-file -write` so
`tools/rx/lint/BUILD.bazel` matches, or `lint-build-file` will be red on
purpose.

## 4. Close the task's exit — in `TODO.md`, where it was stated

`[x]` and a line under `*exit:*` that says what was observed: a test that
passed, a number recorded, a document merged. "Done" is not an observation. If
the exit cannot be observed, the task is `[~]` with its reason, and its clause
moves to `docs/TECHNICAL-DEBT.md` — never deleted.

## 5. Move the map — in the same commit that moved the twin

If a twin of an F crate moved — imported, builds, proved — its `status` in
`port/map.toml` moves with it. `rx port status` is how the next session finds
out where things are; a stale map is a map nobody trusts.

## 6. Say what was verified and what was not — in those words

The last thing a session writes, wherever it reports: what it ran, and what it
did not. An unverified claim presented as verified is the one finding that
stops a reviewer reading the rest (`REVIEW.md`).

## 7. Commit and push — the gate's green is the permission

When a unit of work is logically finished and step 2 is green, commit and
push immediately. Never stage or send a tree the gate has not passed; never
sit on a finished unit waiting for a prompt. One commit per unit, subject in
the project's voice (what is now true that was not), body naming the task
(`X3-B02`) or RFC, `--force-with-lease` only to re-sign one's own unpushed
commits. The push is what starts the gate on the runner; a red there is read
like any other red — in the check that owns it.
