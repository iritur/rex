// SPDX-License-Identifier: Apache-2.0 OR MIT

//! rex:skeleton

//! The semantic tree the system owns, and the handle an application holds to
//! it.
//!
//! The twin of F's `semantic` (`f-semantic`), and nothing of it is here yet.
//! This file is the slot the port lands in: `rx port import semantic -write`
//! brings F's files across, as Rust in Rattle's dialect. A file that still
//! begins with the `rex:skeleton` line is replaced by that; a file without it
//! is a port in progress and is never touched.

