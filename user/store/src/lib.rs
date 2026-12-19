// SPDX-License-Identifier: Apache-2.0 OR MIT

//! rex:skeleton

//! The component a place holds. Spawned from a manifest, killed, and spawned
//! again.
//!
//! The twin of F's `user/store` (`f-store`), and nothing of it is here yet.
//! This file is the slot the port lands in: `rx port import user/store -write`
//! brings F's files across, as Rust in Rattle's dialect. A file that still
//! begins with the `rex:skeleton` line is replaced by that; a file without it
//! is a port in progress and is never touched.

