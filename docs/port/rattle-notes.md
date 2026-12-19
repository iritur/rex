# Rattle, as studied for the port

What the rex port is written in, and what it can and cannot do today. Every
statement here is either quoted from a file in the rattle checkout (cited as
`path:line`, relative to the checkout root, which holds `rattle/`, `antt/` and
`x86-model/`) or marked **inferred**. The checkout is `github.com/anthropics/rattle`
at its single commit `3237c1496` ("Initial release").

"raffle" in the original request is this language: nothing on the machine is
called raffle, and `~/rattle` is the only new language present.

## 1. What it is

- A **Rust-like, dependently-typed language** whose functions carry
  `requires`/`ensures` contracts written in **AnTT**, a proof assistant
  implementing Cartesian cubical type theory (`README.md:8-14`).
- Its goal is verification "all the way down to their executable's bytes": proofs
  are about MIR, the compiler's intermediate representation, and a verified
  backend carries them to x86 machine code (`rattle/rattle/README.md:10`).
- The compiler is **written in Rattle itself** and bootstrapped from AnTT
  (`rattle/rattle/README.md:13-22`).
- Status: "Research preview. Not maintained and not accepting contributions"
  (`README.md:3`), "not security audited" (`README.md:6`).

## 2. Size of the checkout

Lines by `wc -l` over every file found, symlinks counted once.

| Part | `.rt` | `.antt` | `.rs` | What it is |
|---|---:|---:|---:|---|
| `rattle/compiler` | 1,046,431 | 2,186,807 | 14,160 | The compiler, in Rattle; `backend/` alone is 489,703 `.rt` + 1,864,392 `.antt` |
| `rattle/library` | 206,328 | 435,390 | 226 | `core`, `alloc`, `std`, `os`, `heap`, `access`, `arena`, `bump`, `global` |
| `rattle/logic` | 0 | 394,248 | 0 | The semantics of MIR and the program logic |
| `rattle/bootstrap`, `reference` | 4,480 | 63,644 | 853 | The AnTT-written backend and front end that bootstrap the compiler |
| `rattle/examples`, `tests`, `tools` | 94,940 | 88,312 | 19,996 | `exprc`, `zlib`, `ray_tracer`; test programs; formatter, tracer |
| `antt/crates` | 0 | 26,153 | 1,103,455 | The proof checker, in Rust |
| `antt/lib`, `antt/third_party` | 0 | 145,962 | 7,469 | AnTT's standard library and ports |
| `antt/mathlib` | 0 | 5,909,038 | 47,786 | A translation of nearly all of Mathlib |
| `x86-model` | 0 | 147,033 | 0 | The x86 processor and Linux-process model, in AnTT (and Lean under `x86-model/lean`) |

## 3. How a program is verified

The pipeline, from `rattle/rattle/README.md:5-11`, `rattle/rattle/docs/GUIDE.md`,
`rattle/rattle/logic/README.md` and `rattle/rattle/compiler/backend/README.md`:

1. **Contracts.** A function declares `requires` and `ensures` clauses. The text
   inside a clause's braces is an AnTT proposition and never runs
   (`rattle/rattle/docs/GUIDE.md:50-107`).
2. **Proof obligations.** "The compiler turns each function into proof
   obligations, discharges the routine ones from the borrow checker, and leaves
   the rest to a tactic or handwritten proof" (`rattle/rattle/README.md:7`).
3. **A generated goal per obligation.** The compiler generates modules no file
   holds the text of: `Rattle.CRATE.crate.needs` (the goals), `.given` (what
   invariants give), `.goals`, `.contracts`, `.types`, plus
   `RattleGenerated.Prelude` (`rattle/skills/rattle/SKILL.md:170-174`).
4. **Answers.** A proof is a value of the `needs` record type, written in
   `proofs/Lib.antt`; a `default_tactic` rule set tries every goal not answered
   by hand (`rattle/rattle/docs/GUIDE.md:145-180`).
5. **Loops.** Invariants and decreasing measures go in
   `proofs/Invariants.antt`; a loop is named after its `for` variable or a label
   (`rattle/skills/rattle/SKILL.md:158-168`).
6. **Unsafe code.** "Code that uses raw pointers needs a handwritten proof in
   separation logic, which is much more work" (`GUIDE.md:180`); the method is a
   script that steps through the function's MIR (`rattle/rattle/docs/BY_HAND.md`).
7. **The backend's theorem.** Proofs are about MIR; "the backend's theorem
   carries them down to the executable for programs without foreign code"
   (`rattle/rattle/README.md:10`). A verified build is "compiled whole, by its
   verdict" (`compiler/backend/README.md:35`).

### What a verified build guarantees

From `rattle/rattle/docs/THREAT_MODEL.md:9-16`: no undefined behavior for any
input and thread schedule; `main`'s contract holds; termination if `main` is
total. A verified program can still abort by running out of stack, heap or
threads, and "the backend's theorem allows a stack overflow at any call".

### What is trusted

`THREAT_MODEL.md:19-27`: AnTT's kernel, elaborator and cache; the front end
(source to MIR is "trusted to be correct"); the definitions (MIR semantics,
program logic, theorem statements, the standard library's contracts); the
machine model; the driver; the `rattle` executable itself ("not verified");
Bazel and its caches. The borrow checker and proof generator are **not** trusted,
since AnTT checks their output. "Known bugs in the front end" are acknowledged
(`THREAT_MODEL.md:61-63`).

## 4. The language, as it differs from Rust

From `GUIDE.md:195-283` and `REFERENCE.md:397-516`.

| Area | Rule |
|---|---|
| Operators | `+ - * -a` must not overflow; `/ %` need a non-zero divisor; `<< >>` need an in-range shift; `a[i]` needs `i` in bounds; `n as u8` must fit. **None is checked at run time.** Use `wrapping_add` and the like for wrapping. |
| Types | Linear unless `Drop`. A struct, enum, type parameter, closure parameter or `dyn` can't go out of scope unless it is `Drop` or `Copy`: write `#[derive(Drop)]`, `T: Drop`. |
| Panics | No unwinding; a panic kills the process with `SIGILL`; a stack overflow with `SIGTRAP`. |
| Generics | Compiled once, with types' sizes and methods passed at run time (like Swift); specialization is an optimization. An executable reserves 256 MiB of address space for the tables. |
| Unsized types | `str`, `[T]`, `dyn Trait` are not types; `&[T]` and `Box<dyn Trait>` are two-word library structs. |
| Threads | `Mutex<T, Leveled>` with lock levels for deadlock freedom; only a program whose `main` is `#[total]` is proved free of deadlock. |
| Pinning, async | Part of the language (`&pin mut`). |
| SIMD | `Simd<T, N>`; operators need no proof. |
| Marks | `#[total]` (doesn't panic, terminates), `#[never_panics]`, `#[unconfined]` (may exit and do IO); crate defaults `#![total]`, `#![never_panics]`. |

### How a clause sees a value

`rattle/skills/rattle/SKILL.md:142-156`: `u8`…`u64`, `usize` are `ℕ` (natural
numbers, `-` stops at 0); `i32` is `ℤ`; `bool` is `Bool`, not a proposition;
`Vec<T>` and `[T; N]` are `List T`; `&str` and `String` are their bytes; `x: &T`
is `x.now`; `x: &mut T` is `x.old` and `x.new`; `a & b` is `bit_and a b`;
`x << k` is `x * 2 ^ k % 2 ^ w`; `f(a, b)` is `f a b`. An `enum E` is
`types.E` of variants `types.K`.

### Invariants and models

A `ghost` field states a type's invariant; `impl Model for T` says what clauses
see a type as (`GUIDE.md:110-143`). A trait may have ghost members.

## 5. AnTT, the proof language

From `rattle/skills/antt/SKILL.md` and `antt/docs/primer.md`.

- Agda-like layout-driven syntax, Unicode operators written `◌+◌` in imports,
  `λ x. e`, `(x : A) → B`, `×` for conjunction (flat tuples `.0 .1 .2`), `⊎` for
  disjunction, `≡` and `refl`, `⊥`, `→`.
- **Definitions are shut.** A definition does not compute for its users, not
  even in its own file: `twice 2 ≡ 4` by `refl` is refused until `unfolding
  twice` stands under the signature. `abbrev` unfolds everywhere; `unfoldable
  pub` lets others open it. Open little (`SKILL.md:118-124`).
- Two kinds of `ℕ`: **native** (`Prim.Native.Nat`, for programs, arithmetic,
  `omega`/`grind`) and unary (`std.Nat`, for what counts in types). Rattle
  clauses use the native one (`SKILL.md:128-138`).
- Tactics are terms: `omega` (linear arithmetic), `grind`, `grind_qf`, `cc`,
  `rw`, `simp`, `grw`, `search`, `hlevel`, `first_of`. **No tactic does
  induction**: prove the lemma by clauses and list the recursive call
  (`rattle/skills/rattle/SKILL.md:178-182`).
- Limits: 50,000,000 steps per declaration (`SKILL.md:235`). "One of 3,000
  generated functions takes over half of AnTT's step limit, which `rattle` has
  no option to raise" (`REFERENCE.md:528`).
- Checking: `antt check src` exits 0 when accepted; `antt-project.json` names the
  project and its mounts (`SKILL.md:11-24`).

## 6. How a crate is laid out and built

`REFERENCE.md:9-54`, `rattle/rattle/bazel/rules.bzl`, `rattle/rattle/tests/outside/`:

```
CRATE/
  src/lib.rt | src/main.rt   the code and its contracts
  specs/Lib.antt             the definitions that contracts use (AnTT)
  proofs/Lib.antt            the answers to goals (AnTT); exports each `f-by_hand`
  proofs/Invariants.antt     loop invariants, measures, ghost arguments
  lemmas/                    proofs other crates may import
  BUILD.bazel                rattle_library(...) | rattle_binary(...)
```

- The rule's name is the crate's name. Its modules are `Rattle.NAME.specs.X`,
  `Rattle.NAME.crate.proofs.X`, and so on.
- `deps = ["@rattle//library/std"]` for a program that uses the heap or IO; a
  crate that depends on nothing above `core` is the nearest thing to `no_std`.
- `#![targets("x86_64-linux")]` fixes the pointer width; "That is the only
  target so far" (`REFERENCE.md:44`). Without it, goals must hold for a 32-bit
  `usize` too.
- An outside Bazel module depends on rattle with `bazel_dep(name = "rattle")`
  and `local_path_override(module_name = "rattle", path = ...)`
  (`rattle/rattle/tests/outside/MODULE.bazel`). Bazel version `9.3.1`
  (`rattle/rattle/.bazelversion`).
- Iteration: `bazel run //PACKAGE:NAME.dev` rechecks only what changed and
  prints each open goal with the facts it may use; `--only PREFIX` narrows it.
  `proved = False` skips proofs and nothing is then guaranteed
  (`GUIDE.md:30-33`).
- Rule attributes of note (`REFERENCE.md:56-77`): `o3`, `whole_program`,
  `profile`, `fuel`, `stack_size`, `processor` ("Which processor's `asm fn`s run
  their code. A verdict with such code holds only there"), `const_eval`,
  `proved`, `unproved`, `axioms`, `logic`, `large`, `threads`.
- An AnTT library of one's own is a `rattle_logic` listing `libraries =
  {"//target": "MountName"}`, given as the `logic` of the crate and of each
  crate above it (`REFERENCE.md:38-40`, `rattle/rattle/examples/exprc/BUILD.bazel:7-26`).

## 7. The library's contracts

`rattle/rattle/library/core/README.md:175-198`: "Integers' arithmetic, division,
shifts, powers, logarithms and roots have exact contracts"; every integer "says
what its bytes are". Examples read in the source:

- `wrapping_add` — `ensures value { result ≡ (self + other) % 2 ^ bits }`
  (`core/src/num/unsigned/arithmetic.rt:16-20`).
- `rotate_right` — `result ≡ specs.bits.rotate_right bits self amount`
  (`core/src/num/bits.rt:44-45`).
- `to_be_bytes` — `result ≡ specs.bits.big_endian $bytes self`
  (`core/src/num/bytes.rt:12-13`).

So a bit-twiddling function such as SHA-256 can be given the contract
`result ≡ specs.sha256 message`, with `specs.sha256` a transcription of the
standard in AnTT, and the standard's published vectors become theorems.

**Methods that do not exist** (grep of `rattle/rattle/library/{core,alloc,std}/src`):
`copy_from_slice`, `fill` on a slice or array, `as_chunks`, `as_chunks_mut`.
Ported code writes explicit index loops for these. `split_at_mut`, `min`,
`saturating_sub`, `wrapping_mul`, `to_be_bytes`, `from_be_bytes` exist.

## 8. `asm fn`

`rattle/rattle/logic/assembly/README.md`: a function "with machine code that is
proved to give the same answer" as a Rattle reference body. The code is a term
of AnTT, a list of instructions (`:25-27`).

What limits it, which is what a kernel needs past:

- "It is no way out of the language: the code can only compute on its
  arguments" (`:3`).
- One calling convention: arguments in `rdi, rsi, rdx, rcx, r8, r9`, result in
  `rax`; the code must restore `rbx, rbp, rsp, r12`–`r15`; its frame is the
  1,024 bytes below `rsp` (`:58-60`).
- "There is no `push`, `pop` or integer division"; "It calls nothing"; "A signal's
  handler would overwrite the frame. No verdict covers a program that has one"
  (`:66-71`).
- A few thousand instructions work; at 30,000 AnTT runs out of stack (`:69`).

There is therefore today no verified way to write an interrupt entry stub, a
context switch, or any privileged instruction (`cli`, `hlt`, `wrmsr`, a control
register write, port I/O).

## 9. What Rattle lacks for a kernel

**Targets.** One, `x86_64-linux`, a Linux process. The processor is assumed to
be x86-64-v3: "We assume an x86-64-v3 processor that our model covers"
(`THREAT_MODEL.md:33`), and the backend's feature list is
`[sse3, ssse3, sse41, sse42, popcnt, lzcnt, bmi1, bmi2, avx, avx2, fma]`
(`compiler/backend/refinement/assembly/specs/Features.antt:9-11`). Running the
compiler itself needs "x86-64 Linux with AVX2" (`rattle/rattle/README.md:31`).

**Language.** From `REFERENCE.md:520`: "There is no `static mut`, `union`,
`repr(packed)`, `repr(C)` or 128-bit `repr` on an enum, `asm!`, `core::arch` or
`include_bytes!`, and no procedural macro, build script or package manager.
`GlobalAlloc`, `read_volatile`, `#[link]`, `extern "system"` and statics in
`extern` blocks are refused too."

**Library.** `os::linux` has only some system calls and not `mmap`, `mprotect`,
`sigaltstack` or `io_uring` (`REFERENCE.md:521`); `String`, the maps, `VecDeque`,
`Rc` and `Arc` don't take an allocator; most of the library has no functional
contract (`REFERENCE.md:522`). "No access is volatile" (`library/core/README.md:169`).

**Logic and backend.** They are shaped around a Linux process: the logic has a
`linux` library for "Linux's system calls, and the host that programs link
with" (`logic/README.md:23`) and `linux/signatures`, `linux/inputs`
(`logic/README.md:56`); the backend's refinement has `linux/`, `model/process/`
and `threads/` layers (`compiler/backend/refinement/`); every compiled function
"requires a page size that is a multiple of 4,096" (`logic/README.md:210`); a
panic is `SIGILL` and a stack overflow `SIGTRAP`.

**The authors' own list.** `README.md:86`: "Rattle for kernel development: Rattle
is ideal for high assurance kernel development but needs a freestanding target,
model of the hardware, and assembly stubs that don't conform to the calling
convention." Also: only one architecture (`README.md:87`), and no package
manager (`README.md:90`).

**Cost of proving.** The reference `Vec` crate is 90 lines of Rattle
(`rattle/rattle/tests/programs/vec/vec/src/lib.rt`) against 2,021 lines of specs
and proofs in 11 files, one proof file importing some 80 modules
(`proofs/Methods.antt:5-80`).

## 10. What already leans toward a kernel

- `core` "needs no operating system": "no heap, lock or thread local, and its
  proof assumes no threads or mapping. Its one system call is a panic's
  `report`, which a platform may leave doing nothing … Nothing links it into a
  kernel yet, since the only host is Linux and every crate's MIR is type-checked
  for that target" (`library/core/README.md:12-13`).
- That platform exists as a seed: `logic/statements/src/Linking/Bare.antt:5` —
  "The table for a platform with no system calls, such as a kernel. A panic's
  report does nothing there." It defines `bare_calls`, `silent_report` and the
  host fact `reports_silently`.
- "A target may lack mapping, threads, thread locals or system calls, and each
  rule asks only for the one that it uses" (`logic/README.md:208`).
- The machine below Linux is modelled: `x86-model` boots Linux "from reset to a
  shell on four processors" (`README.md:57`), so privileged execution, paging
  and interrupt delivery have a formal semantics in AnTT already, under
  `x86-model/x86` as distinct from `x86-model/x86-user`.
- The Rust dialect (`#![dialect(Rust)]` or a `.rs` file) gives memory-safety
  proofs with no contracts (`GUIDE.md:35-48`): a route to port F's safe code
  first and add contracts afterwards.

## 11. Building and running the toolchain

`rattle/rattle/README.md:29-62`, `rattle/rattle/bootstrap.sh`:

| Need | For |
|---|---|
| x86-64 Linux **with AVX2**, 16 GiB RAM, ~10 GB disk, gcc, Bazelisk installed as `bazel` | running the compiler, the first build of the logic and library ("about 5 minutes on 12 cores") |
| rustup, **32 GiB RAM**, `../x86-model` present, Bash ≥ 4.4 | `./bootstrap.sh`: **four to six hours on 12 cores**; "A healthy run can be silent for an hour" |
| `rustup target add x86_64-unknown-linux-musl` in `antt/` | before `bootstrap.sh` |
| Rust `nightly-2026-08-15` (`antt/rust-toolchain.toml`) | what AnTT is built with |

The bootstrap's stages (`rattle/rattle/bootstrap.sh:5-10`): stage 0 is AnTT,
built by Cargo; stage 1 a slow compiler with no prover that AnTT builds; stage 2
the whole compiler; stages 3–5 dev and O3 rebuilds, of which "the two have to be
equal, byte for byte". After editing the compiler or the logic, `./bootstrap.sh
build/rattle` rebuilds from the existing compiler "in about 45 minutes".

AnTT alone: `cargo build --release -p antt -p antt-core` in `antt/`, "about 15
minutes and 9 GiB of memory" (`antt/README.md:59`). Its release profile is
`lto = "fat"`, `codegen-units = 1` (`antt/Cargo.toml:134-142`);
`bootstrap.sh` relaxes that to `lto=false`, `codegen-units=16` when a compiler
is given, which is the profile `rex/tools/build_antt.sh` uses on a small machine.

## 12. Habits that will bite when porting Rust

`rattle/skills/rattle/SKILL.md:212-222`: a struct, enum, type parameter,
closure parameter or `dyn` can't go out of scope unless `Drop` or `Copy`;
iterator chains, `&mut`-capturing closures, `dyn`, `Cell` and match guards are
hard to prove things about (use `for` loops, generics, `&mut`, plain arms); raw
pointers need a proof by hand; `println!` needs `#[unconfined]`; a name in a
clause's pattern binds a variable, so `Some LIMIT ↦ ..` matches anything.
"Never get a pass by weakening a contract, strengthening a `requires`, or adding
`proved = False`, `unproved` or `axioms`, unless you were asked to"
(`SKILL.md:24`).

