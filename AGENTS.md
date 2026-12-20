# AGENTS.md

For every agent that works in this tree, and for the people who read what they
wrote. It says what is true here, what the rules are, and why each rule is a
rule. The process itself is in `docs/sdlc.md`; the decisions are in
`docs/rfc/`; this file is the short way in.

## What this is, and what it is today

rex is the F operating system (`~/f`), rewritten whole in **Rattle**, a
dependently-typed language whose proofs are carried to the bytes by a verified
backend. `rx` is rex's short form and the name of its tool.

Read this paragraph before doing anything, because it is the state of the
tree:

**A Rattle compiler exists on the development machine, recorded by the sum of
its bytes in `tools/toolchain/rattle.lock`, and the toolchain's proof is in:
Rattle's own three test crates are built and proved by this tree's build
(`bazel test //tools/smoke:smoke`, X0-B09).** Twelve of the twenty-seven
crates under `kernel/`, `user/` and `host/` are across — every class-A kernel
library, X1-B01's whole list: `abi`, `env`, `hash`, `blob`, `zone`, `index`,
`generation`, `interface`, `scene`, `semantic`, `text` and `input` compile in
Rattle's dialect, prove with the build, and run their unit tests in the gate;
the other fifteen (the ring, the frame's kernel slot, the components, the
hosts) are still slots: a BUILD file with F's own dependency edges, and a
`src/` that is a doc comment marked `rex:skeleton`. What is verified is
everything *around* the code, and now those twelve crates themselves. Nothing
in this tree says the kernel boots, because it does not (RFC 0007).

## The layout

Seven directories, and each is one thing (RFC 0001):

| directory | what it is                                                         |
|-----------|--------------------------------------------------------------------|
| `kernel/` | the frame and the libraries it links. `kernel/frame` is the frame; `kernel/entry` is the trusted entry layer |
| `user/`   | the components above the frame                                     |
| `host/`   | programs that run on the build machine and never in the image      |
| `tools/`  | what builds and checks the tree: `bazel/` (the rules), `rx/` (the tool), `smoke/`, `toolchain/`, `policy/` |
| `port/`   | `map.toml`, the map from each crate of F to its twin               |
| `docs/`   | decisions (`rfc/`), the port, the threat model, the process         |
| `records/`| the registries: `claims/`, `intent/`, `evals/`                     |

A crate's directory says what it may depend on, and `tools/bazel/crates.bzl`
refuses at load time a crate that reaches above its layer: a kernel library
names kernel libraries only; a component names kernel libraries and
components; only the frame and a host program name the frame; nothing that
boots names `host/`.

## The one command

```
bazel test //...
```

It is what a session runs before asking for review and what the gate runs
before merging. There is no target named `verify`, on purpose: Bazel 9 takes
only a package's own targets in a `test_suite`, so a hand-kept list would go
stale the day it forgot a package.

What it does **not** run, each by its own tag and with a target of its own:

- `bazel test //tools/smoke:smoke` — the toolchain's proof; `manual`, because
  it needs the Rattle compiler, which a machine has only after `bootstrap.sh`.
  Build it first after the bootstrap, before porting anything.

## Rules

Each is a rule because of what goes wrong without it. The number is for
citing.

**1. Starlark wherever it can do the job; Go, in `rx`, for what reads a
file's contents; never Bash or Python.** If it needs the dependency graph it
is a BUILD file; if it needs what is *in* a file it is `rx` (RFC 0002). No
script file in either language is in the tree, and no new one is written.

**2. A crate is `rx_<name>`**, underscores and never a hyphen, and stands in
the layer it belongs to. A `.rs` or `.rt` file in none of the three layers is
a finding of `rx lint frame` (RFC 0001).

**3. Nothing escapes a verdict outside `tools/policy/trusted.bzl`.** No
`proved = False`, no `unproved`, no `axioms`, no `cc_deps` or `rust_deps`,
anywhere else, and the build refuses it before it builds. If a proof will not
go through, the answer is a weaker claim or an open goal, never an escape.
To widen the base is an RFC (RFC 0003).

**4. Nothing says the kernel boots until it does.** Until the first bare-metal
step (X3 in `TODO.md`) the frame is a library and the only image is the entry
layer. A boot claim is a sentence with a test behind it (RFC 0007).

**5. The dialect first, and contracts after.** F's code comes across as Rust
in Rattle's dialect, builds, and is asked for contracts only then. A source
file beginning with `rex:skeleton` is a slot; `rx port import <crate> -write`
replaces it and never overwrites a file without that line (RFC 0005).

**6. Every source of nondeterminism passes through `kernel/env`.** The list
is F's; an exception is an entry in `tools/policy/determinism.toml` with its
reason; `rx lint determinism` holds the tree to it (RFC 0008).

**7. Every file starts with the line that says what it is licensed under**,
`SPDX-License-Identifier: Apache-2.0 OR MIT`, behind its own comment leader
(`--` in `.antt`, `#` in `.bzl`, `.toml` and workflows). What is imported
keeps the licence it came with: `tools/smoke/` is Rattle's, Apache-2.0 alone,
and is not ours to relicense (LICENSING.md).

**8. A registry number is never reused, and a citation names an entry.** RFCs,
claims and intents are numbered from 0001; a dropped or owed task stays in
`TODO.md` as `[~]` with its reason. A decision of F's is cited as
`F's RFC NNNN`; a bare `RFC NNNN` is rex's own and has to exist
(`rx lint registries`, RFC 0009).

**9. Every task has an exit, and the exit is closed where it was stated.**
`TODO.md` is a dependency graph printed in reading order; ask `rx todo` for
the work order, which is ranked by what each task unblocks. An owed task has a
row in `docs/TECHNICAL-DEBT.md` (`rx lint debt`).

**10. The toolchain is pinned in `tools/toolchain/pin.toml` and checked by
`rx doctor`.** A bump is its own commit followed by a full re-run of the
claims, never a side effect of another change. `.bazelversion` is a literal
and equals Rattle's own (RFC 0004).

**11. Do not start the bootstrap on the owner's machine unasked.** It is four
to six hours on a machine with twice the memory of a laptop, and it is the
owner's afternoon. Say what `rx doctor` reports and let them decide.

**12. A number is recorded only on a machine that can defend it.** Every claim
in `records/claims/` is inherited from F and has measured nothing of rex;
`rx claim <name>` says so and exits 3. To record a number is to name the
compiler by the sum in `tools/toolchain/rattle.lock` and the machine in
`records/claims/README.md` (`docs/sdlc.md`).

**13. A check that cannot see what it needs fails; it never passes for having
seen nothing.** The whole-tree checks read the checkout through the one file
they ask for by name, and `rx` exits 3 when it cannot be found (RFC 0010).

**14. Change files with an editor, not with a script.** A `sed -i` or a heredoc
that rewrites a source file is the Bash this tree does not have, in the one
place it could sneak back in.

## Commands

```
bazel test //...                        everything a session checks
bazel run //:gazelle                    after adding a Go package under tools/
bazel run //tools/rx/cmd/rx -- <cmd>    the tool, with the checkout found for it
bazel test //tools/smoke:smoke          the toolchain's proof (needs the compiler)
```

`rx` answers to:

| command              | for                                                            |
|----------------------|----------------------------------------------------------------|
| `rx help`            | all of the below                                               |
| `rx lint [check…]`   | every policy check, or these; an unwritten one is listed as owed, never left out |
| `rx lint -build-file -write` | after changing the registry: rewrites `tools/rx/lint/BUILD.bazel` |
| `rx audit [crate…]` | the contracts as a person has to read them (REVIEW.md, §4): what to read, where one says less than it seems to, what it owes |
| `rx todo [epoch]`    | what is available now, ranked by what it unblocks              |
| `rx claims`, `rx claim <name>` | the claims registry; one claim, and why nothing measures it yet |
| `rx port map`, `port scan`, `port status`, `port import` | the map from F, where F uses what Rattle refuses, how far each twin is |
| `rx doctor`          | whether this machine can build rex, against the pin            |
| `rx doctor --record` | after a bootstrap: writes the compiler's sum to the lock       |

Exit status means the same thing everywhere: 0 pass, 1 a check failed, 2 a
wrong call, 3 blocked because something the stage needs is not there.

## Finishing a session

1. `bazel run //:gazelle` if a Go package was added. If Gazelle wrote a new
   BUILD file, add the licence line as its first line; it keeps it after that.
2. `bazel run //tools/rx/cmd/rx -- lint -build-file -write` if a check was
   added to the registry in `tools/rx/internal/policy/policy.go`. The check
   `lint-build-file` fails while the file is not what the registry writes.
3. `bazel test //...`, and read every red. A red that is right is a finding to
   fix; a red that is wrong is a bug in a check, and it is fixed there.
4. Close what you finished in `TODO.md`: `[x]` and a line under `*exit:*` that
   says what was observed. Move a twin's `status` in `port/map.toml` when it
   has moved.
5. **Commit and push what is logically finished, without waiting to be
   asked.** This is the owner's standing instruction: when a unit of work is
   done and the gate is green, it goes to the repository at once — one commit
   per unit, subject in the project's voice, the task or RFC named in the
   body. Never push a tree the gate has not passed; never sit on a finished
   unit.
6. Say what was verified and what was not, in those words.

## Common mistakes

Each of these was made in this tree, or caught just before it was made.

- **A `test_suite` with `//...` in it.** Bazel 9 refuses a recursive pattern
  there; `bazel test //...` on the command line is the aggregate.
- **A `use_repo` name guessed by hand.** `bazel mod tidy` writes them, and it
  can only name a module something imports (`in_gopkg_yaml_v3`, not
  `org_gopkg_in_yaml_v3`).
- **Anything in `.bazelversion` but the number.** Bazelisk reads the file
  literally; the reason lives in `MODULE.bazel`.
- **A `glob` across packages.** It sees nothing outside its own package. A
  rule that is handed "the whole tree" that way is handed nothing, and passes.
- **A raw string in Go with a backtick in it.** Help text that quotes a
  command ends the string; write it with escapes or without the backticks.
- **A check whose first version flagged every file.** `lint-licensing` once
  demanded the bare SPDX text as the first byte; the leader is part of the
  line. Run a new check against the real tree before trusting its green.
- **Citing one of F's records as if it were ours.** A bare `RFC NNNN` is
  rex's numbering and has to exist here; write `F's RFC NNNN`, which the
  check leaves alone.
- **A `.md` beside the RFCs that is not one.** `docs/rfc/README.md` is prose
  about the records; the loader skips that one name and nothing else, so a
  misnamed record is an error and not a silence.
- **A commit chain that greps for a summary line instead of checking an exit
  code.** This pushed a red gate twice on 2026-12-19/20: `grep -c FAILED`
  exits 0 when it matches. Chains now run the gate and test its exit code
  directly (`bazel test //... && git commit …`), never a grep of its output.
