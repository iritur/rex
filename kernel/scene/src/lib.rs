// SPDX-License-Identifier: Apache-2.0 OR MIT

//! rex:skeleton

//! The retained scene graph: deltas in, no pixel buffers. One fixed allocation,
//! and a commit is atomic or it is nothing.
//!
//! The twin of F's `scene` (`f-scene`), and nothing of it is here yet. This
//! file is the slot the port lands in: `rx port import scene -write` brings
//! F's files across, as Rust in Rattle's dialect. A file that still begins with
//! the `rex:skeleton` line is replaced by that; a file without it is a port in
//! progress and is never touched.

