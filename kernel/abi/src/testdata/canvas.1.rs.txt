// SPDX-License-Identifier: Apache-2.0 OR MIT
//! What a self-rendering surface declares besides its pixels, and the floor
//! below which it is not a canvas but an escape.
//!
//! Section 13 of `docs/design/ring-scene-boot.html` calls this the case that
//! sank every predecessor. An audio timeline or a 3-D viewport draws its own
//! pixels, and if such a node becomes an opaque rectangle then every projection
//! except the local display goes blind exactly where the application's real work
//! happens — at which point the thesis is true of toolbars and dialogs and of
//! nothing anybody opened the application for. The design's answer is that a
//! canvas declares *both* its rendering *and* a semantic model of its content,
//! and it states the test so that it can fail: **can an agent select the clip
//! between 4.2 s and 6.8 s on track 3, and can a screen reader describe it,
//! without either one seeing a single pixel?**
//!
//! That sentence is a test in this module, with those numbers, and it is the
//! exit of `E3-D02` in executable form. It is worth more than five tests that
//! paraphrase it, because it is the design document's own falsification: if it
//! ever goes red, the thing that has failed is the pillar and not the test.
//!
//! # The floor
//!
//! The hard question this module exists to answer is not *how does a timeline
//! declare itself* — it is **what must any canvas declare to be admitted at
//! all**. A canvas that declares nothing is the opaque rectangle, and a canvas
//! that declares almost nothing is the opaque rectangle with a caption. So the
//! floor is stated as four clauses, and all four are enforced rather than
//! recommended:
//!
//! 1. **Which surface.** The declaration names the [`Role::Canvas`] node it is
//!    about, and that node is in the tree and is a canvas.
//! 2. **In what dimension.** The ordered dimension its content is placed in, and
//!    the scale of that dimension — here a [`TimeBase`]. A number with no
//!    declared base is a number no projection can say out loud.
//! 3. **What is selected in it.** A [`Selection`], which may be
//!    [`Selection::NOTHING`] — but *nothing is selected* is a statement, and
//!    saying nothing is not.
//! 4. **Where every occupant it declares sits, and at least one occupant, and
//!    nothing under it that cannot be placed at all.** Every [`Role::Clip`] and
//!    [`Role::Marker`] the tree declares under that canvas has a placement in
//!    the dimension; a canvas that places none at all is refused outright; and
//!    the canvas's subtree holds nothing but lanes, clips and markers. This is
//!    the clause that does the work, and it is
//!    the one `node.rs` cannot enforce: a canvas may satisfy
//!    [`crate::node::check`] — children exist, nothing is misplaced — and still
//!    be opaque, because knowing that a clip exists is not knowing when it is.
//!
//! The first three are the arguments of [`Arrangement::declaring`], so they
//! cannot be omitted or defaulted. The fourth is checked against the tree by
//! [`Arrangement::admit`], because it is a statement about two things at once.
//!
//! ## Why clause 4 has a second half
//!
//! Because without it the clause is met by declaring nothing, and RFC 0078
//! contains the argument against itself: *the cheapest possible compliance with
//! a rule about children is to declare children, and a rule whose cheapest
//! compliance is worthless is a rule that teaches applications to comply
//! worthlessly*. That is said there about [`crate::node::Defect::EmptyCanvas`],
//! and the first version of this module then made the identical mistake one
//! level up — a canvas declaring one empty [`Role::Track`] and placing nothing
//! satisfied every clause and was admitted as a full [`Participating`]. That is
//! the whole sequence drawn in pixels with a caption under it: one node, no
//! content, four clauses green. The cheapest escape must not also be the
//! cheapest compliance, so [`Escape::NothingPlaced`] refuses it.
//!
//! The price is named rather than hidden. **An application whose canvas is
//! genuinely empty — a new project, three lanes, nothing on them — is refused,
//! and has to declare that node as the [`Role::Group`] it currently is until it
//! has content.** That is the trade RFC 0077 already made when it refused a
//! childless canvas, taken one step further for the same reason, and it is not
//! free: the node's role changes the moment the first clip lands. Its
//! [`NodeId`] does not, which is what makes the change survivable, and RFC 0078
//! carries the reversal condition — the first application for which that role
//! change costs a projection something real.
//!
//! ## Why clause 4 is also about what is not a clip
//!
//! Because the clause counts clips and markers, and the vocabulary does not make
//! a canvas's children be clips and markers. [`Role::List`], [`Role::Group`],
//! [`Role::Item`], [`Role::Text`], [`Role::Image`] and [`Role::Command`] all
//! satisfy `accepts_parent(Some(Canvas))`, so the same argument that closed the
//! zero-occupant case arrives one level down: place one token clip, meet every
//! clause, and declare the content the canvas actually draws as a list hanging
//! off the canvas, placed nowhere and asked nothing. The floor would be a form
//! filled in with a clip.
//!
//! So the canvas's subtree is closed to the three roles the dimension has a
//! place for — a lane, a clip, a marker — and anything else under it is
//! [`Escape::Unplaceable`]. The price, again named rather than hidden: **a
//! canvas may not carry a caption, a legend, an overlay button or a group of
//! them among its descendants.** Those are real things applications draw over
//! timelines, and the declaration for them is a sibling of the canvas rather
//! than a child — which is where a projection that lays out a surface would
//! rather find them anyway, since a node inside a canvas is a node the
//! application claims to be drawing itself. A name for the canvas is a
//! [`Role::Label`] beside it pointing with
//! [`crate::node::Relation::LabelledBy`], which is how the vocabulary already
//! spells naming. RFC 0078 carries the reversal condition: the first canvas
//! whose overlay genuinely belongs inside it.
//!
//! # Why the floor is a type and not a rule
//!
//! Every query in this module is a method on [`Participating`], and the only way
//! to obtain one is [`Arrangement::admit`]. There is no way to ask which clip is
//! at 5 s of a canvas that has not met the floor, because the value that answers
//! the question cannot be constructed. A projection that wants to present a
//! canvas must therefore handle [`Escape`] — and the name of that type is the
//! reading section 13 asks for: **every escape into canvas is a bug report about
//! the vocabulary rather than an application's choice**, so every way of failing
//! to participate is spelled as one word, in one enum, whether it failed when it
//! was written or when it was checked.
//!
//! A convention would have been cheaper and would have failed the way
//! conventions fail: the declaration that omits the placements is the one
//! written last, under pressure, by somebody who has the pixels working. The
//! escape hatch is never a feature anybody asks for — it is the shape of what is
//! left when a deadline removes everything that was not enforced.
//!
//! # Where the pixels are, and why this module can hold one without looking
//!
//! Section 13's sentence has two halves, and the second is the one a module
//! building the first will forget: a canvas declares *both* its custom rendering
//! *and* a semantic model of its content. The rendering is not invented here,
//! because the vocabulary already has the word. [`crate::node::Content::Media`]
//! is *pixels or samples the application holds elsewhere, named by capability*,
//! and a canvas carrying one is saying **these pixels are mine, here is the
//! handle**. [`Participating::rendering`] is how a projection asks for it.
//!
//! Nothing here resolves that handle, decodes it, or derives an answer from it,
//! and that is the property rather than the limitation: every query below is
//! answered from the declaration, so a consumer that cannot render — a screen
//! reader, an agent, a test, a remote client — gets the same answers as the
//! display, and the display keeps pixels nobody else has to understand. The two
//! halves touch at exactly one point, which is that declaring the first half
//! obliges nothing and declaring *neither* half is refused: a rendering with
//! nothing placed under it is the opaque rectangle wearing a capability, and
//! that is what clause 4's second half is for.
//!
//! # Addressable is not scriptable, and they are asked separately
//!
//! Locating a clip and being able to do something to it are two facts, and a
//! module that demonstrated only the first would have met half of what the exit
//! asks. [`Participating::operable`] is the second: for a node this canvas
//! declares, it answers what an agent may invoke on it — the capability the node
//! carries, whether the application currently declares it operable, or
//! [`Operable::Inert`] for one carrying nothing. The same answer rides on every
//! [`Phrase`], so a consumer that linearised the canvas can act on what it heard
//! without walking the tree again. That is the difference between a description
//! and a script.
//!
//! **It is asked of a canvas, and this module offers no way to ask it of a
//! node.** The answer is computed from the node's own declaration, and that
//! computation is private: there is no `Operable::of(node)` for a caller to
//! reach for, because a module publishing one would be publishing exactly the
//! answer [`Participating::operable`] refuses — what may be invoked on a node no
//! canvas admitted. For one round that is what this module was: the scoped
//! method, and the unscoped read public beside it with the refusal documented
//! over it. The same rule reaches the other questions —
//! [`Participating::lane_of`] and the three queries over a lane refuse a node or
//! a lane this canvas does not declare, rather than answering [`Sole::Nothing`],
//! which is a real answer about a real lane and not a way of saying *not mine*.
//!
//! **Carrying an intent is deliberately not a fifth clause of the floor.** A
//! read-only timeline is real — a review copy, a locked lane, a render preview —
//! and `node.rs` spells read-only as the absence of an intent. A floor demanding
//! one would refuse an honest declaration in order to catch a dishonest one,
//! which is the trade this module refuses everywhere else. What it does instead
//! is make the difference *sayable*: an inert occupant answers `Inert`, not
//! silence, so a projection can tell *nothing to invoke here* from *nobody
//! asked*.
//!
//! # Why the time base is the application's, and why it is not milliseconds
//!
//! A timeline's time base is a real decision and not a formatting detail, which
//! is why it is clause 2 of the floor and not a constant in this file.
//!
//! Start with what is not available: 4.2 and 6.8 are not expressible in this
//! tree. RFC 0004 forbids the two floating-point types outright — the two
//! architectures do not agree on them — so every time here is an integer, and an
//! integer is a time only once something says what one of them is worth. The
//! lazy answer is the millisecond, and it is wrong for exactly the case this
//! module exists for. Audio at 48 kHz has a sample every 20.83 µs; video at
//! 30000/1001 frames a second has a frame every 33.3667 ms. A base that cannot
//! name a sample boundary makes every cut an approximation, and the
//! approximation is invisible: the agent asks for the clip between 4.2 s and
//! 6.8 s, gets one that begins a sample away from where the application believes
//! it begins, and nobody finds out until something is rendered and clicks.
//!
//! So the base travels with the declaration, as ticks per second, and
//! [`TimeBase::FLICKS`] is offered because it has the property worth wanting: at
//! 705 600 000 ticks a second, one frame at 24, 25, 30, 48, 50, 60, 90, 100 or
//! 120 frames a second — and at NTSC's 30000/1001 — is a whole number of ticks,
//! and so is one sample at 8, 16, 22.05, 24, 32, 44.1, 48, 88.2 or 96 kHz.
//! [`TimeBase::names`] is that property, asked as a question, and it takes the
//! rate as **a numerator and a denominator** because the rate that makes the
//! question worth asking is not an integer. A predicate that could only be given
//! `29_970` would answer *false* for NTSC — a rate this base names exactly — and
//! would send an application off to declare a base it does not need. Choosing a
//! base is choosing what can be named exactly, and an application whose content
//! this one does not divide should declare its own rather than round into ours.
//!
//! [`Ticks`] is signed, which is a decision and not a default: a count-in, a
//! pre-roll and a clip dragged left of the origin are all real, and a base that
//! cannot express time before zero forces the application to move the origin,
//! which changes every other number it has already declared.
//!
//! # Why a time is stated twice, in two units
//!
//! The declaration holds ticks; a description holds seconds. That is duplication
//! only if both are authored, and only one is: [`Spoken`] is computed from the
//! ticks and the base at the moment a projection asks, by
//! [`TimeBase::seconds_from_ticks`], and it exists because a screen reader does
//! not know what a flick is and should not have to. The conversion is exact
//! whenever the base divides the value — which is what choosing a base is for —
//! and truncates toward zero otherwise, which is said here because a description
//! that rounds is still a description, while a *declaration* that rounded would
//! be a lie every projection would then repeat faithfully.
//!
//! # Why the selection is a stretch of the dimension, not a set of clips
//!
//! [`crate::node::StateSet::SELECTED`] already exists, and a selection stored in
//! both places would be one fact spelled twice, which RFC 0077 refuses elsewhere
//! for good reasons. It is not spelled twice here, because these are two
//! different facts. *This clip is selected* is a property of a clip, and the
//! vocabulary holds it. *4.2 s to 6.8 s on this lane is selected* is a property
//! of the **dimension**; it may cover no clip at all, or half of one, and there
//! is nowhere in the vocabulary to put it — which is precisely why a timeline
//! sank predecessors that had only node state. A ripple delete over an empty
//! stretch is a real operation on a real selection containing nothing.
//!
//! The two meet at [`Participating::selected`], which answers *which occupants
//! does this stretch touch* — and that is the join an agent uses: select a
//! range, learn an identity, invoke the capability that identity carries. The
//! agent never names a pixel and never names an index.
//!
//! # What a viewport would need, and why it is not built here
//!
//! Section 13 names two canvases and this module builds one. A viewport declares
//! objects, a camera and a selection, and the first two are not [`Extent`]s.
//!
//! The floor's four clauses hold for it unchanged, which is the useful part of
//! having stated them abstractly: a viewport names its surface, declares the
//! dimension its objects are placed in, declares what is selected, and places
//! every object it declares. What differs is clause 2 and only clause 2 — a
//! bounded region of three ordered dimensions rather than one — and with it
//! every query built on [`Extent::covers`] and [`Extent::overlaps`].
//!
//! It is not built for the reason `ladder.rs` gives for the third thing a rung
//! does not carry: the guess would be frozen. There is no corpus of declared
//! viewports, a three-dimensional extent invented now would have to be satisfied
//! by a compositor that does not exist, and a wrong guess in this crate is worse
//! than an absent one because everything downstream would have to honour it. The
//! camera is worse still, and it is worth naming the difficulty rather than
//! leaving it to be discovered: **a camera is a projection**, and part III's
//! whole claim is that the system owns projection. A declared camera is either a
//! coordinate — which section 11 forbids in the same sentence that forbids
//! `x = 340` — or a semantic statement, *looking at this object, from its
//! front*, which is the right shape and whose vocabulary nobody has. A viewport
//! also linearises differently: the order a screen reader reads a timeline in is
//! the order its author declared it, while a scene's is a graph of *in front of*
//! and *behind*, which the vocabulary would express with
//! [`crate::node::Relation`]s and not with a sequence.
//!
//! A trait over *any* canvas kind was refused, and the reason is worth keeping.
//! Such a trait must name the type of *where an occupant sits*, and that type is
//! exactly what differs between the two cases — so it is either an associated
//! type, which makes the dimension open and hands every projection an extent it
//! may not understand, or it is erased behind a box, which this crate has no
//! allocator for. An open dimension is the open vocabulary again, arriving
//! through the type system. When there are two kinds, the shared part will be
//! the floor, and the floor is four sentences rather than a trait.
//!
//! # What this module is not
//!
//! It is not a transport, and its capacities say so. [`PLACED_MAX`] is 64, which
//! is a screen of a timeline and not a timeline: a two-hour sequence has
//! thousands of clips, and an application with more occupants than fit must
//! declare the window it is showing. That windowing is a real decision this
//! module deliberately does not take, because it belongs with the delta protocol
//! that does not exist yet — and it is not a canvas problem in any case, since a
//! list of ten thousand rows asks the vocabulary the same question. RFC 0078
//! records it as the first thing a corpus will press on.

use crate::node::{
    CapRef, Content, Defect, Node, NodeId, Quantity, Role, StateSet, Text, Unit, check, children,
    find,
};

/// The most occupants one canvas may place.
///
/// Sixty-four is what a person can look at, not what a sequence can contain.
/// The bound is honest about what this module is: a declaration structure in a
/// crate with no allocator and no wire, sized so that an [`Arrangement`] stays a
/// couple of kilobytes and can live on a stack. An application that needs more
/// is declaring a window of its content rather than all of it, and *which*
/// window is a question for the transport. See the module's last section.
pub const PLACED_MAX: usize = 64;

/// How many decimal places of a second a description carries.
///
/// Three: a millisecond. Below it no description is actionable — a screen reader
/// saying *four point two zero zero zero zero one seconds* has said less than
/// one saying *4.2* — and above it a projection would be reading out digits that
/// exist only because the base does not divide. The *declaration* keeps every
/// tick either way; this is the scale of what is said about it, and nothing
/// computes from it.
pub const SPOKEN_DECIMALS: u8 = 3;

/// The finest scale a conversion will accept, in decimal places of a second.
///
/// Nine is a nanosecond, which is finer than one tick of any base anybody has
/// used, and it is where the arithmetic in [`TimeBase::ticks_from_seconds`]
/// stops being provably free of overflow in a 64-bit integer. Refusing past it
/// is cheaper than a saturating answer somebody would have to notice.
pub const DECIMALS_MAX: u8 = 9;

/// Why this canvas is not a participant.
///
/// One enum for three kinds of failure — a declaration that is malformed, a
/// declaration that is incomplete, and a question this canvas has no standing
/// to answer — because section 13 reads the first two the same way: a canvas
/// that cannot be asked what is in it is an escape, and *how* it got that way is
/// an implementation detail of the mistake. Every variant names the node it is
/// about wherever there is one, so that the answer to *which* does not need a
/// second pass.
///
/// The third kind is four variants and not one, which is worth counting here
/// because the argument for folding them in rests on the count.
/// [`NotOfThisCanvas`](Self::NotOfThisCanvas) and [`NotALane`](Self::NotALane)
/// are asked of a canvas about somebody else's node; [`NoRoom`](Self::NoRoom) is
/// about the buffer a caller offered; [`Unsayable`](Self::Unsayable) is about a
/// conversion a description asked for. None of them is a property of any
/// declaration, and they live here rather than in a second error type for the
/// reason this crate gives for everything it declines to say twice: a caller
/// already handles `Escape`, and a second error type is a second mechanism where
/// one was enough. `NotALane` is both kinds at once — it refuses a selection
/// that names a foreign lane and a query that asks about one — which is the
/// clearest argument there is against splitting the enum along that line.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Escape {
    /// A base of zero ticks a second. A dimension with no scale is not a
    /// dimension, and every number placed in it would mean nothing.
    NotATimeBase,
    /// An extent whose end does not follow its start. A point in the dimension
    /// is a [`Role::Marker`], which the vocabulary already has a word for.
    NotAnExtent,
    /// More placements than [`PLACED_MAX`].
    TooManyPlacements,
    /// One occupant placed twice. Two answers to *when is this* is no answer,
    /// and it is refused where it is written rather than where it is read.
    PlacedTwice(NodeId),
    /// The declaration names a node that is not a [`Role::Canvas`] in this tree.
    NotACanvas(NodeId),
    /// A lane that is not a [`Role::Track`] of this canvas — confined to by a
    /// selection, or asked a question about. Another canvas's track is refused
    /// by this too: it is a lane, and it is not one this canvas may answer for.
    NotALane(NodeId),
    /// A placement names something that is not a clip or a marker of this
    /// canvas.
    NotAnOccupant(NodeId),
    /// A clip placed at an instant, or a marker placed over a span. A clip with
    /// no duration and a marker with one are both somebody meaning the other.
    Mistimed(NodeId),
    /// **The floor.** A clip or a marker this canvas declares that the
    /// arrangement places nowhere: the node exists, the pixels exist, and where
    /// it is does not. This is the escape [`crate::node::check`] cannot see.
    Unplaced(NodeId),
    /// **The floor's other half.** A canvas that places nothing at all, which
    /// meets the clause above by having nothing to meet it with. It is the
    /// cheapest escape on offer — one empty lane under a canvas that draws the
    /// whole sequence itself — and refusing it costs a genuinely empty canvas
    /// too. See the module's *Why clause 4 has a second half*.
    NothingPlaced(NodeId),
    /// **The floor's scope.** A node under this canvas whose role the dimension
    /// cannot hold: anything that is not a lane, a clip or a marker. The
    /// vocabulary lets a [`Role::List`] or a [`Role::Group`] sit under any
    /// parent, so without this a canvas places one token clip and hangs the
    /// content it actually draws off itself as a list, which clause 4 never
    /// looks at. See the module's *Why clause 4 is also about what is not a
    /// clip*.
    Unplaceable(NodeId),
    /// A question about a node this canvas does not declare. Not a defect in
    /// anything: an answer this canvas has no standing to give, said out loud
    /// rather than returned as an absence a caller would read as *no*.
    NotOfThisCanvas(NodeId),
    /// A linearisation was offered less room than the content needs. A
    /// description that stops halfway says the content ends where the buffer
    /// did, so it is refused rather than truncated — [`Participating::phrases`]
    /// says how much room is enough.
    NoRoom,
    /// A time this base can hold but a description cannot express at
    /// [`SPOKEN_DECIMALS`].
    ///
    /// Unreachable at [`TimeBase::FLICKS`] for any tick count an `i64` holds,
    /// and that is a property of the base rather than of this module: at
    /// 705 600 000 ticks a second the whole-seconds term tops out near
    /// 1.3 × 10¹³, nowhere near overflowing. It is reachable at a coarse base
    /// the *application* declares — at one tick a second it takes some
    /// 9.2 × 10¹⁵ seconds, about 292 million years. The variant stays because
    /// clause 2 hands the base to the application, so the bound is theirs to
    /// exceed and not ours to assume; and the time is named rather than silently
    /// dropped because a phrase with its time missing is the opaque rectangle in
    /// miniature.
    Unsayable(NodeId),
    /// The tree does not pass the vocabulary's own check, so the question does
    /// not arise. The two floors compose: this module asks *where is everything*
    /// of a tree `node.rs` has already agreed is a tree, and a canvas whose
    /// identities are ambiguous cannot be asked anything meaningful.
    Vocabulary(Defect),
}

/// A count of ticks in a canvas's declared [`TimeBase`]. Signed, on purpose.
///
/// This is the unit a declaration is written in, and it is deliberately not
/// seconds: seconds with a scale would make every application that wanted a
/// sample boundary pick its own scale anyway, and then two canvases in one tree
/// would disagree about what a number meant. The base says what a tick is worth,
/// once, for everything placed in it.
#[derive(Clone, Copy, Debug, PartialEq, Eq, PartialOrd, Ord)]
pub struct Ticks(i64);

impl Ticks {
    /// The origin of the dimension: whatever the application decided zero is.
    pub const ORIGIN: Self = Self(0);

    /// A count of ticks.
    #[must_use]
    pub const fn new(count: i64) -> Self {
        Self(count)
    }

    /// The count, for whoever does the arithmetic this type deliberately does
    /// not.
    #[must_use]
    pub const fn count(self) -> i64 {
        self.0
    }
}

/// What one tick is worth: the scale of a canvas's dimension.
///
/// The field is private and the only constructor refuses zero, so a base that
/// names nothing cannot be built. See the module documentation for why this is
/// declared per canvas rather than fixed here, and why milliseconds are the
/// wrong answer for the one case this module exists for.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub struct TimeBase {
    /// How many ticks make one second.
    ticks_per_second: u32,
}

impl TimeBase {
    /// 705 600 000 ticks a second: the base that names a frame and a sample
    /// exactly.
    ///
    /// Every common frame rate and every common audio rate divides it — see
    /// [`names`](Self::names), which is that property asked as a question, and
    /// the module documentation for the list. At this base an `i64` of ticks
    /// covers some four centuries either side of the origin, which is more
    /// sequence than anybody has.
    pub const FLICKS: Self = Self { ticks_per_second: 705_600_000 };

    /// A base of `ticks_per_second`.
    ///
    /// # Errors
    ///
    /// [`Escape::NotATimeBase`] for zero.
    pub const fn new(ticks_per_second: u32) -> Result<Self, Escape> {
        if ticks_per_second == 0 {
            return Err(Escape::NotATimeBase);
        }
        Ok(Self { ticks_per_second })
    }

    /// How many ticks make one second.
    #[must_use]
    pub const fn ticks_per_second(self) -> u32 {
        self.ticks_per_second
    }

    /// Does this base name every boundary of something happening
    /// `numerator / denominator` times a second, exactly?
    ///
    /// The question an application should ask of a base before declaring it: a
    /// base that does not divide the content's own rate will put a boundary
    /// between two samples, and nothing downstream can tell that it happened.
    ///
    /// # Why the rate is a fraction and not a number
    ///
    /// Because the rate that decides whether this predicate is worth having is
    /// not an integer. NTSC video runs at 30000/1001 frames a second, which is
    /// the headline case for [`FLICKS`](Self::FLICKS): 705 600 000 × 1001 is
    /// 30000 × 23 543 520, so one frame is a whole number of ticks. Asked as a
    /// single integer that question cannot be put at all — a caller rounds to
    /// 29 970, 705 600 000 does not divide by it, and the predicate answers
    /// *false* about a rate this base names exactly. The wrong answer costs in
    /// the expensive direction, telling an application to invent a base it does
    /// not need; and RFC 0078 arms one of its reversal conditions on this very
    /// predicate, so a predicate that misfires here misfires a reversal.
    ///
    /// A rate with a zero on either side of the line is not a rate, and answers
    /// `false` rather than dividing by zero — and rather than being folded into
    /// the divisibility question, where it would come out right by accident.
    #[must_use]
    pub const fn names(self, numerator: u32, denominator: u32) -> bool {
        if numerator == 0 || denominator == 0 {
            return false;
        }
        // One boundary every `denominator / numerator` seconds is
        // `ticks_per_second * denominator / numerator` ticks. Both factors are a
        // `u32`, so the product is inside a `u64` by construction.
        let ticks_per_boundary = self.ticks_per_second as u64 * denominator as u64;
        ticks_per_boundary.is_multiple_of(numerator as u64)
    }

    /// The tick at `scaled` divided by ten to the power of `decimals` seconds,
    /// truncated toward zero.
    ///
    /// This is how a caller who speaks seconds — an agent, a test, a script —
    /// reaches a declaration written in ticks, and it is the one place *4.2 s*
    /// becomes a number in this tree: `(42, 1)`, or `(4_200, 3)`, and never a
    /// floating-point literal.
    ///
    /// Returns `None` past [`DECIMALS_MAX`], or when the product does not fit an
    /// `i64` — a time this base cannot hold, which is an answer and not a
    /// rounding.
    #[must_use]
    pub const fn ticks_from_seconds(self, scaled: i64, decimals: u8) -> Option<Ticks> {
        let unit = match pow10(decimals) {
            Some(unit) => unit,
            None => return None,
        };
        let per_second = self.ticks_per_second as i64;
        let from_whole = match (scaled / unit).checked_mul(per_second) {
            Some(ticks) => ticks,
            None => return None,
        };
        // The remainder is smaller than `unit`, which is at most ten to the
        // ninth, and `per_second` is at most a `u32` — so this product is inside
        // an `i64` by construction and the check is belt and braces.
        let from_rest = match (scaled % unit).checked_mul(per_second) {
            Some(ticks) => ticks / unit,
            None => return None,
        };
        match from_whole.checked_add(from_rest) {
            Some(ticks) => Some(Ticks(ticks)),
            None => None,
        }
    }

    /// The same instant in seconds, carrying `decimals` decimal places,
    /// truncated toward zero.
    ///
    /// The result is a [`Quantity`] in [`Unit::Seconds`], which is what the
    /// vocabulary already speaks — so a projection that can say a volume can say
    /// a time, with no second mechanism and no floating-point type.
    ///
    /// Returns `None` past [`DECIMALS_MAX`] or on overflow, for the reason
    /// above. Overflow needs a coarse base and an enormous tick count — see
    /// [`Escape::Unsayable`], which is what a linearisation turns it into.
    #[must_use]
    pub const fn seconds_from_ticks(self, ticks: Ticks, decimals: u8) -> Option<Quantity> {
        let unit = match pow10(decimals) {
            Some(unit) => unit,
            None => return None,
        };
        let per_second = self.ticks_per_second as i64;
        let whole = match (ticks.0 / per_second).checked_mul(unit) {
            Some(scaled) => scaled,
            None => return None,
        };
        // As above: the remainder is smaller than the base, the base is a `u32`,
        // and `unit` is at most ten to the ninth.
        let rest = match (ticks.0 % per_second).checked_mul(unit) {
            Some(scaled) => scaled / per_second,
            None => return None,
        };
        match whole.checked_add(rest) {
            Some(scaled) => Some(Quantity::scaled(scaled, decimals, Unit::Seconds)),
            None => None,
        }
    }
}

/// Ten to the power of `decimals`, or `None` past [`DECIMALS_MAX`].
///
/// A free function rather than a method because it is arithmetic about decimal
/// scales and not about time, and because the bound it enforces is what makes
/// both conversions above provably free of overflow in an `i64`.
const fn pow10(decimals: u8) -> Option<i64> {
    if decimals > DECIMALS_MAX {
        return None;
    }
    let mut value: i64 = 1;
    let mut left = decimals;
    while left > 0 {
        value *= 10;
        left -= 1;
    }
    Some(value)
}

/// A stretch of the dimension: from a tick, up to but not including another.
///
/// # Why the interval is half-open
///
/// Because boundaries are where timelines break. A clip ending at 4.2 s and one
/// starting at 4.2 s do not overlap, and the sample at exactly 4.2 s belongs to
/// the second — which is the only convention under which butt-joined clips are
/// neither double-counted nor separated by a gap of one tick that nobody
/// declared. All four predicates below read that way, and a reader who changes
/// one of them has to change the rest.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub struct Extent {
    /// The first tick it occupies.
    start: Ticks,
    /// The first tick after it.
    end: Ticks,
}

impl Extent {
    /// A stretch from `start` up to `end`.
    ///
    /// # Errors
    ///
    /// [`Escape::NotAnExtent`] when `end` does not come after `start`. An
    /// occupant with no duration is a [`Role::Marker`] — the vocabulary has the
    /// word, and a zero-length clip is somebody who did not reach for it.
    pub const fn new(start: Ticks, end: Ticks) -> Result<Self, Escape> {
        if end.0 <= start.0 {
            return Err(Escape::NotAnExtent);
        }
        Ok(Self { start, end })
    }

    /// The first tick it occupies.
    #[must_use]
    pub const fn start(self) -> Ticks {
        self.start
    }

    /// The first tick after it.
    #[must_use]
    pub const fn end(self) -> Ticks {
        self.end
    }

    /// How long it is, in ticks.
    #[must_use]
    pub const fn duration(self) -> Ticks {
        Ticks(self.end.0.saturating_sub(self.start.0))
    }

    /// Is `instant` inside it? Half-open: the end is not.
    #[must_use]
    pub const fn contains(self, instant: Ticks) -> bool {
        self.start.0 <= instant.0 && instant.0 < self.end.0
    }

    /// Does it contain the whole of `other`?
    #[must_use]
    pub const fn covers(self, other: Self) -> bool {
        self.start.0 <= other.start.0 && other.end.0 <= self.end.0
    }

    /// Do the two share any tick at all?
    #[must_use]
    pub const fn overlaps(self, other: Self) -> bool {
        self.start.0 < other.end.0 && other.start.0 < self.end.0
    }
}

/// Where an occupant sits in the dimension.
///
/// Two variants, because the vocabulary has two kinds of occupant and they are
/// not the same shape: a [`Role::Clip`] fills a stretch and a [`Role::Marker`]
/// names an instant. [`Arrangement::admit`] refuses each placed as the other,
/// which is [`Escape::Mistimed`] — not pedantry, since *what is at 5 s* has a
/// different answer depending on which the author meant.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Span {
    /// A point: a playhead, a cue, a bookmark.
    At(Ticks),
    /// A stretch: a clip.
    Between(Extent),
}

impl Span {
    /// Does this sit anywhere inside `extent`?
    ///
    /// Both kinds answer, which is why it is a method here rather than a
    /// `match` written out at each call site: an instant inside a stretch is
    /// inside it. The first version of this module had a `let … else` at one
    /// call site that answered *no* for every marker without saying so, and a
    /// predicate written once cannot disagree with itself in one place.
    #[must_use]
    pub const fn touches(self, extent: Extent) -> bool {
        match self {
            Self::At(instant) => extent.contains(instant),
            Self::Between(own) => own.overlaps(extent),
        }
    }
}

/// One occupant, and where it sits.
///
/// # Why this does not say which lane
///
/// Because the tree already does. A clip's lane is its [`Node`]'s parent, and
/// restating it here would be a second copy of a fact that can disagree with the
/// first — which is the failure mode RFC 0077 refuses when it refuses a time
/// range on `Node`, running in the other direction. The join is [`NodeId`] and
/// it goes both ways: the arrangement says *when*, the tree says *what* and
/// *where among the lanes*, and neither restates the other.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub struct Placement {
    /// Which node. It must be a clip or a marker of this canvas.
    pub occupant: NodeId,
    /// Where it sits in the dimension.
    pub span: Span,
}

impl Placement {
    /// A clip, filling `extent`.
    #[must_use]
    pub const fn over(occupant: NodeId, extent: Extent) -> Self {
        Self { occupant, span: Span::Between(extent) }
    }

    /// A marker, naming `instant`.
    #[must_use]
    pub const fn at(occupant: NodeId, instant: Ticks) -> Self {
        Self { occupant, span: Span::At(instant) }
    }
}

/// What is selected: a stretch of the dimension, optionally confined to one
/// lane.
///
/// See the module documentation for why this is not a set of node identities.
/// The short version is that a set of identities cannot express a selection over
/// a stretch with nothing in it, and that is an operation every timeline has.
///
/// One stretch, not several. A multi-range selection — a ripple delete across
/// three lanes and two stretches — is real, and is refused for version 1 because
/// a bounded array of stretches is a capacity decision with no corpus to size it
/// against while the exit needs exactly one. RFC 0078 carries the reversal
/// condition: the first application whose selection cannot be declared.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub struct Selection {
    /// The stretch, if anything is selected.
    span: Option<Extent>,
    /// The lane it is confined to, if it is confined to one.
    lane: Option<NodeId>,
}

impl Selection {
    /// Nothing is selected — which is a declaration, and is the thing a canvas
    /// that says nothing at all has failed to make.
    pub const NOTHING: Self = Self { span: None, lane: None };

    /// This stretch, across every lane.
    #[must_use]
    pub const fn over(span: Extent) -> Self {
        Self { span: Some(span), lane: None }
    }

    /// The same, confined to one lane.
    #[must_use]
    pub const fn on(self, lane: NodeId) -> Self {
        Self { span: self.span, lane: Some(lane) }
    }

    /// The selected stretch, if there is one.
    #[must_use]
    pub const fn span(self) -> Option<Extent> {
        self.span
    }

    /// The lane it is confined to, if it is.
    #[must_use]
    pub const fn lane(self) -> Option<NodeId> {
        self.lane
    }

    /// Is nothing selected?
    #[must_use]
    pub const fn is_nothing(self) -> bool {
        self.span.is_none()
    }
}

/// The answer to *which one is here*, which has three cases and not two.
///
/// # Why this is not an `Option`
///
/// Because an `Option` collapses the two answers that matter most into one word.
/// *Nothing is at 6.4 s on this lane* and *two things are, and I will not guess
/// which you meant* are opposite facts about a timeline, and an agent acting on
/// them alike deletes the wrong clip in one of the two cases. The first version
/// of this module returned `None` for both, and the test named after the
/// ambiguity then passed identically when the second clip was simply absent —
/// an assertion that could not fail for the reason it claimed.
///
/// [`Several`](Self::Several) is not a defect. Clips on one lane overlap because
/// a crossfade is exactly that, and the honest next question is
/// [`Participating::occupants_over`], which enumerates them.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Sole {
    /// Nothing of that lane is there.
    Nothing,
    /// Exactly one, and this is it.
    One(NodeId),
    /// Two or more. Ask [`Participating::occupants_over`] for all of them.
    Several,
}

impl Sole {
    /// The identity, for a caller that genuinely wants both refusals collapsed.
    ///
    /// Offered so that collapsing is something a call site *does*, visibly,
    /// rather than something the return type did for it silently.
    #[must_use]
    pub const fn one(self) -> Option<NodeId> {
        match self {
            Self::One(id) => Some(id),
            Self::Nothing | Self::Several => None,
        }
    }
}

/// What an agent may invoke on a node this canvas declares.
///
/// The *scriptable* half of the exit, and a type rather than an `Option<CapRef>`
/// because there are three answers and a projection has to tell them apart. A
/// node with a capability the application is currently declining to run is not a
/// node with no capability — the first will work later and the second never
/// will, and an agent treating them alike either gives up too early or retries
/// forever.
///
/// [`crate::node::StateSet::ENABLED`] is what separates the first two, and that
/// reading is `node.rs`'s own: a node carrying an intent and no state is *not
/// operable*, because the safe default in the only direction that matters is
/// that nothing may be invoked until the application says so.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Operable {
    /// It declares a capability and declares itself enabled: this is what to
    /// invoke.
    Invocable(CapRef),
    /// It declares a capability and does not currently declare itself enabled.
    /// Not now, which is not the same as not ever.
    Disabled(CapRef),
    /// It declares no capability at all. Addressable, describable, and not
    /// scriptable — which is how `node.rs` spells read-only, and is a
    /// legitimate thing for a clip on a locked lane to be.
    Inert,
}

impl Operable {
    /// What a node's own declaration says about operating it.
    ///
    /// **Not public, and the privacy is the scoping.** This is a two-field read
    /// of a node that knows nothing about any canvas, so a public version of it
    /// would be this module answering *what may be invoked on this* for a node
    /// no canvas admitted — which is the answer [`Participating::operable`]
    /// exists to refuse, offered under another name thirty lines above the
    /// refusal. It was public once, and the refusal was documented over it.
    ///
    /// It is `pub(crate)` rather than private because
    /// [`crate::reader`](crate::reader) and [`crate::agent`](crate::agent) ask
    /// it of nodes of a **whole tree** they have themselves been admitted
    /// against, which is a wider scope than a canvas has and a narrower one
    /// than none. That widening is deliberate and it is bounded by the same
    /// rule: every caller below holds a value that proves something was
    /// checked, and there is no route from outside this crate to a bare
    /// [`Node`]'s answer.
    ///
    /// Its four callers are [`Participating::operable`], which checks scope
    /// before it reads anything; `Participating::say`, which runs over nodes the
    /// canvas has already been admitted against; `reader::Reader::say`, which
    /// runs over the tree its [`Reader`](crate::reader::Reader) was admitted
    /// against; and `agent::Acting::select`, which runs over the tree its
    /// `Acting` was admitted against — the same admission, since that type
    /// holds the reader's rather than repeating it.
    pub(crate) const fn of(node: &Node) -> Self {
        match node.intent {
            None => Self::Inert,
            Some(intent) => {
                if node.state.holds(StateSet::ENABLED) {
                    Self::Invocable(intent)
                } else {
                    Self::Disabled(intent)
                }
            }
        }
    }

    /// The capability to invoke, if there is one to invoke now.
    #[must_use]
    pub const fn invocable(self) -> Option<CapRef> {
        match self {
            Self::Invocable(intent) => Some(intent),
            Self::Disabled(_) | Self::Inert => None,
        }
    }
}

/// What a canvas declares about its content: the three clauses of the floor a
/// declaration can state on its own, and the placements the fourth is checked
/// against.
///
/// This type is a *claim*, not an admission. It says which canvas, in what
/// dimension, with what selected, and where each occupant it knows about sits —
/// and none of that has been checked against a tree yet. [`admit`](Self::admit)
/// is where it meets one, and [`Participating`] is what comes back.
///
/// It is a couple of kilobytes and it is `Copy`, for the reason [`Node`] is: it
/// is optimised for being read and argued with rather than for being sent. The
/// builders consume and return it, so a declaration is a value and not a
/// mutation, and the wire form — when there is a wire — belongs in `f_abi`
/// carrying placements by reference into an arena, exactly as `node.rs` says of
/// its own text.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub struct Arrangement {
    /// Clause 1: the canvas this is about.
    canvas: NodeId,
    /// Clause 2: what one tick of the dimension is worth.
    base: TimeBase,
    /// Clause 3: what is selected in it.
    selection: Selection,
    /// Clause 4's raw material: where each occupant sits. Slots past `len` are
    /// never read.
    placed: [Option<Placement>; PLACED_MAX],
    /// How many of them are real.
    len: u8,
}

impl Arrangement {
    /// Declare a canvas: which one, in what dimension, with what selected.
    ///
    /// There is no constructor that omits any of the three, and no `Default`.
    /// That is the floor being structural rather than advisory: a canvas whose
    /// dimension has no scale, or whose selection was never stated, is not an
    /// arrangement that can be fixed later — it is the opaque rectangle, and the
    /// type refuses to be that.
    ///
    /// Clause 4 cannot be stated here, because it is a statement about this
    /// declaration *and* a tree. [`admit`](Self::admit) is where it is made,
    /// including the half this constructor could have checked and deliberately
    /// does not: that something is placed at all. Refusing it here would make
    /// the builders unusable, since a declaration is assembled one placement at
    /// a time and begins empty.
    #[must_use]
    pub const fn declaring(canvas: NodeId, base: TimeBase, selection: Selection) -> Self {
        Self { canvas, base, selection, placed: [None; PLACED_MAX], len: 0 }
    }

    /// The same declaration, with one more occupant placed.
    ///
    /// # Errors
    ///
    /// [`Escape::TooManyPlacements`] past [`PLACED_MAX`], and
    /// [`Escape::PlacedTwice`] for an occupant this arrangement already places —
    /// refused here, where the author is present, rather than at admission,
    /// where they are not.
    pub const fn with_placement(mut self, placement: Placement) -> Result<Self, Escape> {
        if self.len as usize >= PLACED_MAX {
            return Err(Escape::TooManyPlacements);
        }
        let mut at = 0;
        while at < self.len as usize {
            if let Some(seen) = self.placed[at]
                && seen.occupant.value() == placement.occupant.value()
            {
                return Err(Escape::PlacedTwice(placement.occupant));
            }
            at += 1;
        }
        self.placed[self.len as usize] = Some(placement);
        self.len += 1;
        Ok(self)
    }

    /// The same declaration, selecting something else.
    ///
    /// A selection changes on every drag and the placements do not, so this is
    /// the redeclaration an application makes constantly. It is a builder rather
    /// than a setter because the type is a value: two selections are two
    /// declarations, and a projection that holds the old one still holds
    /// something true about the frame it came from.
    #[must_use]
    pub const fn with_selection(self, selection: Selection) -> Self {
        Self { canvas: self.canvas, base: self.base, selection, placed: self.placed, len: self.len }
    }

    /// The canvas this is about.
    #[must_use]
    pub const fn canvas(&self) -> NodeId {
        self.canvas
    }

    /// What one tick is worth here.
    #[must_use]
    pub const fn base(&self) -> TimeBase {
        self.base
    }

    /// What is selected.
    #[must_use]
    pub const fn selection(&self) -> Selection {
        self.selection
    }

    /// How many occupants it places.
    #[must_use]
    pub const fn len(&self) -> usize {
        self.len as usize
    }

