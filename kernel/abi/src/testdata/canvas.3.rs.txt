// SPDX-License-Identifier: Apache-2.0 OR MIT
        // The lane is named too, and said before what is on it, so a reader can
        // say *on Foley* without being told which lane separately.
        let lane_said = said.iter().find(|phrase| phrase.node == lane).expect("the lane is named");
        assert_eq!(lane_said.content, text("Foley"));
        assert_eq!(lane_said.when, Spoken::Untimed, "a lane is not placed in the dimension");
        assert!(lane_said.depth < spoken.depth);
        let lane_at = said.iter().position(|phrase| phrase.node == lane).expect("the lane");
        let clip_at = said.iter().position(|phrase| phrase.node == DOOR).expect("the clip");
        assert!(lane_at < clip_at, "a lane is said before what is on it");

        // The decoy is described too, and described as not selected — which is
        // the difference between a description and a rendering: it says what is
        // true of everything, not what is visible. It is also the media clip, so
        // what a reader is handed is a capability and not an empty string.
        let bed = said.iter().find(|phrase| phrase.node == BED).expect("the other lane's clip");
        assert!(!bed.selected);
        assert!(!bed.in_selection, "the selection was confined to one lane");
        assert_eq!(bed.content, Content::Media(BED_SAMPLES));
    }

    #[test]
    fn a_canvas_the_vocabulary_accepts_can_still_be_an_escape() {
        // The floor, and the reason this module exists at all. `node.rs` is
        // satisfied by this tree — the canvas has children, nothing is
        // misplaced, and its own escape metric reports zero — and the canvas is
        // *still* opaque if nobody said when the door slam is. Knowing that a
        // clip exists is not knowing where it is, and every question section 13
        // asks is about where.
        let tree = timeline();
        check(&tree).expect("the vocabulary is satisfied");
        assert_eq!(canvas_escapes(&tree), 0);

        let mut incomplete = Arrangement::declaring(SEQUENCE, TimeBase::FLICKS, Selection::NOTHING);
        for placement in arrangement().placements().filter(|placed| placed.occupant != DOOR) {
            incomplete = incomplete.with_placement(placement).expect("within PLACED_MAX");
        }
        // And the refusal is the whole enforcement: there is no `Participating`,
        // so there is nothing to ask, and the query in the test above cannot be
        // written against this declaration at all. That is a property of the
        // type rather than something to assert — an `assert!(… .is_err())` used
        // to follow this line, and no edit could redden it that did not redden
        // this line first.
        assert_eq!(incomplete.admit(&tree).err(), Some(Escape::Unplaced(DOOR)));
    }

    #[test]
    fn a_canvas_that_declares_one_lane_and_places_nothing_is_the_cheapest_escape() {
        // The hole the first version of this module left, and the one an
        // application finds first because it costs one node. Take the timeline
        // down to a canvas and a single empty lane: `node.rs` is satisfied —
        // `EmptyCanvas` wants *a* child and there is one — and an arrangement
        // that places nothing then met clause 4 by leaving it nothing to be met
        // with. That is the whole sequence in pixels with a caption under it,
        // admitted as a full participant.
        let tree = timeline();
        let one_empty_lane = &tree[..5];
        check(one_empty_lane).expect("the vocabulary is satisfied by one empty lane");
        assert_eq!(canvas_escapes(one_empty_lane), 0, "and its own metric sees nothing wrong");
        assert_eq!(one_empty_lane[3].id, SEQUENCE);
        assert_eq!(one_empty_lane[4].role, Role::Track);

        let silent = Arrangement::declaring(SEQUENCE, TimeBase::FLICKS, Selection::NOTHING);
        assert!(silent.is_empty());
        assert_eq!(
            silent.admit(one_empty_lane).err(),
            Some(Escape::NothingPlaced(SEQUENCE)),
            "a canvas that places nothing has declared nothing"
        );

        // The refusal is about the arrangement and not about the tree being
        // small: the same empty declaration over the whole timeline is refused
        // by the same word, rather than by `Unplaced` naming one node and
        // implying the rest are fine.
        assert_eq!(silent.admit(&tree).err(), Some(Escape::NothingPlaced(SEQUENCE)));

        // And one real placement is the difference. This is deliberately the
        // weakest declaration that passes — one lane, one clip — because the
        // floor is a floor and not a quality bar, and saying so here is what
        // keeps RFC 0078's *compliance in letter and not in substance* an
        // honest reversal condition rather than a claim this test disproves.
        let lone = Arrangement::declaring(SEQUENCE, TimeBase::FLICKS, Selection::NOTHING)
            .with_placement(Placement::over(AMBIENCE, span_x10(0, 20)))
            .expect("room for one");
        let admitted = lone.admit(&tree[..6]).expect("one clip, placed, is the floor exactly");
        assert_eq!(admitted.occupant_at(DIALOGUE, seconds_x10(10)), Ok(Sole::One(AMBIENCE)));
    }

    #[test]
    fn the_pixels_are_declared_and_no_answer_comes_from_them() {
        // Section 13's sentence has two halves and this is the second held to
        // account. The canvas declares its own rendering; the module hands a
        // projection the handle; and nothing the module answers depends on what
        // is behind it.
        let tree = timeline();
        let declared = arrangement();
        let canvas = declared.admit(&tree).expect("a canvas that declared its content");
        assert_eq!(canvas.rendering(), Some(RENDERING));

        let mut said = [Phrase::UNSAID; 16];
        let count = canvas.linearise(&mut said).expect("room enough to say it");

        // The same tree with different pixels behind the canvas. Every phrase
        // but the canvas's own is identical, which is what *the content does not
        // come from the rendering* means once it is a fact rather than an
        // intention.
        let mut repainted = timeline();
        repainted[3] = repainted[3].with_content(Content::Media(CapRef::new(0x0fff)));
        let other = declared.admit(&repainted).expect("still a canvas that declared its content");
        assert_eq!(other.rendering(), Some(CapRef::new(0x0fff)));
        let mut also = [Phrase::UNSAID; 16];
        assert_eq!(other.linearise(&mut also), Ok(count));
        for (before, after) in said[1..count].iter().zip(also[1..count].iter()) {
            assert_eq!(before, after, "nothing below the canvas moved when the pixels did");
        }
        assert_eq!(said[0].node, SEQUENCE);
        assert_eq!(said[0].content, Content::Media(RENDERING));
        assert_eq!(also[0].content, Content::Media(CapRef::new(0x0fff)));

        // A canvas may also declare no rendering at all and answer the same
        // questions, which is the other direction of the same independence: the
        // semantic model is not derived from the pixels, so it does not need
        // them in order to exist.
        let mut unpainted = timeline();
        unpainted[3] = unpainted[3].with_content(Content::None);
        let plain = declared.admit(&unpainted).expect("a canvas that draws nothing of its own");
        assert_eq!(plain.rendering(), None);
        assert_eq!(plain.occupant_between(FOLEY, span_x10(42, 68)), Ok(Sole::One(DOOR)));
    }

    #[test]
    fn the_base_decides_whether_a_sample_boundary_survives() {
        // Why the time base is a decision and not a formatting detail. Sample
        // 201 of a 48 kHz stream — counted from zero, which is why this says the
        // index and not the ordinal: for a stream whose first sample is at t = 0
        // the 201st is at 200/48000 s, and an off-by-one in a sentence about
        // sample boundaries is the mistake this whole section is against — is at
        // 201/48000 s = 0.0041875 s. That is a number of ticks at one base and
        // is not at the other.
        //
        // The scale is in the name, as `CLAUDE.md` asks: ten-millionths of a
        // second, which is what seven decimal places of a second are. It was
        // `x10m` for one round, and `m` reads as *milli* at least as readily as
        // it reads as *million*.
        let sample_x1e7 = 41_875;

        let flicks = TimeBase::FLICKS;
        assert!(flicks.names(48_000, 1), "a sample");
        assert!(flicks.names(44_100, 1), "a sample of the other common rate");
        assert!(flicks.names(24, 1), "a film frame");
        let exact = flicks.ticks_from_seconds(sample_x1e7, 7).expect("a tick");
        let back = flicks.seconds_from_ticks(exact, 7).expect("and back again");
        assert_eq!(back.scaled, sample_x1e7, "the base names the boundary exactly");
        assert_eq!(back.unit, Unit::Seconds);

        // The headline case, and the reason the predicate takes a fraction. NTSC
        // runs at 30000/1001 frames a second, which flicks names exactly — and
        // which cannot be asked as a whole number at all. 29 970 is the rounded
        // *name* of that rate and is not the rate, so answering about it would
        // be answering a question nobody has.
        assert!(flicks.names(30_000, 1_001), "NTSC, asked as the rate it is");
        assert!(!flicks.names(29_970, 1), "and the rounded name of it is a different rate");
        assert_eq!(
            u64::from(flicks.ticks_per_second()) * 1_001 / 30_000,
            23_543_520,
            "one NTSC frame, in whole ticks"
        );

        // The lazy answer, and what it costs: the boundary lands between two
        // samples, the declaration is now approximate, and nothing downstream
        // can tell that it happened.
        let millis = TimeBase::new(1_000).expect("a base");
        assert!(!millis.names(48_000, 1));
        assert!(!millis.names(30_000, 1_001), "nor a frame of the video it would carry");
        let rounded = millis.ticks_from_seconds(sample_x1e7, 7).expect("a tick, of a sort");
        let lost = millis.seconds_from_ticks(rounded, 7).expect("and back again");
        assert_ne!(lost.scaled, sample_x1e7, "a millisecond base cannot name a sample");

        // A rate with a zero on either side of the line is not a rate.
        assert!(!flicks.names(0, 1));
        assert!(!flicks.names(24, 0));

        assert_eq!(seconds_x10(0), Ticks::ORIGIN, "zero is where the application put it");
        assert_eq!(TimeBase::new(0).err(), Some(Escape::NotATimeBase));
        assert_eq!(flicks.ticks_from_seconds(1, DECIMALS_MAX + 1), None);
    }

    #[test]
    fn a_point_in_the_dimension_is_a_marker_and_not_an_empty_clip() {
        // The vocabulary already has a word for a point, so an extent that does
        // not advance is refused where it is written rather than admitted and
        // then guessed about.
        let instant = seconds_x10(42);
        assert_eq!(Extent::new(instant, instant).err(), Some(Escape::NotAnExtent));
        assert_eq!(Extent::new(seconds_x10(68), instant).err(), Some(Escape::NotAnExtent));

        // And the two kinds do not stand in for one another: a clip placed at an
        // instant is somebody who meant a marker, which is a different claim
        // about what is at 4.2 s.
        let tree = timeline();
        let mut mistimed = Arrangement::declaring(SEQUENCE, TimeBase::FLICKS, Selection::NOTHING);
        for placement in arrangement().placements() {
            let placement =
                if placement.occupant == DOOR { Placement::at(DOOR, instant) } else { placement };
            mistimed = mistimed.with_placement(placement).expect("within PLACED_MAX");
        }
        assert_eq!(mistimed.admit(&tree).err(), Some(Escape::Mistimed(DOOR)));
    }

    #[test]
    fn a_selection_can_cover_a_stretch_that_holds_nothing() {
        // The argument for a selection over the dimension rather than a set of
        // identities, made as a test. `Dialogue` runs out at 2 s, so three to
        // four seconds on that lane is a real, declarable, empty selection — and
        // a set of selected clips has no way to be it.
        let tree = timeline();
        let declared = arrangement();

        let over_nothing = declared.with_selection(Selection::over(span_x10(30, 40)).on(DIALOGUE));
        let empty = over_nothing.admit(&tree).expect("a lane of this canvas");
        assert!(!empty.arrangement().selection().is_nothing(), "something is selected");
        assert_eq!(empty.selected().count(), 0, "and nothing is in it");

        // The same stretch on another lane is not empty, which is what makes the
        // first assertion a fact about the dimension rather than about the
        // numbers.
        let over_steps = declared.with_selection(Selection::over(span_x10(30, 40)).on(FOLEY));
        let busy = over_steps.admit(&tree).expect("a lane of this canvas");
        let mut touched = busy.selected();
        assert_eq!(touched.next(), Some(STEPS));
        assert_eq!(touched.next(), None);

        // Nothing selected is a declaration too, and it is not the same thing as
        // a selection that touches nothing.
        let quiet = declared.admit(&tree).expect("the canvas participates");
        assert!(quiet.arrangement().selection().is_nothing());
        assert_eq!(quiet.selected().count(), 0);
    }

    #[test]
    fn a_selection_over_the_dimension_touches_the_cues_inside_it() {
        // A marker is placed in the dimension, so a selection that is a stretch
        // of the dimension covers one sitting inside it. The playhead at 5.0 s
        // is inside 4.2 s to 6.8 s by every reading an editor has, and the first
        // version of this module dropped it — silently, and with a doc comment
        // on `in_selection` that was then false about the playhead.
        let tree = timeline();
        let across = arrangement().with_selection(Selection::over(span_x10(42, 68)));
        let canvas = across.admit(&tree).expect("the canvas participates");

        let mut touched = canvas.selected();
        assert_eq!(touched.next(), Some(BED), "a clip on one lane");
        assert_eq!(touched.next(), Some(DOOR), "a clip on another");
        assert_eq!(touched.next(), Some(PLAYHEAD), "and the cue between them");
        assert_eq!(touched.next(), None);

        // Half-open at both ends, like everything else here: the steps end where
        // the selection starts and are not in it.
        assert!(!canvas.selected().any(|node| node == STEPS));

        let mut said = [Phrase::UNSAID; 16];
        let count = canvas.linearise(&mut said).expect("room enough to say it");
        let playhead =
            said[..count].iter().find(|phrase| phrase.node == PLAYHEAD).expect("the playhead");
        assert!(playhead.in_selection, "and a reader is told so");

        // *What occupies this stretch* is still a question about clips: a
        // playhead over a clip has not made the clip two things. The two
        // questions differ on purpose, and this is where they differ.
        let mut over = canvas.occupants_over(FOLEY, span_x10(42, 68)).expect("a lane here");
        assert!(!over.any(|node| node == PLAYHEAD));
    }

    #[test]
    fn a_crossfade_is_two_occupants_and_the_answer_is_refused_rather_than_guessed() {
        // Overlap on one lane is not a defect — it is a crossfade, and a
        // vocabulary that refused it would have refused an hour of every film.
        // What is refused instead is a confident wrong answer: asked what is at
        // 6.4 s this says *two*, and asked what is over that stretch it says
        // which two.
        let tree = timeline();
        let mut crossfaded = Arrangement::declaring(SEQUENCE, TimeBase::FLICKS, Selection::NOTHING);
        for placement in arrangement().placements() {
            let placement = if placement.occupant == RAIN {
                Placement::over(RAIN, span_x10(60, 100))
            } else {
                placement
            };
            crossfaded = crossfaded.with_placement(placement).expect("within PLACED_MAX");
        }
        let canvas = crossfaded.admit(&tree).expect("a canvas that declared its content");

        // The pair this test is named after, and the pair that could not fail
        // while both refusals were spelled `None`: *two answers* and *no answer*
        // are different words, and the lane next door says the other one at the
        // same instant. An `assert_ne!` of the two used to follow them, which
        // was decorative — no edit reddens it that does not redden one of these
        // first, and the two exact answers say strictly more.
        let ambiguous = canvas.occupant_at(FOLEY, seconds_x10(64)).expect("a lane of this canvas");
        let vacant = canvas.occupant_at(DIALOGUE, seconds_x10(64)).expect("a lane of this canvas");
        assert_eq!(ambiguous, Sole::Several, "two things cover it");
        assert_eq!(vacant, Sole::Nothing, "that lane ran out");

        // A caller that genuinely wants them collapsed does the collapsing
        // itself, where the next reader can watch it happen.
        assert_eq!(ambiguous.one(), None);

        let mut over = canvas.occupants_over(FOLEY, span_x10(64, 65)).expect("a lane here");
        assert_eq!(over.next(), Some(DOOR));
        assert_eq!(over.next(), Some(RAIN));
        assert_eq!(over.next(), None);

        // The ambiguity is local: the stretch the exit asks about still has one
        // answer, because only one clip covers the whole of it.
        assert_eq!(canvas.occupant_between(FOLEY, span_x10(42, 68)), Ok(Sole::One(DOOR)));
    }

    #[test]
    fn a_marker_names_an_instant_and_does_not_occupy_it() {
        // What is under the playhead, asked of the declaration and answered
        // without a rendering. The playhead itself is not an answer to it: a
        // marker names a point rather than occupying it, or every question about
        // a timeline would have the playhead in its answer.
        let tree = timeline();
        let declared = arrangement();
        let canvas = declared.admit(&tree).expect("a canvas that declared its content");

        assert_eq!(canvas.occupant_at(FOLEY, seconds_x10(50)), Ok(Sole::One(DOOR)));
        let ran_out = canvas.occupant_at(DIALOGUE, seconds_x10(50));
        assert_eq!(ran_out, Ok(Sole::Nothing), "that lane ran out");
        // *On the canvas itself*, which is an answer — and is spelled
        // differently from the refusal a node of another canvas gets.
        assert_eq!(canvas.lane_of(PLAYHEAD), Ok(None));

        // Half-open, which is the convention butt-joined clips need: 4.2 s is
        // the first tick of the door slam and not the last of the steps.
        assert_eq!(canvas.occupant_at(FOLEY, seconds_x10(42)), Ok(Sole::One(DOOR)));
        let tick_before = Ticks::new(seconds_x10(42).count() - 1);
        assert_eq!(canvas.occupant_at(FOLEY, tick_before), Ok(Sole::One(STEPS)));

        // And a reader is told where the playhead is, in seconds, like
        // everything else.
        let mut said = [Phrase::UNSAID; 16];
        let count = canvas.linearise(&mut said).expect("room enough to say it");
        let playhead = said[..count]
            .iter()
            .find(|phrase| phrase.node == PLAYHEAD)
            .expect("the playhead is named");
        assert_eq!(playhead.when, Spoken::At(Quantity::scaled(5_000, 3, Unit::Seconds)));
        assert_eq!(playhead.role, Role::Marker);
    }

    #[test]
    fn reading_order_is_the_authors_order_and_not_the_clocks() {
        // The linearisation claims the tree's declaration order, and the only
        // way to hold it to that claim is a tree whose declaration order
        // disagrees with its times. Nothing in `admit` requires a canvas to
        // declare its clips chronologically, so here is one that does not: the
        // Foley lane is declared rain, door, steps and placed at 6.8, 4.2, 0.
        let mut tree = timeline();
        tree.swap(9, 11);
        assert_eq!(tree[9].id, RAIN);
        assert_eq!(tree[11].id, STEPS);
        check(&tree).expect("declaration order is not the vocabulary's business");

        let declared = arrangement();
        let canvas = declared.admit(&tree).expect("nor is it the floor's");
        let mut said = [Phrase::UNSAID; 16];
        let count = canvas.linearise(&mut said).expect("room enough to say it");
        let said = &said[..count];

        let at = |node: NodeId| {
            said.iter().position(|phrase| phrase.node == node).expect("every occupant is said")
        };
        assert!(at(RAIN) < at(DOOR) && at(DOOR) < at(STEPS), "the reader follows the author");

        // And the times say the opposite, which is the whole point: the order is
        // not a claim about the clock, and a consumer that wants chronology has
        // everything it needs to sort — without this module pretending it did.
        let started = |node: NodeId| match said[at(node)].when {
            Spoken::Between(from, _) => from.scaled,
            Spoken::At(_) | Spoken::Untimed => panic!("a clip is a stretch"),
        };
        assert!(started(RAIN) > started(DOOR) && started(DOOR) > started(STEPS));
    }

    #[test]
    fn a_media_clip_keeps_its_capability_through_a_linearisation() {
        // The canonical clip. `node.rs` defines `Content::Media` as pixels or
        // samples the application holds elsewhere, named by capability — which
        // is what an audio clip *is*, so a linearisation that dropped it would
        // be demonstrating the screen-reader half for the one content kind a
        // timeline mostly does not have.
        let tree = timeline();
        let declared = arrangement();
        let canvas = declared.admit(&tree).expect("a canvas that declared its content");
        let mut said = [Phrase::UNSAID; 16];
        let count = canvas.linearise(&mut said).expect("room enough to say it");
        let bed = said[..count].iter().find(|phrase| phrase.node == BED).expect("the bed is said");

        assert_eq!(bed.content, Content::Media(BED_SAMPLES), "the capability survives the trip");
        assert_eq!(bed.says(), None, "and it has no words, which is said rather than faked");
        assert_eq!(
            bed.when,
            Spoken::Between(
                Quantity::scaled(4_200, 3, Unit::Seconds),
                Quantity::scaled(6_800, 3, Unit::Seconds)
            ),
            "a clip with no words still has a when"
        );
        assert_eq!(bed.operable, Operable::Invocable(BED_INTENT), "and a what-to-invoke");

        // Every kind of content the vocabulary has reaches a phrase unchanged,
        // which takes a tree that carries all four: the timeline carries text
        // and media, so the other two go on two of its clips here. What stood
        // here instead was an exhaustive `match` said to make a fifth `Content`
        // kind a compile error — and it asserted nothing, because `say` copies
        // the field whole, so a fifth kind needs no edit there and the only
        // compile error would have been in this test.
        let level = Content::Value(Reading::plain(Quantity::scaled(500, 3, Unit::Ratio)));
        let mut mixed = timeline();
        mixed[5] = mixed[5].with_content(Content::None);
        mixed[11] = mixed[11].with_content(level);
        let other = declared.admit(&mixed).expect("what a clip holds is not the floor's business");
        let mut also = [Phrase::UNSAID; 16];
        let mixed_count = other.linearise(&mut also).expect("room enough to say it");
        for phrase in &also[..mixed_count] {
            let node = find(&mixed, phrase.node).expect("a phrase is about a node");
            assert_eq!(phrase.content, node.content, "the field is copied, not converted");
        }
        let mixed_said = &also[..mixed_count];
        let hush = mixed_said.iter().find(|phrase| phrase.node == AMBIENCE).expect("it is said");
        assert_eq!(hush.content, Content::None);
        assert_eq!(hush.says(), None, "a clip holding nothing has no words either");
        let level_said = mixed_said.iter().find(|phrase| phrase.node == RAIN).expect("it is said");
        assert_eq!(level_said.content, level, "and a reading survives the trip whole");
        assert_eq!(level_said.says(), None);
    }

    #[test]
    fn what_is_not_a_canvas_or_not_its_lane_or_not_its_occupant_is_refused() {
        let tree = timeline();

        let not_a_canvas = Arrangement::declaring(TRANSPORT, TimeBase::FLICKS, Selection::NOTHING);
        assert_eq!(not_a_canvas.admit(&tree).err(), Some(Escape::NotACanvas(TRANSPORT)));

        let elsewhere = arrangement().with_selection(Selection::over(span_x10(0, 10)).on(PLAY));
        assert_eq!(elsewhere.admit(&tree).err(), Some(Escape::NotALane(PLAY)));

        // A lane is not an occupant of the dimension: it is the other axis, and
        // the arrangement says nothing about where lanes are because the tree's
        // declaration order already does.
        let lane_placed = arrangement()
            .with_placement(Placement::over(DIALOGUE, span_x10(0, 10)))
            .expect("within PLACED_MAX");
        assert_eq!(lane_placed.admit(&tree).err(), Some(Escape::NotAnOccupant(DIALOGUE)));

        let stranger = NodeId::new(999);
        let unknown = arrangement()
            .with_placement(Placement::over(stranger, span_x10(0, 10)))
            .expect("within PLACED_MAX");
        assert_eq!(unknown.admit(&tree).err(), Some(Escape::NotAnOccupant(stranger)));

        // One occupant, one place, refused where it is written.
        assert_eq!(
            arrangement().with_placement(Placement::over(DOOR, span_x10(0, 10))).err(),
            Some(Escape::PlacedTwice(DOOR))
        );

        // And the scope of a question is the canvas that answers it. A lane, a
        // marker on the canvas and the canvas itself are inside it; the
        // transport button on the same surface is not.
        let whole = arrangement();
        let canvas = whole.admit(&tree).expect("the canvas participates");
        assert!(canvas.declares(SEQUENCE) && canvas.declares(FOLEY) && canvas.declares(PLAYHEAD));
        assert!(!canvas.declares(PLAY) && !canvas.declares(stranger));
        assert_eq!(canvas.operable(stranger), Err(Escape::NotOfThisCanvas(stranger)));
    }

    #[test]
    fn a_declaration_larger_than_a_screen_is_refused_where_it_is_written() {
        // `PLACED_MAX` is what RFC 0078's *what it makes hard* section is
        // entirely about, and a bound nothing ever reaches is a bound nobody has
        // checked. Sixty-four fit; the sixty-fifth is refused by the builder,
        // where the author is present to do something about it — which is the
        // moment the windowing question this module declines to answer becomes
        // theirs.
        let declared = a_full_screen();
        assert_eq!(declared.len(), PLACED_MAX);
        assert!(!declared.is_empty());

        let one_more = Placement::over(NodeId::new(2_000), span_x10(0, 1));
        assert_eq!(declared.with_placement(one_more).err(), Some(Escape::TooManyPlacements));

        // And the bound is met against a tree, not only against the builder.
        // Sixty-four ids that exist in no tree exercise `with_placement` and
        // nothing else, so the walk the module's *Why this is quadratic*
        // section defends — every occupant of the canvas, against every
        // placement — had never been run at the size it is defended at.
        let tree = a_full_screen_tree();
        check(&tree).expect("one lane carrying sixty-four clips is a tree");
        let canvas = declared.admit(&tree).expect("sixty-four placed occupants meet the floor");
        assert_eq!(canvas.phrases(), 66, "the canvas, its lane, and sixty-four clips");
        let last = full_screen_occupant(PLACED_MAX - 1);
        assert_eq!(canvas.occupant_at(DIALOGUE, seconds_x10(63)), Ok(Sole::One(last)));

        // Drop one of the sixty-four and the walk names it, with a full screen
        // on each side of the comparison.
        let dropped = full_screen_occupant(40);
        let mut short = Arrangement::declaring(SEQUENCE, TimeBase::FLICKS, Selection::NOTHING);
        for placement in declared.placements().filter(|placed| placed.occupant != dropped) {
            short = short.with_placement(placement).expect("sixty-three fit");
        }
        assert_eq!(short.admit(&tree).err(), Some(Escape::Unplaced(dropped)));
    }

    #[test]
    fn a_time_the_base_can_hold_and_a_description_cannot_is_named() {
        // `Escape::Unsayable` guards the conversion to seconds, and a guard is
        // worth having only if it can fire. It cannot at `FLICKS`, for any tick
        // count an `i64` holds — a fact about that base, asserted here so the
        // doc comment saying so is checked rather than believed.
        let huge = Ticks::new(i64::MAX);
        assert!(TimeBase::FLICKS.seconds_from_ticks(huge, SPOKEN_DECIMALS).is_some());

        // It fires at a base the application declared, which is the only reason
        // clause 2 hands the choice over at all: at one tick a second the
        // whole-seconds term is the tick count itself, and a thousand of those
        // do not fit.
        let coarse = TimeBase::new(1).expect("a base");
        assert_eq!(coarse.seconds_from_ticks(huge, SPOKEN_DECIMALS), None);

        let tree = coarse_tree();
        let declared = coarse_arrangement();
        let canvas = declared.admit(&tree).expect("the floor is met: something is placed");

        // The canvas is a participant — the declaration is complete — and the
        // description still refuses, naming the node whose time it could not say
        // rather than emitting a phrase with the time missing.
        let mut said = [Phrase::UNSAID; 4];
        assert_eq!(canvas.linearise(&mut said).err(), Some(Escape::Unsayable(PLAYHEAD)));
    }

    #[test]
    fn a_tree_the_vocabulary_refuses_is_not_a_participant() {
        // The two floors compose, and this one is below. A canvas with no
        // children at all is `node.rs`'s refusal, and asking this module where
        // everything is would be answering a question about a tree nobody has
        // agreed is a tree.
        let tree = timeline();
        let truncated = &tree[..4];
        assert_eq!(truncated[3].role, Role::Canvas);

        let declared = Arrangement::declaring(SEQUENCE, TimeBase::FLICKS, Selection::NOTHING);
        assert_eq!(
            declared.admit(truncated).err(),
            Some(Escape::Vocabulary(Defect::EmptyCanvas(SEQUENCE)))
        );
        assert_eq!(canvas_escapes(truncated), 1);

        // The vocabulary is checked before anything here, so what comes back is
        // the tree's defect and not this module's — even though the same
        // declaration would also have been refused for placing nothing. First
        // cause, not first consequence.
        assert_ne!(declared.admit(truncated).err(), Some(Escape::NothingPlaced(SEQUENCE)));
    }

    #[test]
    fn a_description_is_refused_rather_than_truncated() {
        // A description that stops halfway says the content ends where the
        // buffer did, which is a lie a screen reader would repeat faithfully —
        // the same reason `Text::new` refuses rather than truncating.
        let tree = timeline();
        let declared = arrangement();
        let canvas = declared.admit(&tree).expect("a canvas that declared its content");

        assert_eq!(canvas.phrases(), 10, "the canvas, three lanes, five clips and a marker");
        let mut cramped = [Phrase::UNSAID; 4];
        assert_eq!(canvas.linearise(&mut cramped).err(), Some(Escape::NoRoom));

        let mut said = [Phrase::UNSAID; 10];
        assert_eq!(canvas.linearise(&mut said), Ok(10));
        assert_eq!(said[0].node, SEQUENCE, "the canvas says itself first");
        assert_eq!(said[0].depth, 0);
        assert_eq!(said[0].when, Spoken::Untimed);
    }

    #[test]
    fn what_may_be_invoked_is_asked_of_a_canvas_and_not_of_a_node() {
        // The *scriptable* half, held to the scope it claims. `Operable::of` is
        // a two-field read of a node that knows nothing about any canvas, and
        // while it was public this module published a way to ask what may be
        // invoked on a node no canvas declared — which is the answer `operable`
        // exists to refuse, offered under another name thirty lines above the
        // refusal. It is private now, so every route to an `Operable` runs
        // through a canvas, and the node below is what that is worth.
        let tree = two_canvases();
        let declared = one_of_two();
        let canvas = declared.admit(&tree).expect("a canvas that declared its content");

        // A clip of the other canvas: right role, enabled, carrying an intent —
        // so a scope-blind reading of it answers *invocable*, and the refusal
        // below is the scope check rather than the node having nothing to say.
        let elsewhere = find(&tree, REEL_CLIP).expect("the other canvas declares it");
        assert_eq!(elsewhere.role, Role::Clip);
        assert_eq!(elsewhere.intent, Some(REEL_INTENT));
        assert!(elsewhere.state.holds(StateSet::ENABLED));
        assert!(!canvas.declares(REEL_CLIP));
        assert_eq!(canvas.operable(REEL_CLIP), Err(Escape::NotOfThisCanvas(REEL_CLIP)));
        assert_eq!(canvas.operable(REEL_LANE), Err(Escape::NotOfThisCanvas(REEL_LANE)));
        assert_eq!(canvas.operable(REEL), Err(Escape::NotOfThisCanvas(REEL)));

        // And the canvas that does declare it answers, which is what makes the
        // refusals above about standing rather than about this module being
        // unable to say anything. Both canvases are in one tree, so nothing but
        // the scope separates the two answers.
        let reel_declared = Arrangement::declaring(REEL, TimeBase::FLICKS, Selection::NOTHING)
            .with_placement(Placement::over(REEL_CLIP, span_x10(0, 20)))
            .expect("room for one");
        let reel = reel_declared.admit(&tree).expect("the other canvas declared its content too");
        assert_eq!(reel.operable(REEL_CLIP), Ok(Operable::Invocable(REEL_INTENT)));
        assert_eq!(reel.operable(AMBIENCE), Err(Escape::NotOfThisCanvas(AMBIENCE)));

        // The same on the exit's own surface: the transport's play button is
        // enabled and carries an intent, and the canvas beside it still will not
        // answer for it.
        let surface = timeline();
        let whole = arrangement();
        let sequence = whole.admit(&surface).expect("the canvas participates");
        let play = find(&surface, PLAY).expect("the transport declares it");
        assert_eq!(play.intent, Some(PLAY_INTENT));
        assert!(play.state.holds(StateSet::ENABLED));
        assert_eq!(sequence.operable(PLAY), Err(Escape::NotOfThisCanvas(PLAY)));
    }

    #[test]
    fn a_lane_of_another_canvas_is_refused_rather_than_answered_empty() {
        // `declares` says it is the scope of every question here, and for one
        // round it was the scope of exactly one: the three queries over a lane
        // filtered on *this lane* and never asked whose lane it was, so another
        // canvas's track, a command and a stranger all answered `Sole::Nothing`
        // — the empty answer `Sole` exists to keep apart from a refusal, handed
        // back for a question this canvas has no standing over.
        let tree = two_canvases();
        let declared = one_of_two();
        let canvas = declared.admit(&tree).expect("a canvas that declared its content");
        let span = span_x10(0, 20);

        // The other canvas's lane carries a clip over exactly this stretch, so
        // *nothing is there* would have been wrong twice over: not this canvas's
        // question, and not true either.
        let refused = Err(Escape::NotALane(REEL_LANE));
        assert_eq!(canvas.occupant_at(REEL_LANE, seconds_x10(10)), refused);
        assert_eq!(canvas.occupant_between(REEL_LANE, span), refused);
        match canvas.occupants_over(REEL_LANE, span) {
            Err(escape) => assert_eq!(escape, Escape::NotALane(REEL_LANE)),
            Ok(_) => panic!("a canvas enumerated another canvas's lane"),
        }
        assert_eq!(canvas.lane_of(REEL_CLIP), Err(Escape::NotOfThisCanvas(REEL_CLIP)));

        // A node of this canvas that is not a lane, and a node of no tree at
        // all. Both are refused by the same word, because *what is on this lane*
        // has no answer without a lane.
        let stranger = NodeId::new(999);
        assert_eq!(canvas.occupant_at(AMBIENCE, seconds_x10(10)), Err(Escape::NotALane(AMBIENCE)));
        assert_eq!(canvas.occupant_at(stranger, seconds_x10(10)), Err(Escape::NotALane(stranger)));

        // And this canvas's own lane answers — including answering *nothing*,
        // which is now a different word from the refusals above.
        assert_eq!(canvas.occupant_at(DIALOGUE, seconds_x10(10)), Ok(Sole::One(AMBIENCE)));
        assert_eq!(canvas.occupant_at(DIALOGUE, seconds_x10(30)), Ok(Sole::Nothing));
    }

    #[test]
    fn a_canvas_may_not_hang_its_content_where_the_dimension_cannot_reach() {
        // Clause 4 counts clips and markers, and the vocabulary does not make a
        // canvas's children be clips and markers: `Role::List` sits under any
        // parent that is not a root. So the cheapest escape left after the
        // zero-occupant one was to place a token clip, meet every clause, and
        // declare the content the canvas actually draws as a list hanging off
        // the canvas — placed nowhere, asked nothing, counted by nothing.
        let smuggled = content_smuggled();
        check(&smuggled).expect("the vocabulary is satisfied: a list may sit anywhere");
        assert_eq!(canvas_escapes(&smuggled), 0, "and its own metric sees nothing wrong");

        let declared = one_of_two();
        assert_eq!(declared.admit(&smuggled).err(), Some(Escape::Unplaceable(TAKES)));

        // The same declaration over the same tree without the smuggled subtree
        // is a participant, so the refusal is about what was hung under the
        // canvas and not about anything else in the declaration.
        assert!(declared.admit(&smuggled[..4]).is_ok());

        // And it is refused at any depth, because a caption under a clip is the
        // same escape one level further down.
        let deeper = [
            smuggled[0],
            smuggled[1],
            smuggled[2],
            smuggled[3],
            Node::new(CAPTION, AMBIENCE, Role::Label).with_content(text("ambience")),
        ];
        check(&deeper).expect("a label under a clip is a tree the vocabulary accepts");
        assert_eq!(declared.admit(&deeper).err(), Some(Escape::Unplaceable(CAPTION)));
    }

    #[test]
    fn a_count_in_sits_left_of_the_origin() {
        // `Ticks` is signed and the module argues for it at length: a count-in,
        // a pre-roll and a clip dragged left of zero are all real. An argument
        // nothing exercises is an argument, so here is the count-in — and with
        // it the case the conversions hide, which is that Rust's `/` and `%`
        // both truncate toward zero and `seconds_from_ticks` sums the two terms.
        let tree = timeline();
        let mut counted_in = Arrangement::declaring(SEQUENCE, TimeBase::FLICKS, Selection::NOTHING);
        for placement in arrangement().placements() {
            let placement = if placement.occupant == AMBIENCE {
                Placement::over(AMBIENCE, span_x10(-20, 0))
            } else {
                placement
            };
            counted_in = counted_in.with_placement(placement).expect("within PLACED_MAX");
        }
        let canvas = counted_in.admit(&tree).expect("content before zero is content");

        assert_eq!(canvas.occupant_at(DIALOGUE, seconds_x10(-10)), Ok(Sole::One(AMBIENCE)));
        assert_eq!(canvas.occupant_between(DIALOGUE, span_x10(-20, -10)), Ok(Sole::One(AMBIENCE)));
        let at_origin = canvas.occupant_at(DIALOGUE, Ticks::ORIGIN);
        assert_eq!(at_origin, Ok(Sole::Nothing), "half-open on this side of zero too");

        // The conversion runs both ways on both sides of the origin.
        let before = seconds_x10(-20);
        assert_eq!(before.count(), -1_411_200_000, "two seconds of flicks, left of zero");
        let back = TimeBase::FLICKS.seconds_from_ticks(before, SPOKEN_DECIMALS);
        assert_eq!(back, Some(Quantity::scaled(-2_000, 3, Unit::Seconds)));
        let there = TimeBase::FLICKS.ticks_from_seconds(-4_200, 3);
        assert_eq!(there, Some(Ticks::new(-2_963_520_000)), "and -4.2 s is a tick count");

        // Toward zero, on the side where that is not the same as downward. This
        // is the one place a sign bug hides, because both terms truncate and are
        // then summed.
        let ragged = Ticks::new(before.count() + 1);
        assert_eq!(
            TimeBase::FLICKS.seconds_from_ticks(ragged, SPOKEN_DECIMALS),
            Some(Quantity::scaled(-1_999, 3, Unit::Seconds)),
            "a tick short of -2 s says -1.999 s and never -2.000 s"
        );

        // `Extent::duration` had no test at all, and a stretch that crosses the
        // origin is where a subtraction that lost the sign would show.
        let across = span_x10(-20, 42);
        assert_eq!(across.duration(), Ticks::new(4_374_720_000), "6.2 s of flicks");

        // And a reader is told the count-in is before zero, rather than being
        // told it starts at the origin like everything else.
        let mut said = [Phrase::UNSAID; 16];
        let count = canvas.linearise(&mut said).expect("room enough to say it");
        let hush = said[..count].iter().find(|phrase| phrase.node == AMBIENCE).expect("said");
        assert_eq!(
            hush.when,
            Spoken::Between(
                Quantity::scaled(-2_000, 3, Unit::Seconds),
                Quantity::scaled(0, 3, Unit::Seconds)
            )
        );
    }

    /// Every way this module refuses, produced by doing the thing that causes
    /// it.
    ///
    /// The match is exhaustive and that is the point of it: a sixteenth
    /// [`Escape`] does not compile until somebody writes the arm that produces
    /// one, which is the difference between a closed set of refusals and a list
    /// of words. Three of these had no test at all before — the bound RFC 0078's
    /// *what it makes hard* section is about, a conversion guard whose doc
    /// comment was wrong by nine orders of magnitude, and a refusal that did not
    /// exist yet — and each was unreachable in a way nothing failed over.
    ///
    /// Two ways of defeating it are worth naming, because the sentence here used
    /// to name only the first. One is an arm that hands back its argument
    /// without doing anything, which is visible in a diff in a way an absent
    /// test is not. The other was cheaper and was open: the list of escapes to
    /// walk was a hand-written array beside this function, and a new variant
    /// forced an arm here and forced no row there — so the arm became dead code
    /// and the suite stayed green. `after` is that list now, and it is a match
    /// on the argument too.
    fn produced(escape: Escape) -> Escape {
        let tree = timeline();
        let full = arrangement();
        match escape {
            Escape::NotATimeBase => TimeBase::new(0).expect_err("zero names nothing"),
            Escape::NotAnExtent => {
                Extent::new(seconds_x10(42), seconds_x10(42)).expect_err("a point is not a stretch")
            }
            Escape::TooManyPlacements => a_full_screen()
                .with_placement(Placement::over(NodeId::new(2_000), span_x10(0, 1)))
                .expect_err("the sixty-fifth does not fit"),
            Escape::PlacedTwice(_) => full
                .with_placement(Placement::over(DOOR, span_x10(0, 10)))
                .expect_err("one occupant, one place"),
            Escape::NotACanvas(_) => {
                let group = Arrangement::declaring(TRANSPORT, TimeBase::FLICKS, Selection::NOTHING);
                group.admit(&tree).expect_err("a group is not a canvas")
            }
            Escape::NotALane(_) => {
                let elsewhere = full.with_selection(Selection::over(span_x10(0, 10)).on(PLAY));
                elsewhere.admit(&tree).expect_err("a command is not a lane")
            }
            Escape::NotAnOccupant(_) => {
                let lane_placed = full
                    .with_placement(Placement::over(DIALOGUE, span_x10(0, 10)))
                    .expect("within PLACED_MAX");
                lane_placed.admit(&tree).expect_err("a lane is not placed in the dimension")
            }
            Escape::Mistimed(_) => {
                let mut mistimed =
                    Arrangement::declaring(SEQUENCE, TimeBase::FLICKS, Selection::NOTHING);
                for placement in full.placements() {
                    let placement = if placement.occupant == DOOR {
                        Placement::at(DOOR, seconds_x10(42))
                    } else {
                        placement
                    };
                    mistimed = mistimed.with_placement(placement).expect("within PLACED_MAX");
                }
                mistimed.admit(&tree).expect_err("a clip is not an instant")
            }
            Escape::Unplaced(_) => {
                let mut incomplete =
                    Arrangement::declaring(SEQUENCE, TimeBase::FLICKS, Selection::NOTHING);
                for placement in full.placements().filter(|placed| placed.occupant != DOOR) {
                    incomplete = incomplete.with_placement(placement).expect("within PLACED_MAX");
                }
                incomplete.admit(&tree).expect_err("one occupant placed nowhere")
            }
            Escape::NothingPlaced(_) => {
                let silent = Arrangement::declaring(SEQUENCE, TimeBase::FLICKS, Selection::NOTHING);
                silent.admit(&tree).expect_err("a canvas that placed nothing")
            }
            Escape::Unplaceable(_) => {
                let smuggled = content_smuggled();
                let token = one_of_two();
                token.admit(&smuggled).expect_err("a list hung under a canvas")
            }
            Escape::NotOfThisCanvas(_) => full
                .admit(&tree)
                .expect("the canvas participates")
                .operable(PLAY)
                .expect_err("a node of somebody else's surface"),
            Escape::NoRoom => {
                let canvas = full.admit(&tree).expect("the canvas participates");
                let mut cramped = [Phrase::UNSAID; 1];
                canvas.linearise(&mut cramped).expect_err("ten phrases do not fit in one")
            }
            Escape::Unsayable(_) => {
                let coarse = coarse_tree();
                let declared = coarse_arrangement();
                let canvas = declared.admit(&coarse).expect("the floor is met");
                let mut said = [Phrase::UNSAID; 4];
                canvas.linearise(&mut said).expect_err("a time no description can hold")
            }
            Escape::Vocabulary(_) => {
                let bare = Arrangement::declaring(SEQUENCE, TimeBase::FLICKS, Selection::NOTHING);
                bare.admit(&tree[..4]).expect_err("a canvas with no children")
            }
        }
    }

    /// The escape after this one, or `None` at the end of the list.
    ///
    /// The list `produced` is walked over, written as a match on the argument
    /// so that adding a variant forces an arm here as well as there. What it
    /// still cannot force is that the new arm splices the variant into the chain
    /// rather than ending it — but that arm is one token, written next to the
    /// arm that produces the escape, rather than a row in an array somebody has
    /// to remember exists.
    fn after(escape: Escape) -> Option<Escape> {
        match escape {
            Escape::NotATimeBase => Some(Escape::NotAnExtent),
            Escape::NotAnExtent => Some(Escape::TooManyPlacements),
            Escape::TooManyPlacements => Some(Escape::PlacedTwice(DOOR)),
            Escape::PlacedTwice(_) => Some(Escape::NotACanvas(TRANSPORT)),
            Escape::NotACanvas(_) => Some(Escape::NotALane(PLAY)),
            Escape::NotALane(_) => Some(Escape::NotAnOccupant(DIALOGUE)),
            Escape::NotAnOccupant(_) => Some(Escape::Mistimed(DOOR)),
            Escape::Mistimed(_) => Some(Escape::Unplaced(DOOR)),
            Escape::Unplaced(_) => Some(Escape::NothingPlaced(SEQUENCE)),
            Escape::NothingPlaced(_) => Some(Escape::Unplaceable(TAKES)),
            Escape::Unplaceable(_) => Some(Escape::NotOfThisCanvas(PLAY)),
            Escape::NotOfThisCanvas(_) => Some(Escape::NoRoom),
            Escape::NoRoom => Some(Escape::Unsayable(PLAYHEAD)),
            Escape::Unsayable(_) => Some(Escape::Vocabulary(Defect::EmptyCanvas(SEQUENCE))),
            Escape::Vocabulary(_) => None,
        }
    }

    #[test]
    fn every_escape_is_producible_and_names_what_it_is_about() {
        let mut walking = Some(Escape::NotATimeBase);
        let mut walked = 0;
        while let Some(escape) = walking {
            assert_eq!(produced(escape), escape, "{escape:?} is reachable, and names its node");
            walked += 1;
            assert!(walked <= PLACED_MAX, "`after` is a chain and it has become a loop");
            walking = after(escape);
        }
        // The one hand-written number left. It is what refuses a chain that was
        // shortened; it is not what would catch a variant spliced nowhere, and
        // nothing on stable is, which is why `after` puts that arm next to the
        // arm that produces the escape.
        assert_eq!(walked, 15, "every variant the enum has, walked once");
    }
}
