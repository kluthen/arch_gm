# Offers: handoff

> **Changes since v0.3**
> - *Changed:* an added objective's example words, as the briefing now words objectives, and its verb the server's ([Components and Content](#components-and-content): Effects)
> - *Removed:* nothing

The rail's "Offers" tab panel in `rail-tabs`
([screens/game](../game/handoff.md#rail), Rail: Tab bar): the open
offers, each with its terms, its effects in the server's words, its
deadline and its answer, then the offers answered and lapsed. The steps
around it (arrival, answering, lapsing, returning) are in
[flows/offers](../../flows/offers/handoff.md). Reasoning:
[intent.md](intent.md).

Example data throughout: the offer `big-deal`, "Hartley Group wants a
pilot", category `business`, opened Mon 2027-02-01 · 09:00:00 UTC with
three days to answer.

## Layout Tree

```
tabpanel "Offers"                  (rail-tabs; scrolls in .layout-rail-scroll)
├─ offers-status                   (div role="status", .visually-hidden: this tab's answers)
├─ offers-open                     (section .panel .stack, aria-labelledby its heading)
│  ├─ .panel-head h3 "Open offers"
│  ├─ offers-listing-error         (.load-error; only while the listing's read has failed)
│  ├─ offers-open-empty            (.empty-state; when no offer is open)
│  └─ ol.stack                     (one li per open offer, soonest deadline first)
│     └─ article.offer-card        (aria-labelledby its title)
│        ├─ offer-head             (.spread: .kind-tag category | .chip .chip-info "◇ OPEN")
│        ├─ h4.offer-title         (tabindex -1)
│        ├─ p.offer-text           (the offer)
│        ├─ offer-requirements     (.stack; absent when the offer has none)
│        │  ├─ p.text-sm.ink-2 "Requirements"
│        │  └─ p.offer-text        (the requirements)
│        ├─ offer-effects          (.stack)
│        │  ├─ p.text-sm.ink-2 "If you accept:"
│        │  └─ ul.effect-list      (li ×effect: span "→" aria-hidden | the effect's words)
│        ├─ p.countdown            (span "Answer by …" / span.countdown-left "… left")
│        ├─ offer-answer           (.cluster: Accept | Decline; absent per mode)
│        │  or .inline-confirm.inline-confirm-neutral (while confirming)
│        └─ offer-refusal          (div aria-live="polite": p.field-error when refused)
└─ offers-answered                 (section .panel .stack; absent while none is answered)
   ├─ .panel-head h3 "Answered offers"
   └─ ol.stack                     (one li per answered offer, newest first)
      └─ article.offer-card[data-status]  (accepted | declined | lapsed)
         ├─ offer-head             (.spread: .kind-tag category | status chip)
         ├─ h4.offer-title         (tabindex -1)
         ├─ p.text-sm              (the status and its instant)
         ├─ offer-refusal          (p.field-error; only right after a refused answer)
         ├─ details toggle         (.btn .btn-quiet .btn-sm, aria-expanded, aria-controls)
         └─ answered-details       (.stack, hidden until expanded: text, requirements, effects)
```

- **Order.** The open offers first, because they wait for an answer;
  the answered ones after, as a record.
- **One card, two places.** An offer is one `.offer-card` all its life:
  open, it is in `offers-open`; answered or lapsed, the same offer's
  card is in `offers-answered`, with `data-status`.

## Components and Content

### The Panel

- **Data sources.** Every offer from the state's `offers`, each with
  `id`, `category`, `title`, `offer` (its text), `requirements` (text,
  or absent when it has none), `opened`, `deadline`, `status` and
  `answered`, and its `effects`, each with its `text`. A `status` of
  `open` puts the offer in Open offers; `accepted`, `declined` or
  `lapsed` in Answered offers, with `answered` as the instant it was
  answered or lapsed. The answers come from the listing (`GET
  /v1/games/{id}/actions`), its entries whose `target_kind` is
  `offer`. The panel words nothing the server sends as words: the
  offer, the requirements and each effect's `text` are shown as the
  server gives them; an effect's other fields are not shown.
- **Offer actions.** An open offer's Accept shows only when the listing
  has an `accept_offer` entry whose `target` is the offer's id, and
  its Decline only when the listing has a `decline_offer` entry for it.
  An open offer with neither in the listing shows no answer buttons.
  The panel offers exactly the listing's offer actions.
- **Re-read.** The panel's state and listing are re-read on each
  `offer_received`, `offer_accepted`, `offer_declined` and
  `offer_lapsed` notice, and after an answer is accepted or refused
  ([screens/game](../game/handoff.md#stream-to-screen), Stream to
  Screen: Listing re-read; State re-read). A card moves from open to
  answered when the state says so, never before.
- **Plain text.** The title, the offer, the requirements and the
  effects' words are text, never markup: interpolated as text, their
  line breaks kept (`.offer-text` is `white-space: pre-line`).
- **Answer results announced.** `offers-status` (polite) announces only
  the answers given in this tab: "Offer accepted: Hartley Group wants a
  pilot." or "Offer declined: Hartley Group wants a pilot.". Arrivals
  and lapses are not announced here: the game screen's notice
  announcer says them
  ([screens/game](../game/handoff.md#notices-strip), Notices Strip:
  Offer notices announced), and saying them twice would bury them.
- **Heading terms.** In "Open offers" the word "offers" is a `.term`
  (the glossary's "offer"); in "Answered offers" it is plain, as a
  term is marked once per panel.

### Open Offers

- **Offer card.** `article.offer-card`, open (the info-hue left edge),
  `aria-labelledby` its title, in an `li` of `offers-open`'s `ol`.
  Order: the soonest deadline first; equal deadlines by title, then by
  id.
- **Category.** In `offer-head`, `span.kind-tag` "BUSINESS" or "TECH",
  from the offer's `category`: a label, never a state, so never a chip.
  A `.visually-hidden` " offer" follows it, so it reads "Business
  offer" or "Tech offer". On the
  head's right, `.chip .chip-info` "◇ OPEN".
- **Offer title.** `h4.offer-title`, the offer's title: "Hartley Group
  wants a pilot". `tabindex="-1"` so focus can be placed on it.
- **Offer text.** `p.offer-text`, the offer's text as the server gives
  it, line breaks kept: "Hartley Group (400 users) will sign a
  12-month contract at $36,000 a year, invoiced quarterly at net 60."
- **Requirements.** `offer-requirements`: `p.text-sm.ink-2`
  "Requirements", then `p.offer-text` with the requirements text, line
  breaks kept: "They expect the service to stay up during UK office
  hours." Absent when the offer has no requirements text.
- **[v0.4 changed]** **Effects.** `offer-effects`: `p.text-sm.ink-2` "If you accept:",
  then `ul.effect-list`, one `li` per effect in the server's order: a
  `span` "→" (`aria-hidden="true"`) and the effect's `text`, exactly as
  the server gives it. With the example's two effects:
  - "Adds the account Hartley Group to Accounting firms, 400 users,
    36000.00 a year for 12 months, invoiced quarterly at net 60."
  - "A new objective: Keep Hartley Group (Accounting firms) at its renewal."
  The UI writes no effect itself. An added customer count's verb is the
  server's too: "keep at least …" at or below the segment's customers
  at the start, "reach at least …" above it (the player character's
  audit, row A14); the UI never rewords or recases it. Once accepted,
  the objective is worded by the UI as any other, with its `floor`
  ([screens/briefing](../briefing/handoff.md#objective-wording):
  Customer count: Reach).
- **Effect amounts.** An amount in an effect's `text` reads as the
  server writes it, as the notices' own sentences do ("36000.00"): no
  currency symbol, no thousands separator. The UI never reformats it to
  [screens/game](../game/handoff.md#formats) (Formats: Amount), even
  though the account's row on the Customers tab, worded by the UI from
  its fields, reads "$36,000.00 a year".
- **Deadline.** `p.countdown`, two lines:
  - **Answer by.** First line, "Answer by Thu 2027-02-04 09:00 UTC":
    the deadline per [screens/game](../game/handoff.md#formats)
    (Formats: Minute instant), its seconds dropped, never rounded up,
    so the instant shown is never after the real one.
  - **Time left.** Second line, `span.countdown-left`, the time left
    per [Time Left](#time-left): "2 d 23 h 14 min left".
  - **Neutral.** Both lines keep `.countdown`'s ink-1 whatever is left:
    no colour, weight or glyph change as the deadline nears.
- **Answer buttons.** `offer-answer`, a `.cluster` of `.btn` "Accept"
  and `.btn` "Decline", in that order, each present per Offer actions.
  Same weight for both: neither is `.btn-primary`, as the game takes no
  side. Accessible names "Accept the offer: Hartley Group wants a
  pilot" and "Decline the offer: Hartley Group wants a pilot". Neither
  sends anything: each opens the Answer confirmation.
- **Answer confirmation.** `.inline-confirm.inline-confirm-neutral`
  replaces `offer-answer` in the card while asking:
  - **Accept question.** "Accept this offer? Its effects apply at
    once.", then `.btn .btn-sm` "Accept" and `.btn .btn-quiet .btn-sm`
    "Keep deciding".
  - **Decline question.** "Decline this offer? It closes for good.",
    then `.btn .btn-sm` "Decline" and `.btn .btn-quiet .btn-sm` "Keep
    deciding".
  - **Keep deciding.** "Keep deciding", or Escape while focus is in
    the confirmation, restores `offer-answer`; nothing is sent.
  - **Sending.** The confirmation's Accept or Decline sends `POST
    /v1/games/{id}/actions` `{kind: "accept_offer", target: "big-deal",
    params: {}}` (or `decline_offer`), the request a box action sends
    ([flows/act-on-a-box](../../flows/act-on-a-box/handoff.md#restarting),
    Restarting: Send). Meanwhile the card has `data-busy="true"`, the
    button is `aria-busy="true"` and `aria-disabled="true"`, with
    `.spinner`, and "Keep deciding" is `aria-disabled="true"`. It stays
    so until the re-read state shows the offer answered (the card then
    moves to Answered offers) or a refusal arrives.
  - **One at a time.** Opening another card's confirmation closes this
    one, as Keep deciding.
- **Answer refused.** `offer-refusal` (`aria-live="polite"`) holds a
  `.field-error` under the buttons, in the words of
  [flows/connection](../../flows/connection/handoff.md#refusals-in-words)
  (Refusals in Words: action_unavailable; already_pending), or the
  server's message for an unknown code. The confirmation closes and
  `offer-answer` returns. The UI then re-reads the state and the
  listing and never resends. When the re-read shows the offer closed,
  the card moves to Answered offers and the refusal's words move with
  it, under its status line, until the tab is left. Otherwise they stay
  until the card's next answer.
- **Open offers empty.** `offers-open-empty`, `.empty-state`, when no
  offer is open but some were answered: "No open offer. A new one drops
  the speed to x1 and waits here for your answer." (When no offer was
  ever put, the panel's Empty state shows instead.)

### Answered Offers

- **Answered list.** `offers-answered`, a `.panel .stack` with
  `.panel-head` `h3` "Answered offers", then an `ol.stack`, newest
  `answered` first; equal instants in the reverse of the state's
  order. Absent while no offer is answered.
- **Answered card.** `article.offer-card[data-status]`, its status
  `accepted`, `declined` or `lapsed` (no edge, ink-2 body): the head
  (category and status chip, as an open card's), the `h4.offer-title`
  (`tabindex="-1"`), then the Status line and the Details toggle. Its
  details are collapsed by default.
- **Status chip.** On the head's right: `.chip .chip-ok` "● ACCEPTED",
  `.chip .chip-neutral` "– DECLINED" or `.chip .chip-warn` "△ LAPSED".
- **Status line.** `p.text-sm`: "Accepted Tue 2027-02-02 · 10:14:05
  UTC", "Declined Tue 2027-02-02 · 10:14:05 UTC" or "Lapsed Thu
  2027-02-04 · 09:00:00 UTC, unanswered", the offer's `answered`
  instant per [screens/game](../game/handoff.md#formats) (Formats:
  Game instant).
- **Details toggle.** `.btn .btn-quiet .btn-sm` "Show terms" with
  `aria-expanded="false"` and `aria-controls` its `answered-details`;
  "Hide terms" and `aria-expanded="true"` while open. Accessible name
  "Show terms: Hartley Group wants a pilot" ("Hide terms: …" while
  open), so the visible label is its start. Its state is kept
  for the tab's session, per offer, and lost on a reload.
- **Answered details.** `answered-details`, `.stack`, `hidden` while
  collapsed: the offer text and requirements as on an open card, then
  the effects under "Applied:" for an accepted offer, or "Not applied:"
  for a declined or lapsed one, in `ul.effect-list`. No deadline and no
  buttons.

## Opening the Tab

- **Open on an offer.** When the game screen opens this tab for an
  offer (the offer notice's "Read the offer",
  [screens/game](../game/handoff.md#tab-switching), Tab Switching:
  Offer opens Offers), the panel receives the offer's id, scrolls its
  card to the top of the scroll area at once (no smooth scroll) and
  moves focus to the card's title. When that offer has been answered or
  has lapsed since, its answered card is the one scrolled to, with its
  details expanded.
- **Open by the tab.** Choosing the tab opens the panel at its top;
  focus stays on the tab, as the tabs pattern does.
- **Open on entry.** When a game is entered with an offer open, the
  game screen shows this tab first
  ([screens/game](../game/handoff.md#tab-switching), Tab Switching:
  Initial tab); the panel opens at its top, the soonest deadline
  first, and focus stays where the game screen leaves it.
- **Unknown offer.** An id the panel does not have opens it at its top.

## Time Left

The countdown's second line, recomputed on every clock update from the
offer's deadline and the game time of the latest frame: display
arithmetic, not a game rule. It is replaced in place, with no tween, and
it is never coloured by how little is left. While the clock does not
move (reconnecting, ended), neither does it.

- **Days.** A day or more left: "{d} d {h} h {m} min left", every unit
  shown once the largest is, minutes rounded down: "2 d 23 h 14 min
  left", "1 d 0 h 5 min left".
- **Hours.** Under a day: "{h} h {m} min left": "23 h 14 min left",
  "1 h 0 min left".
- **Under an hour.** Minutes and seconds, seconds two digits: "14 min
  05 s left"; under a minute, "42 s left".
- **Deadline reached.** At or past the deadline while the offer is
  still open in the state (the server closes it at its lapse tick, and
  the `offer_lapsed` notice follows): "deadline reached". The answer
  buttons stay as the listing gives them; an answer then may be
  refused.
- **Not announced.** The line is not a live region and changes no
  focus: at speed it changes many times a second.

## Focus and Keyboard

- **Opening the tab.** Per [Opening the Tab](#opening-the-tab): on the
  offer's title when opened on an offer, otherwise where the game
  screen leaves it.
- **Tab stops.** In document order: the heading terms, then each open
  card's Accept and Decline (or its confirmation's two buttons), then
  each answered card's Details toggle and, when expanded, nothing else
  (the details hold no control). Titles are never tab stops.
- **Opening the confirmation.** Accept or Decline opens the
  confirmation and moves focus to its "Keep deciding", so a stray Enter
  sends nothing.
- **Keep deciding.** "Keep deciding", or Escape inside the
  confirmation, restores the answer buttons and returns focus to the
  button that opened it.
- **After an answer.** When the card moves to Answered offers, focus
  moves to its Details toggle, and `offers-status` announces the
  answer.
- **After a refusal.** Focus moves to the refusal's words
  (`tabindex="-1"`), under the buttons or, when the card moved, under
  its status line.
- **When a focused card moves.** An open offer that lapses while focus
  is in its card: the
  confirmation closes and focus moves to the card's Details toggle in
  Answered offers. Nothing more is announced here: the game screen's
  notice announcer reads the lapse.
- **Updates.** A countdown, a re-read or a new card never moves focus;
  a new card is placed by its deadline without scrolling the panel.

## Responsive Behavior

- **Compact.** `--rail-w` narrows: the offer's text, requirements and
  effects wrap within the card; the answer `.cluster` wraps "Decline"
  under "Accept" when the row is short; the confirmation's question
  wraps above its buttons. The countdown's two lines never wrap
  inside a line.
- **Standard.** As designed.
- **Wide.** `--rail-w` widens; nothing reflows. `.offer-text` keeps its
  `--prose-w` measure.
- **Short.** Nothing changes; the panel scrolls.
- **Projection mode.** Tokens only; `--color-rule` becomes the edge
  colour, so the answered cards' edges show on a projector.

## States

- **Empty.** No offer open and none answered: `offers-open` holds its
  heading and an `.empty-state`: "No offer yet. When the game puts an
  offer to you, the speed drops to x1 and the offer waits here for
  your answer." `offers-answered` is absent.
- **Loading.** The offers come with the state the game screen already
  holds, so the cards show at once. Until the listing's first read, an
  open card's `offer-answer` holds one `.skeleton` line of a button's
  height; a `p.loading-line` "Loading…" appears in the first card's
  answer area after `--skeleton-label-after`.
- **Error.** The listing's read fails: `offers-listing-error`, a
  `.load-error` "Could not load the answers to these offers." with
  `.btn .btn-sm` "Try again", under the "Open offers" heading; the
  cards show without answer buttons; the rest keeps working. Its "Try
  again" follows [screens/game](../game/handoff.md#a-failed-parts-try-again)
  (A Failed Part's Try Again).
- **Refused.** Per [Open Offers](#open-offers): Answer refused.
- **Open offer.** An open card shows its deadline, its time left and,
  while playing, its answer buttons as the listing gives them.
- **Watching.** Every card shows, the open ones with their deadline and
  time left, and no `offer-answer` in the DOM; the Details toggles
  work.
- **Waiting for its player.** As Watching.
- **Game left.** As Watching; an open confirmation closes without
  sending. A failed listing's "Try again" stays enabled
  ([screens/game](../game/handoff.md#a-failed-parts-try-again): Game
  left).
- **Ended.** As Watching. An offer still open at the end keeps its "◇
  OPEN" chip and "Answer by" line; its time left line is absent, the
  game no longer running. An open confirmation closes without sending.
- **Reconnecting.** Accept, Decline and an open confirmation's two
  buttons stay in place with `aria-disabled="true"` and the accessible
  description "Reconnecting…"; activating one does nothing. The time
  left stops with the clock. A failed listing's "Try again" per
  [screens/game](../game/handoff.md#a-failed-parts-try-again)
  (Reconnecting).
- **Connecting.** A failed listing's "Try again" per
  [screens/game](../game/handoff.md#a-failed-parts-try-again)
  (Connecting).
- **Server unreachable.** As Reconnecting.
