// SPDX-License-Identifier: Apache-2.0 OR MIT

//! rex:skeleton

//! The read path: a hash to a zone and an offset, and the device landing the
//! bytes in the caller's own registered buffer.
//!
//! The twin of F's `user/objects` (`f-objects`), and nothing of it is here yet.
//! This file is the slot the port lands in: `rx port import user/objects
//! -write` brings F's files across, as Rust in Rattle's dialect. A file that
//! still begins with the `rex:skeleton` line is replaced by that; a file
//! without it is a port in progress and is never touched.

