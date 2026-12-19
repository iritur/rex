// SPDX-License-Identifier: Apache-2.0 OR MIT

//! rex:skeleton

//! Paths, metadata and declared attributes to hashes. A library the caller
//! links, not a service it calls.
//!
//! The twin of F's `index` (`f-index`), and nothing of it is here yet. This
//! file is the slot the port lands in: `rx port import index -write` brings
//! F's files across, as Rust in Rattle's dialect. A file that still begins with
//! the `rex:skeleton` line is replaced by that; a file without it is a port in
//! progress and is never touched.

