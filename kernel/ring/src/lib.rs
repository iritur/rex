// SPDX-License-Identifier: Apache-2.0 OR MIT

//! rex:skeleton

//! The universal system interface. One implementation, used by both kernel and
//! user space.
//!
//! The twin of F's `ring` (`f-ring`), and nothing of it is here yet. This file
//! is the slot the port lands in: `rx port import ring -write` brings F's files
//! across, as Rust in Rattle's dialect. A file that still begins with the
//! `rex:skeleton` line is replaced by that; a file without it is a port in
//! progress and is never touched.

