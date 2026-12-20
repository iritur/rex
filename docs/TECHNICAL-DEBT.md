# Technical debt: what this tree cannot answer from here

Every row on this page is a sentence that would otherwise be a lie somewhere
else. A criterion quietly dropped is indistinguishable, six months later, from
a criterion that was met — so the clause is stored verbatim, beside who could
pay it and what paying it is, and the task that carries it stays in `TODO.md`
marked `[~]` with a reason naming this register. `rx lint debt` holds the two
together: an owed task without a row is a finding, and so is a row whose task
was deleted.

## How to read this

A row is **not** a to-do. Nothing on this page can be worked on with a commit
to this tree; if it could, it would be a task in `TODO.md` instead, and putting
it here would be the scope cut this page exists to prevent. What each row is
for is a reader asking *what does this project not know about itself*, and
getting a straight answer with the reason attached.

The blocker behind most rows is one fact, and it is worth stating once at the
top: **no Rattle compiler exists on any machine of this project.** Everything
below is a consequence of that, or of the language's own stated limits, or of a
machine that has not been bought.

## The register

### 1. The Rattle compiler does not exist on any machine of this project

Task: `X0-B08`.

`bootstrap.sh` in the pinned Rattle checkout builds one: AnTT by a nightly
Rust, then five stages of the compiler in itself. Until it has run on some
machine, nothing of rex compiles, proves or runs, and every sentence in
`docs/TESTING-STATUS.md` about the crates is about slots.

**Who could pay it:** a person, on a machine that meets the pin
(`tools/toolchain/pin.toml`). The build is four to six hours on twelve cores
with 32 GiB, and it is the owner's afternoon, not a session's — AGENTS.md
rule 11 says so and this register is why.

**What paying it is:** running the bootstrap, then `rx doctor` until it reports
the compiler present at the pinned commit, then `rx doctor --record` so every
number and proof afterwards names the compiler by the sum of its bytes.

**Paid, 2026-12-19**, on this machine, by the owner's choice: `bootstrap.sh`
exited 0 in ten hours; stages 4 and 5 are equal byte for byte; SHA-256
`f33002fbf311d44a0c1d4df229dbcbed5bdb06e401a992fb12f615fdc35747e0` is in
`tools/toolchain/rattle.lock`. The row stays as the record of what was owed.

### 2. This machine is below the bootstrap's own requirement

Task: `X0-B08` (the same clause, on this machine's terms).

The development machine has 4 threads and 15.5 GiB. Rattle's README asks for 12
cores and 32 GiB. `rx doctor` says so in as many words before anybody starts a
four-hour build that is likely to die in stage 2 or later. Less has built it,
on a machine with time — the row is a warning and not a refusal — but a
bootstrap that dies at hour three is an afternoon spent learning what this
register already knew.

**Who could pay it:** the owner, by starting it anyway and accepting the risk,
or on another machine.

**Paid, 2026-12-19**, the same run: the machine stayed below the stated need
the whole way — 4 threads, 15.5 GiB, a 32 GiB disk swapfile armed and never
touched — and the fixed point held anyway. The row's warning stays for the
next machine.

**What paying it is:** a completed bootstrap on this hardware, recorded in the
lock with the same standing as any other.

### 3. There is no freestanding Rattle target

Task: `X3-B01`.

Rattle compiles for one target, `x86_64-linux`: a Linux process, started by
libc, with an operating system under it. A kernel is none of those things. The
logic's target table states one target, the backend emits for one, and nothing
in rex can change that (`docs/rfc/0007`). Until the target exists, the frame is
a library, the only image is the entry layer, and **no sentence in this tree
says the kernel boots**.

**Who could pay it:** the Rattle project, or a fork of it that writes the
platform table in the logic and the backend support. It is work in another
tree, and its exits are observations there.

**What paying it is:** Rattle's own tests passing with the freestanding target,
rex's build using it, and `docs/rfc/0007`'s steps 2 and 3 becoming available.

### 4. The trusted base is what the logic cannot yet state

Task: `X4-B01` (and, until the bare target, none — the row is the standing cost).

No single task: shrunk by `X4-B01`, and until then it is the standing cost.

`abi`'s one `syscall` and the frame's privileged code — boot entry, interrupt
entry and exit, context switch, port and model-specific register access — can
be nothing but the trusted base until the logic can state what they do
(`docs/rfc/0003`). They are listed in `tools/policy/trusted.bzl`, which is one
file a reader can audit; the list is short, and it is the honest shape of the
threat model until X4 shrinks it.

**Who could pay it:** this project, at X4, once row 3 is paid.

**What paying it is:** the bare theorem holding, and the file naming less than
it does today.

### 5. `ring`'s `unsafe` needs hand proofs nobody has written

Task: `X2-B03`.

F's ring keeps its unprivileged `unsafe` — sixty-eight uses — and F could only
confine it. Rattle's promise is larger: `unsafe` is verified, each use
discharged by a hand proof in separation logic. That promise is untested here
because no proof has been written, and the first one will price the whole
route: if a single use costs more than the port of a crate, the route is
re-read before twenty more are written.

Priced once, 2026-12-20, and the price is not the one feared. The sixteen
casts from a number to a pointer cost nothing by hand: each is a call to
`core`'s own `without_provenance_mut`, and three functions proved with no
text. What is left — seventeen blocks and thirty goal sets — cannot be bought
with effort at all until something is decided: Rattle models neither volatile
accesses nor device memory, and a block that follows a raw pointer is handed
no byte to read. `X2-D02` closed the same day on the owner's decision
(`docs/rfc/0012`): a granted region is bytes the caller owns, and each access
is a small by-hand function that lends one atom for one call. So this row is
owed on work again — about twenty-five small proofs where forty whole
functions were priced, in two phases — and its condition stands: if the first
access costs more than a crate's port, the route is re-read before the rest.

Met, 2026-12-20, in measurement: the first access is written (`wide::store32`,
on the branch `wip/first-wide-access`, passing its trial), and it cost a
crate's port and more — not in its script, which is forty-five lines, but in
what had to be found before a script could be written. `core`'s one-step wide
functions are private and each by hand; its proofs cannot be named from
another crate; no proof learns its target's byte order; and a dialect crate
with a `.rs` root cannot make a one-step statement. So the route is re-read
before the rest are written, and the re-read is `X2-D03` in `TODO.md`. The
row stays open, and nothing of it is on `main`.

**Who could pay it:** this project, at X2, on a machine with the compiler
(rows 1 and 2).

**What paying it is:** `rx_ring` building proved with every use discharged,
the proofs beside the crate, and the port map marking `ring` proved.

### 6. `bench`'s floats, allowed in the open

Task: `A-01` — the standing keeper holds this row against the tree, as it
holds the testing-status page.

Standing allowance, recorded: `host/bench` may name `f64` and `f32`, per
`tools/policy/determinism.toml`, because F's measurement harness records
distributions as floating-point quantiles and a host program is a program with
an operating system. Nothing it computes is part of a run the system repeats.

**Who could pay it:** nobody, today — it is an allowance, not a debt — but the
row is here because a reader auditing the determinism list should find the
exception in the register and not discover it in a config file. The day the
harness moves into `rx`, or the language gains a deterministic decimal, the
allowance and this row go together.

### 7. A second architecture does not exist

Task: `A-01` — standing debt per F's E5, until Rattle states a second target;
the keeper holds the row against the tree.

Standing debt per `docs/rfc/0011`: rex is written for one processor, x86-64,
because Rattle proves for one. F's check that every architecture-specific test
runs under both architectures is superseded, with the reason, and comes back
the day there is a second architecture to run under. The determinism list's
floats row is kept for a reason that is today hypothetical and tomorrow's
first bug.

**Who could pay it:** the Rattle project, by stating a second target table.

**What paying it is:** `lint-arch-tests` written, this row removed, and
`docs/rfc/0011` superseded by whichever RFC decides what the second
architecture is.

### 8. Rattle's front end miscompiles some programs a proof cannot catch

Task: `X2-B05`.

Rattle's threat model lists bugs its front end has: it silently runs other
code than the source reads, and a proof describes the MIR the front end
produced. The shapes text can find are `Display`'s `fmt` gathered whole before
a capping writer sees it, `vec::at` with no bound check, and a derived
`partial_cmp` that calls `cmp`. A kernel that renders into a fixed buffer
meets the first. The check that reads for them is owed until there is code
to read: no file of the three layers renders or indexes as F's did yet.

**Who could pay it:** any session, once a crate of the three layers is ported
far enough to render.

**What paying it is:** `lint-front-end` written, shown failing once on each
shape, and this row removed.

## What is deliberately *not* here

**Claims waiting on a machine.** F moved measurement clauses its virtual
machines could not answer into a register like this one. rex's inherited
claims are all `pending` and say so in their own files
(`records/claims/README.md`); a claim whose workload does not exist is not a
debt, it is a target on record, and its machine requirements live in its
`[hardware]` block where a reader comparing machines will look.

**The evals' missing runner and the hooks' missing stable path.** Both are
tasks with exits (`X0-B10`, `X0-B11`) and belong on the list, because a commit
in this tree can close them. A row here would say this project cannot know
something about itself, and that would be false.
