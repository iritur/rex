// SPDX-License-Identifier: Apache-2.0 OR MIT

//! rex:skeleton

//! A topology from a root: refold the boot module, route what it declares,
//! bind drivers by property, and leave a failed driver's subtree unstarted.
//!
//! The twin of F's `user/assembler` (`f-assembler`), and nothing of it is here
//! yet. This file is the slot the port lands in: `rx port import
//! user/assembler -write` brings F's files across, as Rust in Rattle's
//! dialect. A file that still begins with the `rex:skeleton` line is replaced
//! by that; a file without it is a port in progress and is never touched.

