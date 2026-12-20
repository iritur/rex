# How work moves through this repository

Seven stages, from somebody wanting something to the system running it and
telling us what happened. Each one names its artifact, who closes it, and what
a session is allowed to do without asking.

The reason to write this down is the same reason `AGENTS.md` exists: most of
it is already how the project works, and the parts that are not become visible
the moment somebody tries to follow the document.

```
  1 plan      records/intent/NNNN-name/intent.md   a person wants something
  2 decide    docs/rfc/ (an RFC), or spec.md       we agree what it means
  3 build     a TODO.md task, then a diff          it gets made
  4 test      bazel test //...                     the tree checks its own work
  5 review    REVIEW.md, then a merge              a human read it
  6 release   RELEASING.md, then a tag             it leaves
  7 maintain  records/evals/, the debt register    it tells us what happened
```

## 1 — Plan

**Artifact:** `records/intent/NNNN-short-name/intent.md`. **Closed by:** the
originator.

What is wanted, in the originator's own words, quoting them rather than
tidying them — `records/intent/README.md` has the rules and the reason each
file is separate. An intent that quotes the user badly is an intent about
something else.

Git history carries the author, the timestamp and the approval, so none of
those are fields in the files.

## 2 — Decide

**Artifact:** an RFC in `docs/rfc/`, or `spec.md` beside the intent when no
decision is needed. **Closed by:** whoever reads it.

A change that decides something — what a layer may name, what is trusted, what
a number is measured on — is an RFC, and the eleven that exist are in
`docs/rfc/README.md`'s table. A draft is in force while it is a draft, because
the tree is built to it; accepting or reversing one is its own commit. A
decision of F's is cited as `F's RFC NNNN` and lives in F's tree.

The spec goes back to the originator before a plan starts. This is the review
that is still cheap.

## 3 — Build

**Artifacts:** a task in `TODO.md`, then a diff. **Closed by:** whoever did the
work.

`rx todo` says what is available and ranks it by what it unblocks. Take the
task, do it, and close its exit in the file with a line under `*exit:*` that
says what was seen — a test that passed, a number recorded, a document merged.
"Done" is not an observation. A task whose exit cannot be observed is marked
`[~]` with its reason and keeps its clause in `docs/TECHNICAL-DEBT.md`; it is
never quietly dropped.

When a twin of an F crate moves, `rx port import <crate> -write` brings the
sources across and the map's `status` moves in the same commit. The dialect
first, contracts after (`docs/rfc/0005`); the `rex:skeleton` line is what makes
an import safe to re-run.

## 4 — Test

**Artifact:** a green `bazel test //...`. **Closed by:** the session itself.

One command, and it is also what the gate runs, so "it passed locally" and "it
passed in the gate" are one statement. There is no target named `verify`, on
purpose: Bazel 9 takes only a package's own targets in a `test_suite`, so a
hand-kept list would go stale the day it forgot a package.

What the command does not run is stated where the gap is: the smoke test is
`manual` because it needs the compiler, and the stages that do not exist yet
are tasks and not targets, so the wildcard passing means what it says
(`docs/TESTING-STATUS.md`).

Bug fixes go the other way round: the failing test is written first, from the
report, before the cause is understood — so that it tests the bug rather than
the fix.

Two gaps stated rather than papered over. The tree has no eval runner yet
(`TODO.md`, X0-B10), so a change to the agent configuration is reviewed by
reading and not measured. And the hooks that would make the rules not depend on
being read wait on `rx` having a stable path outside `bazel-bin`
(`TODO.md`, X0-B11).

## 5 — Review

**Artifacts:** a review against `REVIEW.md`. **Closed by:** a human who did not
write the change.

The build answers the first questions, so the reviewer reads second. What sends
a change back is listed there; the two that matter most here are the words
"boots", "proved" or "measured" without a test, a verdict or a machine behind
them, and anything the author did not run that is not listed as unverified.

## 6 — Release

**Artifact:** a tag. **Closed by:** the owner.

`RELEASING.md` holds the contract for the first release; until then there is
none, and the file says why. A toolchain bump is its own commit followed by a
full re-run of the claims (`docs/rfc/0004`) — never a side effect of another
change, because the compiler is part of every number it ever produced.

## 7 — Maintain

**Artifacts:** the debt register, the evals, this page. **Closed by:** whoever
noticed.

`docs/TECHNICAL-DEBT.md` is the register of what the tree cannot answer from
here; a row is a receipt, not a to-do. `records/evals/` holds the tasks that
check whether the agent configuration still works; the runner is owed
(`TODO.md`, X0-B10) and the tasks were written at the moment the rules they
defend were being written down, which is the only moment the defence is cheap.

Then the step that is easy to skip: **an incident becomes something that
runs.** A mistake made twice earns a line under *Common mistakes* in
`AGENTS.md`; a mistake made a third time means the instruction is not working
and becomes a task in `records/evals/`.

## The tool

`rx` is the part of the loop that reads a file's contents; the build graph is
Bazel's, and nothing here repeats it (`docs/rfc/0002`).

| command | for |
|---|---|
| `rx todo [epoch]` | what is available now, ranked by what it unblocks |
| `rx lint [check…]` | every policy check, or these; an unwritten one is listed as owed, never left out |
| `rx audit [crate…]` | the contracts as a person has to read them (REVIEW.md, §4): what to read, where one says less than it seems to, what it owes |
| `rx claims` / `rx claim <name>` | the claims registry; one claim, and why nothing measures it yet |
| `rx port map` / `scan` / `status` / `import` | the map from F, what Rattle refuses, how far each twin is |
| `rx doctor [--record]` | whether this machine can build rex, against the pin |

Exit status means the same thing everywhere: 0 pass, 1 a check failed, 2 a
wrong call, 3 blocked because something the stage needs is not there. A caller
must be able to tell "the tree is wrong" from "this machine cannot build it
yet", which is why `rx claim` exits 3 and not 0 while no workload exists.

## Scheduled jobs

There are none, on purpose, and the reason is a pair of F's postmortems.

F learned twice (`docs/postmortem/0002` and `0003` in its tree) that a
scheduled job whose subject cannot run is a red cross being trained to be
ignored — and that a red run nobody is woken for is a defect nobody connects to
its fix. The two things a rex nightly would run are the smoke test and the
claims, and both need a compiler and numbers that no machine of this project
has. A nightly today would be red by construction, and red-by-construction is
the exact input that taught F to stop reading its schedules.

So the first scheduled job is added the day its subject can run, and it arrives
with the watcher in the same commit: a job that `needs` every other job, runs
`if: always()`, and holds `issues: write` — one issue per red run, closed when
the run goes green. `rx lint schedules` holds every scheduled workflow to that
shape, which is the mechanism F built after the second postmortem, kept here
before the first schedule exists.

## Where artifacts live, and what links to what

This repository is authoritative. There is no ticket system to reconcile with,
and if one is ever introduced the linkage rule is the minimum: every artifact
notes the record id, every record contains the commit SHA.

Inside the tree, four identifier spaces point at each other:

- `records/intent/NNNN` — what somebody wanted.
- `TODO.md` task IDs (`X2-B04`) — permanent, ranked by what they unblock. An
  intent that becomes work names its task IDs; the task names the intent.
- `docs/rfc/NNNN` — decisions and reversals.
- `records/claims/NNNN` — targets, with baselines and thresholds.

An intent that produces a decision gets an RFC. One that produces a number gets
a claim. One that produces neither produced a patch, which is fine.

## What is deliberately not adopted

Recorded because "we did not think of it" and "we decided against it" look
identical a year later.

- **A `verify` target.** The wildcard on the command line cannot forget a
  package; a hand-kept suite can (the root `BUILD.bazel` says this where the
  decision is visible).
- **A scheduled nightly, for now.** Above.
- **An external tracker.** Nothing to reconcile with. The linkage minimum is
  the rule if one arrives.
- **A separate intent repository.** One product, one repository, so
  `records/intent/` lives beside the code it argues about.
