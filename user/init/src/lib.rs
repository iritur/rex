// SPDX-License-Identifier: Apache-2.0 OR MIT

//! rex:skeleton

//! The first user component. Holds only what it was granted.
//!
//! The twin of F's `user/init` (`f-init`), and nothing of it is here yet. This
//! file is the slot the port lands in: `rx port import user/init -write` brings
//! F's files across, as Rust in Rattle's dialect. A file that still begins with
//! the `rex:skeleton` line is replaced by that; a file without it is a port in
//! progress and is never touched.

