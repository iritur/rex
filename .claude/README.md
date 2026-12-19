# .claude/

The agent-facing half of the development loop. Everything here is version
controlled and reviewed like code, because it decides what a session is
allowed to do in this repository and what it is told before it does it.

`settings.json` is checked in and applies to everyone working in this tree.
Personal preferences go in `.claude/settings.local.json`, which is not
tracked — the same split as `user.bazelrc`, for the same reason: a machine's
own conveniences are not a fact about the repository.

```
settings.json      the team's allow-list: the commands a session runs unasked
skills/            the standing policies, written for whoever is about to break one
```

## The division of labour

**Skills are instructions.** They apply when a model reads them and decides to
follow them, which is most of the time and not all of it. Use them for the
things that need judgment: which route a crate takes across the port, what
Rattle refuses, what to run before calling a session finished.

**Hooks are mechanism.** They apply whether or not anything was read. Since
`rx` found its stable path on the machine's `PATH` (X0-B08's record step
installed it beside Bazelisk), the two filters are wired in `settings.json`
(X0-B11):

- **`rx guard`** (PreToolUse, edits): denies edits of the protected paths —
  `tools/policy/trusted.bzl`, the toolchain pin and lock, `.bazelversion`,
  the determinism allow-list — with the decision that editing them is
  (RFC 0003, RFC 0004, RFC 0008). Widening the base, bumping the toolchain,
  changing the recorded compiler: each is a reviewable diff, and the denial
  says so instead of only stopping.
- **`rx licence-reminder`** (PostToolUse, edits): a one-line reminder when a
  written source file lacks its licence line. A reminder and not a check —
  `rx lint licensing` is the check, and it holds the whole tree.

Both filters live in `tools/rx/internal/hooks` and are tested there
(`go test ./tools/rx/internal/hooks`); the weakened wiring test
(`wiring_test.go`) fails if a hook is dropped or renamed away from `rx`.
Both **fail open**: when `rx` is not on the PATH, the edit is allowed,
because a broken guard that bricked the editor would train people to delete
the guard. A refusal with no route out of it gets worked around, so each one
blocks with a message that says what to do instead.

**Why the allow-list is what it is.** The five allowed commands are the safe
inner loop: build, query, and the tool — the things a session runs constantly
and runs read-only or into Bazel's own output tree. Everything else asks,
which is not friction; it is the point at which a human is told what is about
to happen to their tree.

## Changing any of this

A change to `settings.json` or to a skill is a change to how every future
session behaves, and it is not observable in the way a code change is.
`docs/sdlc.md` stage 7 carries the escalation, and `records/evals/` is where a
rule that has failed twice earns a task — once the runner exists
(`TODO.md`, X0-B10), the gate on a diff to this directory runs it.
