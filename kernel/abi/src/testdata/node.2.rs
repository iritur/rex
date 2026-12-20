// SPDX-License-Identifier: Apache-2.0 OR MIT
        impl Role {
            /// How many roles version 1 of the vocabulary has.
            ///
            /// Counted from the list rather than written as a literal. It was a
            /// literal, under a comment claiming that writing the size down
            /// twice is what gave the closedness test its teeth. It did not:
            /// the second copy was an array, and a variant left out of an array
            /// is a variant no loop over that array can see. A number that is
            /// derived cannot disagree with what it is derived from. Changing
            /// this number means adding or removing a line of the vocabulary,
            /// and RFC 0077 says what that costs.
            pub const COUNT: usize = [$(stringify!($variant)),*].len();

            /// Every role, in declaration order, indexed by
            /// [`index`](Self::index).
            ///
            /// Emitted from the same list as the enum, so it holds every
            /// variant the enum has. Not because a test checks it — the test
            /// that used to is deleted, and deleting it is the repair — but
            /// because there is no way to write a variant this array does not
            /// get.
            ///
            /// **`pub(crate)`, and that is the whole of RFC 0083's *a second
            /// decoder*.** It was public, and a public array is a public
            /// ordinal-to-role map: `Role::ALL[ordinal as usize]` compiled in
            /// every crate, needed no admission, and panicked rather than
            /// refused when the ordinal was out of range — which is exactly the
            /// route a wire ordinal takes when somebody is in a hurry. What is
            /// public now is [`all`](Self::all), which cannot be indexed, and
            /// [`from_index`](Self::from_index), which answers `None`. The
            /// reversal condition is this line saying `pub` again.
            pub(crate) const ALL: [Self; Self::COUNT] = [$(Self::$variant),*];

            /// Every role, in declaration order.
            ///
            /// The iteration [`ALL`](Self::ALL) used to be, without the
            /// subscript. A caller that wants *all of them* gets all of them; a
            /// caller that wants *the one at ordinal `i`* is asking a different
            /// question and [`from_index`](Self::from_index) is where it is
            /// asked, because that is the question that has a wrong answer.
            pub fn all() -> impl Iterator<Item = Self> {
                Self::ALL.into_iter()
            }

            /// The role at that position in the vocabulary, if the vocabulary
            /// has one.
            ///
            /// **The one function that turns an ordinal into a [`Role`].** RFC
            /// 0083's *not representable* rests on there being exactly one, and
            /// this is it: `f_abi::semantic` admits an ordinal against the
            /// agreed version and hands it across the crate boundary as a
            /// number, because that crate cannot see this one, and this is
            /// where the number stops being a number.
            ///
            /// Derived from [`ALL`](Self::ALL) rather than written as a match,
            /// for [`from_name`](Self::from_name)'s reason and it is the same
            /// reason: there is no index this function accepts that is not
            /// already a role, so an integer cannot become an escape hatch by
            /// being passed through here. `None` and never a neutral role —
            /// the module's own *the vocabulary has no escape hatch* is the
            /// argument, and a fallback here would be the wildcard arm moved
            /// one function upstream of the projections that would have held
            /// it.
            ///
            /// It takes no version, and that is deliberate rather than
            /// forgotten: *which versions name this ordinal* is
            /// [`since`](Self::since) against the agreed version, asked by the
            /// `f_abi::semantic::Vocabulary` implementor before the ordinal
            /// gets here. A `from_index` that also took a version would be the
            /// admission written twice.
            #[must_use]
            pub fn from_index(index: usize) -> Option<Self> {
                Self::ALL.get(index).copied()
            }

            /// This role's position in [`ALL`](Self::ALL).
            ///
            /// The enum's own discriminant, which is the position of the line
            /// that declared the role, which is the position of its entry in
            /// `ALL`: one list, read three ways. Two earlier versions of this
            /// comment argued that a second hand-written sequence here was a
            /// check on the first. Neither was; there is no second sequence
            /// now.
            #[must_use]
            pub const fn index(self) -> usize {
                self as usize
            }

            /// The role's name, for a manifest, a log line, or a projection
            /// that prints one.
            ///
            /// Two roles spelled the same would make
            /// [`from_name`](Self::from_name) answer with the earlier one,
            /// which is the one way the list below can be internally wrong. So
            /// that is what `each_role_has_a_name_no_other_role_has` tests, and
            /// it is the only property of the list a test still carries.
            #[must_use]
            pub const fn name(self) -> &'static str {
                match self {
                    $(Self::$variant => $spelling,)*
                }
            }

            /// The role of that name, if the vocabulary has one.
            ///
            /// Derived from [`ALL`](Self::ALL) rather than written as a second
            /// match, which is what makes the negative answer structural: there
            /// is no name this function accepts that is not already a role, so
            /// a string cannot become an escape hatch by being passed through
            /// here.
            #[must_use]
            pub fn from_name(name: &str) -> Option<Self> {
                Self::ALL.into_iter().find(|role| role.name() == name)
            }

            /// The vocabulary version this role was introduced in.
            ///
            /// The second field of the role's line. RFC 0083's admission rule
            /// is `from_index(i)` **and** `since(role) <= agreed`, and this is
            /// the half that was missing: without it a `Vocabulary` implementor
            /// has nothing to filter by, so the version it was handed is a
            /// number it can only discard, and an older receiver is protected
            /// by its own list length — which is what it would have had with no
            /// handshake at all.
            ///
            /// Written on the line rather than derived from the position,
            /// because two roles appended in one release share a version and
            /// nothing about a position says so. The column is asserted
            /// non-decreasing at compile time below this macro, so a role
            /// appended out of order fails the build rather than a review: RFC
            /// 0083 part two's *the vocabulary's indices are append-only* is
            /// what that assertion is, said in the one place a build can read
            /// it.
            /// Unit: none — a vocabulary version ordinal.
            #[must_use]
            pub const fn since(self) -> u16 {
                match self {
                    $(Self::$variant => $since,)*
                }
            }

            /// Which part of the vocabulary this role belongs to.
            ///
            /// The third field of the role's line. A role belonging to no
            /// family cannot be written, because the line does not parse
            /// without one — the small version of the whole argument here: the
            /// question *what can a projection do with this* is asked where the
            /// role is declared rather than left for a test to ask later.
            #[must_use]
            pub const fn family(self) -> Family {
                match self {
                    $(Self::$variant => Family::$family,)*
                }
            }

            /// May a node of this role carry an intent?
            ///
            /// The dividing line is whether invoking it is unambiguous about
            /// *what* was invoked. A [`Role::Label`] with an intent is a
            /// control whose label is itself, which is exactly the ambiguity
            /// that made advisory annotation useless everywhere it was tried; a
            /// [`Role::Row`] with one is a file you can open, and there is
            /// nothing ambiguous about that.
            #[must_use]
            pub const fn is_operable(self) -> bool {
                match self {
                    $(Self::$variant => $operable,)*
                }
            }

            /// May a node of this role sit under a parent of that role?
            ///
            /// `None` is the root position. Only a [`Role::Surface`] may be a
            /// root: a tree with a floating control in it is a tree whose
            /// author has not said which surface it belongs to, and no
            /// projection can guess.
            ///
            /// The rule is the last field of the role's line, written as the
            /// pattern its parent must match. `Some(_any)` is *under anything
            /// at all, but never a root*. The rules that are not `Some(_any)`
            /// are the ones the vocabulary's meaning rests on — cells live in
            /// rows, rows in tables, clips on tracks, tracks in a canvas. Those
            /// are not conventions here.
            #[must_use]
            pub const fn accepts_parent(self, parent: Option<Self>) -> bool {
                match self {
                    $(Self::$variant => matches!(parent, $parent),)*
                }
            }
        }

        /// The `since` column never goes backwards, checked by the compiler.
        ///
        /// RFC 0083 part two says the vocabulary's indices are append-only, and
        /// this is the half of that a build can see: a role inserted in the
        /// middle of the list, or appended with a version below the one before
        /// it, is an index that has been re-meant. That failure is the one
        /// nobody notices — both peers say version 1, both are honest, and 14
        /// is `Toggle` on one and `Command` on the other — so it is refused
        /// here, where the answer arrives as a build error with the list in
        /// front of whoever caused it, rather than in a test that runs later
        /// and names a digest.
        ///
        /// It does not catch a *reorder within one version*, and nothing here
        /// could: two roles both `since: 1` may be swapped and this stays true.
        /// That is what `abi`'s frozen digest over version 1's names is for,
        /// and the two guards are complementary rather than redundant — this
        /// one covers the append, that one covers the shuffle.
        const _: () = {
            let since = [$($since),*];
            let mut i = 1;
            while i < since.len() {
                assert!(
                    since[i - 1] <= since[i],
                    "a role's `since` is below the role before it: the list is not append-only"
                );
                i += 1;
            }
            assert!(
                since.is_empty() || since[0] == 1,
                "the vocabulary's first role belongs to version 1, which is what version 1 is"
            );
        };
    };
}

vocabulary! {
    /// A region a projection can present on its own: a window, a screen, a pane.
    /// The only role that may be a root.
    Surface, "surface", 1, Structure, false, None | Some(Role::Surface),

    /// Children that belong together and are named together. The vocabulary's
    /// workhorse, and deliberately the answer to *toolbar*, *section*,
    /// *fieldset* and *card*, none of which tells a projection anything its
    /// children do not already.
    Group, "group", 1, Structure, false, Some(_any),

    /// An ordered sequence of [`Role::Item`]s that are alike.
    List, "list", 1, Structure, false, Some(_any),

    /// A hierarchy of [`Role::Item`]s that expands and collapses.
    Tree, "tree", 1, Structure, false, Some(_any),

    /// A member of a [`Role::List`], [`Role::Tree`] or [`Role::Choice`], or of
    /// another item where the hierarchy nests.
    Item, "item", 1, Structure, true, Some(Role::List | Role::Tree | Role::Choice | Role::Item),

    /// A grid whose rows carry the same cells in the same order. That equality
    /// is the whole of what makes a column a column here, and [`check`] enforces
    /// it rather than trusting it.
    Table, "table", 1, Structure, false, Some(_any),

    /// One row of a [`Role::Table`].
    Row, "row", 1, Structure, true, Some(Role::Table),

    /// One cell of a [`Role::Row`].
    Cell, "cell", 1, Structure, true, Some(Role::Row),

    /// A declared boundary between groups. Not decoration: it is the difference
    /// between two groups and one group with a gap in it, and only the author
    /// knows which was meant.
    Separator, "separator", 1, Structure, false, Some(_any),

    /// Text that names another node, which says so with
    /// [`Relation::LabelledBy`].
    Label, "label", 1, Content, false, Some(_any),

    /// Text that is itself the content: a paragraph, a file name, a message.
    Text, "text", 1, Content, false, Some(_any),

    /// A picture the projection may describe, substitute, or decline to render.
    /// It carries no intent: a picture you can click is a [`Role::Command`]
    /// whose content is media.
    Image, "image", 1, Content, false, Some(_any),

    /// A reading of how something stands — a count, a message, a condition. A
    /// separate role for *alert* was refused deliberately: urgency is
    /// [`StateSet::INVALID`] or a style token, and a role meaning *pay
    /// attention* is a role every author uses for everything.
    Status, "status", 1, Content, false, Some(_any),

    /// Invoking it does one thing, named by its intent.
    Command, "command", 1, Control, true, Some(_any),

    /// Two states, and invoking it moves between them.
    Toggle, "toggle", 1, Control, true, Some(_any),

    /// Free text a caller supplies.
    Entry, "entry", 1, Control, true, Some(_any),

    /// Exactly one of its [`Role::Item`] children is selected. A radio group, a
    /// dropdown and a segmented control are one role here because they are one
    /// fact and three appearances.
    Choice, "choice", 1, Control, true, Some(_any),

    /// A quantity a caller sets, within whatever its [`Reading`] says. A slider,
    /// a stepper and a spinner are presentations of this — and so is a progress
    /// bar, which is this role with no intent.
    Number, "number", 1, Control, true, Some(_any),

    /// A region whose pixels the application draws, and whose content it must
    /// still declare as children.
    ///
    /// This is the loophole section 13 says could eat the thesis from inside, so
    /// it is not left as a convention: a canvas with no declared children is a
    /// [`Defect::EmptyCanvas`] and the tree does not pass [`check`]. A canvas
    /// that declares nothing is strictly less expressive than the [`Role::Group`]
    /// it should have been.
    Canvas, "canvas", 1, Arrangement, true, Some(_any),

    /// A named lane of an arrangement, declared under a [`Role::Canvas`].
    Track, "track", 1, Arrangement, true, Some(Role::Canvas),

    /// A placed occupant of a [`Role::Track`]. *Where* it is placed — the time
    /// range section 13's question turns on — is not a field here: `canvas.rs`
    /// (`E3-D02`) holds the arrangement and keys it by [`NodeId`], because a
    /// vocabulary extended by widening its node is not closed.
    Clip, "clip", 1, Arrangement, true, Some(Role::Track),

    /// A named point in the arrangement's dimension: a playhead, a cue, a
    /// bookmark.
    Marker, "marker", 1, Arrangement, true, Some(Role::Canvas | Role::Track),
}

/// What an application declares. Section 11's struct, plus one field.
///
/// # The one field section 11 does not have
///
/// [`parent`](Self::parent). Section 11's struct carries no structure at all,
/// because there the tree's shape is stated by the transport — `DeclareNode`
/// says where a node goes — and the struct is only what a node *holds*. This
/// crate has no transport, and a vocabulary you cannot build a tree out of
/// cannot be shown to express three interfaces, which is this decision's exit.
/// So the parent is carried on the node, and a `&[Node]` is a tree. RFC 0077
/// records this as a deliberate departure and names what would make it wrong.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub struct Node {
    /// Stable, author-assigned, and surviving redesign. See [`NodeId`].
    pub id: NodeId,
    /// The node this one sits under, or [`NodeId::UNNAMED`] for a root.
    pub parent: NodeId,
    /// What it is. Closed: see [`Role`].
    pub role: Role,
    /// What it holds.
    pub content: Content,
    /// How it stands.
    pub state: StateSet,
    /// Edges the tree's shape does not already say.
    pub relations: Relations,
    /// What operating it does — a capability, never a callback. `None` means the
    /// node is not operable, which is how read-only is spelled.
    pub intent: Option<CapRef>,
    /// What it needs in order to be useful. Never where it is.
    pub layout: Constraints,
    /// Which semantic tokens it wears. Never what they resolve to.
    pub style: TokenSet,
}

impl Node {
    /// A node with an identity, a place and a role, and nothing else said.
    #[must_use]
    pub const fn new(id: NodeId, parent: NodeId, role: Role) -> Self {
        Self {
            id,
            parent,
            role,
            content: Content::None,
            state: StateSet::NONE,
            relations: Relations::EMPTY,
            intent: None,
            layout: Constraints::LEAF,
            style: TokenSet::EMPTY,
        }
    }

    /// The same node, saying this.
    #[must_use]
    pub fn with_content(self, content: Content) -> Self {
        Self { content, ..self }
    }

    /// The same node, standing like this.
    #[must_use]
    pub fn with_state(self, state: StateSet) -> Self {
        Self { state, ..self }
    }

    /// The same node, doing this when operated.
    ///
    /// Nothing here refuses an intent on an inert role. That refusal belongs to
    /// [`check`], which sees the whole tree and can therefore say which node it
    /// is talking about.
    #[must_use]
    pub fn with_intent(self, intent: CapRef) -> Self {
        Self { intent: Some(intent), ..self }
    }

    /// The same node, needing this.
    #[must_use]
    pub fn with_layout(self, layout: Constraints) -> Self {
        Self { layout, ..self }
    }

    /// The same node, wearing these.
    #[must_use]
    pub fn with_style(self, style: TokenSet) -> Self {
        Self { style, ..self }
    }

    /// The same node, with one more edge.
    ///
    /// # Errors
    ///
    /// [`Refused::TooManyRelations`] past [`RELATIONS_MAX`].
    pub fn with_relation(self, relation: Relation) -> Result<Self, Refused> {
        match self.relations.push(relation) {
            Ok(relations) => Ok(Self { relations, ..self }),
            Err(refused) => Err(refused),
        }
    }
}

/// What is wrong with a declared tree.
///
/// Closed, like everything else here, and each variant names the node so that
/// *which one* does not need a second pass to answer. These are defects of the
/// declaration rather than of the projection: every one of them is something an
/// author can fix and no projection can work around.
///
/// **A variant here owes a test that produces it.** Four of them had none — a
/// review found `DuplicateId`, `UnknownParent`, `UnknownRelation` and `TooDeep`
/// carrying documented claims that nothing ran, and `TooDeep` carries two at
/// once, since it is also how [`check`] terminates on a cycle. All nine have
/// one now. This is an obligation on whoever adds the tenth rather than a
/// property anything mechanical checks: a defect nothing constructs is a
/// sentence, and this module has been wrong about enough of those.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Defect {
    /// A node whose own identity is [`NodeId::UNNAMED`], which names nothing.
    ///
    /// Named here by the parent it claimed, because its own identity is the
    /// value that identifies nothing — which is the whole of why this is a
    /// defect. Nothing can address the node; worse, [`find`] answers it for
    /// every edge that meant *nobody*, so a [`Relation::LabelledBy`] pointing
    /// at [`NodeId::UNNAMED`] would resolve and the tree would pass. Refusing
    /// the identity is what makes that relation a
    /// [`Defect::UnknownRelation`] instead.
    Unnamed {
        /// What it claimed to sit under. [`NodeId::UNNAMED`] here means it
        /// claimed to be a root as well, which is the whole of what it said.
        parent: NodeId,
    },
    /// Two nodes claim one identity, so nothing can address either.
    DuplicateId(NodeId),
    /// A node sits under something that was never declared.
    UnknownParent {
        /// The node with the dangling parent.
        node: NodeId,
        /// What it claimed to sit under.
        parent: NodeId,
    },
    /// A relation points at something that was never declared.
    UnknownRelation {
        /// The node that declared the edge.
        node: NodeId,
        /// What the edge pointed at.
        target: NodeId,
    },
    /// A node sits somewhere its role does not permit — a cell outside a row, a
    /// clip off a track, a control with no surface over it.
    MisplacedChild(NodeId),
    /// A table whose rows carry different numbers of cells, which means it has
    /// no columns, which means it is a list wearing a table's name.
    RaggedTable(NodeId),
    /// An intent on a role that cannot carry one. See [`Role::is_operable`].
    IntentOnInertRole(NodeId),
    /// A canvas that declared no content: the escape hatch, refused.
    EmptyCanvas(NodeId),
    /// A node deeper than [`DEPTH_MAX`], or one whose parent chain never reaches
    /// a root. The two are one check, because a cycle is a chain that does not
    /// end, and the tree is equally unprojectable either way.
    TooDeep(NodeId),
}

/// The node with this identity, if the tree declares one.
#[must_use]
pub fn find(nodes: &[Node], id: NodeId) -> Option<&Node> {
    nodes.iter().find(|node| node.id == id)
}

/// Every node declared directly under `parent`, in declaration order.
pub fn children(nodes: &[Node], parent: NodeId) -> impl Iterator<Item = &Node> {
    nodes.iter().filter(move |node| node.parent == parent)
}

/// Does anything sit under `parent`?
#[must_use]
pub fn has_children(nodes: &[Node], parent: NodeId) -> bool {
    children(nodes, parent).next().is_some()
}

/// How many of this tree's canvases declared nothing.
///
/// **Not the canvas-escape rate, and this comment used to say it was the rate's
/// single-tree term.** It is not: RFC 0077's condition counts *canvases*
/// against nodes, and this counts the narrower thing — a canvas that kept its
/// pixels and declared no content, which is the floor of
/// [`Defect::EmptyCanvas`] being evaded rather than the vocabulary being too
/// small. [`canvas_census`] is the rate's per-tree half.
///
/// A tree that passes [`check`] therefore scores zero here **by construction**,
/// because `check` refuses exactly what this counts — which means an assertion
/// that a checked tree scores zero asserts nothing, and three of this module's
/// assertions used to. What the count is for is a tree nobody checked: a corpus
/// gathered from applications, a projection handed a tree from across a ring, a
/// fixture. `the_escape_count_is_not_the_checker_wearing_a_different_name`
/// exercises it where it can be wrong — `check` names the first defect and
/// stops, and a report that stopped at the first escape would understate.
#[must_use]
pub fn canvas_escapes(nodes: &[Node]) -> usize {
    nodes.iter().filter(|node| node.role == Role::Canvas && !has_children(nodes, node.id)).count()
}

/// The two terms RFC 0077's reversal condition is a ratio of, for one tree: how
/// many nodes are a [`Role::Canvas`], and how many nodes there are.
///
/// `None` for a tree with no nodes, and the `Option` is the whole point of the
/// signature. A rate over an empty corpus is not zero, it is **absent**, and a
/// clean zero is the answer that would retire a reversal condition by accident —
/// the one direction in which this metric can do real damage, because it damages
/// it silently and in the reassuring direction. `E3-B06l`'s exit asks the
/// corpus-level reproduction for the same refusal; this is the per-tree half of
/// it, and the two halves are written the same way on purpose.
///
/// Two integers rather than a ratio, deliberately. A ratio here would be a fixed
/// point whose scale this module chose, and the scale belongs with the target —
/// `claims/0034-canvas-escape-rate.toml` carries both, spelled
/// `canvas_escape_rate_x1000`. It would also be a ratio of one tree, and the
/// rate is defined over a corpus: summing two integers per tree is the only
/// composition that gives the corpus its own denominator rather than an average
/// of averages.
#[must_use]
pub fn canvas_census(nodes: &[Node]) -> Option<(usize, usize)> {
    if nodes.is_empty() {
        return None;
    }
    Some((nodes.iter().filter(|node| node.role == Role::Canvas).count(), nodes.len()))
}

/// Is this a tree a projection can be given?
///
/// # Errors
///
/// The first [`Defect`] found, rather than all of them: a tree with two defects
/// is a tree whose author is still writing it, and a list of consequences is
/// less useful than the first cause.
///
/// # Why this is quadratic, and why that is the right answer here
///
/// Identity and relation targets are resolved by scanning, because this tree has
/// no hash set — RFC 0004, and the iteration order of one is seeded per process
/// — and a sorted index would be scratch memory this signature does not have. A
/// tree large enough for the cost to matter is a tree that fails [`DEPTH_MAX`],
/// or belongs to a projection, which validates incrementally at the delta that
/// changed something rather than over the whole tree. This function is for
/// authors and for tests, and saying so is cheaper than a benchmark nobody would
/// act on.
pub fn check(nodes: &[Node]) -> Result<(), Defect> {
    for (at, node) in nodes.iter().enumerate() {
        // First, because everything below this line reads identities. A node
        // holding `UNNAMED` is not a node with a bad name, it is a node that
        // makes `find` lie: an edge pointing at nothing would resolve to it.
        if !node.id.is_named() {
            return Err(Defect::Unnamed { parent: node.parent });
        }

        if nodes[..at].iter().any(|earlier| earlier.id == node.id) {
            return Err(Defect::DuplicateId(node.id));
        }

        let parent = if node.parent.is_named() {
            match find(nodes, node.parent) {
                Some(found) => Some(found.role),
                None => return Err(Defect::UnknownParent { node: node.id, parent: node.parent }),
            }
        } else {
            None
        };
        if !node.role.accepts_parent(parent) {
            return Err(Defect::MisplacedChild(node.id));
        }

        for relation in node.relations.iter() {
            if find(nodes, relation.target()).is_none() {
                return Err(Defect::UnknownRelation { node: node.id, target: relation.target() });
            }
        }

        if node.intent.is_some() && !node.role.is_operable() {
            return Err(Defect::IntentOnInertRole(node.id));
        }

        if node.role == Role::Canvas && !has_children(nodes, node.id) {
            return Err(Defect::EmptyCanvas(node.id));
        }

        if node.role == Role::Table {
            let mut width: Option<usize> = None;
            // Rows, not children. `accepts_parent` admits a separator under a
            // table — and a separator between two groups of rows is precisely
            // what that role is for, being the difference between two groups
            // and one group with a gap — but a separator carries no cells, so
            // walking every child measured it as a row of width zero and
            // refused the table. `Defect::RaggedTable` says *a table whose rows
            // carry different numbers of cells*; this is the walk that sentence
            // describes. The same reading applies to every other role a table
            // may hold: a caption is not a short row.
            for row in children(nodes, node.id).filter(|child| child.role == Role::Row) {
                let cells = children(nodes, row.id).filter(|cell| cell.role == Role::Cell).count();
                match width {
                    None => width = Some(cells),
                    Some(seen) if seen != cells => return Err(Defect::RaggedTable(node.id)),
                    Some(_) => {}
                }
            }
        }

        // Walk to the root, bounded. A chain longer than the bound is either too
        // deep or a cycle, and nothing downstream can tell the difference.
        let mut walked = 0;
        let mut walking = node.parent;
        while walking.is_named() {
            if walked >= DEPTH_MAX {
                return Err(Defect::TooDeep(node.id));
            }
            match find(nodes, walking) {
                Some(found) => walking = found.parent,
                None => return Err(Defect::UnknownParent { node: node.id, parent: walking }),
            }
            walked += 1;
        }
    }
    Ok(())
}

#[cfg(test)]
mod tests {
    use super::*;

    /// Words a role would be called if somebody gave up.
    ///
    /// The exit of `E3-D01` is *no node marked "other"*, and the cheapest way
    /// for that to stop being true is not a `Role::Other` — which would be
    /// argued about — but a role added late with a name that means the same
    /// thing and a doc comment that apologises for it. So the refusal is
    /// checked against the spellings rather than against the one variant, and
    /// it is checked over `Role::ALL` rather than over the nodes of any one
    /// tree, so that the assertion is about the vocabulary and not about three
    /// examples of it.
    const ESCAPE_WORDS: [&str; 10] = [
        "other",
        "custom",
        "generic",
        "misc",
        "unknown",
        "unspecified",
        "extension",
        "vendor",
        "opaque",
        "any",
    ];

    // `same_name` and `all_holds` were here — two `const fn`s supporting an
    // exhaustive match that asserted every variant into `Role::ALL` at compile
    // time. They are gone with it. The question they answered, *does `ALL` hold
    // this variant*, is no longer a question: `ALL` is emitted from the same
    // list as the enum, so there is no variant it can fail to hold. A helper
    // whose answer is fixed by construction reads as a check and is a decoration.

    fn text(value: &str) -> Content {
        Content::Text(Text::new(value).expect("fits within TEXT_MAX"))
    }

    fn styled(names: &[&str]) -> TokenSet {
        let mut set = TokenSet::EMPTY;
        for name in names {
            set = set
                .push(TokenName::new(name).expect("a token name, not a value"))
                .expect("within TOKENS_MAX");
        }
        set
    }

    fn related(node: Node, edges: &[Relation]) -> Node {
        let mut built = node;
        for edge in edges {
            built = built.with_relation(*edge).expect("within RELATIONS_MAX");
        }
        built
    }

    /// How many canvases a tree is supposed to have, asserted per fixture.
    ///
    /// **This used to be called `no_node_is_an_escape` and used to do three more
    /// things, none of which could fail.** It walked the tree asserting that
    /// each `node.role` was in `Role::ALL`, that no role name read as an escape
    /// word, and that `from_name` round-tripped — but `node.role` is a `Role`,
    /// so all three were questions about the *type* restricted to the roles
    /// three fixtures happen to use, and the type is what
    /// `the_vocabulary_has_no_escape_hatch` and
    /// `each_role_has_a_name_no_other_role_has` already cover over every role.
    ///
    /// What is left is the one thing that is about the tree: the count is a
    /// parameter rather than a zero because two of the three interfaces contain
    /// no canvas at all, and a fixture that loses its canvas or grows one says
    /// so here. The timeline losing its canvas is the timeline ceasing to be the
    /// hard case this module chose it for.
    fn canvases_number(nodes: &[Node], canvases: usize) {
        assert_eq!(
            nodes.iter().filter(|node| node.role == Role::Canvas).count(),
            canvases,
            "the tree's canvases moved, and the exit's hard case moved with them"
        );
    }

    // `all_is_every_variant_the_enum_has` was here, and deleting it is the
    // repair rather than a casualty of it.
    //
    // It matched a `Role` exhaustively, one `const` arm per variant, each arm
    // asserting that `Role::ALL` held the variant that arm named. The claim
    // written about it — in this file and in RFC 0077 — was that a
    // twenty-third role then had two endings and neither was green. There was a
    // third and it was green: `Role::Other => {}`. An exhaustive match demands
    // an *arm*, not an arm that says anything, so a `Role::Other` with an
    // index, a name, the other required arms and an empty arm here passed the
    // whole suite with `ALL` and `COUNT` untouched — including
    // `the_vocabulary_has_no_escape_hatch`, which carries this decision's one
    // named clause.
    //
    // The lesson is not that the test needed a sharper assertion. It is that a
    // test cannot guard a registry it has to be kept in step with by hand. So
    // the registry is gone: `vocabulary!` above emits the enum, `ALL`, `COUNT`,
    // `index`, `name`, `family`, `is_operable` and `accepts_parent` from one
    // list, and a role that is not in that list does not exist to be tested
    // for. What the tests below assert is what the list can still get wrong.

    #[test]
    fn each_role_has_a_name_no_other_role_has() {
        // The one way the vocabulary list can be internally wrong. Everything
        // else about it — that `ALL` holds every variant, that `index` agrees
        // with `ALL`'s order, that `COUNT` is `ALL`'s length — is emitted from
        // the list and cannot disagree with it. Two *spellings* can collide,
        // because the spelling is written out per line, and a collision is not
        // loud: `from_name` answers the earlier role and a projection keyed by
        // name silently merges two roles into one.
        //
        // *The edit that makes this go red:* give two lines in `vocabulary!`
        // one spelling — `Marker, "clip", ...` — and this fails on the round
        // trip before it fails on the uniqueness scan.
        for (at, role) in Role::ALL.iter().enumerate() {
            assert_eq!(
                Role::from_name(role.name()),
                Some(*role),
                "{} does not resolve to itself",
                role.name()
            );
            assert!(
                Role::ALL[..at].iter().all(|earlier| earlier.name() != role.name()),
                "{} shares a name with an earlier role",
                role.name()
            );
        }
    }

    #[test]
    fn the_vocabulary_has_no_escape_hatch() {
        // This decision's one named clause, and the loop over `Role::ALL` is
        // now sound for a structural reason rather than a tested one: `ALL` is
        // emitted from the vocabulary list, so it is every role there is. The
        // version of this test that failed review could not see a `Role::Other`
        // kept out of a hand-written array. There is no hand-written array.
        //
        // *The edit that makes this go red:* add a line to `vocabulary!` —
        // `Other, "other", 1, Structure, false, Some(_any),` — which is the
        // whole of what adding the escape hatch now costs, and this test names
        // it.
        // (`the_family_census_is_what_the_rfc_says` fails on the same line, for
        // the second reason: the census and `COUNT` both move.)
        for role in Role::ALL {
            for word in ESCAPE_WORDS {
                assert!(
                    !role.name().contains(word),
                    "{} is an escape hatch wearing a role's name",
                    role.name()
                );
            }
        }
    }

    #[test]
    fn a_name_that_is_not_a_role_is_refused() {
        // `from_name` is derived from `ALL`, so this asserts a property of the
        // vocabulary rather than of a second match somebody could widen: there
        // is no string that becomes a role by being passed through it.
        for word in ESCAPE_WORDS {
            assert_eq!(Role::from_name(word), None, "{word} was accepted as a role");
        }
        assert_eq!(Role::from_name(""), None);
        assert_eq!(Role::from_name("Surface"), None, "names are exact, not case-folded");
        assert_eq!(Role::from_name("timeline-widget"), None);
    }

    #[test]
    fn an_ordinal_becomes_a_role_here_or_it_does_not_become_one() {
        // RFC 0083's *not representable* rests on there being exactly one
        // function that turns an ordinal into a `Role`, and for three rounds
        // there was none — the RFC named `Role::from_index` as a fact and the
        // item did not exist, while `Role::ALL` was public and
        // `Role::ALL[ordinal as usize]` was a shorter route to the same answer
        // that skipped the admission and panicked instead of refusing. `ALL` is
        // `pub(crate)` now, so that route does not compile outside this crate;
        // this is the route that replaced it.
        //
        // The negative answer is the whole test. A `from_index` that clamped,
        // wrapped or fell back to a neutral role would be the wildcard arm
        // moved one function upstream of the projections that were closed to
        // prevent it, and it would be invisible: every ordinal would decode and
        // a settings panel would be announced wrongly forever.
        //
        // *The edits that make this go red:* making `from_index` total —
        // `ALL[index % COUNT]`, `ALL.get(index).copied().unwrap_or(Role::Group)`
        // — or deriving it from anything but `ALL`, which is how it comes to
        // accept an index that is not a role.
        for (at, role) in Role::all().enumerate() {
            assert_eq!(role.index(), at, "{} is not at its own index", role.name());
            assert_eq!(Role::from_index(at), Some(role), "{} does not round-trip", role.name());
        }
        assert_eq!(Role::all().count(), Role::COUNT);

        // One past the end, and the two values a wire ordinal widened to a
        // `usize` most easily becomes. None of them is a role.
        assert_eq!(Role::from_index(Role::COUNT), None);
        assert_eq!(Role::from_index(Role::COUNT + 1), None);
        assert_eq!(Role::from_index(usize::from(u16::MAX)), None);
        assert_eq!(Role::from_index(usize::MAX), None);
    }

    #[test]
    fn every_role_says_which_version_introduced_it_and_the_column_only_goes_up() {
        // The half of RFC 0083's admission rule that lives here.
        // `f_abi::semantic` asks a `Vocabulary` implementor whether the agreed
        // version names an ordinal, and what the implementor is supposed to
        // answer with is `ALL.iter().filter(|r| r.since() <= agreed)`. Until
        // this column existed there was nothing to filter by, so the agreed
        // version was a number every implementor discarded and an older
        // receiver was protected by its own list length — which is what it
        // would have had with no handshake at all.
        //
        // The non-decreasing property is asserted by the compiler beside the
        // macro, so the edit that breaks it is a build failure rather than this
        // test. It is asserted again here for the reason the tree asserts
        // `size_of::<Sqe>()` twice: a fact held in another item is a fact this
        // one is trusting rather than stating, and a reader of this test should
        // not have to find the `const` block to know the rule exists.
        let mut floor = 0;
        for role in Role::all() {
            assert!(
                role.since() >= floor,
                "{} was introduced before the role in front of it",
                role.name()
            );
            assert!(
                role.since() >= 1,
                "{} claims a version zero, which is no version",
                role.name()
            );
            floor = role.since();
        }

        // And version 1 is the whole list today, which is the fact RFC 0083's
        // frozen digest is a digest *of*. When this stops being true — the day
        // a role is appended under version 2 — the honest edit is to say so
        // here rather than to loosen it, because the number this asserts is
        // what `abi`'s `VOCABULARY_VERSION` has to agree with.
        assert_eq!(floor, 1, "the vocabulary has a version 2 and this test still says it does not");
    }

    #[test]
    fn the_family_census_is_what_the_rfc_says() {
        // Nine, four, five, four. A role cannot be added without a family —
        // the `vocabulary!` line does not parse without one — so what this
        // catches is the addition itself: any new line moves one of these four
        // numbers, and all four are quoted by RFC 0077. That is the point. The
        // diff that grows the vocabulary is the diff that has to argue for it.
        //
        // *The edit that makes this go red:* add any line to `vocabulary!`, or
        // move an existing role between families — `Status` from `Content` to
        // `Control`, say, which is the change somebody would make to give a
        // status an intent without saying so.
        let census =
            |family: Family| Role::ALL.iter().filter(|role| role.family() == family).count();
        assert_eq!(census(Family::Structure), 9);
        assert_eq!(census(Family::Content), 4);
        assert_eq!(census(Family::Control), 5);
        assert_eq!(census(Family::Arrangement), 4);
        assert_eq!(
            census(Family::Structure)
                + census(Family::Content)
                + census(Family::Control)
                + census(Family::Arrangement),
            Role::COUNT
        );
    }

    #[test]
    fn a_token_name_spelled_like_a_value_is_refused() {
        // The one hole in *style is never values*, closed at construction.
        assert_eq!(TokenName::new("ff0000"), Err(Refused::NotATokenName));
        assert_eq!(TokenName::new("12px"), Err(Refused::NotATokenName));
        assert_eq!(TokenName::new("50%"), Err(Refused::NotATokenName));
        assert_eq!(TokenName::new("#surface"), Err(Refused::NotATokenName));
        assert_eq!(TokenName::new("Surface"), Err(Refused::NotATokenName));
        assert_eq!(TokenName::new(""), Err(Refused::NotATokenName));
        // The hex alphabet, not the leading byte: every one of these begins
        // with a letter and would have passed a grammar that only checked that.
        assert_eq!(TokenName::new("abcdef"), Err(Refused::NotATokenName));
        assert_eq!(TokenName::new("a1b2c3"), Err(Refused::NotATokenName));
        assert_eq!(TokenName::new("beef"), Err(Refused::NotATokenName));
        assert!(TokenName::new("surface-2").is_ok());
        assert!(TokenName::new("emphasis").is_ok());
        assert!(TokenName::new("text.danger").is_ok());
    }

    #[test]
    fn text_too_long_is_refused_rather_than_truncated() {
        // Built from an array rather than from `str::repeat`, which lives in
        // `alloc` and this crate does not have one.
        let bytes = [b'n'; TEXT_MAX + 1];
        let long = core::str::from_utf8(&bytes).expect("ASCII");
        assert_eq!(Text::new(long), Err(Refused::TextTooLong));
        let fits = core::str::from_utf8(&bytes[..TEXT_MAX]).expect("ASCII");
        assert_eq!(Text::new(fits).expect("exactly the maximum").len(), TEXT_MAX);
    }

    #[test]
    fn a_fifth_relation_is_refused() {
        // `RELATIONS_MAX` and `TOKENS_MAX` each carry a paragraph of reasoning
        // and neither bound was ever reached by a test, which is how
        // `RELATIONS_MAX` came to be explained by a sentence about `check` that
        // was not true of `check`. A bound nothing hits is a bound nobody has
        // read.
        //
        // *The edit that makes this go red:* change `RELATIONS_MAX` to 5. The
        // fifth relation is then accepted and the refusal never arrives.
        let node = Node::new(NodeId::new(1), NodeId::UNNAMED, Role::Surface);
        let edges = [
            Relation::LabelledBy(NodeId::new(2)),
            Relation::Controls(NodeId::new(3)),
            Relation::Owns(NodeId::new(4)),
            Relation::FlowsTo(NodeId::new(5)),
        ];
        let full = related(node, &edges);
        assert_eq!(full.relations.len(), RELATIONS_MAX);
        assert_eq!(
            full.with_relation(Relation::Owns(NodeId::new(6))),
            Err(Refused::TooManyRelations)
        );
    }

    #[test]
    fn a_fifth_token_is_refused() {
        // *The edit that makes this go red:* change `TOKENS_MAX` to 5.
        let mut set = TokenSet::EMPTY;
        for name in ["surface-1", "emphasis", "text.muted", "field.danger"] {
            set = set.push(TokenName::new(name).expect("a name")).expect("within the bound");
        }
        assert_eq!(set.len(), TOKENS_MAX);
        assert_eq!(set.push(TokenName::new("panel").expect("a name")), Err(Refused::TooManyTokens));
    }

    /// The first hard interface: a settings panel — **the shipped one**.
    ///
    /// It moved to [`crate::example`] and is imported rather than rebuilt
    /// here. `E3-B06h`'s exit is about *one unmodified application*, and a
    /// fixture only this file can reach is a fixture every projection copies;
    /// two copies of a declaration are two applications, and the second one
    /// stops being the one anybody declares the moment a node is added to the
    /// first. The assertions below are unchanged and now run against the value
    /// the projections are handed.
    use crate::example::settings_panel;

