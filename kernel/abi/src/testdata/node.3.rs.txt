// SPDX-License-Identifier: Apache-2.0 OR MIT
    #[test]
    fn a_settings_panel_is_expressible() {
        let panel = settings_panel();
        check(&panel).expect("a settings panel the vocabulary can hold");
        canvases_number(&panel, 0);

        // What a projection gets for free, and what the four rules bought.
        let volume = find(&panel, NodeId::new(16)).expect("the volume");
        let Content::Value(reading) = volume.content else { panic!("a volume is a quantity") };
        assert_eq!(reading.value.unit, Unit::Ratio);
        assert_eq!(reading.low.expect("a floor").scaled, 0);
        assert_eq!(reading.high.expect("a ceiling").scaled, 100);
        assert_eq!(reading.step.expect("an increment").scaled, 5);
        assert!(volume.intent.is_some(), "a settable quantity names the capability that sets it");
        assert!(
            volume.relations.iter().any(|edge| edge == Relation::LabelledBy(NodeId::new(15))),
            "a screen reader learns the name from the tree, not from the author"
        );

        let mute = find(&panel, NodeId::new(17)).expect("the mute toggle");
        assert!(mute.relations.iter().any(|edge| edge == Relation::Controls(NodeId::new(16))));

        // Style is names. Nothing in this tree can hold a value, and the one
        // place one could be smuggled in is refused at construction.
        let entry = find(&panel, NodeId::new(22)).expect("the name entry");
        assert!(entry.style.contains("field.danger"));
        assert!(entry.state.holds(StateSet::INVALID));
        for node in &panel {
            for token in node.style.iter() {
                assert!(
                    TokenName::new(token.as_str()).is_ok(),
                    "a token that would not be accepted today is in a tree"
                );
            }
        }
    }

    /// The second hard interface: a file browser.
    ///
    /// Chosen because it punishes a vocabulary with no honest notion of a
    /// column. A listing is a [`Role::Table`] whose rows carry the same cells in
    /// the same order, and that equality is the whole of what makes *the size
    /// column* something an agent can name — so [`check`] enforces it rather
    /// than leaving it to whoever wrote the rows.
    ///
    /// The tree is ordered so that a cell is last, which lets the ragged case
    /// below be this same tree one node shorter rather than a second fixture
    /// that could drift away from it.
    fn file_browser() -> [Node; 23] {
        const SURFACE: NodeId = NodeId::new(100);
        const BAR: NodeId = NodeId::new(110);
        const BACK: NodeId = NodeId::new(111);
        const FORWARD: NodeId = NodeId::new(112);
        const SEARCH_LABEL: NodeId = NodeId::new(113);
        const SEARCH: NodeId = NodeId::new(114);
        const PLACES: NodeId = NodeId::new(120);
        const HOME: NodeId = NodeId::new(121);
        const DOCUMENTS: NodeId = NodeId::new(122);
        const PICTURES: NodeId = NodeId::new(123);
        const PREVIEW: NodeId = NodeId::new(130);
        const THUMBNAIL: NodeId = NodeId::new(131);
        const COUNTED: NodeId = NodeId::new(140);
        const LISTING: NodeId = NodeId::new(150);
        const HEAD: NodeId = NodeId::new(151);
        const HEAD_NAME: NodeId = NodeId::new(152);
        const HEAD_SIZE: NodeId = NodeId::new(153);
        const REPORT: NodeId = NodeId::new(160);
        const REPORT_NAME: NodeId = NodeId::new(161);
        const REPORT_SIZE: NodeId = NodeId::new(162);
        const NOTES: NodeId = NodeId::new(170);
        const NOTES_NAME: NodeId = NodeId::new(171);
        const NOTES_SIZE: NodeId = NodeId::new(172);

        [
            Node::new(SURFACE, NodeId::UNNAMED, Role::Surface)
                .with_content(text("Files"))
                .with_layout(Constraints::flowing(Flow::Block)),
            Node::new(BAR, SURFACE, Role::Group)
                .with_content(text("Navigation"))
                .with_layout(Constraints::flowing(Flow::Inline)),
            Node::new(BACK, BAR, Role::Command)
                .with_content(text("Back"))
                .with_state(StateSet::ENABLED)
                .with_intent(CapRef::new(0x0101)),
            Node::new(FORWARD, BAR, Role::Command)
                .with_content(text("Forward"))
                .with_intent(CapRef::new(0x0102)),
            Node::new(SEARCH_LABEL, BAR, Role::Label).with_content(text("Search")),
            related(
                Node::new(SEARCH, BAR, Role::Entry)
                    .with_state(StateSet::ENABLED)
                    .with_intent(CapRef::new(0x0103))
                    .with_layout(Constraints::flowing(Flow::Inline).growing(1)),
                &[Relation::LabelledBy(SEARCH_LABEL)],
            ),
            Node::new(PLACES, SURFACE, Role::Tree)
                .with_content(text("Places"))
                .with_layout(Constraints::flowing(Flow::Block).at_most(1600)),
            Node::new(HOME, PLACES, Role::Item)
                .with_content(text("Home"))
                .with_state(StateSet::ENABLED.with(StateSet::EXPANDED))
                .with_intent(CapRef::new(0x0104)),
            Node::new(DOCUMENTS, HOME, Role::Item)
                .with_content(text("Documents"))
                .with_state(StateSet::ENABLED.with(StateSet::SELECTED))
                .with_intent(CapRef::new(0x0105)),
            Node::new(PICTURES, HOME, Role::Item)
                .with_content(text("Pictures"))
                .with_state(StateSet::ENABLED)
                .with_intent(CapRef::new(0x0106)),
            Node::new(PREVIEW, SURFACE, Role::Group).with_content(text("Preview")),
            Node::new(THUMBNAIL, PREVIEW, Role::Image)
                .with_content(Content::Media(CapRef::new(0x0107)))
                .with_layout(Constraints::LEAF.at_least(600)),
            Node::new(COUNTED, SURFACE, Role::Status)
                .with_content(Content::Value(Reading::plain(Quantity::whole(2, Unit::Count)))),
            related(
                Node::new(LISTING, SURFACE, Role::Table)
                    .with_content(text("Documents"))
                    .with_layout(Constraints::flowing(Flow::Block).growing(1)),
                &[Relation::LabelledBy(HEAD)],
            ),
            Node::new(HEAD, LISTING, Role::Row),
            related(
                Node::new(HEAD_NAME, HEAD, Role::Cell)
                    .with_content(text("Name"))
                    .with_state(StateSet::ENABLED)
                    .with_intent(CapRef::new(0x0108)),
                &[Relation::Controls(LISTING)],
            ),
            related(
                Node::new(HEAD_SIZE, HEAD, Role::Cell)
                    .with_content(text("Size"))
                    .with_state(StateSet::ENABLED)
                    .with_intent(CapRef::new(0x0109)),
                &[Relation::Controls(LISTING)],
            ),
            Node::new(REPORT, LISTING, Role::Row)
                .with_state(StateSet::ENABLED.with(StateSet::SELECTED))
                .with_intent(CapRef::new(0x010a)),
            Node::new(REPORT_NAME, REPORT, Role::Cell).with_content(text("quarterly-report.pdf")),
            Node::new(REPORT_SIZE, REPORT, Role::Cell)
                .with_content(Content::Value(Reading::plain(Quantity::whole(20418, Unit::Bytes)))),
            Node::new(NOTES, LISTING, Role::Row)
                .with_state(StateSet::ENABLED)
                .with_intent(CapRef::new(0x010b)),
            Node::new(NOTES_NAME, NOTES, Role::Cell).with_content(text("notes.md")),
            Node::new(NOTES_SIZE, NOTES, Role::Cell)
                .with_content(Content::Value(Reading::plain(Quantity::whole(1177, Unit::Bytes)))),
        ]
    }

    #[test]
    fn a_file_browser_is_expressible() {
        let browser = file_browser();
        check(&browser).expect("a file browser the vocabulary can hold");
        canvases_number(&browser, 0);

        // A column is a position in equal rows, and that is the only thing
        // making *the size column* nameable without a role for a column header.
        let listing = find(&browser, NodeId::new(150)).expect("the listing");
        let widths: [usize; 3] = [151, 160, 170].map(|id| {
            children(&browser, NodeId::new(id)).filter(|cell| cell.role == Role::Cell).count()
        });
        assert_eq!(widths, [2, 2, 2]);
        assert!(
            listing.relations.iter().any(|edge| edge == Relation::LabelledBy(NodeId::new(151))),
            "the table names the row its columns are named by"
        );

        // A size is a quantity in bytes and not a rendered string, so a
        // projection with four characters of room and one with forty both get it
        // right without the application knowing which it is talking to.
        let size = find(&browser, NodeId::new(162)).expect("the report's size");
        let Content::Value(reading) = size.content else { panic!("a size is a quantity") };
        assert_eq!(reading.value.unit, Unit::Bytes);
        assert_eq!(reading.value.scaled, 20418);

        // A row is operable, and so is a cell in the header row: opening a file
        // and sorting a column are both capability invocations, and neither is a
        // gesture a projection has to recognise in order to offer.
        let report = find(&browser, NodeId::new(160)).expect("the selected row");
        assert!(report.state.holds(StateSet::SELECTED));
        assert!(report.intent.is_some());
        assert!(find(&browser, NodeId::new(152)).expect("a header cell").intent.is_some());
    }

    #[test]
    fn a_ragged_table_is_a_defect() {
        // The same tree, one cell shorter. Without the equal-row rule this is a
        // listing with a missing size and no way for anything to know.
        let browser = file_browser();
        let short = &browser[..browser.len() - 1];
        assert_eq!(check(short), Err(Defect::RaggedTable(NodeId::new(150))));
    }

    /// The third hard interface: a timeline, as far as nodes go.
    ///
    /// This is the case section 13 says sank every predecessor, and it is
    /// deliberately only *partly* expressible here. What is nodes is here: the
    /// canvas whose pixels the application draws, the tracks, the clips on them,
    /// the playhead, the transport, and the selection — every one of them
    /// addressable by [`NodeId`] and operable through a capability.
    ///
    /// What is **not** here is where a clip sits, and the split is worth stating
    /// precisely because the last version of this comment quoted section 13's
    /// question while the fixture answered a smaller one. The question is *can
    /// an agent select the clip between 4.2 s and 6.8 s on track 3*. It has two
    /// halves and this decision owns one of them:
    ///
    /// - **Track 3, and the clip on it.** This tree's, and it is here: three
    ///   named tracks under the canvas, each with an occupant, every one of them
    ///   addressable by [`NodeId`] and operable through a capability. The
    ///   fixture had two tracks when that sentence was first written, which made
    ///   the quoted question unanswerable in a way nothing said out loud.
    /// - **Between 4.2 s and 6.8 s.** Not this decision's, and refused by name:
    ///   RFC 0077 refuses a time range on [`Node`], so the ranges, the selection
    ///   over them and the arithmetic that answers *which clip is at this
    ///   instant* are `canvas.rs`'s (`E3-D02`), attached to this tree by node
    ///   identity rather than by a field. That is the whole reason the
    ///   vocabulary can be closed and still grow a neighbour, and it is not this
    ///   module deciding its own scope: `E3-D02`'s exit in `TODO.md` names
    ///   *times* among the four things it owes.
    ///
    /// So what this fixture asserts is the seam: the clips have stable
    /// identities, they are distinct, and the tree says which track each one is
    /// on. `a_timeline_is_expressible_as_far_as_nodes_go` is named for the half
    /// it covers.
    fn timeline() -> [Node; 14] {
        const SURFACE: NodeId = NodeId::new(200);
        const TRANSPORT: NodeId = NodeId::new(210);
        const PLAY: NodeId = NodeId::new(211);
        const STOP: NodeId = NodeId::new(212);
        const ELAPSED: NodeId = NodeId::new(213);
        const ARRANGEMENT: NodeId = NodeId::new(220);
        const DIALOGUE: NodeId = NodeId::new(221);
        const TAKE_THREE: NodeId = NodeId::new(222);
        const TAKE_FOUR: NodeId = NodeId::new(223);
        const MUSIC: NodeId = NodeId::new(224);
        const BED: NodeId = NodeId::new(225);
        const PLAYHEAD: NodeId = NodeId::new(226);
        const EFFECTS: NodeId = NodeId::new(227);
        const STING: NodeId = NodeId::new(228);

        let elapsed_at = Quantity::scaled(4_200, 3, Unit::Seconds);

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
                .with_intent(CapRef::new(0x0201)),
            Node::new(STOP, TRANSPORT, Role::Command)
                .with_content(text("Stop"))
                .with_intent(CapRef::new(0x0202)),
            Node::new(ELAPSED, TRANSPORT, Role::Status)
                .with_content(Content::Value(Reading::plain(elapsed_at))),
            // The canvas. Its pixels are the application's and its content is
            // not: everything below it is declared, which is what stops this
            // being an opaque rectangle and the thesis being true only for
            // toolbars.
            Node::new(ARRANGEMENT, SURFACE, Role::Canvas)
                .with_state(StateSet::ENABLED)
                .with_intent(CapRef::new(0x0203))
                .with_layout(Constraints::flowing(Flow::Own).growing(1)),
            Node::new(DIALOGUE, ARRANGEMENT, Role::Track)
                .with_content(text("Dialogue"))
                .with_state(StateSet::ENABLED)
                .with_intent(CapRef::new(0x0204)),
            Node::new(TAKE_THREE, DIALOGUE, Role::Clip)
                .with_content(text("take-3"))
                .with_state(StateSet::ENABLED.with(StateSet::SELECTED))
                .with_intent(CapRef::new(0x0205)),
            Node::new(TAKE_FOUR, DIALOGUE, Role::Clip)
                .with_content(text("take-4"))
                .with_state(StateSet::ENABLED)
                .with_intent(CapRef::new(0x0206)),
            Node::new(MUSIC, ARRANGEMENT, Role::Track)
                .with_content(text("Music"))
                .with_state(StateSet::ENABLED)
                .with_intent(CapRef::new(0x0207)),
            Node::new(BED, MUSIC, Role::Clip)
                .with_content(text("bed"))
                .with_state(StateSet::ENABLED)
                .with_intent(CapRef::new(0x0208)),
            // The third track, and it is here for one reason: section 13's
            // question is about *the clip on track 3*, and a fixture with two
            // tracks let this module quote that question while answering a
            // smaller one. The review that found that was right. What the tree
            // owes the question is the addressable half — a third named lane
            // with an occupant on it — and it now has one; the other half, the
            // 4.2 s to 6.8 s, is `canvas.rs`'s and is scoped out by name in
            // this fixture's documentation rather than left to be assumed.
            Node::new(EFFECTS, ARRANGEMENT, Role::Track)
                .with_content(text("Effects"))
                .with_state(StateSet::ENABLED)
                .with_intent(CapRef::new(0x020a)),
            Node::new(STING, EFFECTS, Role::Clip)
                .with_content(text("sting"))
                .with_state(StateSet::ENABLED)
                .with_intent(CapRef::new(0x020b)),
            Node::new(PLAYHEAD, ARRANGEMENT, Role::Marker)
                .with_content(text("Playhead"))
                .with_state(StateSet::ENABLED)
                .with_intent(CapRef::new(0x0209)),
        ]
    }

    #[test]
    fn a_timeline_is_expressible_as_far_as_nodes_go() {
        let sequence = timeline();
        check(&sequence).expect("a timeline the vocabulary can hold");
        canvases_number(&sequence, 1);

        // The canvas declares content, so it is not an escape. Said plainly
        // because `check` has already refused the opposite one line up: what is
        // asserted here is not that the tree is clean, it is which node is the
        // canvas and what is under it, which is the part a fixture can silently
        // lose while staying green.
        let canvas = find(&sequence, NodeId::new(220)).expect("the arrangement");
        assert_eq!(canvas.role, Role::Canvas);
        assert!(has_children(&sequence, canvas.id));

        // Three, because section 13's question is about the clip on *track 3*
        // and a two-track fixture cannot be asked it. The third track is the
        // artefact half of that repair; the fixture's documentation is the half
        // that says what is still not here.
        let tracks: usize =
            children(&sequence, canvas.id).filter(|node| node.role == Role::Track).count();
        assert_eq!(tracks, 3);
        let third = children(&sequence, canvas.id)
            .filter(|node| node.role == Role::Track)
            .nth(2)
            .expect("track 3");
        assert_eq!(third.id, NodeId::new(227));
        let on_third: usize =
            children(&sequence, third.id).filter(|node| node.role == Role::Clip).count();
        assert_eq!(on_third, 1, "track 3 with nothing on it cannot be asked the question either");

        // The seam to `canvas.rs`: every clip is addressable, distinct, and on a
        // named track. The time range it occupies is that module's, and nothing
        // here pretends otherwise.
        let clips: [&Node; 4] =
            [222, 223, 225, 228].map(|id| find(&sequence, NodeId::new(id)).expect("a clip"));
        for clip in clips {
            assert_eq!(clip.role, Role::Clip);
            assert!(clip.intent.is_some(), "a clip is operated through a capability");
            let track = find(&sequence, clip.parent).expect("the track it is on");
            assert_eq!(track.role, Role::Track);
        }
        // Pairwise, not neighbour-by-neighbour: `canvas.rs` keys a time range by
        // identity, so two clips sharing one is the failure that would make the
        // seam silently wrong, and a chain of two comparisons could miss it.
        for (at, clip) in clips.iter().enumerate() {
            assert!(
                clips[..at].iter().all(|earlier| earlier.id != clip.id),
                "two clips share an identity"
            );
        }
        assert!(clips[0].state.holds(StateSet::SELECTED));
        assert!(!clips[1].state.holds(StateSet::SELECTED));

        // A screen reader can say *the elapsed time is 4.2 seconds* from the
        // tree alone, with no pixel and no floating-point type anywhere near it.
        let elapsed = find(&sequence, NodeId::new(213)).expect("the elapsed time");
        let Content::Value(reading) = elapsed.content else { panic!("a time is a quantity") };
        assert_eq!(reading.value.unit, Unit::Seconds);
        assert_eq!((reading.value.scaled, reading.value.scale_decimals), (4_200, 3));
    }

    #[test]
    fn a_canvas_that_declares_nothing_is_a_defect() {
        // The timeline with everything under the canvas removed: exactly the
        // opaque rectangle section 13 warns about, and the tree does not pass.
        // This is why *no node marked other* is structural here rather than a
        // convention — the escape hatch that would matter is not a role name, it
        // is a canvas nobody filled in.
        let sequence = timeline();
        let truncated = &sequence[..6];
        assert_eq!(truncated[5].role, Role::Canvas);
        assert_eq!(check(truncated), Err(Defect::EmptyCanvas(NodeId::new(220))));
        assert_eq!(canvas_escapes(truncated), 1);
        // `canvas_escapes(&sequence) == 0` was asserted here and is gone: the
        // full tree passed `check` two tests over, and `check` refuses exactly
        // what the count counts, so the zero was a restatement of the checker
        // rather than a second opinion about the tree. Where the count is made
        // to earn its keep is the next test.
    }

    #[test]
    fn the_escape_count_is_not_the_checker_wearing_a_different_name() {
        // `canvas_escapes` over a checked tree is zero by construction, so the
        // only case that can tell the two apart is a tree nobody checked — which
        // is also the only case the count exists for, since the rate RFC 0077
        // registers is taken over a corpus rather than over a tree somebody has
        // already refused.
        //
        // Two empty canvases. `check` names the first and stops, because a tree
        // with two defects is a tree whose author is still writing it. The count
        // is two, because a report that stopped at the first escape would
        // understate the rate it feeds.
        //
        // *The edit that makes this go red:* giving `canvas_escapes` an early
        // return at its first hit, or widening it to count every canvas rather
        // than every empty one.
        let two = [
            Node::new(NodeId::new(400), NodeId::UNNAMED, Role::Surface),
            Node::new(NodeId::new(401), NodeId::new(400), Role::Canvas),
            Node::new(NodeId::new(402), NodeId::new(400), Role::Canvas),
        ];
        assert_eq!(check(&two), Err(Defect::EmptyCanvas(NodeId::new(401))));
        assert_eq!(canvas_escapes(&two), 2);

        // And the count is about the canvas rather than about the tree's health:
        // a canvas that declared something is not an escape even in a tree that
        // is refused for an unrelated reason, and a tree refused before the
        // walk reached its empty canvas still reports that canvas.
        let mixed = [
            Node::new(NodeId::new(400), NodeId::UNNAMED, Role::Surface),
            Node::new(NodeId::new(401), NodeId::new(400), Role::Canvas),
            Node::new(NodeId::new(403), NodeId::new(401), Role::Track),
            Node::new(NodeId::new(404), NodeId::new(400), Role::Cell),
            Node::new(NodeId::new(402), NodeId::new(400), Role::Canvas),
        ];
        assert_eq!(check(&mixed), Err(Defect::MisplacedChild(NodeId::new(404))));
        assert_eq!(canvas_escapes(&mixed), 1);
    }

    #[test]
    fn the_rate_over_nothing_is_absent_rather_than_clean() {
        // `canvas_census` is the per-tree half of RFC 0077's reversal condition,
        // and the `Option` is the half of *that* which matters: a corpus with no
        // nodes in it has no rate, and reporting zero would report the
        // vocabulary as doing perfectly well on the day nobody had ported
        // anything. `E3-B06l`'s exit asks the corpus-level command for the same
        // refusal.
        //
        // *The edit that makes this go red:* returning `Some((0, 0))` for the
        // empty tree, which is the tidy-up that makes the signature simpler and
        // the metric dishonest.
        assert_eq!(canvas_census(&[]), None);
        assert_eq!(canvas_census(&settings_panel()), Some((0, 15)));
        assert_eq!(canvas_census(&file_browser()), Some((0, 23)));
        assert_eq!(canvas_census(&timeline()), Some((1, 14)));
    }

    #[test]
    fn a_separator_between_rows_does_not_make_a_table_ragged() {
        // The table rule counted the cells of every child of the table, and a
        // separator has none — so a table with a declared boundary between two
        // groups of rows was `RaggedTable`, naming the table for a defect that
        // was neither the table's nor the separator's. A separator under a table
        // is admitted by `accepts_parent` and is the exact case that role's own
        // documentation describes.
        //
        // *The edit that makes this go red:* dropping the `role == Role::Row`
        // filter from `check`'s table arm.
        const TABLE: NodeId = NodeId::new(500);
        const SURFACE: NodeId = NodeId::new(501);
        let tree = [
            Node::new(SURFACE, NodeId::UNNAMED, Role::Surface),
            Node::new(TABLE, SURFACE, Role::Table),
            Node::new(NodeId::new(510), TABLE, Role::Row),
            Node::new(NodeId::new(511), NodeId::new(510), Role::Cell),
            Node::new(NodeId::new(520), TABLE, Role::Separator),
            Node::new(NodeId::new(530), TABLE, Role::Row),
            Node::new(NodeId::new(531), NodeId::new(530), Role::Cell),
        ];
        check(&tree).expect("a separator is a boundary between rows, not a row of width zero");

        // And the rule still bites, so the fix is a narrowing rather than a
        // switching-off: the same tree with the second row's only cell removed
        // is ragged, separator and all.
        assert_eq!(check(&tree[..tree.len() - 1]), Err(Defect::RaggedTable(TABLE)));
    }

    #[test]
    fn a_state_bit_this_version_does_not_define_is_visible() {
        // `is_known` could not return `false` and nothing called it: every other
        // constructor builds from this version's own constants, so no reachable
        // value could carry an unknown bit. `from_bits` is the decoder's half
        // the predicate's documentation already presupposed, and this is the
        // case it exists for.
        //
        // *The edit that makes this go red:* masking `from_bits` against
        // `KNOWN`, which is the obvious tidy-up and the one that turns the
        // predicate back into a tautology.
        assert!(StateSet::NONE.is_known());
        assert!(StateSet::KNOWN.is_known());
        assert!(StateSet::ENABLED.with(StateSet::INVALID).is_known());

        let later = StateSet::from_bits(StateSet::ENABLED.bits() | (1 << 5));
        assert!(!later.is_known(), "a bit this version does not define went unnoticed");
        assert!(later.holds(StateSet::ENABLED), "the bits it did understand are still there");
        assert_eq!(later.bits() & !StateSet::KNOWN.bits(), 1 << 5, "the evidence was kept");
    }

    #[test]
    fn an_intent_on_an_inert_role_is_a_defect() {
        // A label you can click is a control whose label is itself, which is the
        // ambiguity the vocabulary exists to refuse.
        let mut panel = settings_panel();
        panel[2] = panel[2].with_intent(CapRef::new(0x0058));
        assert_eq!(panel[2].role, Role::Label);
        assert_eq!(check(&panel), Err(Defect::IntentOnInertRole(NodeId::new(11))));
    }

    #[test]
    fn a_node_in_the_wrong_place_is_a_defect() {
        // A clip off a track, and a control with no surface over it. Both are
        // trees a projection would have to guess about.
        let mut sequence = timeline();
        sequence[7] = Node::new(NodeId::new(222), NodeId::new(220), Role::Clip);
        assert_eq!(check(&sequence), Err(Defect::MisplacedChild(NodeId::new(222))));

        let orphan = [Node::new(NodeId::new(300), NodeId::UNNAMED, Role::Command)];
        assert_eq!(check(&orphan), Err(Defect::MisplacedChild(NodeId::new(300))));
    }

    #[test]
    fn a_node_that_names_nothing_is_a_defect() {
        // The hole this closes was a sentence: `NodeId::new`'s documentation
        // said a tree using zero as an identity "fails `check` at its first
        // parent walk". It did not. A node whose *parent* is unnamed is a root,
        // so the walk ran zero times, and this tree passed clean — after which
        // `find(nodes, NodeId::UNNAMED)` answered it, and the relation to
        // nothing that `UNNAMED`'s own documentation says no relation may carry
        // resolved and passed too. Both halves are below.
        //
        // *The edit that makes this go red:* delete the `is_named` guard at the
        // top of `check`'s loop.
        let nameless = [Node::new(NodeId::UNNAMED, NodeId::UNNAMED, Role::Surface)];
        assert_eq!(check(&nameless), Err(Defect::Unnamed { parent: NodeId::UNNAMED }));

        // Not only at the root: a named surface with a nameless child under it.
        let under = [
            Node::new(NodeId::new(1), NodeId::UNNAMED, Role::Surface),
            Node::new(NodeId::UNNAMED, NodeId::new(1), Role::Group),
        ];
        assert_eq!(check(&under), Err(Defect::Unnamed { parent: NodeId::new(1) }));

        // And the consequence that made the sentence worth repairing rather
        // than deleting: with no node holding zero, an edge to nothing is an
        // edge to a node that was never declared.
        let pointing = [
            Node::new(NodeId::new(1), NodeId::UNNAMED, Role::Surface),
            related(
                Node::new(NodeId::new(2), NodeId::new(1), Role::Entry),
                &[Relation::LabelledBy(NodeId::UNNAMED)],
            ),
        ];
        assert_eq!(
            check(&pointing),
            Err(Defect::UnknownRelation { node: NodeId::new(2), target: NodeId::UNNAMED })
        );
    }

    #[test]
    fn two_nodes_with_one_identity_is_a_defect() {
        // The stated cost of author-assigned identity: `NodeId`'s documentation
        // says a duplicate becomes a defect rather than an impossibility and
        // that `check` reports it, "which is the trade taken deliberately".
        // Nothing checked that it does.
        //
        // *The edit that makes this go red:* delete the `nodes[..at]` scan in
        // `check`.
        let mut panel = settings_panel();
        panel[3].id = panel[2].id;
        assert_eq!(check(&panel), Err(Defect::DuplicateId(panel[2].id)));
    }

    #[test]
    fn a_parent_that_was_never_declared_is_a_defect() {
        // *The edit that makes this go red:* make `check` treat an unresolvable
        // parent as a root — `None => None` instead of the refusal — which is
        // exactly the shortcut that would make a partial tree look valid.
        let mut panel = settings_panel();
        panel[2].parent = NodeId::new(9_999);
        assert_eq!(
            check(&panel),
            Err(Defect::UnknownParent { node: panel[2].id, parent: NodeId::new(9_999) })
        );
    }

    #[test]
    fn a_relation_to_a_node_nobody_declared_is_a_defect() {
        // A tree may be built one node at a time and an edge may name a node
        // that has not been written yet; `check` is where that stops being
        // acceptable, because a projection resolving `LabelledBy` has nowhere
        // to go. This is the *dangling* case — the relation to nothing is in
        // `a_node_that_names_nothing_is_a_defect`.
        //
        // *The edit that makes this go red:* drop the relation loop from
        // `check`.
        let mut panel = settings_panel();
        panel[3] = related(panel[3], &[Relation::Owns(NodeId::new(4_242))]);
        assert_eq!(
            check(&panel),
            Err(Defect::UnknownRelation { node: panel[3].id, target: NodeId::new(4_242) })
        );
    }

    #[test]
    fn a_chain_deeper_than_the_bound_is_a_defect() {
        // `DEPTH_MAX` says sixteen is deeper than a reader holds in their head,
        // and that the bound is also how `check` finds a cycle without a
        // visited set. Neither half was ever run. Surfaces nest, so the chain
        // can be built from one role and the only thing under test is depth.
        //
        // *The edit that makes this go red:* raise `DEPTH_MAX`. At 64 this
        // chain of eighteen passes and the assertion below it never fires.
        let mut chain = [Node::new(NodeId::new(1), NodeId::UNNAMED, Role::Surface); DEPTH_MAX + 2];
        for (at, node) in chain.iter_mut().enumerate().skip(1) {
            let id = at as u64 + 1;
            *node = Node::new(NodeId::new(id), NodeId::new(id - 1), Role::Surface);
        }
        // One node shallower is the deepest tree that is still a tree: the last
        // node has exactly `DEPTH_MAX` ancestors.
        check(&chain[..DEPTH_MAX + 1]).expect("exactly the bound");
        assert_eq!(check(&chain), Err(Defect::TooDeep(NodeId::new(DEPTH_MAX as u64 + 2))));
    }

    #[test]
    fn a_cycle_is_the_same_defect_as_too_deep() {
        // `Defect::TooDeep` says *a cycle is a chain that does not end*, and
        // this is the tree that sentence is about: two surfaces, each the
        // other's parent, no root, and a walk that would not terminate if the
        // bound were not there.
        //
        // *The edit that makes this go red:* remove the `walked >= DEPTH_MAX`
        // guard from `check`'s parent walk — this test then hangs rather than
        // failing, which is the honest demonstration of what the bound buys.
        let ouroboros = [
            Node::new(NodeId::new(1), NodeId::new(2), Role::Surface),
            Node::new(NodeId::new(2), NodeId::new(1), Role::Surface),
        ];
        assert_eq!(check(&ouroboros), Err(Defect::TooDeep(NodeId::new(1))));
    }

    /// The same settings panel, redesigned — and **written out rather than
    /// derived**, which is the whole reason it is a function and not three
    /// lines inside the test.
    ///
    /// The test below used to build its *after* tree by calling
    /// [`settings_panel`] a second time, reversing it, and reassigning layout,
    /// style and one parent. Nothing in that transform could change a role, an
    /// intent or a content — so the three assertions saying a redesign had not
    /// changed them were guarantees of the constructor rather than findings
    /// about a redesign. A survival test whose subject cannot die is not a
    /// survival test, and that is the finding that failed this work.
    ///
    /// This is a second authoring of the same fifteen identities: two columns
    /// rather than one, the status promoted out of the output group to the
    /// surface, the rule moved down into it, the reset promoted to a footer
    /// action, every constraint and every token different, and the declaration
    /// order rewritten with children before their parents. What it does not
    /// change is what each node *is*, does, says, how it stands and what it is
    /// joined to — and because fifteen nodes were retyped by hand, every one of
    /// those is now a thing the test can catch this file getting wrong.
    fn settings_panel_redesigned() -> [Node; 15] {
        const SURFACE: NodeId = NodeId::new(1);
        const RULE: NodeId = NodeId::new(2);
        const OUTPUT: NodeId = NodeId::new(10);
        const DEVICE_LABEL: NodeId = NodeId::new(11);
        const DEVICE: NodeId = NodeId::new(12);
        const SPEAKERS: NodeId = NodeId::new(13);
        const HEADPHONES: NodeId = NodeId::new(14);
        const VOLUME_LABEL: NodeId = NodeId::new(15);
        const VOLUME: NodeId = NodeId::new(16);
        const MUTE: NodeId = NodeId::new(17);
        const APPLIED: NodeId = NodeId::new(18);
        const INPUT: NodeId = NodeId::new(20);
        const NAME_LABEL: NodeId = NodeId::new(21);
        const NAME: NodeId = NodeId::new(22);
        const RESET: NodeId = NodeId::new(23);

        let percent = |value: i64| Quantity::whole(value, Unit::Ratio);

        [
            Node::new(RESET, SURFACE, Role::Command)
                .with_content(text("Reset to defaults"))
                .with_state(StateSet::ENABLED)
                .with_intent(CapRef::new(0x0057))
                .with_layout(Constraints::flowing(Flow::Inline).at_least(500))
                .with_style(styled(&["command", "emphasis"])),
            Node::new(INPUT, SURFACE, Role::Group)
                .with_content(text("Input"))
                .with_layout(Constraints::flowing(Flow::Wrap).growing(2))
                .with_style(styled(&["panel"])),
            related(
                Node::new(NAME, INPUT, Role::Entry)
                    .with_content(text("built-in"))
                    .with_state(StateSet::ENABLED.with(StateSet::INVALID))
                    .with_intent(CapRef::new(0x0056))
                    .with_layout(Constraints::flowing(Flow::Block).at_least(1000).growing(2))
                    .with_style(styled(&["field", "text.danger"])),
                &[Relation::LabelledBy(NAME_LABEL)],
            ),
            Node::new(NAME_LABEL, INPUT, Role::Label)
                .with_content(text("Microphone name"))
                .with_layout(Constraints::flowing(Flow::Inline).at_least(300))
                .with_style(styled(&["text.muted"])),
            Node::new(SURFACE, NodeId::UNNAMED, Role::Surface)
                .with_content(text("Sound"))
                .with_layout(Constraints::flowing(Flow::Inline).at_least(2400))
                .with_style(styled(&["surface-2"])),
            Node::new(APPLIED, SURFACE, Role::Status)
                .with_content(text("Applied"))
                .with_layout(Constraints::flowing(Flow::Inline).growing(1))
                .with_style(styled(&["status", "emphasis"])),
            related(
                Node::new(MUTE, OUTPUT, Role::Toggle)
                    .with_content(text("Mute"))
                    .with_state(StateSet::ENABLED)
                    .with_intent(CapRef::new(0x0055))
                    .with_layout(Constraints::flowing(Flow::Inline).at_least(400))
                    .with_style(styled(&["emphasis"])),
                &[Relation::Controls(VOLUME)],
            ),
            related(
                Node::new(VOLUME, OUTPUT, Role::Number)
                    .with_content(Content::Value(
                        Reading::bounded(percent(70), percent(0), percent(100)).stepped(percent(5)),
                    ))
                    .with_state(StateSet::ENABLED)
                    .with_intent(CapRef::new(0x0054))
                    .with_layout(Constraints::flowing(Flow::Block).growing(3))
                    .with_style(styled(&["slider"])),
                &[Relation::LabelledBy(VOLUME_LABEL)],
            ),
            Node::new(VOLUME_LABEL, OUTPUT, Role::Label)
                .with_content(text("Volume"))
                .with_layout(Constraints::flowing(Flow::Inline).at_least(300))
                .with_style(styled(&["text.muted"])),
            Node::new(HEADPHONES, DEVICE, Role::Item)
                .with_content(text("Headphones"))
                .with_state(StateSet::ENABLED)
                .with_intent(CapRef::new(0x0053))
                .with_layout(Constraints::flowing(Flow::Inline).at_least(200))
                .with_style(styled(&["item"])),
            Node::new(SPEAKERS, DEVICE, Role::Item)
                .with_content(text("Speakers"))
                .with_state(StateSet::ENABLED.with(StateSet::SELECTED))
                .with_intent(CapRef::new(0x0052))
                .with_layout(Constraints::flowing(Flow::Inline).at_least(200))
                .with_style(styled(&["item"])),
            related(
                Node::new(DEVICE, OUTPUT, Role::Choice)
                    .with_state(StateSet::ENABLED)
                    .with_intent(CapRef::new(0x0051))
                    .with_layout(Constraints::flowing(Flow::Inline).at_most(1800))
                    .with_style(styled(&["field"])),
                &[Relation::LabelledBy(DEVICE_LABEL)],
            ),
            Node::new(DEVICE_LABEL, OUTPUT, Role::Label)
                .with_content(text("Device"))
                .with_layout(Constraints::flowing(Flow::Inline).at_least(300))
                .with_style(styled(&["text.muted"])),
            Node::new(RULE, OUTPUT, Role::Separator)
                .with_layout(Constraints::flowing(Flow::Block).at_least(100))
                .with_style(styled(&["rule"])),
            Node::new(OUTPUT, SURFACE, Role::Group)
                .with_content(text("Output"))
                .with_layout(Constraints::flowing(Flow::Wrap).growing(1))
                .with_style(styled(&["panel"])),
        ]
    }

    #[test]
    fn identity_survives_a_redesign() {
        // `E3-P05`'s exit in miniature: the same application, visually
        // reorganised, and every assertion anybody wrote against it still names
        // the same thing. What makes it a test rather than a demonstration is
        // that the *after* tree was authored rather than transformed — see
        // `settings_panel_redesigned` for what the transform could not fail.
        //
        // *The edit that makes this go red:* any role, content, intent, state or
        // relation mistyped in that fixture — a `Role::Command` written as a
        // `Role::Toggle`, a capability transposed, a label reworded, a
        // `Relation::Controls` pointed at the wrong node. None of those was
        // visible to the version this replaced.
        let before = settings_panel();
        let after = settings_panel_redesigned();

        check(&before).expect("the tree before");
        check(&after).expect("the tree after");
        assert_eq!(before.len(), after.len());
        assert_ne!(
            before.map(|node| node.id),
            after.map(|node| node.id),
            "a redesign that kept its declaration order is not the thing being tested"
        );

        let mut reparented = 0;
        for node in &before {
            let same = find(&after, node.id).expect("a node the redesign dropped");
            assert_eq!(same.role, node.role, "a redesign changed what a node is");
            assert_eq!(same.intent, node.intent, "a redesign changed what a node does");
            assert_eq!(same.content, node.content, "a redesign changed what a node says");
            assert_eq!(same.state, node.state, "a redesign changed how a node stands");
            assert_eq!(same.relations, node.relations, "a redesign changed a node's edges");

            // And it is a redesign. Every node is laid out differently, or
            // wearing different tokens, or both: a node copied across unchanged
            // is a node this test would not be testing anything about.
            assert!(
                (same.layout, same.style) != (node.layout, node.style),
                "{} came through the redesign untouched",
                node.role.name()
            );
            if same.parent != node.parent {
                reparented += 1;
            }
        }
        assert_eq!(reparented, 3, "the status, the rule and the reset each changed parent");
    }

    #[test]
    fn the_token_bound_is_four_times_the_corpus() {
        // `TOKENS_MAX`'s documentation has now made a claim about this number
        // twice and been wrong twice — first that a case in the corpus pushed on
        // the bound, then that the corpus reached two. The observation is here
        // instead, where a fixture that changes says so.
        //
        // The corpus is the three interfaces the exit is about, which is the
        // same three `the_three_interfaces_reach_most_of_the_vocabulary` chains:
        // the redesign fixture is a re-authoring of the first and no test counts
        // it as a fourth interface. It is measured separately because it is
        // where the only two-token nodes in this file are, and the previous
        // sentence's "two" came from reading it.
        //
        // *The edit that makes this go red:* change `TOKENS_MAX`. The sentence
        // this guards is about the ratio between the bound and the corpus, so
        // moving either end has to move the prose.
        let panel = settings_panel();
        let browser = file_browser();
        let sequence = timeline();
        let corpus = panel.iter().chain(browser.iter()).chain(sequence.iter());

        let widest = corpus.clone().map(|node| node.style.len()).max().expect("nodes");
        assert_eq!(widest, 1, "the corpus's widest token set moved; TOKENS_MAX's doc says one");
        assert_eq!(corpus.filter(|node| !node.style.is_empty()).count(), 4, "four styled nodes");
        assert!(
            browser.iter().chain(sequence.iter()).all(|node| node.style.is_empty()),
            "two of the three interfaces style nothing at all, and the doc says so"
        );

        let redesigned = settings_panel_redesigned();
        let widest_anywhere = redesigned.iter().map(|node| node.style.len()).max().expect("nodes");
        assert_eq!(widest_anywhere, 2, "the only two-token nodes in this file are the redesign's");

        assert_eq!(TOKENS_MAX, 4 * widest, "the bound is four times what the corpus needed");
    }

    #[test]
    fn the_three_interfaces_reach_most_of_the_vocabulary() {
        // The size argument, asserted rather than asserted-in-prose. Between
        // them the three trees use twenty of the twenty-two roles. Two are
        // unreached — `List` and `Text` — and both are there because a fourth
        // interface reaches for them immediately: a menu is a list of operable
        // items, and a document viewer is paragraphs. A vocabulary where this
        // number were much lower would be a vocabulary sized for three examples,
        // which is how *too large* arrives quietly; one where it were twenty-two
        // would mean nothing was being held in reserve for the interfaces that
        // have not been tried yet, which is how *too small* does.
        let panel = settings_panel();
        let browser = file_browser();
        let sequence = timeline();

        let mut seen = [false; Role::COUNT];
        for node in panel.iter().chain(browser.iter()).chain(sequence.iter()) {
            seen[node.role.index()] = true;
        }
        let used = seen.iter().filter(|touched| **touched).count();
        assert_eq!(used, 20, "the corpus moved; the size argument moved with it");
        assert!(!seen[Role::List.index()]);
        assert!(!seen[Role::Text.index()]);

        // How many of the three reach each role. The module documentation used
        // to describe the selection criterion as *every role only one of the
        // three needed was refused*, which this census contradicts flatly:
        // thirteen of the twenty are reached by exactly one tree. That is what
        // three interfaces chosen for three *different* pressures produce —
        // mostly disjoint parts of the vocabulary over a common spine of four
        // roles — and it is not a defect; but the prose said the opposite of the
        // code two hundred lines above it, so the four numbers are asserted here
        // and the prose now points at them.
        //
        // *The edit that makes this go red:* moving a role between fixtures —
        // giving the browser a toggle, say — which changes the shape of the
        // argument the module documentation makes and should not be possible to
        // do silently.
        let trees = [&panel[..], &browser[..], &sequence[..]];
        let reach = |role: Role| trees.iter().filter(|t| t.iter().any(|n| n.role == role)).count();
        let reached_by = |times: usize| Role::ALL.iter().filter(|r| reach(**r) == times).count();
        assert_eq!(reached_by(0), 2, "List and Text, held in reserve");
        assert_eq!(reached_by(1), 13, "a role one interface needs is the common case here");
        assert_eq!(reached_by(2), 3);
        assert_eq!(reached_by(3), 4, "Surface, Group, Status, Command: what every tree has");
    }
}
