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

**Hooks are mechanism.** They apply whether or not anything was read. There
are no hooks in this tree yet, and that is a stated gap rather than an
omission: hooks that call `rx` wait until `rx` has a stable path outside
`bazel-bin` — a hook that shells out through `bazel run` pays a Bazel
start-up per keystroke, and a hook too slow to run is a hook switched off.
The task that owes them is `TODO.md` X0-B11, and when they land they carry the
small set of things that must not depend on a model's cooperation: protected
paths, the licence line, a weakened test. A refusal with no route out of it
gets worked around, so each one will block with a message that says what to do
instead.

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
