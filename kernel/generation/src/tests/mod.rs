// SPDX-License-Identifier: Apache-2.0 OR MIT
//! The crate's unit tests.
//!
//! F held these in `generation/tests/` — three files against the crate's
//! public surface, and no inline module in `src/`. Here they sit inside the
//! crate, because `rx_test` runs what the crate carries, and a crate whose
//! only tests stayed outside it is a crate the gate cannot see: the abi
//! lesson, one step earlier. The files are F's own, renamed into the crate
//! (`f_generation` became `crate`) and otherwise untouched.

mod divergence;
mod root;
mod select;
