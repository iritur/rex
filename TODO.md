# TODO

The long list. Twelve epochs, four movements each, one gate at the end of every
epoch, and one release behind the gates that ship something. rex is the F
operating system rewritten whole in Rattle; this file is rex's own plan, not
F's. F's decomposition of its epochs is cited where it is the source material
and is never inherited wholesale: an epoch here is taken apart for Rattle, in
its own right, at its `X<n>-00` task.

Reasoning and the decisions the epochs are built on are in `docs/rfc/`; what
the tree can honestly do today is `docs/TESTING-STATUS.md`; what it cannot do
from any machine it has is `docs/TECHNICAL-DEBT.md`. This file is the
operational list: it is meant to be edited constantly and read by anyone who
wants to pick up work without asking permission.

---

## How this list works

**Four movements per epoch.** `D` decide, `B` build, `P` prove, `R` release.
They are separated here because the failure mode of this project is doing all
of `B` and none of `P` — so the balance has to be visible.

**They are not four phases, and `D` is not a queue to be drained first.** This
file is a dependency graph printed in reading order, and reading order is not
work order. For the work order, ask:

```
rx todo        # everything available now, ranked by what it unblocks
rx todo X0     # one epoch
```

`rx todo` computes what is available now and ranks it by how much each task
unblocks. That last number is the one nobody can work out by eye, because
`needs:` points backwards: the file tells you what a task waits for and never
what waits on it.

**Every task carries an exit.** `exit:` is the observation that closes the task
— a test that passes, a number recorded, a document merged. A task with no exit
is a wish and does not belong on this list. The one exception is the *always
on* section at the end, whose items never close: those carry a `cadence:`
instead, and an always-on item with neither is a rule nobody is keeping.

**Every task carries its blockers.** `needs:` names the task IDs that must be
done first. A task with no `needs:` and no open blocker upstream is immediately
available to anybody. That is what makes the list freely realizable rather than
a plan only its author can execute.

**IDs are permanent.** `X1-B04` means the same thing forever
(`docs/rfc/0009`). Dropped tasks are marked `[~]` with a one-line reason and
stay in place; they are not deleted, because the reason is the useful part.

`[~]` carries a second meaning, inherited from F's RFC 0093, and the one-line
reason is what tells them apart. A task that is **owed** rather than dropped is
one whose whole exit is something no commit in this tree can supply — a
compiler that exists on no machine of this project, a language target nobody
has written. Its clause is kept verbatim in `docs/TECHNICAL-DEBT.md` rather
than deleted, and its reason names the row. A dropped task says why nobody
should do it; an owed one says who could. `rx lint debt` is what keeps the
register and this file from drifting apart.

**Epochs X5 and later are headers, not plans.** Each carries its `X<n>-00`
decide task and the tasks the policy registry already names against it, and
nothing else. The decomposition is owed at `X<n>-00`, and an `XL` task is not
written below a `X<n>-00` that is still open — a size nobody can defend is a
size nobody decomposed.

## Ordering

Four rules, in priority order. They exist because "ready" and "next" are
different questions, and the graph only answers the first.

**1. The compiler goes first, whatever else is ready.** Everything under X1
and later is prose until `bootstrap.sh` has run on a machine that meets the
pin: `rx todo` will show a wall of unavailable tasks and one honest `[~]`. The
only work that outranks it is work that survives without it, which is what X0
is.

**2. Otherwise, take what unblocks the most.** `rx todo` sorts by it. A task
holding up twenty others is the critical path; a task holding up nothing is
real work that can wait for a quiet afternoon however urgent it feels.

**3. A decision goes immediately before the work that would be expensive to
redo without it — never at the head of the epoch.** The contracts inventory
(`X2-D01`) exists to be written while F is the only authority to read, not to
precede everything: written after the port it would be reconstructing reasons
the tree never recorded.

**4. When two tasks are otherwise equal, prefer the one that produces
information.** Building teaches you things deciding cannot. The first port of a
class-A crate will produce findings about the dialect that no amount of prior
deciding would have surfaced.

**Status:** `[ ]` todo · `[>]` in progress · `[x]` done · `[~]` dropped or owed.

**Sizes:** `S` under a day · `M` under a week · `L` under a month · `XL` longer,
and an open `XL` is written only in an epoch whose `X<n>-00` has closed. An
**owed** task may carry `XL`, because its size is often the reason it is owed —
nobody decomposes a target that does not exist yet.

---

## X0 — Ground truth

*The tree checks itself; the toolchain exists on a machine; the entry layer
boots a seed in QEMU; the registries and the process exist. Nothing here is
novel; all of it is load-bearing.*

### Decide

- [x] **X0-D01** `S` Read the nine draft RFCs and accept, amend or send each back.
  `docs/rfc/0003` through `docs/rfc/0011` were written with the infrastructure
  that puts them into practice and are drafts until they are read. Each says
  what it costs and what would reverse it, which is what a reader needs to
  accept it or to send it back. Accepting or reversing a draft is its own
  commit; a draft that is silently ignored is a decision made by omission.
  *exit:* met. Each of the nine read against the tree the night built to it
  and accepted in its own commit (RFC 0003 through 0011, c5f0c17 through
  4a56f7d), each body gaining the evidence the night produced — the registry
  refusing abi's raw pointers (0003), the pin held through the first
  bootstrap (0004), the dialect-first prediction holding on seven crates
  (0005), the verdict's refusal (0006), and the rest unchanged with their
  anchors confirmed. The README's table reads accepted throughout.

### Build

- [x] **X0-B01** `M` The repository: a Bazel module that resolves Rattle by path and pins it by commit, and the crate rules with their refusals shown refusing.
  *exit:* met. `bazel test //tools/bazel:all` passes: every refusal of
  `crates.bzl` — a crate named without `rx_`, a dependency that reaches above
  its layer, a `proved = False` outside the trusted base — is shown refusing by
  a test.
- [x] **X0-B02** `L` `rx`, the tool for everything that reads a file's contents: the policy checks, the registries, the map from F, the machine check.
  *exit:* met. `go test ./tools/rx/...` passes against F's own files as
  fixtures, and `bazel test //tools/rx/internal/...` passes the same tests
  through Bazel, which is what proves Bazel fetches its own Go and needs none
  installed.
- [x] **X0-B03** `M` The twenty-seven crate slots: a BUILD file per twin with F's dependency edges, and a `src/lib.rs` marked `rex:skeleton`.
  *exit:* met. `bazel query //...` loads with no errors, and `rx port map`
  prints all 28 rows with no gap other than twins not yet built.
- [x] **X0-B04** `M` The policy checks as Bazel tests: one target per written check, and the registry's owed and superseded rows visible in `rx lint`.
  *exit:* met. `bazel test //tools/rx/lint:all` passes all 17 checks, and
  `rx lint` reports 0 failed with the 13 owed rows and 4 superseded rows listed.
  The five checks that were red at the start of this file — exits, debt,
  snapshot, gate and the claims' own checks — went green when the process this
  file is part of landed, which is the checks working.
- [x] **X0-B05** `M` The two checks X0 still owes: `lint-testing-status` (TESTING-STATUS says what records/claims holds) and `lint-owed` (reversal conditions named and not paid, declared as a set).
  Both are listed as owed in the registry, and the gap they leave is visible
  rather than silent: today this page can drift from the claims directory and
  nothing notices, and a reversal condition can be paid without the set being
  updated. Each check lands with a fixture that makes it fail, the registry
  row moves from owed to ported, and `rx lint -build-file -write` is run in the
  same change.
  *exit:* both checks are written, each shown failing once, and listed ported
  in `rx lint`.
- [x] **X0-B06** `M` The entry layer's seed: the trusted entry layer boots in QEMU and exits through the device F's claims are denominated in.
  In progress; the owner of that work closes this. It is the one boot sentence
  the tree is allowed today, because the entry layer is the trusted base
  (`docs/rfc/0003`) and its exit is a QEMU observation, not a Rattle compile.
  *exit:* met, with the harness shown able to fail. `bazel test //kernel/entry:all`
  passes uncached; the image is ELF32 i386 with a Multiboot 1 header inside its
  first 8 KiB; the serial log holds `rex entry: ok`; the test asserts exit 33.
  A probe image ending with 35 against an expectation of 33 failed, with the
  serial log in the failure output. The one-line fix it needed in
  `tools/bazel/system.bzl` (Bazel 9.3.1's `rctx.which` returns a `path`, not a
  string) is recorded in `kernel/entry/README.md`.
- [x] **X0-B07** `M` The policy checks' own test file: each check shown failing once against a tree that breaks its rule.
  In progress; the owner of that work closes this. A check that has never
  refused anything is indistinguishable from one that cannot, which
  `CONTRIBUTING.md` already says and the tree cannot yet show for its own
  checks.
  *exit:* met. `tools/rx/internal/policy/policy_test.go` holds 55 cases: a
  green fixture whole enough that `RunAll` passes on it, one mutation per
  written check that makes that check report the right file and message,
  keep-quiet cases on the far side of each rule, and an assertion that a
  missing file is an error and never an empty pass. While being written it
  found three real bugs (a workflow's `on:` key unread by `lint-gate`, the
  licensing prefix match, `ram_gib` unread in the pin), each fixed in its
  check. `go test ./tools/rx/internal/policy` and
  `bazel test //tools/rx/internal/policy:all` pass.
- [x] **X0-B08** `L` The Rattle compiler exists on a machine of this project and is recorded: `bootstrap.sh` has run in the pinned checkout, `rx doctor` reports the compiler present at the pinned commit, and `rx doctor --record` has written `tools/toolchain/rattle.lock`.
  **Owed, not dropped** — and then paid, on 2026-12-19, by the owner's choice
  to run it here (AGENTS.md rule 11). The machine stayed below the stated
  need the whole way: 4 cores against 12, 15.5 GiB against 32, a 32 GiB disk
  swapfile armed and never touched. Ten hours, exit 0, and the fixed point
  held: stages 4 and 5 are equal byte for byte. The debt rows in
  `docs/TECHNICAL-DEBT.md` say what this does not buy — the claims runner
  machines, and the second architecture.
  *exit:* met. `bootstrap.sh` exited 0 in the pinned checkout;
  "Stages 4 and 5 are equal. The compiler is build/rattle"; SHA-256
  `f33002fbf311d44a0c1d4df229dbcbed5bdb06e401a992fb12f615fdc35747e0` at the
  pinned commit, written to `tools/toolchain/rattle.lock` by
  `rx doctor --record`; `rx doctor` reports every row ok and says this
  machine can build what the tree holds today.
- [x] **X0-B09** `S` The toolchain's proof: `bazel test //tools/smoke:smoke` passes — Rattle's own three test crates, unchanged but for their names, built and proved by this tree's build.
  The first thing to build after the bootstrap and the last thing to blame: if
  it does not prove here, the fault is the toolchain's and not in a proof
  anybody wrote here.
  *exit:* met. The smoke suite passes on the machine that ran the bootstrap:
  22 minutes of Bazel proving `@rattle//library/{core,alloc,std}` through this
  tree's rules, then the three crates built, proved and run — the program
  ended with status 42, the verdict `result ≡ 42` observed as an exit code.
  Nothing of rex is compiled yet; what is proved is the toolchain underneath
  it.
  *needs:* X0-B08
- [x] **X0-B10** `M` The eval runner: the tasks in `records/evals/` run and grade their verdict tokens, and the gate on agent-configuration diffs runs the suite.
  The tasks exist and the runner does not; a suite nobody can run is a policy
  that is only written down. The runner is an `rx` command — it reads the task
  files, drives the agent, and grades by substring — which keeps it inside
  `docs/rfc/0002`'s line: it reads file contents.
  *exit:* met, with the driver decision recorded where it binds. `rx eval`
  reads the suite and the six tasks, sends each prompt to the driver command
  named in `records/evals/driver.toml` (prompt on stdin, answer on stdout),
  grades each answer by its expect/forbid substrings, and exits 1 below the
  floor — proven end to end with a stub driver that answers each of the six
  correctly (6 of 6, 100%) and with one answering wrongly (below the floor,
  exit 1). Without a driver configured it exits 3 and runs nothing: which
  agent CLI drives the suite is the owner's configuration, not rx's code —
  set the repository variable `EVAL_DRIVER` and `.github/workflows/eval.yml`
  writes it in and runs the suite, gated on the agent-config diffs.
- [x] **X0-B11** `S` Hooks that call `rx`: the protected paths, the licence line, and a weakened test, wired as `.claude/` hooks.
  Owed until `rx` has a stable path outside `bazel-bin`: a hook that shells out
  through `bazel run` pays a Bazel start-up per keystroke, and a hook too slow
  to run is a hook switched off. The path arrives with the toolchain work —
  once `bootstrap.sh` exists as a step, `rx` next to it is one decision.
  *exit:* met. `rx guard` denies an edit of a protected path with the
  decision that edit is (RFC 0003/0004/0008) — exercised through the built
  binary against `tools/policy/trusted.bzl`, exit 2 — and `rx
  licence-reminder` answers a licence-less source write with rule 7. The
  wiring is `.claude/settings.json` (PreToolUse/PostToolUse on
  Edit|Write|MultiEdit), both commands fail open when `rx` is off the PATH,
  `.claude/README.md` names the wiring, and the weakened test
  (`tools/rx/internal/hooks/wiring_test.go`) fails if a hook is dropped or
  renamed away from `rx`. The filters' logic is tested in the same package:
  `go test ./tools/rx/internal/hooks`.
- [x] **X0-B12** `M` The process: the registries under `records/`, this list, the debt register, the pull-request gate, the development container, and the agent settings.
  *exit:* met. `rx lint` reports every written check ok — exits, debt,
  snapshot, claims, registries, gate among them; `rx claims` lists 37
  inherited entries; `rx claim ring-submit-latency` exits 3 and says nothing
  measures it; `rx todo` and `rx todo X0` print ranked lists.

> ### Gate G0
> A stranger clones this tree onto a machine that has never heard of it, runs
> `bazel test //...`, and every green is green because a check ran — the owed
> rows are rows, the superseded ones say why — and `rx doctor` says in as many
> words what that machine is still missing.

---

## X1 — The dialect

*Every class-A crate across as Rust in Rattle's dialect, building, with its
unit tests. The route per crate is `port/map.toml`; nothing here is asked for
contracts yet (`docs/rfc/0005`).*

### Build

- [x] **X1-B01** `L` The class-A kernel libraries across: `env`, `hash`, `blob`, `zone`, `index`, `generation`, `interface`, `scene`, `semantic`, `text`, `input`, and `abi`'s safe surface — imported by `rx port import`, building, with F's unit tests.
  The import is mostly mechanical by design; the findings it produces about the
  dialect are the information this epoch exists to produce. `abi`'s one
  `syscall` is not here — it is the trusted entry layer and stays in
  `kernel/entry`.
  *exit:* met. All twelve import, build, and run their unit tests through
  their `rx_test` rows in `bazel test //...` — 60 targets, exit 0, uncached,
  2026-12-20. Seven came across in one night (blob, zone, index, generation,
  scene, input, semantic), and the findings are the ones this epoch exists to
  produce: five (blob, zone, index, scene, input) proved on the first pass
  with no judgement beyond the import's renames; generation met the manifest
  retype it was waiting for and its call sites held; semantic met the
  dialect's three walls and fell each by safe redesign, not by a proof by
  hand — three associated constants of generic types became `empty()` beside
  their `Default` impls (text's precedent), a slice-identity assertion became
  value equality the types already carry the borrow for, and the self-include
  of a 69,623-byte source became two byte-exact pieces under `src/testdata/`
  (abi's answer to the same wall). F's `tests/` directories stay in F, except
  generation's, whose three files are the crate's only tests and came inside
  as `src/tests/` — its map row says why.
  *needs:* X0-B09
- [ ] **X1-B02** `L` The class-A components across: `init`, `panel`, `store`, `assembler`, `supervisor`, `objects`, `compositor`, and the four virtio drivers.
  Taken so far (2026-12-20): `assembler` is across, and the other ten are
  imported with the std edge and `const_eval` — six have no error of their
  own, and all ten wait on `rx_ring`'s theorem, which Bazel wires into every
  dependent's contract. Three findings are the components' own: tests read a
  component's manifest from above the crate root, which `include_str!`
  refuses (one decision for every component); `compositor` names
  `ring::heap`, which is held out of that crate's build; and `init`'s
  `component.rs` is the bare-metal image's half (`X3`).
  *exit:* each imports and builds, and `rx port status` reports every
  class-A twin at `builds`.
  *needs:* X1-B01, X2-B03
- [x] **X1-B03** `M` `lint-boundary`: the licence boundary read from the build's own dependency graph, not from strings in files.
  The check exists in F as a walk; here the dependency graph is Bazel's, so the
  check reads what the build already computed instead of re-deriving it
  (`docs/rfc/0002` — a check with a second opinion about the graph is a second
  graph). It is owed until real dependency edges exist to read.
  *exit:* met. The check reads the `deps` and `test_deps` of every BUILD file —
  the build's own declaration of its graph — against
  `tools/policy/licences.toml`, the licence registry whose rows name the
  packages whose licence is not ours (today one: `tools/smoke`, Rattle's, per
  LICENSING.md), each with its reason; a missing registry is an error and
  never an empty pass. Shown failing once on a fixture crate that names
  `//tools/smoke:sift` — reported at the dep's own line, with the keep-quiet
  cases on the far side (a listed package reaching another listed package, a
  label of another module) — and listed ported: `rx lint` runs 33, 0 failed,
  11 owed.
  *needs:* X1-B01

> ### Gate G1
> Every class-A crate of F builds in the dialect on a machine with the
> compiler, and `rx port status` says so — the map tells the truth about
> twenty-four twins, and nothing that claims to build is unbuilt.

---

## X2 — The contracts

*`requires`/`ensures` on what X1 brought, starting with the invariants F proved
under Kani and Verus and those its RFCs name (`docs/rfc/0005`, `docs/rfc/0006`).
One verdict replaces both checkers; the proof is the build.*

### Decide

- [x] **X2-D01** `M` The contracts inventory: what F proved and what its RFCs state, as the queue the contract work draws from.
  Taken from F's `kernel/proofs`, `ring/proofs` and `abi/proofs` and from the
  invariants its RFCs name in prose — written while F is the only authority to
  read, because reconstructing this after the port means guessing which
  sentences were load-bearing. Each item names its rex crate and the sentence
  it must hold.
  *exit:* met. `docs/port/contracts.md` holds the inventory, written
  2026-12-20 with F's three proof crates read in full: the five capability
  properties (ten Kani harnesses over `cap.rs`, rex's frame), the grant
  table's four (over `reserve`, which is already in the crossed abi), the
  ring's shared-region sentence reduced from seventeen harnesses to seven
  rows, and the RFC-stated invariants of the storage and interface crates —
  each row naming its rex crate, its sentence, and whether it becomes a
  contract, a check already owed (`X2-B01`, `X2-B02`), or the by-hand proofs
  `X2-B03` carries. The page also records what the inventory deliberately
  does not carry: F's runtime per-boot checks and its benchmark exits, which
  are observations and claims, not contracts.
- [x] **X2-D02** `M` What a frame-granted region is in the separation logic, and who owns it there.
  Found at `X2-B03`, and it goes before that work because every proof still
  owed there is one answer away: `Window`, `Region`, `Granted` and `Mapping`
  are a number and a length, and the logic's load needs a place that somebody
  owns. Three facts bound the answer, each put to the compiler or read from
  Rattle's own text on 2026-12-20. (1) Rattle models neither volatile
  accesses nor device memory (`rattle/logic/semantics/README.md`, "Not
  modeled"), so a register window has no statement to prove short of a model
  this project states itself. (2) A block that follows a raw pointer is handed
  six things and no more — the pointer, its own `requires`, the lifetime
  token, the thread, the function's other locals and the frame — and none is
  a byte (`kernel/ring/proofs/Invariants.antt`), so the memory comes in
  through a contract: a `requires*` the caller supplies, or an `impl Owns`
  on the type. (3) In the image nothing inside a component can supply it,
  since the frame maps the region before the component's first instruction,
  so the honest source is the frame's own theorem (`X4`). The same question
  holds `abi`'s `state_words.rs` — the reader and writer over the state
  tree's words — out of that crate's build, so the answer covers two crates.
  The decision is which of those each of the four types takes, and what rex
  then claims about a driver's device accesses.
  *exit:* met. `docs/rfc/0012` is the RFC, accepted by the owner on
  2026-12-20: memory the frame grants enters a proof as bytes the caller owns
  and never as a number; a device window is an owning handle — a reader
  `&self`, a writer `&mut self`, no `Copy` — modelled as bytes with what that
  does not claim written beside it; a channel's region is bytes the handle
  owns, reached only through small by-hand functions on the template of
  Rattle's own one-slot ring; and the work is phased, memory safety and bounds
  before F's seven sentences. Its body holds each fact with where it was put
  to the compiler. It re-sizes `X2-B03` from forty whole functions to about
  twenty-five small proofs, each one atom for one call: a count until the
  first is written, and a measurement after. It records two further costs.
  About twenty-three of F's sixty-seven ring unit tests assert a value that
  travelled through shared memory, which no Rattle contract can see, and stay
  in F until the second phase. And F's two tests that write through one
  window and read through a narrower one over the same bytes change shape,
  since one range now has one owner.
  *needs:* X2-D01
- [ ] **X2-D03** `M` How a wide access over owned bytes is proved, now that the first is written.
  Found at `X2-B03`, where RFC 0012 priced "about twenty-five small
  proofs, each on one template". The first is written — `wide::store32`,
  one thirty-two-bit store into four bytes the caller owns, as one statement
  of MIR's — and it passes its trial. It is on the local branch
  `wip/first-wide-access` and not on `main`, because writing it found three
  things, each put to the compiler or read in Rattle's own text on
  2026-12-20. (1) `core`'s one-step wide functions are each a proof by hand
  of their own (`library/core/proofs/Sequences/Slice/Whole.antt`:
  `store_u16`, `store_u32`, `store_u64`, `join_u16`, `join_u32`, `join_u64`,
  `load_u64`), and they are `pub(crate)`: no other crate can call one, so
  every width `ring` needs is a script of its own. (2) Another crate cannot
  name `core`'s proofs at all — `Rattle.core.crate.proofs` is not a library
  its proofs may depend on, and no crate outside `library/core` imports one —
  so the lemmas those scripts lean on (`opening`, `closing`, `number_found`,
  `as_number`, `middle_of`, and the byte-order probe's) are restated in
  `ring`, and about twenty-five lines of the restatement are line for line.
  They are Rattle's, under Apache-2.0, and `lint-licensing` accepts that
  header under `tools/smoke/` alone. (3) No proof can learn its target's byte
  order: `S.declarations.target.endianness` is abstract in every proof, the
  host facts carry the pointer's size and nothing about order, and that is
  why `from_le_bytes` probes at run time and swaps on the other answer
  (`library/core/src/num/bits.rt`). A contract that says what a wide read
  returned has to carry that probe and swap, and the first access's says
  only that the four bytes are still four.
  Two findings go with them. Below a `.rs` root, `core` and `alloc` are names
  for `std` (`compiler/resolve/src/collect/options.rt`), and `std` does not
  re-export `core::operations`: a dialect crate cannot make a one-step
  statement at all until its root is `.rt`, which is why the branch's root is
  `lib.rt` and F's `lib.rs` body is `ring.rs`. And a function that takes a
  `&mut` and writes no `ensures` has no by-hand ending that the guide or
  `core` shows: every template turns the closed borrow's last value into a
  written clause with `to_clause`.
  The price, measured: one store is a script of forty-five lines over
  seventy-five of lemmas, and it took about twenty-five runs of `.dev` to
  make, after a session of finding the walls above. Each further store is a
  copy of that script; each load opens a shared borrow instead, and has no
  template but `load_u64-by_hand`; and a contract that names the bytes adds
  the probe's chain, about eighty lines in `core`.
  The decision is the route. (a) Rattle publishes `slice::loading`'s
  one-step loads and stores, adding the two loads it lacks, or exports the
  lemmas as specs: `ring`'s accessors are then derived callers of public
  functions with plain contracts, no proof text of Rattle's is in this tree,
  and the root stays `.rs`. (b) The five by-hand functions are finished in
  `ring` as the branch begins to, which needs `lint-licensing` to accept
  Rattle's header in `kernel/ring/proofs/` and a row in `NOTICE.md`. (c) Phase
  one keeps wide accesses silent, as the first is: by hand, saying bounds and
  nothing about what was read or written, so F's device tests that read a
  value back stay in F with the ring's.
  *exit:* one of the three is chosen and recorded, RFC 0012's count of
  proofs is corrected to what was measured, and `X2-B03` says which functions
  it owes.
  *needs:* X2-D02

### Build

- [ ] **X2-B01** `M` R03 on `abi`: every public field of the wire format states its unit, its epoch and its zero, held by `lint-units`.
  F's twelve rules are inherited with the crates; this is the one that caught
  `deadline` on its first run there, and `abi` is where it bites first here.
  The check is owed until the fields exist to read.
  *exit:* the check is written, shown failing once on a field without its
  unit, listed ported, and every public `abi` field states all three or says
  `none` and why.
  *needs:* X1-B01, X2-D01
- [ ] **X2-B02** `M` R05 and the stamp: no interface registers a callback (`lint-callbacks`), and the input path reads a clock exactly once (`lint-stamp`).
  Both checks are owed against code that does not exist yet: the callbacks rule
  needs the interface crates' real shape, and the stamp needs the ported input
  path (`docs/rfc/0008` names why it waits for X2). F's RFCs 0009–0011 are the
  design behind each.
  *exit:* both checks are written, each shown failing once, listed ported, and
  the input path reads the clock through `env` at exactly one call site.
  *needs:* X1-B01, X1-B02, X2-D01
- [>] **X2-B03** `L` `ring`'s sixty-eight uses of `unsafe`, each with its hand proof in separation logic.
  This is the first place the language is asked to do what F's checkers could
  not: F could only confine its ring's `unsafe`; Rattle verifies it. The hand
  proofs are the work, and nobody has written one yet — the debt register
  carries the row.
  Taken so far (2026-12-20): the crate type-checks end to end, and the route's
  first price is in. Its sixteen casts from a number to a pointer, each of
  which made its whole function a proof by hand, are calls to `core`'s own
  `without_provenance_mut` instead, which is that statement with its contract
  on it; three functions then proved with no text (`adopt::addressable`,
  `Adopted::bind`, `Granted::at`), and the compiler asks for no whole function
  by hand any more. What it asks for is seventeen blocks of one statement each
  and thirty goal sets, and every one of them is the same question: the memory
  is not in the logic. `X2-D02` answered it the same day (`docs/rfc/0012`),
  and the work is re-shaped rather than continued: a region is bytes the
  handle owns, and each access is a small by-hand function that lends one atom
  for one call, on the template of Rattle's own one-slot ring — about
  twenty-five where forty whole functions were priced. It is in two phases,
  memory safety and bounds first; a test that asserts a value which travelled
  through the ring stays in F until the second.
  Measured (2026-12-20, later): the first wide access is proved by hand and
  passes its trial — `wide::store32`, on the branch `wip/first-wide-access`
  — and it is not on `main` until `X2-D03` is decided. What it rests on is
  Rattle's in part, and the register's condition for this row is met: the
  first access cost a crate's port, and the route is re-read before the rest
  are written.
  *exit:* `rx_ring` builds proved with every `unsafe` use discharged, and the
  proofs live beside the crate they are about.
  *needs:* X1-B01, X2-D01, X2-D02, X2-D03
- [x] **X2-B04** `M` `rx audit`: the contracts read as a person has to, and the checks that hold the tree to them.
  REVIEW.md asks a person to read each contract, and Rattle's own threat model
  lists the shapes its compiler takes with no word. `rx audit` lists the public
  contracts, what each rests on — definitions, constants, models, proofs by
  hand — and where one says less than it seems to; the `lint-contract-*`
  checks hold the three layers to the warnings, and
  `tools/policy/contracts.toml` is where one is kept, with its reason. A public
  function of a `.rt` file that promises nothing is owed, not red: a contract
  is asked for once a file is Rattle's own (RFC 0005).
  *exit:* `rx audit` on the tree reads 27 crates and the one public contract
  with the four things it rests on, and exits 0; each check is shown failing
  once; the rules taken from Rattle's threat model raise nothing on Rattle's
  own library (216 crates, 5,685 public contracts), each hit they first raised
  having been read in the source and found the rule's own fault.
  *needs:* X1-B01
- [~] **X2-B05** `S` `lint-front-end`: the known bugs of Rattle's front end that text can find.
  Rattle's threat model lists bugs its front end has that a proof cannot
  catch, since the proof describes the MIR the front end produced: `Display`'s
  `fmt` is gathered whole before a capping writer sees it, `vec::at` checks no
  bound, a derived `partial_cmp` calls `cmp`. A kernel that renders into a
  fixed buffer meets the first. The check is owed until there is code to
  read: no file of ours renders yet.
  *exit:* the check is written, shown failing once on each shape, listed
  ported, and no source of the three layers has one.
  *needs:* X2-B04

> ### Gate G2
> Every contract F proved is a contract rex states, in the crate it is about,
> and the build refuses a crate whose contracts do not hold — there is no
> harness left to compile (`docs/rfc/0006`).

---

## X3 — Bare metal, unproved

*The frame's code linked into the image beside the trusted entry layer, and the
image boots. Nothing here claims a proof of the link (`docs/rfc/0007`); the
image says unproved, and so does everything measured on it.*

### Decide

- [ ] **X3-00** `M` Decompose this epoch before starting it, and re-state gate G3 for what a link nobody proved can honestly gate.
  Everything below is coarse on purpose; each task becomes five to fifteen
  tasks with exits when the epoch opens. The boot sentence the tree has been
  withholding since `docs/rfc/0007` becomes available exactly when this epoch's
  first image boots, and not before.
  *exit:* the epoch is decomposed into five to fifteen tasks with exits, under
  this ID.

### Build

- [~] **X3-B01** `XL` The freestanding Rattle target: the platform table in the logic, the machine model beside it, and the compiler emitting for it.
  **Owed, not dropped.** Work in Rattle's tree, not rex's: the logic states one
  target and the backend emits for one, and nothing in this repository can
  change that. The clause is kept in `docs/TECHNICAL-DEBT.md` with who could
  pay it; the exits are observations in Rattle's own tree.
  *exit:* Rattle's own tests pass with the freestanding target, and rex's build
  uses it.
- [ ] **X3-B02** `L` The frame linked into the image unproved, and the image boots in QEMU; the image's name, the map and every claim measured on it say unproved.
  This is the sentence the tree has been saving: the first boot from Rattle
  code, on the strength of a link nobody proved. It is the step the threat
  model is least comfortable with, and it is marked everywhere a reader will
  look.
  *exit:* the boot test passes against the linked image, and `port/map.toml`
  marks the frame's step and the image's unproved state in the same commit.
  *needs:* X3-B01, X3-00
- [ ] **X3-R01** `L` **Release 0.1**: the image, the component files, the manifest that names them, and the release notes saying where each was observed.
  `RELEASING.md` holds the contract for the first one; this task is its
  execution. What 0.1 does not contain is named in the release rather than
  left silent.
  *exit:* the tag exists, the package matches the release contract, and the
  notes name every claim outside its bounds.
  *needs:* X3-B02, X3-00

> ### Gate G3
> The image boots, unproved, and says so in its own name; a stranger reading
> the tree can tell, without asking, which sentences the boot proved and which
> it merely performed.

---

## X4 — Bare metal, proved

*The bare target's theorem: what the entry layer does to the machine is in the
logic, and the trusted base shrinks to what the logic still cannot state
(`docs/rfc/0007`, step 3).*

### Decide

- [ ] **X4-00** `S` Decompose this epoch before starting it; the work is mostly Rattle's, and rex's share is the theorem's statement and the base shrinking.
  *exit:* the epoch is decomposed into five to fifteen tasks with exits, under
  this ID.

### Build

- [ ] **X4-B01** `L` The bare theorem: the link stated and proved, and `tools/policy/trusted.bzl` re-read and smaller in the same change.
  Widening the base is an RFC; shrinking it is this task, and it is the only
  direction the base moves without one. The entry layer's assembly becomes
  code the logic can state, or the register says precisely why not.
  *exit:* the theorem holds in Rattle's tree, the trusted base names less, and
  the diff that shrinks it cites this task.
  *needs:* X3-B01, X4-00

> ### Gate G4
> The trusted base is one file that names less than it did at G3, and the
> threat model reads the difference.

---

## X5 — The datapath

*F's E1: rings everywhere, drivers in user space, the simulator that makes
everything after this cheap to debug. F took its own E1 apart over three
epochs of tasks; rex does the same for Rattle at `X5-00`, in its own right.*

### Decide

- [ ] **X5-00** `M` Take F's E1 apart for Rattle, in its own right: the drivers as restartable components, the simulator against Rattle's types, the datapath claims' workloads.
  Everything below is coarse on purpose; each task becomes five to fifteen
  tasks with exits when the epoch opens. The decomposition is owed here, and
  F's own decomposition of this epoch — its intent 0005 and its E1 task list —
  is source material, not a plan to copy.
  *exit:* the epoch is decomposed into five to fifteen tasks with exits, under
  this ID.

### Build

- [ ] **X5-B05** `M` `lint-manifests` and `lint-components`: every component manifest fits the manifest's schema, and the components the tree declares are the ones it builds.
  Both checks are owed until manifests and component builds exist; they are the
  pair F used to catch a component the build forgot before it shipped one.
  *exit:* both checks are written, each shown failing once, listed ported.
  *needs:* X5-00
- [ ] **X5-B07** `M` `lint-datapath`: each zero-copy crate moves bytes in exactly one function.
  The claim this check serves is `records/claims/0036`; a crate with two
  byte-movers is a crate whose copies can be counted by neither.
  *exit:* the check is written, shown failing once on a crate with a second
  mover, listed ported.
  *needs:* X5-00
- [ ] **X5-P01** `M` `lint-claim-runs`: every gating claim is compared to its bounds by some workflow, or its status says why not.
  This is the check that keeps a gating claim from being a number nobody takes.
  It is owed until a workflow takes numbers, which needs the compiler first.
  *exit:* the check is written, shown failing once on a gating claim no
  workflow runs, listed ported.
  *needs:* X5-00

> ### Gate G5
> A driver is killed under sustained load and the system does not notice —
> `records/claims/0005`'s sentence, taken on a rex workload, gating.

---

## X6 — State

*F's E2: the state tree, generations, the collector. The decomposition is owed
at `X6-00`; F's intent 0006 is source material.*

### Decide

- [ ] **X6-00** `M` Take F's E2 apart for Rattle, in its own right: the state tree over Rattle's types, generations as the update mechanism, the collector's three invariants as contracts.
  Everything below is coarse on purpose; each task becomes five to fifteen
  tasks with exits when the epoch opens. The decomposition is owed here.
  *exit:* the epoch is decomposed into five to fifteen tasks with exits, under
  this ID.

### Build

- [ ] **X6-B04** `M` `lint-generations`: every generation round-trips to a fixpoint.
  A generation that does not reproduce from its own record is an update that
  cannot be rolled back; the check is the cheap half of claim 0028's sentence.
  *exit:* the check is written, shown failing once on a generation that does
  not round-trip, listed ported.
  *needs:* X6-00

> ### Gate G6
> A generation is broken on purpose, the machine rolls back, and the three
> comparisons of `records/claims/0030` all match — on a rex workload.

---

## X7 — The interface

*F's E3: the semantic vocabulary, scenes, the compositor, the text stack. The
decomposition is owed at `X7-00`; F's intent 0012 is source material.*

### Decide

- [ ] **X7-00** `M` Take F's E3 apart for Rattle, in its own right: the vocabulary closed, scenes as declarations, the compositor and its ladder.
  Everything below is coarse on purpose; each task becomes five to fifteen
  tasks with exits when the epoch opens. The decomposition is owed here.
  *exit:* the epoch is decomposed into five to fifteen tasks with exits, under
  this ID.

### Build

- [ ] **X7-B03** `M` `lint-projections` and `lint-token-pair`: no projection branches on the text or label role, and no colour exists without the token pair it was checked against.
  Both are interface-era rules F mechanised late; carrying them as owed checks
  from the start is what stops the interface being built without them.
  *exit:* both checks are written, each shown failing once, listed ported.
  *needs:* X7-00

> ### Gate G7
> A canvas declares its content or it is an escape, a theme may not make the
> interface unreadable, and both are checks and not review notes.

---

## X8 — The platform

*F's E4: the assembler above the frame, more drivers, the platform's own
shape. The decomposition is owed at `X8-00`.*

### Decide

- [ ] **X8-00** `M` Take F's E4 apart for Rattle, in its own right.
  Everything below the header is written at decomposition, not before: an
  `XL` here would be a plan nobody decomposed.
  *exit:* the epoch is decomposed into five to fifteen tasks with exits, under
  this ID.

---

## X9 — Real hardware

*F's E5: boots outside the emulator, the measurement workstation, the
photodiode rig. The decomposition is owed at `X9-00`; this is also where the
claims waiting on runner-class-A get their machine, or their honest
withdrawal.*

### Decide

- [ ] **X9-00** `M` Take F's E5 apart for Rattle, in its own right, and name the measurement machine as a specification rather than a hope.
  F's `claims/runner-class-A.md` is the precedent: capabilities before part
  numbers. rex's machine, when there is one, gets its own file beside
  `records/claims/runner-class-A.md` and its own class name.
  *exit:* the epoch is decomposed into five to fifteen tasks with exits, under
  this ID.

---

## X10 — The AI substrate

*F's E6. The decomposition is owed at `X10-00`, and the field is the one most
likely to have moved since the design was written.*

### Decide

- [ ] **X10-00** `M` Take F's E6 apart for Rattle, in its own right, and re-survey the field first.
  *exit:* the epoch is decomposed into five to fifteen tasks with exits, under
  this ID.

---

## X11 — The result

*F's E7: the claims defended, the replication guide, the write-up. The
decomposition is owed at `X11-00`.*

### Decide

- [ ] **X11-00** `M` Take F's E7 apart for Rattle, in its own right.
  *exit:* the epoch is decomposed into five to fifteen tasks with exits, under
  this ID.

---

## Always on

Not epoch work, and never finished. These decay if nobody touches them, and
each one is cheap to maintain and expensive to restore. They carry a cadence
rather than an exit, because they do not close.

- [ ] **A-01** `docs/TESTING-STATUS.md` reflects reality. It is the page that stops the plan from being mistaken for the state of the tree.
  *cadence:* every release, and every time a layer changes status.
- [ ] **A-02** Every reversal gets an RFC, and a superseded RFC is marked, never edited away.
  *cadence:* every decision that changes something already written down.
- [ ] **A-03** No silent scope cuts. Anything dropped moves to `[~]` with its reason, in place; anything owed keeps its clause in `docs/TECHNICAL-DEBT.md`.
  *cadence:* whenever something is dropped, which is the moment it is easiest not to do.
- [ ] **A-04** `port/map.toml` tells the truth: a twin's status moves in the same commit that moved it, and `rx port status` never disagrees with the build.
  *cadence:* every commit that moves a twin, which is the commit that says so.
- [ ] **A-05** The eval suite stays in step with the rules it defends: a rule added to `AGENTS.md` or `.claude/` without a task in `records/evals/` is a rule whose failure nobody would notice.
  *cadence:* every diff to `AGENTS.md`, `.claude/` or `REVIEW.md`, and every time a mistake is made twice.
- [ ] **A-06** The debt register stays true: a row whose reason stops being true is paid in the same change that made it false, and `rx lint debt` holds the register to the list.
  *cadence:* every change that touches what a row names.
