// SPDX-License-Identifier: Apache-2.0 OR MIT

//! rex:skeleton

//! The semantic vocabulary an application declares, and what a projection is
//! allowed to do with it.
//!
//! The twin of F's `interface` (`f-interface`), and nothing of it is here yet.
//! This file is the slot the port lands in: `rx port import interface -write`
//! brings F's files across, as Rust in Rattle's dialect. A file that still
//! begins with the `rex:skeleton` line is replaced by that; a file without it
//! is a port in progress and is never touched.

