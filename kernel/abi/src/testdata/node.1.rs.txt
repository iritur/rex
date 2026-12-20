// SPDX-License-Identifier: Apache-2.0 OR MIT
//! The semantic node vocabulary, version 1.
//!
//! `docs/design/ring-scene-boot.html` section 11 gives the struct and four
//! rules that are load-bearing rather than stylistic. This module is that
//! struct, those four rules made into types, and the refusal that the exit of
//! `E3-D01` asks for: **there is no role meaning *other***, and there is no
//! spelling of one. RFC 0077 is the argument; this is the artefact.
//!
//! # Why the vocabulary is closed, and what closed costs
//!
//! [`Role`] is an ordinary Rust enum with twenty-two variants and it is
//! deliberately **not** `#[non_exhaustive]`. That attribute is the escape hatch
//! arriving through the back door: it forces every projection ever written to
//! carry a wildcard arm, and a wildcard arm is where a node nobody understood
//! goes to be presented as a grey box. A closed enum means a projection that
//! compiles has decided what to do with every role in the vocabulary, and a
//! twenty-third role is a change that every projection's author is told about
//! by their compiler rather than by a user.
//!
//! The cost is real and is stated so nobody has to discover it: an application
//! with a genuinely novel control cannot invent a role. It must argue for one,
//! in an RFC, against a vocabulary that will say no most of the time. Section
//! 13 says that is the correct bias — the failure that overtook accessibility
//! annotation on the web was not too few roles, it was roles whose meanings
//! nobody agreed on, which is what an open vocabulary converges to.
//!
//! **Inside this crate, closedness rests on there being one list.** The
//! `vocabulary!` invocation below is the only place a role is written: the
//! enum, [`Role::ALL`], [`Role::COUNT`], the index, the name, the family, the
//! operability and the parent rule are all emitted from it. Two earlier
//! versions of this module kept `ALL` and `COUNT` by hand and tried to catch a
//! rogue variant with a test — first a loop, which cannot see what a list
//! omits, then an exhaustive match, which demands an arm and not an arm that
//! says anything. Neither worked, both are recorded where they were written,
//! and what replaced them is not a better test. It is the absence of a second
//! place to write a role.
//!
//! # Why twenty-two
//!
//! Section 13 states the two failure directions and does not give a number:
//! too small and applications escape into canvas, too large and the meanings go
//! ambiguous. Twenty is what the three interfaces in this module's tests cost —
//! a settings panel, a file browser, a timeline. Each puts a different pressure
//! on the vocabulary: the settings panel is where *layout is constraints* and
//! *style is tokens* are most tempting to break, the file browser punishes a
//! vocabulary with no honest notion of a column, and the timeline is the canvas
//! case. **Only the third is chosen for breaking a predecessor**, and an
//! earlier version of this sentence said all three were — section 13 says the
//! canvas sank every predecessor and says nothing of the kind about the other
//! two, so the stronger claim was this module's invention. The two roles in
//! reserve, [`Role::List`] and [`Role::Text`], are the ones a fourth interface
//! reaches for immediately: a menu is a list of operable items, and a document
//! is paragraphs.
//!
//! **The criterion is not how many of the three needed a role, and an earlier
//! version of this paragraph said it was.** It said every role only one of the
//! three needed was refused, which the code two hundred lines below contradicts:
//! thirteen of the twenty are reached by exactly one tree, three by two, and
//! four by all three. That census is not an embarrassment, it is what three
//! interfaces chosen for three *different* pressures produce — mostly disjoint
//! parts of the vocabulary over a common spine of four roles — and
//! `the_three_interfaces_reach_most_of_the_vocabulary` now asserts all four
//! numbers so the prose cannot drift away from them again. The criterion that
//! was actually applied is RFC 0077's: *can a projection do something with this
//! role that it could not do without it*. What that refuses is the role which
//! **reduces** — an appearance of a role already here — and every refusal in the
//! next paragraph is of that kind.
//!
//! The economies are worth naming, because they are where a fourth interface
//! will push back. A *link* is a [`Role::Command`] whose intent is a navigation
//! capability. A *progress bar* is a [`Role::Number`] with no intent — read-only
//! is what `intent: None` already means, so a second role for it would be one
//! fact spelled twice. An *icon* is a [`Role::Image`], or more often a style
//! token on the node it decorates. A *toolbar* is a [`Role::Group`] whose
//! children are commands, which a projection can see for itself. A *menu* is a
//! [`Role::List`] of operable [`Role::Item`]s. Each of those would be a role
//! here if the criterion were *does a toolkit have a name for it* rather than
//! *can a projection do something with it that it could not do without it*.
//!
//! **How the number is judged later is not by argument.** Section 13 converts
//! the question into a measurement: the **canvas-escape rate** across a corpus
//! of real applications, where every escape into [`Role::Canvas`] is read as a
//! bug report about the vocabulary rather than as an application's choice. It is
//! registered as `claims/0034-canvas-escape-rate.toml`, at one node in twenty,
//! as a **target** — the rate has never been measured, nothing in `E3` has, and
//! that file says so in its own first paragraph rather than leaving a reader to
//! infer it from a threshold.
//!
//! Two functions here relate to it and they count different things, which is
//! worth stating because the first version of this comment ran them together.
//! [`canvas_census`] is the per-tree half of the rate: how many nodes are
//! canvases, over how many nodes there are. [`canvas_escapes`] counts something
//! narrower — canvases that declared *nothing* — which is the floor being
//! evaded rather than the rate being high, and is zero for any tree that passed
//! [`check`]. The corpus the rate is actually taken over is owed by `E3-B06l`,
//! which the claim names.
//!
//! # The four rules, and where each is enforced
//!
//! **Intent is a capability reference, not a callback.** [`Node::intent`] is an
//! `Option<`[`CapRef`]`>` and there is nowhere in this module to put a function
//! pointer. That is what lets a projection describe an action without the author
//! writing a label, check whether a caller may invoke it, and log it.
//!
//! **Layout is constraints, never coordinates.** [`Constraints`] carries an
//! intrinsic size range, a growth share and a [`Flow`], and there is no field
//! anywhere in this module that could hold an *x*. There is no partial version
//! of this rule: one escape hatch and every projection except the local one
//! degrades silently, which is a failure nobody sees on the machine they wrote
//! the application on.
//!
//! **Style is a token set, never values.** [`TokenSet`] holds token *names*.
//! What a name resolves to is `token.rs`'s business — `E3-D03` owns the typed
//! token layer, its ranges, and what a hostile theme cannot break — and this
//! module deliberately cannot express a colour, a length or an opacity. The one
//! place somebody would smuggle one in is the name itself, so [`TokenName`]
//! refuses a name spelled like a value.
//!
//! **Identity is author-assigned and survives redesign.** [`NodeId`] is chosen
//! by the application and derived from nothing — not position, not role, not
//! content, none of which survives a redesign. This is what makes tests and
//! automation non-brittle, and it is also the join to every other module in this
//! crate: `canvas.rs` attaches an arrangement's time ranges to clips **by
//! `NodeId`**, and not by a field this struct grew. A vocabulary extended by
//! widening its node is a vocabulary that is not closed.
//!
//! # What this module is not
//!
//! It is not a wire format. A [`Node`] is some hundreds of bytes because it owns
//! its text and its tokens inline, which is the right shape for something that
//! is *read* — by a test, by a projection, by somebody arguing with it — and the
//! wrong shape for something that is *sent*. The day the tree crosses a ring,
//! the entry form belongs in `f_abi`, carrying text by reference into the inline
//! arena exactly as `Sqe` does, and this crate keeps the meaning.

/// The longest text a node may carry, in bytes of UTF-8.
///
/// **Nothing in the corpus pushed on this, and the first version of this comment
/// claimed one case did.** The longest string the three interfaces below produce
/// is `quarterly-report.pdf`, at twenty bytes; they would not notice sixty-four.
/// So this is not a bound derived from evidence, and a reader should not treat
/// it as one.
///
/// What it is instead is a bound on **what a node costs**, which is a real
/// constraint and the one this number was actually chosen against: [`Node`] owns
/// its text inline, so every node in every tree pays for the longest one any
/// node may carry. That is why it is not a POSIX component's 255. It is equally
/// why it is not the corpus's twenty with a margin: a bound fitted to three
/// examples is a bound the fourth interface breaks, and breaking it here means
/// refusing a name a real application has — this refuses rather than truncates,
/// because a truncated name in a *declaration* is a lie that every projection
/// then repeats faithfully.
///
/// **What would reverse it.** Either end, and each has a different answer. A
/// real corpus producing names that do not fit: the answer is the inline arena
/// the wire form needs anyway, not a larger array here. Or a [`Node`] that has
/// become too expensive to copy, at which point this is the first field to cut
/// and the arena is again the answer. Nothing between those two observations is
/// evidence about this number, and no test in this module asserts it is right.
pub const TEXT_MAX: usize = 192;

/// The longest token name, in bytes.
pub const TOKEN_NAME_MAX: usize = 24;

/// The most style tokens one node may wear.
///
/// Four. **The count under this sentence has now been wrong twice, in opposite
/// directions, so here it is as a test rather than as a recollection.** It said
/// no node in the three interfaces wears more than two; the maximum is **one**.
/// `settings_panel` is the only one of the three that styles anything at all —
/// four nodes, one token each — and `file_browser` and `timeline` contain no
/// `with_style` call. The two-token nodes are in `settings_panel_redesigned`,
/// which is the redesign fixture and is in no corpus any test counts. So this
/// bound is four times what the corpus needed, not twice, and it is not a
/// measured bound in any direction. `the_token_bound_is_four_times_the_corpus`
/// asserts all three numbers, so the next reader of this paragraph gets a
/// failing test rather than a third version of the sentence.
///
/// The argument for having a bound at all is the part worth keeping: a node
/// wearing many tokens is a node whose meaning is being assembled out of style,
/// which is exactly what a token set exists to prevent, and a design that needs
/// five is a design that wants a role. Where the line falls between four and
/// eight is a judgement nothing here has tested.
///
/// **What would reverse it:** a design system whose ordinary node genuinely
/// wears five. The question then is whether `token.rs` (`E3-D03`) has a
/// composition this set is standing in for — one token that means what five
/// were spelling — because that is the layer that owns what names resolve to,
/// and a larger array here would answer the symptom.
pub const TOKENS_MAX: usize = 4;

/// The most relations one node may declare.
///
/// There are exactly four relation kinds, and a node needing more than four
/// edges is a node doing more than one job.
///
/// **The second reason written here was borrowed and false**: that the bound is
/// what lets [`check`] resolve every edge without a set to remember things in.
/// It is not. `check` resolves an edge with `find`, a linear scan run once per
/// edge, and that needs no bound at any number of relations —
/// [`DEPTH_MAX`]'s analogous sentence is true and this one was copied from it.
/// The real second reason is duller: [`Relations`] is a fixed-size array in a
/// crate with no allocator, so *some* number has to be written, and this is the
/// number. `a_fifth_relation_is_refused` is where the refusal is exercised.
pub const RELATIONS_MAX: usize = 4;

/// The deepest a declared tree may nest.
///
/// Sixteen. Deeper is a structure no reader holds in their head and no screen
/// reader linearises usefully, and the bound is also how [`check`] finds a cycle
/// without a visited set: the parent walk terminates against it.
pub const DEPTH_MAX: usize = 16;

/// Why a declaration was refused at construction.
///
/// Every refusal here is a fixed capacity exceeded or a value smuggled into a
/// name. None of them is a condition a caller should recover from by trying
/// something slightly different — each says the declaration was wrong, which is
/// why they are refused where they are written rather than discovered where they
/// are projected.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Refused {
    /// Text longer than [`TEXT_MAX`] bytes. Not truncated: see that constant.
    TextTooLong,
    /// A token name that is empty, longer than [`TOKEN_NAME_MAX`], or not
    /// spelled as a name. See [`TokenName::new`] for the grammar, and for why
    /// the grammar is where *style is never values* is actually enforced.
    NotATokenName,
    /// A fifth relation. See [`RELATIONS_MAX`].
    TooManyRelations,
    /// A fifth style token. See [`TOKENS_MAX`].
    TooManyTokens,
}

/// A node's identity: author-assigned, stable, and outliving every redesign.
///
/// # Why the author assigns it and the system does not
///
/// A system-assigned identity would be derived from something — insertion order,
/// a path through the tree, a hash of the content — and every one of those is a
/// thing a visual redesign changes. The whole value of identity here is that
/// `E3-P05`'s exit can be met: a test asserts against a node, somebody moves
/// that node into a different panel, and the test still names the same thing.
/// That property cannot be bought from a derivation.
///
/// The cost is that identity becomes the application's responsibility and a
/// duplicate becomes a defect rather than an impossibility. [`check`] reports
/// it, which is the trade taken deliberately.
#[derive(Clone, Copy, Debug, PartialEq, Eq, PartialOrd, Ord, Hash)]
pub struct NodeId(u64);

impl NodeId {
    /// Names no node.
    ///
    /// The parent of a root, and a value no relation may carry — a relation to
    /// nothing is a relation somebody meant to fill in. That second half is
    /// enforced by one rule rather than asked for by two: no node may *hold*
    /// this identity, so nothing resolves it, and an edge carrying it is a
    /// [`Defect::UnknownRelation`].
    pub const UNNAMED: Self = Self(0);

    /// The identity an author chose.
    ///
    /// **This does not refuse zero, and this sentence used to say it did.** It
    /// said a tree using zero as an identity fails [`check`] at its first
    /// parent walk. It did not: a node whose *parent* is unnamed is a root, so
    /// the walk ran zero times, and `[Node::new(NodeId::UNNAMED,
    /// NodeId::UNNAMED, Role::Surface)]` passed clean — after which `find`
    /// answered that node for every edge that meant *nobody*.
    ///
    /// A constructor that cannot fail is the right shape for a `const fn` an
    /// author writes inside an array literal, so the refusal is where the tree
    /// is read rather than where the number is written: [`check`] rejects a
    /// node that names nothing with [`Defect::Unnamed`].
    #[must_use]
    pub const fn new(value: u64) -> Self {
        Self(value)
    }

    /// The underlying value, for a module that keys a side table off it — which
    /// is how everything else in this crate joins to this one.
    #[must_use]
    pub const fn value(self) -> u64 {
        self.0
    }

    /// Does this name a node at all?
    #[must_use]
    pub const fn is_named(self) -> bool {
        self.0 != Self::UNNAMED.0
    }
}

/// A reference to a capability: what a control *does*, stated so the system can
/// read it.
///
/// # Why this is not `f_abi::cap::Handle`, yet
///
/// Two reasons, and the second is the one that matters. The first is the
/// crate's: `interface/Cargo.toml` takes no dependencies so that this layer can
/// be abandoned without taking anything else down, and depending on the wire
/// crate is depending on the wire.
///
/// The second is that a handle is an index into *one component's* capability
/// table and means nothing outside that component. The tree is owned by the
/// system and read by projections that are not the declaring component — a
/// screen reader, an agent, a remote client — so what a node carries has to be
/// something the *owner of the tree* can resolve. Today nothing resolves it,
/// because nothing here is on a ring; the value is an opaque token an
/// application hands over, and this module only ever compares it for equality.
///
/// It is a `u32` deliberately, matching `f_abi::cap::Handle`'s width, so that
/// the day the tree crosses a ring the translation is a rename in one place
/// rather than a re-encoding in every projection. That day needs its own RFC,
/// because it is the day this crate stops being a leaf.
#[derive(Clone, Copy, Debug, PartialEq, Eq, PartialOrd, Ord, Hash)]
pub struct CapRef(u32);

impl CapRef {
    /// The reference an application handed over.
    #[must_use]
    pub const fn new(bits: u32) -> Self {
        Self(bits)
    }

    /// The underlying value, for whoever eventually resolves it.
    #[must_use]
    pub const fn bits(self) -> u32 {
        self.0
    }
}

/// Owned, bounded UTF-8: what a node says.
///
/// # Why a node owns its text instead of borrowing it
///
/// Because the system owns the tree. A node outlives the call that declared it,
/// and it outlives the application's own copy of whatever it was rendering; a
/// borrow would tie the lifetime of the whole semantic layer to the lifetime of
/// the frame that produced one label. The price is [`TEXT_MAX`] and a node that
/// is large to copy, which is the trade this module is willing to make because
/// it optimises for being read rather than for being sent.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub struct Text {
    /// The bytes, zero-filled past `len` so that equality compares meaning
    /// rather than whatever the tail happened to hold.
    bytes: [u8; TEXT_MAX],
    /// How many of them are the text.
    len: u8,
}

impl Text {
    /// Nothing said.
    pub const EMPTY: Self = Self { bytes: [0; TEXT_MAX], len: 0 };

    /// Copy `text`, or refuse it whole.
    ///
    /// # Errors
    ///
    /// [`Refused::TextTooLong`] when `text` exceeds [`TEXT_MAX`] bytes. The
    /// refusal is the point: see that constant for why this does not truncate.
    pub const fn new(text: &str) -> Result<Self, Refused> {
        let src = text.as_bytes();
        if src.len() > TEXT_MAX {
            return Err(Refused::TextTooLong);
        }
        let mut bytes = [0u8; TEXT_MAX];
        let mut at = 0;
        while at < src.len() {
            bytes[at] = src[at];
            at += 1;
        }
        Ok(Self { bytes, len: src.len() as u8 })
    }

    /// What it says.
    #[must_use]
    pub fn as_str(&self) -> &str {
        // The error arm is unreachable: the only constructor copies a `&str`
        // whole, so the prefix is always a run of whole code points. It answers
        // with the empty string rather than panicking, because that is the right
        // failure for a library a projection calls once per node per frame.
        core::str::from_utf8(&self.bytes[..self.len as usize]).unwrap_or_default()
    }

    /// Bytes, not code points — the only honest count for a bounded buffer.
    #[must_use]
    pub const fn len(&self) -> usize {
        self.len as usize
    }

    /// Does this node say nothing?
    #[must_use]
    pub const fn is_empty(&self) -> bool {
        self.len == 0
    }
}

/// What a [`Quantity`] counts.
///
/// Closed, and short for the reason [`Role`] is: a unit a projection does not
/// understand is a number it can only print, and printing a number is what this
/// layer exists to stop being the only option. Four is what the three interfaces
/// needed — a count of things, a ratio for a volume, a size in bytes, a position
/// in seconds — and a fifth needs the argument a fifth role needs.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Unit {
    /// A count of things. The scale is always zero for a count: half an item is
    /// not a quantity, it is a mistake.
    Count,
    /// A proportion, where ten to the power of `scale_decimals` is the whole. A
    /// volume, a completion, a zoom.
    Ratio,
    /// Bytes. Not kibibytes and not a rendered string — how a size is *shown*
    /// is the projection's decision and depends on how much room it has.
    Bytes,
    /// Seconds, scaled. The unit the timeline's times are in, and therefore the
    /// unit `canvas.rs` reads them back in.
    Seconds,
}

/// A number, with its scale beside it, because this tree has no floating-point
/// types.
///
/// # Why the scale is a field and not part of a name
///
/// `CLAUDE.md` asks for a fixed point with its scale in the name —
/// `contrast_x1000`, `cost_us_x100` — and that rule works because whoever names
/// the field knows what is being counted. This module does not: the vocabulary
/// carries an application's numbers, and the application picks the scale. So the
/// scale travels with the value, as data. This is the one place in the crate
/// where that convention cannot apply, and saying so here is cheaper than having
/// the argument again at review.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub struct Quantity {
    /// The value, multiplied by ten to the power of `scale_decimals`.
    pub scaled: i64,
    /// How many decimal places `scaled` carries. Zero means `scaled` is the
    /// value.
    pub scale_decimals: u8,
    /// What is being counted.
    pub unit: Unit,
}

impl Quantity {
    /// A whole number of `unit`.
    #[must_use]
    pub const fn whole(value: i64, unit: Unit) -> Self {
        Self { scaled: value, scale_decimals: 0, unit }
    }

    /// A value carrying `scale_decimals` decimal places.
    #[must_use]
    pub const fn scaled(scaled: i64, scale_decimals: u8, unit: Unit) -> Self {
        Self { scaled, scale_decimals, unit }
    }
}

/// A number a node holds, and what a caller is allowed to do to it.
///
/// # Why the bounds live in the content and not in the constraints
///
/// Because they are not layout. The range of a volume control is a fact about
/// the volume: true in a screen reader that renders no pixels, and true for an
/// agent that never looks at one. Putting it in [`Constraints`] would make the
/// only complete description of a control depend on the one thing this layer
/// promises is a projection's business.
///
/// `step` is here for the same reason and earns its place separately: without it
/// an agent asking for a value between two settable ones gets a silent rounding,
/// and *any value in the range* is a lie for every control that moves in
/// increments.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub struct Reading {
    /// What it is now.
    pub value: Quantity,
    /// The smallest settable value, if there is one.
    pub low: Option<Quantity>,
    /// The largest settable value, if there is one.
    pub high: Option<Quantity>,
    /// The increment between settable values, if the control moves in steps.
    pub step: Option<Quantity>,
}

impl Reading {
    /// A reading with no declared bounds — a size, a duration, a count.
    #[must_use]
    pub const fn plain(value: Quantity) -> Self {
        Self { value, low: None, high: None, step: None }
    }

    /// A reading a caller may move between `low` and `high`.
    #[must_use]
    pub const fn bounded(value: Quantity, low: Quantity, high: Quantity) -> Self {
        Self { value, low: Some(low), high: Some(high), step: None }
    }

    /// The same, moving in increments of `step`.
    #[must_use]
    pub fn stepped(self, step: Quantity) -> Self {
        Self { step: Some(step), ..self }
    }
}

/// What a node holds. Section 11's *text | value | media | none*.
///
/// # Why media is a capability reference
///
/// For the reason [`Node::intent`] is one. A picture inlined into a declaration
/// is bytes the system must copy, store and version on every redeclaration, and
/// they are bytes no projection can ask a question about. A reference names an
/// object the system already knows how to describe, permit and revoke — and it
/// is the same mechanism twice rather than a second mechanism, which is the test
/// this vocabulary applies to everything it considers adding.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Content {
    /// Nothing. The node's meaning is its role, its state and its children,
    /// which is the common case for every container in the vocabulary.
    None,
    /// Human-readable text.
    Text(Text),
    /// A number, with its unit and whatever bounds apply to it.
    Value(Reading),
    /// Pixels or samples the application holds elsewhere, named by capability.
    Media(CapRef),
}

/// The interaction states a node may be in.
///
/// Exactly the five section 11 names, in a `u8` with three bits spare. The spare
/// bits are not an invitation: a sixth state is a change to what every
/// projection must be able to present, and that is an RFC. Two states were
/// refused, and the refusals are worth keeping.
///
/// *Focused* is refused because focus belongs to the projection rather than to
/// the declaration — one tree projected simultaneously to a display, a screen
/// reader and an agent has three focuses, and a field here could only hold one
/// of them, wrongly.
///
/// *Hidden* is refused because a node that should not be presented should not be
/// declared, and because the decision is not the application's to make: a screen
/// reader may usefully present what a display elides. The one case that looks
/// like hiding — a collapsed subtree — is the absence of
/// [`EXPANDED`](Self::EXPANDED) on the node that collapsed it.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub struct StateSet(u8);

impl StateSet {
    /// No state stated. On a node that carries intent this means *not
    /// operable*, which is the safe default in the only direction that matters:
    /// the alternative default is *anything may be invoked*.
    pub const NONE: Self = Self(0);

    /// The node may be operated. Meaningful only where [`Node::intent`] is
    /// present, and ignored elsewhere.
    pub const ENABLED: Self = Self(1 << 0);
    /// The node is part of the current selection.
    pub const SELECTED: Self = Self(1 << 1);
    /// The node's children are being presented. Its absence on a node that has
    /// children is a collapsed subtree, not an empty one.
    pub const EXPANDED: Self = Self(1 << 2);
    /// The node is working, and what it shows may be stale.
    pub const BUSY: Self = Self(1 << 3);
    /// The node's content has been refused. A projection is expected to say so
    /// without the author writing the sentence.
    pub const INVALID: Self = Self(1 << 4);

    /// Every bit this version defines. A set carrying a bit outside this came
    /// from a version this build does not speak.
    pub const KNOWN: Self = Self(
        Self::ENABLED.0 | Self::SELECTED.0 | Self::EXPANDED.0 | Self::BUSY.0 | Self::INVALID.0,
    );

    /// This set with `other`'s bits added.
    #[must_use]
    pub const fn with(self, other: Self) -> Self {
        Self(self.0 | other.0)
    }

    /// This set with `other`'s bits removed.
    #[must_use]
    pub const fn without(self, other: Self) -> Self {
        Self(self.0 & !other.0)
    }

    /// Does this set hold every bit of `other`?
    #[must_use]
    pub const fn holds(self, other: Self) -> bool {
        self.0 & other.0 == other.0
    }

    /// The raw bits, for a projection that indexes a table with them.
    #[must_use]
    pub const fn bits(self) -> u8 {
        self.0
    }

    /// A set from bits that came from somewhere this build did not write.
    ///
    /// The other half of [`bits`](Self::bits), and the reason
    /// [`is_known`](Self::is_known) can answer at all. Every other constructor
    /// here builds from this version's own constants, so until this existed no
    /// value reachable through the public API could carry a bit outside
    /// [`KNOWN`](Self::KNOWN), `is_known` could not return `false`, and a
    /// predicate that cannot return `false` is documentation wearing a
    /// function's clothes. The reviewer who found that was right, and the choice
    /// it forced was between deleting the predicate and supplying the
    /// constructor its own documentation already presupposed.
    ///
    /// It keeps every bit it is given, including the ones it does not
    /// understand, rather than masking against `KNOWN`. Masking would make the
    /// loss silent and leave `is_known` answering about a value nobody sent —
    /// the bits are evidence that the sender and this build disagree, and
    /// evidence is not tidied away by the layer that noticed it.
    ///
    /// What to *do* about an unknown bit is deliberately not decided here: that
    /// is vocabulary version negotiation, which RFC 0077 names as a reversal
    /// condition and `E3-B06a` owns. This exists so the question can be asked on
    /// the day there is a decoder, rather than answered now by whoever happens
    /// to write the first one.
    #[must_use]
    pub const fn from_bits(bits: u8) -> Self {
        Self(bits)
    }

    /// Is every bit set here one this version defines?
    #[must_use]
    pub const fn is_known(self) -> bool {
        self.0 & !Self::KNOWN.0 == 0
    }
}

/// An edge between two nodes that the tree's shape does not already say.
///
/// Section 11 names four, and these are those four. Parenthood is not among them
/// because parenthood is [`Node::parent`]; these are the edges that cross the
/// tree rather than describe it.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Relation {
    /// Another node supplies this one's name. This is the mechanism behind *a
    /// screen reader describes a control without the author writing a label*:
    /// the label is already a node, and this says which.
    LabelledBy(NodeId),
    /// Operating this node changes that one. A mute toggle and the volume it
    /// disables; a column header and the ordering it sets.
    Controls(NodeId),
    /// This node is responsible for that one although the tree does not nest
    /// them — a menu a button opens, a panel a tab reveals.
    Owns(NodeId),
    /// Completing this node leads to that one. The declared form of *what
    /// happens next*, which is what makes a multi-step flow legible to an agent
    /// that cannot see the animation.
    FlowsTo(NodeId),
}

impl Relation {
    /// The node at the far end, whichever kind of edge this is.
    #[must_use]
    pub const fn target(self) -> NodeId {
        match self {
            Self::LabelledBy(id) | Self::Controls(id) | Self::Owns(id) | Self::FlowsTo(id) => id,
        }
    }
}

/// The relations one node declares, bounded by [`RELATIONS_MAX`].
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub struct Relations {
    /// The edges, oldest first. Slots past `len` are never read.
    items: [Option<Relation>; RELATIONS_MAX],
    /// How many are real.
    len: u8,
}

impl Relations {
    /// No edges.
    pub const EMPTY: Self = Self { items: [None; RELATIONS_MAX], len: 0 };

    /// This set with one more edge.
    ///
    /// # Errors
    ///
    /// [`Refused::TooManyRelations`] past [`RELATIONS_MAX`].
    pub const fn push(mut self, relation: Relation) -> Result<Self, Refused> {
        if self.len as usize >= RELATIONS_MAX {
            return Err(Refused::TooManyRelations);
        }
        self.items[self.len as usize] = Some(relation);
        self.len += 1;
        Ok(self)
    }

    /// How many edges this node declares.
    #[must_use]
    pub const fn len(&self) -> usize {
        self.len as usize
    }

    /// Does it declare none?
    #[must_use]
    pub const fn is_empty(&self) -> bool {
        self.len == 0
    }

    /// Every edge, in declaration order.
    pub fn iter(&self) -> impl Iterator<Item = Relation> + '_ {
        self.items[..self.len as usize].iter().copied().flatten()
    }
}

/// How a node's children are arranged relative to one another.
///
/// Four, and none of them is a coordinate system. Direction is deliberately
/// relative to the reading order rather than to a screen: a vocabulary that said
/// *horizontal* would be a vocabulary that had already decided the script runs
/// left to right, which is the same category of mistake as `x = 340` and is much
/// harder to see.
///
/// A grid flow was refused. A table's alignment is a property of the table — its
/// rows carry equal numbers of cells, which [`check`] enforces — so a grid flow
/// would be a second way to say what the vocabulary already says, and the second
/// way is the one that ends up used for things that are not tables.
///
/// Alignment was refused as well: *start*, *centre*, *stretch* resolve against a
/// theme and a writing direction, which makes them style tokens rather than
/// structure. What is left is size and order, which is all a solver needs from a
/// declaration.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Flow {
    /// Children follow one another along the reading direction.
    Inline,
    /// Children follow one another across it.
    Block,
    /// Inline, and the projection may break the run wherever it must.
    Wrap,
    /// The node arranges its own children and a solver must not. The honest
    /// answer for a leaf, and the *only* answer for a [`Role::Canvas`] — which
    /// is what a canvas is: an application that has taken back arrangement and
    /// nothing else.
    Own,
}

/// What a node needs in order to be useful, stated so a solver can decide what
/// it gets.
///
/// # Why sizes are in ems and not in pixels
///
/// A pixel is a property of a display; an em is a property of the resolved text
/// style. A size expressed in ems therefore survives projection to a different
/// density, a different theme, and a client that has never heard of this
/// machine's display. It is the move [`TokenSet`] makes for colour, applied to
/// length, and it is why this struct can carry a number at all without breaking
/// *layout is never coordinates*: a number here is a **requirement**, and a
/// requirement is not a position.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub struct Constraints {
    /// The smallest size at which this node is still useful, in hundredths of
    /// the resolved em, measured along the parent's flow. Zero makes no demand.
    pub min_em_x100: u16,
    /// The largest size worth giving it, same units.
    /// [`UNBOUNDED`](Self::UNBOUNDED) means *as much as there is*.
    pub max_em_x100: u16,
    /// Share of whatever space is left over, relative to siblings. Zero means
    /// this node takes none of it, which is right for everything except the one
    /// thing on a surface that should absorb the window.
    pub grow: u16,
    /// How this node's own children are arranged.
    pub flow: Flow,
}

impl Constraints {
    /// As much room as there is.
    pub const UNBOUNDED: u16 = u16::MAX;

    /// No demand, no growth, no arrangement: what a leaf declares.
    pub const LEAF: Self =
        Self { min_em_x100: 0, max_em_x100: Self::UNBOUNDED, grow: 0, flow: Flow::Own };

    /// A container arranging its children with `flow`, making no size demand of
    /// its own.
    #[must_use]
    pub const fn flowing(flow: Flow) -> Self {
        Self { min_em_x100: 0, max_em_x100: Self::UNBOUNDED, grow: 0, flow }
    }

    /// The same, but needing at least `min_em_x100`.
    #[must_use]
    pub fn at_least(self, min_em_x100: u16) -> Self {
        Self { min_em_x100, ..self }
    }

    /// The same, but wanting no more than `max_em_x100`.
    #[must_use]
    pub fn at_most(self, max_em_x100: u16) -> Self {
        Self { max_em_x100, ..self }
    }

    /// The same, but taking `grow` shares of the leftover.
    #[must_use]
    pub fn growing(self, grow: u16) -> Self {
        Self { grow, ..self }
    }
}

/// The name of a style token. What it resolves to is `token.rs`'s business.
///
/// # Why a name, and why the grammar refuses some of them
///
/// *Style is semantic tokens, never values* is a rule with exactly one hole in
/// it, and the hole is the name. Nothing stops an author writing a token called
/// `ff0000` or `12px` or `50%` and a theme obliging, at which point the rule is a
/// convention and the claim that a theme reaches applications its author never
/// saw is decoration. So the grammar is the enforcement: a name is lowercase
/// ASCII letters, digits, `-` and `.`, and it **must begin with a letter**, and
/// it **may not be spelled entirely from the hexadecimal alphabet**. Both
/// clauses refuse at construction rather than at projection, where the author is
/// no longer present to be told.
///
/// The second clause is there because the first one does not reach the value
/// spelling authors reach for most. RFC 0077 lists `ff0000`, `12px` and `50%` as
/// the three this grammar refuses, and *begins with a letter* refuses only the
/// last two: `ff0000` begins with `f`, which is a letter, and a colour literal
/// that happens to start in the first six letters of the alphabet would have
/// walked straight through a grammar written to keep colour literals out. A name
/// whose every byte is a hex digit is a value wearing a name's clothes, and there
/// is no second reading of it.
///
/// What it costs, said rather than discovered: a genuine word spelled only from
/// `a`-`f` and the digits — `facade`, `decade`, `added` — is refused too, and the
/// author has to spell it differently. That is the whole of the collateral, and
/// it is accepted because a token vocabulary that needs one of those words has a
/// naming problem the grammar is not the right place to solve. **What would
/// reverse this clause:** a real application whose design system needs such a
/// word as a token name, which would mean the rule is obstructing naming rather
/// than enforcing the pillar, and the replacement is a check against the shapes
/// of an actual colour literal — three, four, six or eight digits — rather than
/// against the alphabet.
///
/// `E3-D03` owns what the names mean, which ranges are checked, and what a
/// hostile theme cannot do with them. This type exists so the two modules can
/// agree on one minimal shared thing without either waiting on the other.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub struct TokenName {
    /// The bytes, zero-filled past `len`.
    bytes: [u8; TOKEN_NAME_MAX],
    /// How many of them are the name.
    len: u8,
}

impl TokenName {
    /// Check `name` against the grammar and keep it.
    ///
    /// # Errors
    ///
    /// [`Refused::NotATokenName`] for a name that is empty, longer than
    /// [`TOKEN_NAME_MAX`], contains anything outside `a-z`, `0-9`, `-` and `.`,
    /// does not start with a letter, or is spelled entirely from `0-9` and
    /// `a-f`. The last two clauses are the ones doing the work; see the type's
    /// documentation for why it takes both of them.
    pub const fn new(name: &str) -> Result<Self, Refused> {
        let src = name.as_bytes();
        if src.is_empty() || src.len() > TOKEN_NAME_MAX || !src[0].is_ascii_lowercase() {
            return Err(Refused::NotATokenName);
        }
        let mut bytes = [0u8; TOKEN_NAME_MAX];
        let mut at = 0;
        // Carried through the one pass rather than computed in a second one, so
        // that the two clauses of the grammar cannot come to disagree about
        // which bytes they read.
        let mut all_hex = true;
        while at < src.len() {
            let byte = src[at];
            let permitted =
                byte.is_ascii_lowercase() || byte.is_ascii_digit() || byte == b'-' || byte == b'.';
            if !permitted {
                return Err(Refused::NotATokenName);
            }
            all_hex = all_hex && byte.is_ascii_hexdigit();
            bytes[at] = byte;
            at += 1;
        }
        if all_hex {
            return Err(Refused::NotATokenName);
        }
        Ok(Self { bytes, len: src.len() as u8 })
    }

    /// The name.
    #[must_use]
    pub fn as_str(&self) -> &str {
        // The error arm is unreachable: the grammar admits ASCII only.
        core::str::from_utf8(&self.bytes[..self.len as usize]).unwrap_or_default()
    }

    /// Its length in bytes.
    #[must_use]
    pub const fn len(&self) -> usize {
        self.len as usize
    }

    /// Never, for a constructed name. Present because a length without it is
    /// half an interface.
    #[must_use]
    pub const fn is_empty(&self) -> bool {
        self.len == 0
    }
}

/// The style tokens a node wears, bounded by [`TOKENS_MAX`].
///
/// Opaque to this module on purpose: nothing here can resolve a token, order two
/// by precedence, or ask what colour one is. That is not an omission to be
/// filled in later — it is the reason a projection can hand one tree to a
/// high-contrast theme, a monochrome remote client and a screen reader that
/// renders nothing at all, and have all three be right.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub struct TokenSet {
    /// The names, in declaration order. `token.rs` decides what order means.
    items: [Option<TokenName>; TOKENS_MAX],
    /// How many are real.
    len: u8,
}

impl TokenSet {
    /// Bare: the node takes whatever the theme gives a node of its role.
    pub const EMPTY: Self = Self { items: [None; TOKENS_MAX], len: 0 };

    /// This set with one more token.
    ///
    /// # Errors
    ///
    /// [`Refused::TooManyTokens`] past [`TOKENS_MAX`].
    pub const fn push(mut self, name: TokenName) -> Result<Self, Refused> {
        if self.len as usize >= TOKENS_MAX {
            return Err(Refused::TooManyTokens);
        }
        self.items[self.len as usize] = Some(name);
        self.len += 1;
        Ok(self)
    }

    /// How many tokens this node wears.
    #[must_use]
    pub const fn len(&self) -> usize {
        self.len as usize
    }

    /// Does it wear none?
    #[must_use]
    pub const fn is_empty(&self) -> bool {
        self.len == 0
    }

    /// Every token, in declaration order.
    pub fn iter(&self) -> impl Iterator<Item = TokenName> + '_ {
        self.items[..self.len as usize].iter().copied().flatten()
    }

    /// Is `name` among them?
    #[must_use]
    pub fn contains(&self, name: &str) -> bool {
        self.iter().any(|token| token.as_str() == name)
    }
}

/// Which part of the vocabulary a role belongs to.
///
/// Four families, and the census is load-bearing rather than descriptive: a role
/// belonging to none of them would be a role with no answer to *what can a
/// projection do with this*, and cannot be written, because a `vocabulary!` line
/// without a family does not parse. A role that would need a fifth family is a
/// change to what this layer claims to be. The census is asserted by
/// `the_family_census_is_what_the_rfc_says`, so a twenty-third role fails a test
/// until somebody edits a number that RFC 0077 quotes.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Family {
    /// Holds other nodes and says how they relate. Nine roles.
    Structure,
    /// Says something and holds nothing. Four roles.
    Content,
    /// Carries intent: operating it changes the world. Five roles.
    Control,
    /// Places content in an ordered dimension the application owns. Four roles.
    Arrangement,
}

/// The vocabulary, written once so that it cannot be written twice.
///
/// # Why this is a macro, in a tree that mostly refuses them
///
/// Because the alternative was four sequences that had to agree. [`Role`]'s
/// variants, `Role::ALL`, `Role::COUNT` and `Role::index` were each written by
/// hand, and a role could be added to the enum and left out of the array: every
/// test in this module iterates `ALL`, and a loop over a list cannot see what
/// the list omits. Two adversarial reviews found that hole. The first was
/// answered with a test — an exhaustive match, one `const` arm per variant —
/// and the second found the hole still open underneath it, because an
/// exhaustive match demands an *arm*, not an arm that says anything.
/// `Role::Other => {}` compiles, and an empty arm is what somebody adding a
/// role in a hurry would write.
///
/// No test closes that. What closes it is that there is no second place to
/// write a role. One line below carries everything the rest of this module asks
/// a role for — what it is called, which family it belongs to, whether it may
/// carry an intent, and where it may sit — and `ALL`, `COUNT`, `index`, `name`,
/// `family`, `is_operable` and `accepts_parent` are all emitted from it. Adding
/// `Role::Other` means adding a line to a list somebody reads, in a diff that
/// also moves the family census `the_family_census_is_what_the_rfc_says`
/// asserts and trips `the_vocabulary_has_no_escape_hatch` by name. That is what
/// the exit of `E3-D01` wants: enlarging the vocabulary is a visible, arguable
/// act rather than something that can be smuggled past an array.
///
/// The order of the lines is the order of `ALL` and the value of `index`, and a
/// projection's dispatch table is indexed by it. The cost of the macro is that
/// one indirection stands between a reader and the enum, which is real and is
/// why nothing else in this crate is written this way: it is paid here because
/// here the second copy was the defect.
macro_rules! vocabulary {
    (
        $(
            $(#[$about:meta])*
            $variant:ident, $spelling:literal, $since:literal, $family:ident, $operable:literal,
            $parent:pat,
        )*
    ) => {
        /// What a node *is*. The closed vocabulary, version 1.
        ///
        /// Twenty-two variants: no `Other`, no `Custom`, no variant carrying a
        /// string, and no `#[non_exhaustive]`. The module documentation argues
        /// the size; RFC 0077 records what was refused to reach it, and what
        /// observation would say the number was wrong.
        ///
        /// Read the families rather than the list. [`Family::Structure`] is
        /// what a projection must preserve, [`Family::Content`] is what it must
        /// present, [`Family::Control`] is what it must make operable, and
        /// [`Family::Arrangement`] is the part an application draws itself
        /// while still saying what is in it.
        ///
        /// The variants, and everything this module answers about them, are
        /// emitted from the `vocabulary!` invocation that declares them, which
        /// is the only place a role is written.
        #[derive(Clone, Copy, Debug, PartialEq, Eq)]
        pub enum Role {
            $($(#[$about])* $variant,)*
        }

