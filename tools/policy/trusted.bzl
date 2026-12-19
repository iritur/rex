# SPDX-License-Identifier: Apache-2.0 OR MIT

"""What a verdict does not cover. RFC 0003.

Every build rule reads this file and refuses, where it loads, what only the
entries below may do. A crate outside `packages` may not be built unproved,
leave a module unproved, use an axiom, call foreign code or hold machine code
of its own. Nothing here is trusted because it is listed; it is listed because
it is trusted, so the list is what a reader audits and what `rx lint frame`
holds the tree to.

To widen the base is an RFC, never a diff to this file alone.
"""

TRUSTED = struct(
    # Packages whose code a verdict does not cover: hand-written machine code
    # and the stubs that call it. `kernel/entry/` holds what Rattle cannot
    # express today: boot entry, interrupt entry and exit, context switch, port
    # and model-specific register access. docs/port/freestanding.md says which.
    packages = ["//kernel/entry"],

    # The logic's axioms any crate may use, by whole name. Empty: our logic,
    # standard library and compiler use none, and so do we.
    axioms = [],

    # Crates that may call foreign code (`cc_deps`, `rust_deps`). None may: a
    # foreign function's contract is an axiom, and one false axiom voids every
    # guarantee, including memory safety.
    foreign = [],
)
