# The contracts inventory

What F proved and what its RFCs state, as the queue the contract work draws
from (`TODO.md` X2-D01, written 2026-12-20 — while F is the only authority to
read, for the reason the task states: reconstructing this after the port means
guessing which sentences were load-bearing). One verdict replaces both of F's
checkers, and the proof is the build (`docs/rfc/0006`); what is below is what
that build is asked to carry, item by item, each naming its rex crate.

F proved with Kani, over bounded models, in three crates: `kernel/proofs` (the
capability properties, over `kernel/src/cap.rs` recompiled against stand-ins —
F's RFC 0053), `ring/proofs` (the shared-region sentence, over `f-ring` linked
directly — F's RFC 0057), and `abi/proofs` (the grant table). The harness
names below are F's; the sentences are theirs stated once. Every item becomes
a task or a contract before X2 closes; the disposition says which.

## rx_kernel — the capability table (F's `kernel/src/cap.rs`)

The five properties `cap::properties::Property` names, checked at every boot
in F and *proved* there over arbitrary handles and arbitrary table contents
within a stated bound (`kernel/proofs/src/proofs.rs`, ten harnesses —
`unnamed`, `forged`, `forged_across_a_process`, `stale`, `narrowing`, and five
`total_*`). The same five sentences, with the quantifier over all four billion
handle words, are what rex's frame owes:

| sentence | becomes |
|---|---|
| A handle resolves only to a slot the table was actually given (`Unnamed`) | a contract on the frame's `cap` inspect path |
| A handle nobody issued does not resolve — neither a generation never handed out nor the zero word (`Forged`) | a contract on `cap` issue/inspect |
| A revoked capability is refused, and refused as revoked — neither usable nor silently misnamed (`Stale`) | a contract on revoke/sweep, two-sided |
| Rights never widen: a derivation narrows, and no operation passes a check its capability does not carry (`Rights`) | a contract on `rights::narrows` and every right check |
| No operation reaches outside the table, and a hostile handle answers with a refusal and nothing else (`Total`) | a contract on every table entry point — the totality half of the verdict |

The frame is a slot today (route `entry`); these land when it crosses, and
`X2-B03`-style by-hand proofs are not among them — the table's logic is safe
code, which is why F could recompile it for a host checker at all.

## rx_abi — the grant table (F's `abi/proofs`)

Four harnesses over `reserve`/`grants`, both already in the crate that
crossed:

| sentence | becomes |
|---|---|
| An arbitrary demand is either admitted with a grant or refused, and admission means exactly the grant's record (`admitting_an_arbitrary_demand`) | a contract on `reserve`, two-sided |
| Two grants never name the same core (`two_grants_never_share_a_core`) | a contract on the grant table's invariant |
| A refusal leaves the table exactly as it was (`a_refusal_leaves_the_table_as_it_was`) | a contract on every refusing path |
| A release gives back precisely what its grant took (`a_release_gives_back_what_was_granted`) | a contract on release |

Plus what the crate's RFCs state rather than proved: R03 — every public wire
field states its unit, its epoch and its zero (`X2-B01`, `lint-units`); the
manifest codec's size assertions (`size_of == SIZE` per record, carried in the
`Image` trait today); the door's `call` — the trusted entry layer, outside
every verdict by RFC 0007, and the one sentence rex does *not* restate.

## rx_ring — the shared region (F's `ring/proofs`)

One sentence with no instrument under it in F's own words: *never panic on
anything a peer wrote* — the last of `ring/src/lib.rs`'s shared-region rules
(validate every cursor on every read; indices only, never pointers; read each
field exactly once; no locks in the shared region). F proved it seventeen ways
(`ring/proofs/src/proofs.rs`) over a mapping every byte of which the solver
chose, bounded in geometry (`peer::REGION`, arena 8, registration 2×sets) and
unbounded in cursors, slots and bytes — with `kani::cover!` holding each
harness to reaching the code it names, because a harness that always refuses
proves nothing about `pop`. The seventeen reduce to these sentences:

| sentence | becomes |
|---|---|
| No byte pattern of a mapping makes adopt, pop, take, submit, drain, execute, register, resolve or retire panic (`adopting/popping/taking/submitting/draining/executing/registering/resolving/retiring_an_arbitrary_*`) | the crate's theorem once it crosses — the safe surface's totality, stated as the build's own verdict |
| A refusal on this path is exactly the refusal R04 names, and a resolved buffer lies inside its registration (`believing_an_arbitrary_completion`, `resolving_an_arbitrary_buffer_name`, two-sided) | contracts, two-sided as F's are |
| A drain does no more work than its budget (`draining_an_arbitrary_channel`) | a contract on `drain` |
| The two transports refuse a name of the wrong kind, and a lent buffer is the completion's own (`both_transports_refuse…`, `lending_a_buffer_over_an_arbitrary_completion`) | contracts on `buffers` |
| A granted window narrows only (`narrowing_a_granted_window`) | a contract on `device::Window` |
| Ordering: the producer's `Release` cursor store, the consumer's `Acquire` read — the pair lib.rs calls the entire correctness argument | the atomics' orderings in the logic, when the ring crosses (X2-B03) |

What F could *not* prove — the same wall rex inherits: the chunking loop's
multi-pass path was checked and not proved (arena 8 never reaches a second
pass at `CHUNK` 256; the hostile suite sampled it a billion times). In rex
that gap closes or is stated as an open goal, never silently.

**The volatile windows** (`device.rs`, `mapping.rs`, `heap.rs` — the 68 uses
of `unsafe`, each a `read_volatile` through a bounds-checked window on an
address the frame granted): translated as abi's `state_words.rs` already is —
`std::sync::atomic` through a reference cast, ordering stated — and *proved by
hand in separation logic*, which is `X2-B03`'s work and the reason the ring
crosses last among the kernel crates. `X2-B03`'s exit counts what survives the
translation; any use a safe redesign removes shrinks the task, as abi's did.

## The storage crates — invariants the RFCs state

| crate | sentence | F's authority | becomes |
|---|---|---|---|
| rx_blob | An edit at `X` costs bounded re-chunking: nothing before the last boundary preceding `X − 64` moves; the sequences agree from `X + L + CHUNK_MIN + 64`, in no case later than `RESYNC_BOUND`, *except* across a starved run, where they agree at the run's end plus one chunk | F's RFC 0061/0062, and `claims/0017` | contracts on `chunk::Chunker`, stated in the AnTT the loop already builds |
| rx_blob | The gear table's zero-run fixed point does not hit the mask — the derivation constraint, not a hope | F's RFC 0061 | carried by `gear`'s unit tests today; a contract where the fold needs it |
| rx_blob | An extent's edit costs `2 × EXTENT_BYTES` however large the extent | F's RFC 0058 | a contract on `extent::write` |
| rx_zone | The collector's three invariants, and rollback reproduces a generation to a fixpoint | F's RFC 0059, `claims/0028`/`0030` | contracts on `collect`/`mark`; `X6-B04` (`lint-generations`) is the cheap half |
| rx_zone | A publish is *write the blobs, `FLUSH`, append the root record, `FLUSH`* — the ordering, not the rate | F's RFC 0060 | a contract on `publish` |
| rx_index | The query reads no block and allocates nothing — `E2-B03`'s exit | F's `index/tests/query.rs` (a benchmark, not a proof) | a contract on `Index::get`, the zero-cost half stated in the spec |
| rx_generation | The fold covers each leaf's name and content address, and the root covers the generation node itself; a root that matches is necessary and not bit-identity (`E2-P07`'s strict clause) | F's `generation/tests/`, carried | unit tests today; contracts on `fold`/`select` when X2 opens them |

## The interface crates — conformance and the checks X2 owes

| crate | sentence | becomes |
|---|---|---|
| rx_text | The line-break, grapheme and bidi properties hold on the specification's own conformance files | F's `tests/*_conformance.rs`, referenced in the twin's docs; a task when the corpus reader crosses (`corpus.rs` carries the fixture format) |
| rx_scene | A commit is atomic or it is nothing | the contract X1-B01's BUILD comment names as the first thing worth one, in `specs/` once the dialect builds — now it builds |
| rx_semantic | The vocabulary is closed and stays closed: the projection's match carries no wildcard, and no two roles are said alike | carried by the self-reading tests today (F's RFC 0104's device); a contract on `emit::kind_of` where the fold needs it |
| rx_input | The input path reads a clock exactly once, through `env` | `X2-B02`'s `lint-stamp`, owed until then |
| rx_interface | No interface registers a callback (`R05`) | `X2-B02`'s `lint-callbacks`, owed |
| all of X1 | Every public field states its unit, epoch and zero (`R03`) | `X2-B01`, `lint-units` |

## What this inventory does not carry

F's per-boot runtime checks (`cap::properties::check`, the isolation suite's
seven boots) are observations about a *running* F, not sentences rex's build
can state yet; they return with the frame and the image (`X3`). F's benchmark
exits (`E2-B01`'s million blobs, `E2-B03`'s query cost) are claims with
machines behind them (`records/claims/`), not contracts, and stay on the
claims side of the line the claims README draws.
