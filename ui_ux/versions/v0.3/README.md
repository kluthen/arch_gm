# arch_gm UI/UX: v0.3, frozen

v0.3, "Customers and business, in depth", adds offers, several
segments, contract accounts, signals and cash timing to the browser UI
that v0.2 introduced. This folder is its design as built and checked at
v0.3's release gate on 2026-12-10. It is frozen: nothing here is
edited, except a correction that makes it match what v0.3 actually
shipped. The work in progress for the next version is at the `ui_ux/`
root.

v0.3's design was prepared while the owner was unavailable. Every call
made in the owner's stead waits for the owner's end review, as does the
review of v0.3's specimens. A call the owner changes becomes a
correction, at the root and here, and is listed below.

The behaviour it serves is the
[v0.3 master spec](../../../specs/versions/v0.3/master-spec.md), for the
[personas](../../../specs/personas.md); the words are the
[lexicon](../../../docs/lexicon.md)'s.

## What Is Here

| Document | What |
|---|---|
| [strategy.md](strategy.md) | Tier 1: problem, context of use, mental models, trade-offs, edge-case policy, flow index, growth ahead |
| [ui_common.css](ui_common.css) | Tier 2: tokens and component classes, at the freeze |
| [motion.md](motion.md) | Tier 2: what moves and what must not |
| `flows/<name>/` | Tier 3: each flow's `intent.md` and `handoff.md` |
| `screens/<name>/` | Tier 3: each screen's `intent.md` and `handoff.md` |

**Marked against v0.2.** Each document that v0.3 changed opens with a
"Changes since v0.2" block, and its changed items carry `[v0.3 new]` or
`[v0.3 changed]`; each removal links to the wording in
[versions/v0.2/](../v0.2/README.md). A document new in v0.3 says so
under its title. The token source marks its v0.3 blocks in comments.

**The token source.** The build imports the live `ui_ux/ui_common.css`
at the root (Tailwind reads it). The copy here is its state at the
freeze; v0.3's release tag holds the state that shipped.

**The specimens.** v0.3's specimens, the static pages drawing its new
components in every state, are still at the root,
[ui_ux/specimens/](../../specimens/index.html), for the owner's review.
They are review material, not design source, and predate a few
corrections listed in their index; the handoffs and `ui_common.css` here
are authoritative where the two differ.

## Decisions Worth Keeping

- **Offers live in a fifth rail tab.** Box · Costs · Customers · Offers
  · Alerts; an open offer puts "◇ n" on the tab. Its arrival claims no
  more than the drop to x1, its reason line, a notice and the badge:
  the tab never switches by itself and nothing pulses.
  [screens/offers](screens/offers/handoff.md#layout-tree),
  [flows/offers](flows/offers/handoff.md#arrival).
- **Both answers confirm inline.** Accept and Decline weigh the same,
  each opens a neutral inline confirmation whose "Keep deciding" takes
  focus, so a stray Enter sends nothing.
  [screens/offers](screens/offers/handoff.md#components-and-content),
  [screens/offers](screens/offers/intent.md#two-answers-both-confirmed).
- **The deadline shown twice, neutral.** An instant and a time left,
  with no colour, weight or glyph change as it nears.
  [screens/offers](screens/offers/handoff.md#time-left).
- **An effect reads as the server writes it.** The UI never reformats
  the amounts inside an offer's effect sentence.
  [screens/offers](screens/offers/intent.md#what-was-left-out).
- **Several segments fan in to the server on the map**, each with its
  own local time in the clock (two at most, then "+n", whose accessible
  name starts with its visible text). An activated segment appears
  without motion: the map is laid out again in one step.
  [screens/game](screens/game/handoff.md#map),
  [screens/game](screens/game/handoff.md#top-bar),
  [motion.md](motion.md#never-animated).
- **Accounts as a list, soonest renewal first;** lost accounts listed
  apart under "Lost", newest first, with date and cause.
  [screens/customers-and-cash](screens/customers-and-cash/intent.md#accounts-as-a-list).
- **Signals live in the Customers tab and the rule form, not on the
  map;** a signal no frame has carried yet reads "not yet known", never
  0 and never a skeleton.
  [screens/customers-and-cash](screens/customers-and-cash/intent.md#signals-live-here-not-on-the-map),
  [strategy.md](strategy.md#edge-case-mapping).
- **Cash timing sits beside cash:** receivables, and the next 30 days'
  movements, ten then "Show all", estimates marked.
  [screens/customers-and-cash](screens/customers-and-cash/intent.md#cash-timing-beside-cash).
- **Objectives name their instant or period,** from the mode the server
  states, never a default the UI applies.
  [screens/briefing](screens/briefing/handoff.md#objective-wording).
- **The result grows by rows and scrolls sideways:** won from pushes,
  through offers and by acquisition, accounts renewed, in term, lost
  (with the cause) and pending, a column per segment.
  [screens/result](screens/result/handoff.md#components-and-content).
- **The briefing lists the segments and accounts** from the scenarios
  listing. [screens/briefing](screens/briefing/handoff.md#the-customers-part).
- **The rule form's now line carries its unit,** "Now: 10 customers",
  and the Watch field leaves out a segment not yet active.
  [screens/alert-rules](screens/alert-rules/handoff.md#components-and-content),
  [screens/alert-rules](screens/alert-rules/handoff.md#composing-the-condition).
- **Re-reads coalesce:** at most one in flight and one waiting per
  part, so a read lands even at x10,000.
  [flows/connection](flows/connection/handoff.md#connecting).
- **Unlocked actions and sizes appear in place, unmarked:** the
  offer's effect words already said it. [screens/box-details](screens/box-details/handoff.md#components-and-content).

## Checked Against the Build

At the release gate (2026-12-10), against `web/src/components`:

- **The clock's "+n"** (`Clock.vue`): its accessible name is its
  visible text, then the hidden segments' local times joined by ", ";
  its tip is shown with no accessible description. As
  [screens/game](screens/game/handoff.md#top-bar) states.
- **The rule form's now line** (`RuleForm.vue`): "Now: {value}" with a
  count's noun ("10 customers", "1 account", "4 tickets"), "not yet
  known" for a signal no frame has carried. As
  [screens/alert-rules](screens/alert-rules/handoff.md#components-and-content)
  states.
- **The keyboard-only pass** found nothing unreachable. Two behaviours
  it noted are the design's: an offer's confirmation puts its Accept or
  Decline before "Keep deciding", and opening it focuses "Keep
  deciding" ([screens/offers](screens/offers/handoff.md#focus-and-keyboard));
  an empty chart's message takes the plot's place and is not a tab stop
  ([screens/box-details](screens/box-details/handoff.md#history-chart)).

## Corrections Since the Freeze

None yet.
