// SPDX-License-Identifier: Apache-2.0 OR MIT

//! rex:skeleton

//! SHA-256, once. Every content address in the system is this function.
//!
//! The twin of F's `hash` (`f-hash`), and nothing of it is here yet. This file
//! is the slot the port lands in: `rx port import hash -write` brings F's files
//! across, as Rust in Rattle's dialect. A file that still begins with the
//! `rex:skeleton` line is replaced by that; a file without it is a port in
//! progress and is never touched.

