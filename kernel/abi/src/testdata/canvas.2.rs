// SPDX-License-Identifier: Apache-2.0 OR MIT
    /// Does it place none?
    ///
    /// Legal to build, and never admitted. [`admit`](Self::admit) refuses it
    /// with [`Escape::NothingPlaced`] once the tree is a tree and the named node
    /// is a canvas of it, and with whatever is wrong *before* that when
    /// something is — a tree that fails [`check`], a node that is not a canvas,
    /// a selection on a foreign lane. First cause, not first consequence, which
    /// is what `a_tree_the_vocabulary_refuses_is_not_a_participant` asserts and
    /// what two earlier versions of this sentence got wrong in both directions.
    /// A canvas that places nothing has declared nothing; see the module's *Why
    /// clause 4 has a second half*.
    #[must_use]
    pub const fn is_empty(&self) -> bool {
        self.len == 0
    }

    /// Every placement, in declaration order.
    pub fn placements(&self) -> impl Iterator<Item = Placement> + '_ {
        self.placed[..self.len as usize].iter().copied().flatten()
    }

    /// Where this arrangement puts `occupant`, if it puts it anywhere.
    #[must_use]
    pub fn placement_of(&self, occupant: NodeId) -> Option<Placement> {
        self.placements().find(|placement| placement.occupant == occupant)
    }

    /// Meet a tree, and be admitted as a participant or refused as an escape.
    ///
    /// This is where the floor is enforced and where the only [`Participating`]
    /// in existence comes from. It checks, in order: that the tree is a tree at
    /// all; that the named canvas is one; that a confined selection names a lane
    /// of it; that every placement names an occupant of it, placed as its role
    /// permits; that nothing under the canvas is of a role its dimension cannot
    /// hold; and finally the clause that matters — that **something is placed,
    /// and every clip and every marker the tree declares under this canvas is
    /// placed**.
    ///
    /// # Why it checks the vocabulary first
    ///
    /// Two reasons, and the second is why it is not merely tidy.
    /// [`crate::node::check`] is what makes *belongs to this canvas* decidable:
    /// it bounds the parent walk, so a tree whose parents form a cycle is
    /// refused before anything here walks one. And an arrangement over a tree
    /// with two nodes of one identity would answer questions with whichever it
    /// found first, which is worse than refusing.
    ///
    /// # Errors
    ///
    /// The first [`Escape`] found, for the reason `check` returns the first
    /// [`Defect`]: a declaration with two faults is one somebody is still
    /// writing.
    ///
    /// # Why this is quadratic, and why that is right here
    ///
    /// It resolves identities by scanning, because this crate has no hash set —
    /// RFC 0004 — and because a projection is not meant to call it every frame
    /// any more than it calls `check` every frame. This is for authors, for
    /// tests, and for the moment a canvas is first declared; a projection
    /// validates incrementally at the delta that moved a clip.
    pub fn admit<'a>(&'a self, nodes: &'a [Node]) -> Result<Participating<'a>, Escape> {
        if let Err(defect) = check(nodes) {
            return Err(Escape::Vocabulary(defect));
        }

        match find(nodes, self.canvas) {
            Some(node) if node.role == Role::Canvas => {}
            _ => return Err(Escape::NotACanvas(self.canvas)),
        }

        if let Some(lane) = self.selection.lane
            && !is_lane_of(nodes, lane, self.canvas)
        {
            return Err(Escape::NotALane(lane));
        }

        for placement in self.placements() {
            let Some(node) = find(nodes, placement.occupant) else {
                return Err(Escape::NotAnOccupant(placement.occupant));
            };
            if !occupies(nodes, node, self.canvas) {
                return Err(Escape::NotAnOccupant(node.id));
            }
            let agrees = matches!(
                (node.role, placement.span),
                (Role::Clip, Span::Between(_)) | (Role::Marker, Span::At(_))
            );
            if !agrees {
                return Err(Escape::Mistimed(node.id));
            }
        }

        // The floor's scope, and the reason it is checked before the two halves
        // below rather than after them: those two are about *the clips and
        // markers* under this canvas, and this is what stops that being a set an
        // author chooses. `Role::List`, `Role::Group` and the rest accept any
        // parent the vocabulary allows, so the content a canvas actually draws
        // could hang off it as a list — placed nowhere, asked nothing, and
        // invisible to a clause that only counts clips — while one token clip
        // satisfied everything below. That is RFC 0078's own argument about
        // vacuous compliance, one level down from where it was made.
        placeable_below(nodes, self.canvas)?;

        // The floor, first half. A declaration that places nothing complies with
        // the loop below by giving it nothing to object to, and that is the
        // cheapest escape available: one empty lane under a canvas drawing the
        // whole sequence itself. It is refused before the loop rather than
        // inside it, because there is no one node to name — the canvas is the
        // thing that said nothing.
        if self.len == 0 {
            return Err(Escape::NothingPlaced(self.canvas));
        }

        // The floor, second half. Everything above refuses a declaration that
        // says something wrong; this refuses one that does not say enough, which
        // is the failure section 13 is actually about.
        for node in nodes {
            if occupies(nodes, node, self.canvas) && self.placement_of(node.id).is_none() {
                return Err(Escape::Unplaced(node.id));
            }
        }

        Ok(Participating { nodes, arrangement: self })
    }
}

/// Is everything under `parent` something the dimension can hold — or which
/// node is the first that is not?
///
/// A lane, a clip and a marker are the three roles a canvas's dimension has a
/// place for, and this walks the whole subtree rather than the canvas's own
/// children because the smuggling works at any depth: a list under a clip is the
/// same escape one level further down. The recursion terminates because
/// [`check`] has already refused a parent chain that does not reach a root.
///
/// # Errors
///
/// [`Escape::Unplaceable`], naming the first such node in declaration order.
fn placeable_below(nodes: &[Node], parent: NodeId) -> Result<(), Escape> {
    for child in children(nodes, parent) {
        match child.role {
            Role::Track | Role::Clip | Role::Marker => {}
            _ => return Err(Escape::Unplaceable(child.id)),
        }
        placeable_below(nodes, child.id)?;
    }
    Ok(())
}

/// Is `lane` a track of `canvas` in this tree?
fn is_lane_of(nodes: &[Node], lane: NodeId, canvas: NodeId) -> bool {
    matches!(find(nodes, lane), Some(node) if node.role == Role::Track && node.parent == canvas)
}

/// Is `node` a clip or a marker that belongs to `canvas`?
///
/// The vocabulary's placement rules make this two steps and never more: a clip
/// sits on a track and a track sits on a canvas, and a marker sits on either. So
/// this is the whole of *belongs to*, and it is written here rather than in
/// `node.rs` because it is a question about one canvas rather than about the
/// tree.
fn occupies(nodes: &[Node], node: &Node, canvas: NodeId) -> bool {
    if node.role != Role::Clip && node.role != Role::Marker {
        return false;
    }
    if node.parent == canvas {
        return true;
    }
    let Some(lane) = find(nodes, node.parent) else { return false };
    lane.role == Role::Track && lane.parent == canvas
}

/// A canvas that has met the floor, and the only thing in this module that can
/// be asked a question.
///
/// Holding one of these is a proof rather than a convenience: it cannot be
/// built except by [`Arrangement::admit`], so every query below is asking
/// something of a canvas that has declared its content. That is the whole
/// mechanism by which *a canvas may keep its pixels and may not keep its
/// content* is a property of the types rather than a sentence in a style guide.
#[derive(Clone, Copy, Debug)]
pub struct Participating<'a> {
    /// The declared tree, checked.
    nodes: &'a [Node],
    /// The arrangement over it, admitted.
    arrangement: &'a Arrangement,
}

impl<'a> Participating<'a> {
    /// The canvas this is about.
    #[must_use]
    pub const fn canvas(&self) -> NodeId {
        self.arrangement.canvas
    }

    /// The admitted declaration.
    #[must_use]
    pub const fn arrangement(&self) -> &'a Arrangement {
        self.arrangement
    }

    /// The tree it was admitted against.
    #[must_use]
    pub const fn nodes(&self) -> &'a [Node] {
        self.nodes
    }

    /// The handle to the pixels this canvas draws itself, if it declared one.
    ///
    /// The other half of section 13's sentence, and the half a declaration is
    /// most likely to have and least likely to be asked for: an application that
    /// renders a timeline holds that rendering somewhere, and
    /// [`crate::node::Content::Media`] is the vocabulary's word for *it is mine,
    /// here is the capability that names it*.
    ///
    /// Nothing in this module resolves it, decodes it, or derives an answer from
    /// it, and that independence is a property worth testing rather than an
    /// omission to apologise for: every query here returns exactly what it would
    /// return if this were `None`, so a consumer that cannot render is not a
    /// consumer that gets less. Where the two halves do meet is
    /// [`Escape::NothingPlaced`] — a canvas may not declare a rendering and
    /// place nothing under it.
    #[must_use]
    pub fn rendering(&self) -> Option<CapRef> {
        match find(self.nodes, self.arrangement.canvas)?.content {
            Content::Media(handle) => Some(handle),
            Content::None | Content::Text(_) | Content::Value(_) => None,
        }
    }

    /// Which lane an occupant of this canvas is on, or `Ok(None)` for one that
    /// sits on the canvas itself.
    ///
    /// Answered from the tree, because the tree is where it is said. This is the
    /// join working in the direction the arrangement deliberately does not
    /// carry.
    ///
    /// # Errors
    ///
    /// [`Escape::NotOfThisCanvas`] for a node this canvas does not declare. The
    /// two answers that separates are *it sits on the canvas itself* and *it is
    /// not mine to say about* — this canvas's marker and another canvas's clip —
    /// and while this returned an `Option` it spelled both of them `None`, which
    /// is the collapse [`Sole`] exists to refuse, happening one method over.
    pub fn lane_of(&self, occupant: NodeId) -> Result<Option<NodeId>, Escape> {
        if !self.declares(occupant) {
            return Err(Escape::NotOfThisCanvas(occupant));
        }
        Ok(self.lane_of_declared(occupant))
    }

    /// The same question, asked of a node this canvas is already known to
    /// declare.
    ///
    /// Every caller of this is walking placements, and a placement is in the
    /// arrangement only because [`Arrangement::admit`] found its occupant under
    /// this canvas — so the scope check above would be asking again what
    /// admission already answered, once per placement.
    fn lane_of_declared(&self, occupant: NodeId) -> Option<NodeId> {
        let node = find(self.nodes, occupant)?;
        let parent = find(self.nodes, node.parent)?;
        (parent.role == Role::Track).then_some(parent.id)
    }

    /// Does this canvas declare `node` — is it the canvas, one of its lanes, or
    /// one of its occupants?
    ///
    /// The scope of every question here, and what each of them is refused by. A
    /// canvas answering about a node from elsewhere in the tree would be
    /// answering for a surface it has no standing over, and that answer would
    /// look exactly like a real one.
    ///
    /// [`operable`](Self::operable) and [`lane_of`](Self::lane_of) ask this of
    /// the node they are about. The three queries over a lane ask the narrower
    /// half of it — that the lane is a [`Role::Track`] of this canvas — because
    /// *what is on this lane* is not a question a marker or a clip can answer
    /// either, and the word for the refusal is [`Escape::NotALane`]. Once, only
    /// `operable` asked anything: a lane query given a stranger, a command or
    /// another canvas's track answered [`Sole::Nothing`], which is the one
    /// answer [`Sole`] exists to keep apart from a refusal.
    #[must_use]
    pub fn declares(&self, node: NodeId) -> bool {
        let canvas = self.arrangement.canvas;
        if node == canvas || is_lane_of(self.nodes, node, canvas) {
            return true;
        }
        matches!(find(self.nodes, node), Some(found) if occupies(self.nodes, found, canvas))
    }

    /// What an agent may invoke on a node of this canvas.
    ///
    /// **The scriptable half of the exit.** Addressability got the agent an
    /// identity; this is what it does with one. The answer comes from the node's
    /// own declaration — the capability it carries and whether the application
    /// currently declares it operable — so an agent that located a clip by time
    /// and lane can act on it without a coordinate, a pixel or an index, and a
    /// projection can tell the three cases apart. See [`Operable`].
    ///
    /// # Errors
    ///
    /// [`Escape::NotOfThisCanvas`] for anything this canvas does not declare.
    /// This is the only place in the module that reads a node's declaration and
    /// answers what may be invoked on it — the read itself is private — so there
    /// is no unscoped version of this answer to reach for instead. The claim is
    /// that narrow on purpose, because two things next to it are still true and
    /// should not be: a caller can write [`Operable::Invocable`] for itself out
    /// of a capability it already holds, and can read [`Node::intent`], which
    /// `node.rs` publishes. Both of those are a caller stating a fact about a
    /// node. Neither is this module turning a node into an answer for a surface
    /// that did not declare it, which is the answer an agent acts on.
    pub fn operable(&self, node: NodeId) -> Result<Operable, Escape> {
        if !self.declares(node) {
            return Err(Escape::NotOfThisCanvas(node));
        }
        match find(self.nodes, node) {
            Some(found) => Ok(Operable::of(found)),
            None => Err(Escape::NotOfThisCanvas(node)),
        }
    }

    /// Every occupant of `lane` that shares any tick with `span`, in declaration
    /// order.
    ///
    /// Markers are not among them. A marker names an instant rather than
    /// occupying it — a playhead over a clip has not made the clip two things —
    /// so *what is here* is a question about clips.
    ///
    /// That is deliberately not the rule [`selected`](Self::selected) follows,
    /// and the difference is the difference between the questions: *what
    /// occupies this stretch* is about what fills it, while *what does this
    /// selection touch* is about everything placed inside it, cues included,
    /// because a ripple delete over a stretch moves the cues in it too.
    ///
    /// # Errors
    ///
    /// [`Escape::NotALane`] for anything that is not a [`Role::Track`] of this
    /// canvas. See [`declares`](Self::declares).
    pub fn occupants_over(
        &self,
        lane: NodeId,
        span: Extent,
    ) -> Result<impl Iterator<Item = NodeId> + '_, Escape> {
        if !is_lane_of(self.nodes, lane, self.arrangement.canvas) {
            return Err(Escape::NotALane(lane));
        }
        let placed = self.arrangement.placements();
        let over = placed
            .filter(move |placement| match placement.span {
                Span::Between(extent) => {
                    extent.overlaps(span) && self.lane_of_declared(placement.occupant) == Some(lane)
                }
                Span::At(_) => false,
            })
            .map(|placement| placement.occupant);
        Ok(over)
    }

    /// The occupant of `lane` that contains the whole of `span` — the question
    /// section 13 asks.
    ///
    /// Three answers, not two: see [`Sole`]. [`Sole::Several`] is what a
    /// crossfade produces and is a different word from [`Sole::Nothing`],
    /// because an agent told *the clip* when there are two has been given a
    /// wrong answer confidently, and one told *nothing is there* when two things
    /// are has been given a different wrong answer. The honest next call is
    /// [`occupants_over`](Self::occupants_over).
    ///
    /// # Errors
    ///
    /// [`Escape::NotALane`] for anything that is not a [`Role::Track`] of this
    /// canvas — which is a third refusal on top of [`Sole`]'s two, and belongs
    /// outside it: *nothing is there* and *two things are* are answers about a
    /// lane, and this is the absence of one to answer about.
    pub fn occupant_between(&self, lane: NodeId, span: Extent) -> Result<Sole, Escape> {
        self.sole(lane, |extent| extent.covers(span))
    }

    /// The occupant of `lane` at `instant` — *what is under the playhead*.
    ///
    /// Three answers, on [`occupant_between`](Self::occupant_between)'s
    /// reasoning exactly.
    ///
    /// # Errors
    ///
    /// [`Escape::NotALane`], as above.
    pub fn occupant_at(&self, lane: NodeId, instant: Ticks) -> Result<Sole, Escape> {
        self.sole(lane, |extent| extent.contains(instant))
    }

    /// The one clip of `lane` whose extent satisfies `wanted`, or why there is
    /// not one.
    ///
    /// Both public queries are this with a different predicate, so the counting
    /// — and the refusal to guess once the count is two, and the refusal to
    /// answer at all about a lane that is not this canvas's — is written once
    /// and cannot drift between them.
    fn sole(&self, lane: NodeId, wanted: impl Fn(Extent) -> bool) -> Result<Sole, Escape> {
        if !is_lane_of(self.nodes, lane, self.arrangement.canvas) {
            return Err(Escape::NotALane(lane));
        }
        let mut only = Sole::Nothing;
        for placement in self.arrangement.placements() {
            let Span::Between(extent) = placement.span else { continue };
            if !wanted(extent) || self.lane_of_declared(placement.occupant) != Some(lane) {
                continue;
            }
            only = match only {
                Sole::Nothing => Sole::One(placement.occupant),
                Sole::One(_) | Sole::Several => return Ok(Sole::Several),
            };
        }
        Ok(only)
    }

    /// Which occupants the declared selection touches.
    ///
    /// The join between a selection over the dimension and the identities the
    /// vocabulary addresses: an agent selects a stretch, this says what is in
    /// it, and what it does next is invoke the capability one of those nodes
    /// carries — [`operable`](Self::operable) is that step. Empty when nothing
    /// is selected, and empty when the selected stretch is empty, which are
    /// different facts that [`Selection::is_nothing`] tells apart.
    ///
    /// Markers are included, unlike in
    /// [`occupants_over`](Self::occupants_over), because a marker is placed in
    /// the dimension and a selection is a stretch of it: a cue at 5 s is inside
    /// a selection of 4.2 s to 6.8 s by every reading an editor has. The first
    /// version of this dropped every marker silently, which also made
    /// [`Phrase::in_selection`] false for a playhead the selection plainly
    /// covered.
    pub fn selected(&self) -> impl Iterator<Item = NodeId> + '_ {
        self.arrangement
            .placements()
            .filter(move |placement| self.within_selection(*placement))
            .map(|placement| placement.occupant)
    }

    /// Does the declared selection touch this placement?
    fn within_selection(&self, placement: Placement) -> bool {
        let Some(span) = self.arrangement.selection.span else { return false };
        if !placement.span.touches(span) {
            return false;
        }
        match self.arrangement.selection.lane {
            Some(lane) => self.lane_of_declared(placement.occupant) == Some(lane),
            None => true,
        }
    }

    /// How many phrases a full description of this canvas takes.
    ///
    /// Call it to size the buffer [`linearise`](Self::linearise) is given. It is
    /// a walk rather than a stored count because the tree is the authority on
    /// what is in the canvas and this module refuses to keep a second copy of
    /// that.
    #[must_use]
    pub fn phrases(&self) -> usize {
        1 + self.below(self.arrangement.canvas)
    }

    /// How many nodes sit under `parent`, at any depth.
    fn below(&self, parent: NodeId) -> usize {
        children(self.nodes, parent).map(|child| 1 + self.below(child.id)).sum()
    }

    /// Say the whole canvas, in reading order, into `into`; answer how many
    /// phrases that took.
    ///
    /// This is the screen-reader half of section 13's test, and the claim it
    /// makes is narrow and checkable: **a consumer that never renders anything
    /// can name every occupant of a canvas, say when it is, say which lane it is
    /// on, and know what may be invoked on it**, from the declaration alone.
    ///
    /// # What reading order is, and what it is not
    ///
    /// It is the tree's declaration order, depth first: the canvas, then each
    /// lane, then what is on it. That is the order the **author** declared, and
    /// it is deliberately not the order the clock runs. Nothing in
    /// [`admit`](Arrangement::admit) requires a tree to declare its clips
    /// chronologically and nothing here sorts them, because a timeline read in
    /// time order interleaves every lane and leaves a screen reader announcing
    /// three lanes' worth of clips with no structure to hang them on.
    ///
    /// A consumer that wants chronological order can have it without this
    /// module's help, because every phrase carries its own [`Spoken`] time — and
    /// sorting needs room to put the result, which this crate does not have and
    /// a consumer does. What would be wrong is claiming an order this does not
    /// produce, so the claim is stated in the direction it is true and there is
    /// a test that declares its clips backwards to hold it there.
    ///
    /// It does not produce a sentence. Assembling words is a projection's job
    /// and a locale's, and a module that emitted English here would be a module
    /// every non-English projection had to work around. What it produces is what
    /// a sentence is assembled *from*.
    ///
    /// # Errors
    ///
    /// [`Escape::NoRoom`] when `into` is shorter than
    /// [`phrases`](Self::phrases) — a description that stops halfway says the
    /// content ends where the buffer did — and [`Escape::Unsayable`] for a time
    /// that will not fit [`SPOKEN_DECIMALS`].
    pub fn linearise(&self, into: &mut [Phrase]) -> Result<usize, Escape> {
        let canvas = match find(self.nodes, self.arrangement.canvas) {
            Some(node) => node,
            None => return Err(Escape::NotACanvas(self.arrangement.canvas)),
        };
        let mut at = 0;
        self.say(canvas, 0, into, &mut at)?;
        self.say_below(canvas.id, 1, into, &mut at)?;
        Ok(at)
    }

    /// One node, said.
    ///
    /// The content is copied across whole rather than converted. An earlier
    /// version narrowed it to [`Text`] and mapped the other three kinds to the
    /// empty string, so a clip declared the honest way — `Content::Media`,
    /// samples the application holds elsewhere — linearised to a nameless phrase
    /// with a time and nothing else. There is no conversion here now, and so
    /// there is no conversion to forget to extend: a fifth `Content` kind
    /// arrives in every phrase without this function being touched.
    fn say(
        &self,
        node: &Node,
        depth: u8,
        into: &mut [Phrase],
        at: &mut usize,
    ) -> Result<(), Escape> {
        if *at >= into.len() {
            return Err(Escape::NoRoom);
        }
        let placement = self.arrangement.placement_of(node.id);
        let when = match placement {
            Some(placement) => self.spoken(node.id, placement.span)?,
            None => Spoken::Untimed,
        };
        into[*at] = Phrase {
            node: node.id,
            role: node.role,
            content: node.content,
            depth,
            selected: node.state.holds(StateSet::SELECTED),
            in_selection: matches!(placement, Some(placement) if self.within_selection(placement)),
            when,
            operable: Operable::of(node),
        };
        *at += 1;
        Ok(())
    }

    /// Everything under `parent`, in declaration order, depth first.
    fn say_below(
        &self,
        parent: NodeId,
        depth: u8,
        into: &mut [Phrase],
        at: &mut usize,
    ) -> Result<(), Escape> {
        for child in children(self.nodes, parent) {
            self.say(child, depth, into, at)?;
            self.say_below(child.id, depth + 1, into, at)?;
        }
        Ok(())
    }

    /// A placement, in the unit a description speaks.
    fn spoken(&self, node: NodeId, span: Span) -> Result<Spoken, Escape> {
        let base = self.arrangement.base;
        match span {
            Span::At(instant) => match base.seconds_from_ticks(instant, SPOKEN_DECIMALS) {
                Some(when) => Ok(Spoken::At(when)),
                None => Err(Escape::Unsayable(node)),
            },
            Span::Between(extent) => {
                let from = base.seconds_from_ticks(extent.start(), SPOKEN_DECIMALS);
                let to = base.seconds_from_ticks(extent.end(), SPOKEN_DECIMALS);
                match (from, to) {
                    (Some(from), Some(to)) => Ok(Spoken::Between(from, to)),
                    _ => Err(Escape::Unsayable(node)),
                }
            }
        }
    }
}

/// When a phrase is, in seconds, for a consumer that does not know what a tick
/// is worth.
///
/// Three variants because a description has three cases and not two: the canvas
/// and its lanes are not placed in the dimension at all, a marker is a point in
/// it, and a clip is a stretch. Every [`Quantity`] here is in
/// [`Unit::Seconds`] at [`SPOKEN_DECIMALS`], which is what makes *4.2 s*
/// sayable by something that has never heard of this canvas's base.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Spoken {
    /// Not placed in the dimension: the canvas itself, or a lane, or anything
    /// else the tree declares under them.
    Untimed,
    /// At an instant.
    At(Quantity),
    /// From the first, up to the second.
    Between(Quantity, Quantity),
}

/// One line of a description: what a consumer that renders nothing has to work
/// with.
///
/// # Why it carries the content rather than only an identity
///
/// Because a phrase that carried an identity alone would force every consumer to
/// walk the tree again to say anything, and the point of a linearisation is that
/// the consumer does not have to understand the tree. The cost is that a phrase
/// is a couple of hundred bytes, for the reason a [`Node`] is — this is a thing
/// to be read rather than sent, and the day it is sent the text goes by
/// reference into an arena.
///
/// It carries the whole [`Content`] and not a string. A narrower field has to
/// decide what to do with the three kinds that are not text, and every answer to
/// that is a loss: the audio clip whose content is [`Content::Media`] is the
/// *canonical* clip rather than an edge case, and a linearisation that dropped
/// its capability would demonstrate the screen-reader half for the one content
/// kind a timeline mostly does not have.
///
/// # Why two flags for selection
///
/// [`selected`](Self::selected) is what the node says about itself.
/// [`in_selection`](Self::in_selection) is whether the canvas's declared
/// selection covers where it sits. They are two different claims, they can
/// disagree — an application that has moved the selection and not yet
/// redeclared the node states is in an ordinary intermediate frame, not a
/// defect — and a projection that saw only one of them would be guessing about
/// the other. Nothing here reconciles them, deliberately: a module that picked
/// a winner would be making a decision the application did not delegate.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub struct Phrase {
    /// Which node this is about. Stable, so an agent can address what it hears.
    pub node: NodeId,
    /// What it is.
    pub role: Role,
    /// What it holds, whole and unconverted.
    pub content: Content,
    /// How deep under the canvas it sits. The canvas itself is zero.
    pub depth: u8,
    /// The node declares itself selected.
    pub selected: bool,
    /// The canvas's declared selection covers where this sits.
    pub in_selection: bool,
    /// When it is.
    pub when: Spoken,
    /// What may be invoked on it. Carried so that a consumer which linearised
    /// the canvas can act on what it heard without walking the tree again —
    /// which is the difference between a description and a script.
    pub operable: Operable,
}

impl Phrase {
    /// A phrase nobody wrote: what a caller fills a buffer with before handing
    /// it to [`Participating::linearise`].
    ///
    /// Its role is [`Role::Surface`] because the vocabulary has no *no role* and
    /// this crate will not invent one for a filler — the honest reading is that
    /// the slots past what `linearise` returns are not phrases at all, and a
    /// consumer that reads them is reading past the end of what was said.
    pub const UNSAID: Self = Self {
        node: NodeId::UNNAMED,
        role: Role::Surface,
        content: Content::None,
        depth: 0,
        selected: false,
        in_selection: false,
        when: Spoken::Untimed,
        operable: Operable::Inert,
    };

    /// What it says, for a consumer that wanted words and can be told there are
    /// none.
    ///
    /// A convenience over [`content`](Self::content), and deliberately an
    /// `Option`: a media clip has no words, which is a fact about the
    /// vocabulary's single content field rather than something to paper over
    /// with an empty string. A projection that needs a name for one reads the
    /// [`Role::Label`] pointed at it by
    /// [`crate::node::Relation::LabelledBy`].
    #[must_use]
    pub const fn says(&self) -> Option<Text> {
        match self.content {
            Content::Text(text) => Some(text),
            Content::None | Content::Value(_) | Content::Media(_) => None,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::node::{
        CapRef, Constraints, Content, Defect, Flow, Node, NodeId, Quantity, Reading, Role,
        StateSet, Text, Unit, canvas_escapes, check, children, find,
    };

    const SURFACE: NodeId = NodeId::new(300);
    const TRANSPORT: NodeId = NodeId::new(310);
    const PLAY: NodeId = NodeId::new(311);
    const SEQUENCE: NodeId = NodeId::new(320);
    const DIALOGUE: NodeId = NodeId::new(321);
    const AMBIENCE: NodeId = NodeId::new(322);
    const MUSIC: NodeId = NodeId::new(323);
    const BED: NodeId = NodeId::new(324);
    const FOLEY: NodeId = NodeId::new(325);
    const STEPS: NodeId = NodeId::new(326);
    const DOOR: NodeId = NodeId::new(327);
    const RAIN: NodeId = NodeId::new(328);
    const PLAYHEAD: NodeId = NodeId::new(329);
    /// A list of takes, declared under a canvas by an application that would
    /// rather not place anything.
    const TAKES: NodeId = NodeId::new(330);
    const TAKE_ONE: NodeId = NodeId::new(331);
    /// A caption, declared under a clip, which is the same escape one level
    /// further down.
    const CAPTION: NodeId = NodeId::new(332);
    /// A second canvas on the same surface, with a lane and a clip of its own.
    const REEL: NodeId = NodeId::new(340);
    const REEL_LANE: NodeId = NodeId::new(341);
    const REEL_CLIP: NodeId = NodeId::new(342);

    /// The canvas's own rendering: the pixels the application draws, named and
    /// never resolved here.
    const RENDERING: CapRef = CapRef::new(0x0300);
    /// What operating the transport's play button does. It is enabled and it
    /// carries this, so a scope-blind reading of that node answers *invocable* —
    /// which is what makes the refusal in
    /// `what_may_be_invoked_is_asked_of_a_canvas_and_not_of_a_node` about scope
    /// rather than about the node having nothing to say.
    const PLAY_INTENT: CapRef = CapRef::new(0x0301);
    /// What operating the other canvas's clip does.
    const REEL_INTENT: CapRef = CapRef::new(0x0340);
    /// The samples behind the music bed — the honest form of a clip's content.
    const BED_SAMPLES: CapRef = CapRef::new(0x03b0);
    /// What operating the music bed does.
    const BED_INTENT: CapRef = CapRef::new(0x0306);
    /// What operating the door slam does.
    const DOOR_INTENT: CapRef = CapRef::new(0x0309);
    /// What operating the rain would do, if the application were letting it.
    const RAIN_INTENT: CapRef = CapRef::new(0x030a);

    fn text(value: &str) -> Content {
        Content::Text(Text::new(value).expect("fits within TEXT_MAX"))
    }

    /// A time in tenths of a second, as ticks of the canvas's base.
    ///
    /// The scale is in the name because `CLAUDE.md` asks for that wherever the
    /// writer knows what is being counted, and here it does: these are the
    /// numbers section 13's sentence is written in, and `42` is 4.2 s.
    fn seconds_x10(value: i64) -> Ticks {
        TimeBase::FLICKS.ticks_from_seconds(value, 1).expect("a time this base can name")
    }

    /// A stretch, in tenths of a second.
    fn span_x10(from: i64, to: i64) -> Extent {
        Extent::new(seconds_x10(from), seconds_x10(to)).expect("a span that advances")
    }

    /// The timeline, as nodes.
    ///
    /// Three lanes rather than the two `node.rs`'s tests needed, because the
    /// question is about *track 3* and a case with no third lane would let the
    /// query pass by having nowhere else to go. `Music` carries a clip with the
    /// same extent as the answer for the same reason: a query that ignored the
    /// lane would return it, and a test that could not tell the two apart would
    /// be asserting less than the sentence it is named after.
    ///
    /// Four declarations here are deliberately unalike, because a fixture where
    /// every node is the same shape proves only that the module works on nodes
    /// that are the same shape:
    ///
    /// - the canvas carries [`Content::Media`], which is section 13's *custom
    ///   rendering* — the half of the sentence a fixture full of `Content::None`
    ///   passes by never declaring;
    /// - `bed` carries media too, because a music bed *is* samples, and a clip
    ///   whose content is text is the unusual case rather than the normal one;
    /// - `ambience` carries no intent, so something in the tree is addressable
    ///   and not scriptable, and the two adjectives cannot be satisfied by one
    ///   assertion;
    /// - `rain` carries an intent and is not enabled, so *not now* has a case
    ///   distinct from *not ever*.
    fn timeline() -> [Node; 13] {
        [
            Node::new(SURFACE, NodeId::UNNAMED, Role::Surface)
                .with_content(text("Sequence"))
                .with_layout(Constraints::flowing(Flow::Block)),
            Node::new(TRANSPORT, SURFACE, Role::Group)
                .with_content(text("Transport"))
                .with_layout(Constraints::flowing(Flow::Inline)),
            Node::new(PLAY, TRANSPORT, Role::Command)
                .with_content(text("Play"))
                .with_state(StateSet::ENABLED)
                .with_intent(PLAY_INTENT),
            // The canvas. Its pixels are the application's — named, not inlined,
            // never resolved here — and everything below it is the content it is
            // not allowed to keep.
            Node::new(SEQUENCE, SURFACE, Role::Canvas)
                .with_content(Content::Media(RENDERING))
                .with_state(StateSet::ENABLED)
                .with_intent(CapRef::new(0x0302))
                .with_layout(Constraints::flowing(Flow::Own).growing(1)),
            Node::new(DIALOGUE, SEQUENCE, Role::Track)
                .with_content(text("Dialogue"))
                .with_state(StateSet::ENABLED)
                .with_intent(CapRef::new(0x0303)),
            // No intent: a clip on a locked lane. Addressable, describable, and
            // nothing an agent may invoke — which `node.rs` spells as the
            // absence of a capability and this module has to be able to say.
            Node::new(AMBIENCE, DIALOGUE, Role::Clip)
                .with_content(text("ambience"))
                .with_state(StateSet::ENABLED),
            Node::new(MUSIC, SEQUENCE, Role::Track)
                .with_content(text("Music"))
                .with_state(StateSet::ENABLED)
                .with_intent(CapRef::new(0x0305)),
            Node::new(BED, MUSIC, Role::Clip)
                .with_content(Content::Media(BED_SAMPLES))
                .with_state(StateSet::ENABLED)
                .with_intent(BED_INTENT),
            Node::new(FOLEY, SEQUENCE, Role::Track)
                .with_content(text("Foley"))
                .with_state(StateSet::ENABLED)
                .with_intent(CapRef::new(0x0307)),
            Node::new(STEPS, FOLEY, Role::Clip)
                .with_content(text("steps"))
                .with_state(StateSet::ENABLED)
                .with_intent(CapRef::new(0x0308)),
            Node::new(DOOR, FOLEY, Role::Clip)
                .with_content(text("door-slam"))
                .with_state(StateSet::ENABLED.with(StateSet::SELECTED))
                .with_intent(DOOR_INTENT),
            // Busy and not enabled: the application is rendering it and is
            // declining to operate it meanwhile.
            Node::new(RAIN, FOLEY, Role::Clip)
                .with_content(text("rain"))
                .with_state(StateSet::BUSY)
                .with_intent(RAIN_INTENT),
            Node::new(PLAYHEAD, SEQUENCE, Role::Marker)
                .with_content(text("Playhead"))
                .with_state(StateSet::ENABLED)
                .with_intent(CapRef::new(0x030b)),
        ]
    }

    /// The same timeline, as an arrangement: the four clauses, met.
    ///
    /// `Dialogue` deliberately runs out at 2 s, so there is a stretch of the
    /// dimension with nothing in it — which is what the selection test needs and
    /// what a set of selected identities could not express.
    fn arrangement() -> Arrangement {
        let placements = [
            Placement::over(AMBIENCE, span_x10(0, 20)),
            Placement::over(BED, span_x10(42, 68)),
            Placement::over(STEPS, span_x10(0, 42)),
            Placement::over(DOOR, span_x10(42, 68)),
            Placement::over(RAIN, span_x10(68, 100)),
            Placement::at(PLAYHEAD, seconds_x10(50)),
        ];
        let mut declared = Arrangement::declaring(SEQUENCE, TimeBase::FLICKS, Selection::NOTHING);
        for placement in placements {
            declared = declared.with_placement(placement).expect("within PLACED_MAX");
        }
        declared
    }

    /// A canvas, a marker on it, and nothing else: the smallest tree that can
    /// carry a time no description is able to hold.
    fn coarse_tree() -> [Node; 3] {
        [
            Node::new(SURFACE, NodeId::UNNAMED, Role::Surface)
                .with_layout(Constraints::flowing(Flow::Block)),
            Node::new(SEQUENCE, SURFACE, Role::Canvas).with_content(Content::Media(RENDERING)),
            Node::new(PLAYHEAD, SEQUENCE, Role::Marker).with_content(text("Playhead")),
        ]
    }

    /// A declaration at one tick a second, placing the playhead past where a
    /// description in seconds can reach.
    fn coarse_arrangement() -> Arrangement {
        let base = TimeBase::new(1).expect("a base, and the coarsest one there is");
        Arrangement::declaring(SEQUENCE, base, Selection::NOTHING)
            .with_placement(Placement::at(PLAYHEAD, Ticks::new(i64::MAX)))
            .expect("one placement")
    }

    /// The nth occupant of a full screen. Written once, because the arrangement
    /// and the tree below have to agree about it or the bound is exercised
    /// against nothing.
    fn full_screen_occupant(nth: usize) -> NodeId {
        NodeId::new(1_000 + nth as u64)
    }

    /// Sixty-four placements of distinct occupants: the bound, filled exactly.
    fn a_full_screen() -> Arrangement {
        let mut declared = Arrangement::declaring(SEQUENCE, TimeBase::FLICKS, Selection::NOTHING);
        for nth in 0..PLACED_MAX {
            let at = nth as i64;
            let placement = Placement::over(full_screen_occupant(nth), span_x10(at, at + 1));
            declared = declared.with_placement(placement).expect("sixty-four fit");
        }
        declared
    }

    /// The tree those sixty-four placements are about: one canvas, one lane, and
    /// a clip for every occupant `a_full_screen` places.
    ///
    /// Without it `PLACED_MAX` is exercised against the builder and nothing
    /// else, because ids that exist in no tree never reach `admit`.
    fn a_full_screen_tree() -> [Node; 67] {
        let surface = Node::new(SURFACE, NodeId::UNNAMED, Role::Surface)
            .with_layout(Constraints::flowing(Flow::Block));
        let mut nodes = [surface; 67];
        nodes[1] =
            Node::new(SEQUENCE, SURFACE, Role::Canvas).with_content(Content::Media(RENDERING));
        nodes[2] = Node::new(DIALOGUE, SEQUENCE, Role::Track).with_content(text("Dialogue"));
        for nth in 0..PLACED_MAX {
            nodes[3 + nth] = Node::new(full_screen_occupant(nth), DIALOGUE, Role::Clip);
        }
        nodes
    }

    /// One surface, two canvases: a sequence, and a reel with a lane and a clip
    /// of its own.
    ///
    /// The fixture every question about scope needs. A stranger id and a
    /// transport button are easy to refuse; the case that decides whether the
    /// scope is real is a node of exactly the right shape — a `Role::Track`, a
    /// `Role::Clip` that is enabled and carries an intent — belonging to a
    /// different surface, because that is the answer a canvas would otherwise
    /// give confidently and have no standing to give.
    fn two_canvases() -> [Node; 7] {
        [
            Node::new(SURFACE, NodeId::UNNAMED, Role::Surface)
                .with_content(text("Sequence"))
                .with_layout(Constraints::flowing(Flow::Block)),
            Node::new(SEQUENCE, SURFACE, Role::Canvas).with_content(Content::Media(RENDERING)),
            Node::new(DIALOGUE, SEQUENCE, Role::Track).with_content(text("Dialogue")),
            Node::new(AMBIENCE, DIALOGUE, Role::Clip).with_content(text("ambience")),
            Node::new(REEL, SURFACE, Role::Canvas),
            Node::new(REEL_LANE, REEL, Role::Track).with_content(text("Reel")),
            Node::new(REEL_CLIP, REEL_LANE, Role::Clip)
                .with_content(text("take"))
                .with_state(StateSet::ENABLED)
                .with_intent(REEL_INTENT),
        ]
    }

    /// The sequence of `two_canvases`, declared: one lane, one clip, placed. The
    /// floor exactly, so that what the tests below assert is the scope and not
    /// the declaration.
    fn one_of_two() -> Arrangement {
        Arrangement::declaring(SEQUENCE, TimeBase::FLICKS, Selection::NOTHING)
            .with_placement(Placement::over(AMBIENCE, span_x10(0, 20)))
            .expect("room for one")
    }

    /// A canvas that places one token clip and hangs the content it actually
    /// draws off itself as a list, where no clause counts it.
    fn content_smuggled() -> [Node; 6] {
        [
            Node::new(SURFACE, NodeId::UNNAMED, Role::Surface)
                .with_layout(Constraints::flowing(Flow::Block)),
            Node::new(SEQUENCE, SURFACE, Role::Canvas).with_content(Content::Media(RENDERING)),
            Node::new(DIALOGUE, SEQUENCE, Role::Track).with_content(text("Dialogue")),
            Node::new(AMBIENCE, DIALOGUE, Role::Clip).with_content(text("ambience")),
            Node::new(TAKES, SEQUENCE, Role::List).with_content(text("Takes")),
            Node::new(TAKE_ONE, TAKES, Role::Item).with_content(text("take 1")),
        ]
    }

    /// **The exit, and section 13's own falsification.**
    ///
    /// *Can an agent select the clip between 4.2 s and 6.8 s on track 3, and can
    /// a screen reader describe it, without either one seeing a single pixel?*
    ///
    /// Nothing in this test constructs, reads or asserts a pixel. The canvas
    /// declares a rendering — it is a canvas, it draws itself — and the test
    /// never resolves the handle; every fact asserted below comes from the
    /// declaration, which is the whole of what the question is asking.
    #[test]
    fn an_agent_selects_the_clip_between_4_2_s_and_6_8_s_on_track_3_and_a_reader_describes_it() {
        let tree = timeline();
        let declared = arrangement();
        let canvas = declared.admit(&tree).expect("a canvas that declared its content");

        // *Without seeing a single pixel.* The pixels exist and are declared:
        // this canvas draws its own and says so with a capability. Nothing below
        // resolves it, and nothing below would answer differently if it were
        // absent — which is the half of section 13's sentence a fixture that
        // declared no rendering at all could never have shown.
        assert_eq!(canvas.rendering(), Some(RENDERING), "the pixels stay the application's");

        // *Track 3.* The agent has no pixels, so the lane is the third one the
        // canvas declares, resolved from the tree — and the identity it gets
        // back is what it addresses from here, because an ordinal is exactly the
        // brittle thing `NodeId` exists to replace.
        let lane = children(&tree, SEQUENCE)
            .filter(|node| node.role == Role::Track)
            .nth(2)
            .expect("a third lane")
            .id;
        assert_eq!(lane, FOLEY);

        // *Between 4.2 s and 6.8 s.* The agent speaks seconds; the canvas
        // declared what a tick is worth; the conversion is exact and there is no
        // floating-point value anywhere in it.
        let span = Extent::new(seconds_x10(42), seconds_x10(68)).expect("a span that advances");
        let answer = canvas.occupant_between(lane, span).expect("a lane of this canvas");
        assert_eq!(answer, Sole::One(DOOR), "one clip covers it, and it is named");
        let clip = answer.one().expect("exactly one");

        // And the lane was load-bearing: another lane holds a clip over exactly
        // the same stretch, and the query did not return it.
        assert_eq!(canvas.occupant_between(MUSIC, span), Ok(Sole::One(BED)));

        // *Select.* What comes back is a node of the tree, so what an agent does
        // next is invoke the capability that node carries — an authorised call
        // and not a click at a coordinate. This is the *scriptable* half, and it
        // is asked of the module rather than of the fixture: the answer is
        // computed from the declaration, and an occupant with nothing to invoke
        // gets a different word rather than the same one.
        let node = find(&tree, clip).expect("the clip is a node");
        assert_eq!(node.role, Role::Clip);
        assert_eq!(node.parent, lane);
        assert_eq!(canvas.lane_of(clip), Ok(Some(FOLEY)));
        assert_eq!(canvas.operable(clip), Ok(Operable::Invocable(DOOR_INTENT)));
        assert_eq!(canvas.operable(AMBIENCE), Ok(Operable::Inert), "addressable, not scriptable");
        let rain = canvas.operable(RAIN);
        assert_eq!(rain, Ok(Operable::Disabled(RAIN_INTENT)), "not now, which is not not ever");
        assert_eq!(
            canvas.operable(PLAY),
            Err(Escape::NotOfThisCanvas(PLAY)),
            "and a canvas refuses to answer for somebody else's surface"
        );

        // The same identity again by the other route: declare the selection an
        // agent would make, and ask what it touches.
        let selecting = declared.with_selection(Selection::over(span).on(lane));
        let selected = selecting.admit(&tree).expect("the selection names a lane of this canvas");
        let mut touched = selected.selected();
        assert_eq!(touched.next(), Some(DOOR));
        assert_eq!(touched.next(), None, "the stretch touches one clip on that lane");

        // *And can a screen reader describe it.* A linearisation names every
        // occupant, in reading order, with its time in seconds — from the
        // declaration, with nothing rendered.
        let mut said = [Phrase::UNSAID; 16];
        let count = selected.linearise(&mut said).expect("room enough to say it");
        assert_eq!(count, selected.phrases());
        let said = &said[..count];

        let spoken = said.iter().find(|phrase| phrase.node == DOOR).expect("the clip is named");
        assert_eq!(spoken.content, text("door-slam"));
        assert_eq!(spoken.says().expect("this one has words").as_str(), "door-slam");
        assert_eq!(spoken.role, Role::Clip);
        assert_eq!(
            spoken.when,
            Spoken::Between(
                Quantity::scaled(4_200, 3, Unit::Seconds),
                Quantity::scaled(6_800, 3, Unit::Seconds)
            ),
            "4.2 s and 6.8 s, as integers with their scale beside them"
        );
        assert!(spoken.selected, "the node says it is selected");
        assert!(spoken.in_selection, "and the declared selection covers where it sits");
        assert_eq!(
            spoken.operable,
            Operable::Invocable(DOOR_INTENT),
            "and what to invoke rides on the phrase, so hearing it is enough to act on it"
        );

