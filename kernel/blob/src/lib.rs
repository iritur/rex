// SPDX-License-Identifier: Apache-2.0 OR MIT

//! rex:skeleton

//! Content-defined chunking, and the store built on it. A blob is named by
//! what it contains.
//!
//! The twin of F's `blob` (`f-blob`), and nothing of it is here yet. This file
//! is the slot the port lands in: `rx port import blob -write` brings F's files
//! across, as Rust in Rattle's dialect. A file that still begins with the
//! `rex:skeleton` line is replaced by that; a file without it is a port in
//! progress and is never touched.

