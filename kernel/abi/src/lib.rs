// SPDX-License-Identifier: Apache-2.0 OR MIT

//! rex:skeleton

//! Wire types crossing a trust boundary: `repr(C)`, fixed-width, no generics,
//! no Drop.
//!
//! The twin of F's `abi` (`f-abi`), and nothing of it is here yet. This file
//! is the slot the port lands in: `rx port import abi -write` brings F's files
//! across, as Rust in Rattle's dialect. A file that still begins with the
//! `rex:skeleton` line is replaced by that; a file without it is a port in
//! progress and is never touched.

