# Review

What a reviewer looks at, in the order that saves the most time. The build
answers the first questions; a reviewer who answers them by reading is doing
the build's work slower.

## 1. What the build says

`bazel test //...` on a clean checkout of the branch. Red is read before
anything else, and a red that is *right* is the review: the change broke a
rule and the tree said so. A red that is *wrong* is a bug in a check, and it
is fixed in the check, in the same change, with the test that shows it.

If the change says a check cannot be written yet, the check is listed as owed
in `rx lint` with the task that owes it. A row that simply is not there is a
finding of the review.

## 2. Where the code stands

- Every crate is `rx_<name>`, in the layer it belongs to, and its dependencies
  go down, not up (`tools/bazel/crates.bzl` already refused the alternative).
- Nothing outside `tools/policy/trusted.bzl` escapes a verdict. If the change
  widens the base, there is an RFC, and the reviewer reads it before the code.
- A `.rs` or `.rt` file outside `kernel/`, `user/` and `host/` is a finding
  unless it is one of Rattle's own test programs under `tools/smoke/`.

## 3. What the change says it did

- **The exit.** If the change closes a task in `TODO.md`, the line under
  `*exit:*` says what was observed. "Done" is not an observation.
- **The map.** If a twin of an F crate moved, `port/map.toml` says so.
- **The claim.** If a number appears, the claim names the machine, the compiler
  sum from `tools/toolchain/rattle.lock`, and the command. A number without
  them is not a number.
- **The unverified.** Anything the author did not run is listed. The first job
  of the review is to find that list before the author forgets it.

## 4. Whether the code can be wrong

- **Can the test fail?** A new check has a test that breaks its rule. A new
  rule in Starlark has a case in `tools/bazel/crates_test.bzl`. A boot test
  was once made to fail and its failure output was read.
- **Is it reading what it says?** A whole-tree check that passes in a second on
  a tree it should have taken longer on is looked at: `rx` exits 3 when it
  cannot find a checkout, so a green is a green.
- **Is a proof a proof?** A contract added in `specs/` or `proofs/` is read as
  a claim about the code beside it: does it say what the RFC said, and is the
  code what it says it is about? A weak contract that passes is worse than
  none, because it stops the question.
- **What is there to read?** `rx audit <crate>` lists the public contracts,
  what each rests on — definitions, constants, models, proofs by hand — and
  where one says less than it seems to, in the shapes Rattle's own threat
  model lists. A clean audit says each was read; whether it says what the RFC
  said is still the question above.

## 5. The prose

A comment says why. A doc comment on a crate or a function says what it is for
and what it refuses. Prose in the project's voice: declarative, no marketing,
and every rule with the reason a person who wants to disagree needs. A reader
who cannot find the reason cannot review the rule.

## What sends it back

- An escape from a verdict without an RFC.
- The words "boots", "proved" or "measured" without a test, a verdict or a
  machine behind them.
- A toolchain bump inside another change.
- A check that cannot be shown to fail.
- A deleted task, a reused registry number, or a citation of an RFC that does
  not exist.
- A file without its licence line, or imported code with a licence line that
  is not its own.
