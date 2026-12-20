# RFC 0012: A granted region is bytes the caller owns

- Status: accepted
- Date: 2026-12-20
- Affects: `kernel/ring/` (every one of its `unsafe` uses and the types around
  them), `kernel/abi/src/state_words.rs`, the components that hold a `Window`,
  a `Region`, a `Granted` or an `Adopted`, `port/map.toml`, `TODO.md` (`X2-D02`,
  `X2-B03`), the debt register's fifth row

## Decision

Memory that the frame grants a component — a channel it shares with a peer, a
device's registers, a buffer it transfers through, a region it alone may
touch — enters a proof as **bytes the caller owns**, and never as a number.

Four rules, decided by the owner on 2026-12-20:

1. **Functions take their memory from the caller** through `requires*` and
   `ensures*` or through a borrow, and nobody makes memory from a number.
2. **Constructors take bytes the caller owns.** In the image that caller is
   the frame.
3. **A device window is modelled as bytes**, and this RFC says plainly what
   that does not claim.
4. **It is phased.** Memory safety and bounds come first; F's seven
   shared-region sentences (`docs/port/contracts.md`) come after.

Two questions the route raised were put to the owner the same day, each on
evidence from Rattle's own definitions, and decided:

- **A device window is an owning handle.** It owns its bytes in the logic; a
  reader takes `&self` and a writer takes `&mut self`; a handle is no longer
  `Copy`, and narrowing lends a sub-window. The device transaction is
  unchanged on real hardware.
- **A test that asserts a value which travelled through shared memory stays
  in F** until the second phase gives such a value a meaning. Phase one's gate
  carries the tests that prove.

## Context

Everything below was put to the compiler or read in Rattle's own text on
2026-12-20. The checkout is the one `tools/toolchain/rattle.lock` names.

**A raw pointer brings no memory with it.** A labelled block that follows one
is handed six things and no more — the pointer, the block's own `requires`, the
lifetime token, the thread, the function's other locals and the frame — and its
first statement needs a place at that address. `Window`, `Region`, `Granted`
and `Mapping` were a number and a length, so they owned no byte and lent none
(`kernel/ring/proofs/Invariants.antt`).

**Rattle models neither volatile accesses nor device memory**
(`rattle/logic/semantics/README.md`, "Not modeled"), and compiles no volatile
access (`library/core/README.md`: "No access is volatile"). A register window
has no statement to prove short of a model this project states itself.

**One byte range is an atom of one width.** An atomic word's formula holds
`has_addresses whole p.address kept` (`library/core/specs/Threads/AtomicWord.antt`):
it owns the addresses it covers. So the bytes of a register cannot be a byte
atom and a 32-bit atom at once. And a `&` can be copied, so it can never lend
an exclusive right to write: a `&self` writer needs an atom. F's `Window` and
`Region` were `Copy`, were written through `&self`, and were read at three
widths on one range (F's RFC 0033) — a shape with no sound model here.

**A shared cell lends nothing.** "An owner has the content. A `&` knows only
that a cell could lie at its address" (`library/core/specs/Unsafe/Cell.antt`).
`Producer::stage` and `Consumer::pop` wrote and read an entry through
`UnsafeCell::get()` on a `&self`, which no proof can justify.

**A value read through shared memory means nothing to a contract.**
`Atomic::load` has no `ensures` (`library/core/src/sync/atomic/plain.rt`). The
compiler's own counterexample to `store(7); load() ≡ 7` is a load of `8`, and
it answers the same for `Cell::set` and `Cell::get`. Rattle's own programs
never assert a loaded value: they branch on it, or thread what they know
through ghost shares (`tests/programs/dekker`, `tests/programs/counter`).

**What the logic does provide.** An atom is born from an owned place of an
atomic type (`word_from`), is lent for a lifetime (`lend_word`), and is taken
back when that lifetime ends (`word_back`); a share can be split (`word_twice`),
and a `&Atomic<T>` *is* a share (`library/core/specs/Threads/PlainAtomic.antt`).
`core` ships the proved operations: `ptr::without_provenance_mut` for a pointer
from an address, `as_ref` and `from_raw_parts` for a reference against a share.
Rattle's own one-slot ring (`library/core/tests/threads/ring`) is the template:
three `unsafe fn`s over pointers whose starred clauses pass the memory through.

**Memory shared between two address spaces is not modelled** ("shared
mappings", the same list). Within one program, shares stand in for a peer.
Across the image, the hand-over is the frame's own theorem (RFC 0007, X4).

**What was live instead.** By-hand scripts for every function that held a
cast: sixteen whole functions, priced at five to eight times their source.
They are no longer owed — each cast is a call to `core`'s operation — and what
that left was one question, which is this decision.

## Consequences

**The constructors change shape.** `Window::at`, `Region::at`, `Granted::at`,
`Mapping::describe` and `Mapping::adopt` take a region the caller owns, and
refuse one that is empty or misaligned. No function in `ring` makes a pointer
from an integer.

**The device types own their bytes.** `Window` and `Region` hold the bytes
they were given; a reader takes `&self`; a writer takes `&mut self`; neither is
`Copy`; `slice` lends a narrower window rather than returning an owned one. A
byte access is an index. A wider access is one load or store of that width, by
hand, over bytes the handle owns.

**The channel is held as bytes and read as atoms.** A channel's region is
bytes the handle owns. The bytes a peer may rewrite are reached only through a
small by-hand function on the template of Rattle's `poll`: it lends the one
atom it touches for the call, performs the operation, and takes the place back.
An entry, a completion and the arena are atomic words with a codec to and from
`Sqe`, `Cqe` and bytes; the bytes on the wire are the same.

**What phase one claims, and what it does not.** For any peer at all, including
a hostile one: every access lies inside the region its layout names and is
aligned to its width; nothing outside it is touched; nothing a peer wrote
produces a panic, an overflow or a reference out of range. It does not claim
what a read returns, since no contract can; the order in which writes become
visible; that a device reads or writes anything; or that a peer leaves the
padding between zones alone. Those are the second phase's, where they are
Rattle's to give.

**What it costs.** F's ring unit tests split: of sixty-seven, about forty-four
prove in phase one and stay in the gate; about twenty-three assert a value that
travelled through the ring's ends or cursors, stay in F's checkout as F's
tests, and are owed to the second phase. `ring`'s twin says where they live.
F's two tests that write through one window and read through a narrower one
over the same bytes change shape, since one range now has one owner.

**What it forecloses.** A `Copy` handle to device memory; a writer through
`&self` on bytes a device also touches; an address as an argument anywhere in
`ring`. `abi`'s held-out `state_words.rs` takes the same route.

**What it makes easy.** Every proof is one of about twenty-five small ones,
each on one template, where the first pricing had forty whole functions.
Nothing is proved about the ring's protocol until the second phase, and nothing
pretends to be.

## What would reverse this

**Rattle models device memory, or a volatile access.** The byte model of a
window is then replaced by the real one, and a writer can take `&self` again.

**A contract can say what a load returned.** The tests that stayed in F come
back, and the second phase begins with them.

**The frame's theorem cannot hand a region over as bytes a component owns.**
The constructors change again, to whatever X4 shows the frame can promise; the
accessors do not.

**The first access costs more than a crate's port.** That was the debt
register's condition from the day it was written, and it stands: the route is
re-read before the rest are written.
