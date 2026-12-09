# Offers: handoff

> **New in v0.3.**

An offer arrives, is read, accepted or declined, or lapses; a game
entered with an offer open shows it first. Screens:
[screens/game](../../screens/game/handoff.md) (the speed's reason line,
the notices strip, the rail's tab bar) and
[screens/offers](../../screens/offers/handoff.md) (the Offers tab).
Reasoning: [intent.md](intent.md).

The API: the state's `offers`, each with its `status` (`open`,
`accepted`, `declined`, `lapsed`) and its effects' `text`; the
listing's entries with `target_kind` `offer` (`accept_offer`,
`decline_offer`, one of each per open offer); the answer sent as
`POST /v1/games/{id}/actions` `{kind: "accept_offer" | "decline_offer",
target: <offer id>, params: {}}`, as a box action is
([flows/act-on-a-box](../act-on-a-box/handoff.md#restarting),
Restarting: Send); the `speed` message's reason `offer`; the notices
`offer_received`, `offer_accepted`, `offer_declined` (info) and
`offer_lapsed` (warning).

## Flow

```mermaid
flowchart TD
  run["screens/game: the game runs, any tab shown"]
  arr["offer opens: speed to x1 if above (reason offer);<br/>offer_received notice with 'Read the offer';<br/>Offers tab badge ◇ n"]
  card["screens/offers: open offer card"]
  conf["screens/offers: inline confirmation<br/>(Accept or Decline)"]
  send["POST actions: accept_offer / decline_offer"]
  done["screens/offers: answered card<br/>(accepted / declined)"]
  ref["screens/offers: refusal under the buttons;<br/>state and listing re-read"]
  lap["screens/offers: answered card (lapsed);<br/>offer_lapsed notice"]
  entry["entering a game with an offer open"]

  run --> arr
  arr -->|"player carries on (no tab switch)"| run
  arr -->|"'Read the offer' in the notice"| card
  run -->|"Offers tab chosen"| card
  entry -->|"initial tab: Offers"| card
  card -->|"Accept or Decline"| conf
  conf -->|"Keep deciding or Escape"| card
  conf -->|"confirm"| send
  send -->|"accepted; state and listing re-read"| done
  send -->|"refused"| ref
  ref -->|"offer still open"| card
  ref -->|"offer closed"| lap
  card -->|"deadline passes unanswered"| lap
  done --> run
  lap --> run
```

## Arrival

- **When.** The server opens an offer at a tick (its own schedule, its
  own rule); the player cannot see it coming.
- **Drop to x1.** Above x1, the speed drops to x1 once, a run until
  included, with the `speed` message's reason `offer`: "Dropped to x1:
  an offer arrived." ([flows/control-speed](../control-speed/handoff.md#drop-to-x1),
  Drop to x1: An offer's arrival). Nothing holds the speed: every
  option stays free. At x1, the speed does not change and no line is
  written.
- **Notice.** The `offer_received` notice enters the notices strip
  (`○ INFO`), worded per [screens/game](../../screens/game/handoff.md#notice-wording)
  (Notice Wording: offer_received), with its "Read the offer" link
  ([screens/game](../../screens/game/handoff.md#notices-strip), Notices
  Strip: Notice row).
- **Badge.** The Offers tab carries "◇ n", the count of open offers
  ([screens/game](../../screens/game/handoff.md#rail), Rail: Offers tab
  badge).
- **No switch.** The shown tab stays the player's choice; the Offers
  tab is never switched to by an arrival.
- **No motion.** Nothing pulses, flashes or slides: the drop line, the
  notice and the badge appear at once.
- **Re-read.** The notice triggers a re-read of the state and the
  listing, so the new card and its answers appear in the Offers tab,
  shown or not, for the player and for a watcher alike.
- **Several at once.** Two offers opening in one tick give one drop
  line, one notice each, and a badge of "◇ 2".

## Answering

- **Read.** The player opens the Offers tab (by the tab, or by "Read
  the offer") and reads the card: offer, requirements, effects in the
  server's words, deadline and time left.
- **Ask.** Accept or Decline opens the card's inline confirmation
  ([screens/offers](../../screens/offers/handoff.md#open-offers), Open
  Offers: Answer confirmation); nothing is sent yet.
- **Keep deciding.** "Keep deciding" or Escape restores the buttons;
  nothing is sent.
- **Send.** The confirmation's Accept or Decline sends the answer,
  once; busy until the state shows the offer answered or a refusal
  arrives.
- **Accepted answer.** The state and the listing are re-read; the card
  moves to Answered offers with "● ACCEPTED" or "– DECLINED"; the
  `offer_accepted` or `offer_declined` notice enters the strip; the
  badge counts one fewer. An accepted offer's effects then show where
  they belong, unmarked: an account in the Customers tab, a new
  objective at the end of the rail's list, an unlocked action or size in
  the Box tab ([screens/box-details](../../screens/box-details/handoff.md)),
  a segment on the map.
- **Refused answer.** Its words under the card's buttons, per
  [flows/connection](../connection/handoff.md#refusals-in-words)
  (Refusals in Words: action_unavailable; already_pending); the state
  and the listing are re-read; nothing is resent.
- **Speed.** Answering never changes the speed.

## Lapsing

- **At the deadline.** Unanswered at its deadline, the offer lapses:
  the server closes it and sends `offer_lapsed` (`△ WARNING`). The
  state and the listing are re-read; the card moves to Answered offers
  with "△ LAPSED"; the badge counts one fewer.
- **Deadline reached.** Between the clock passing the deadline and the
  re-read, the card's time left reads "deadline reached"
  ([screens/offers](../../screens/offers/handoff.md#time-left), Time
  Left: Deadline reached), and its buttons stay as the listing gives
  them.
- **While confirming.** An offer that lapses while its confirmation is
  open: the confirmation closes with the card, nothing is sent.
- **Answer against the deadline.** An answer sent as the offer lapses
  is refused `action_unavailable`; the card follows the state into the
  answered list, the refusal's words with it.
- **No speed change.** A lapse does not touch the speed.

## Returning to a Game

- **Offers first.** A game entered with an offer open (resumed,
  joined or watched) shows the Offers tab first; a reload restores the
  tab shown before it, as every reload does
  ([screens/game](../../screens/game/handoff.md#tab-switching), Tab
  Switching: Initial tab), the soonest deadline at the top.
- **No replay.** The drop line is not replayed; the reason line is the
  entry's own ("Game resumed at x1.",
  [flows/control-speed](../control-speed/handoff.md#reason-lines),
  Reason Lines).
- **Time left from now.** The time left is computed from the clock the
  screen opens on: the student sees at once what is left.
- **Nothing lapses away.** Leaving is the stop: a game with no player
  does not run, so an offer's deadline does not pass while the player
  is away. One that lapsed during the last session is in Answered
  offers.

## Routing Rules

- **Read the offer.** Shows the Offers tab on that offer
  ([screens/offers](../../screens/offers/handoff.md#opening-the-tab),
  Opening the Tab: Open on an offer).
- **Offers tab chosen.** Shows the Offers tab at its top.
- **Entering with an offer open.** The initial tab is Offers.
- **Accept or Decline.** Opens the inline confirmation; sends nothing.
- **Keep deciding or Escape.** Closes the confirmation; sends nothing.
- **Confirmed.** Sends `accept_offer` or `decline_offer` for the offer.
- **Answer accepted.** Re-read the state and the listing; the card
  moves when the state shows it answered; focus to its Details toggle.
- **Answer refused.** Words under the buttons; re-read the state and
  the listing; focus to the words.
- **Refusal not_joined.** The screen re-reads the state and shows Game
  left ([flows/connection](../connection/handoff.md#game-left), Game
  Left).
- **Refusal game_ended.** [flows/game-end](../game-end/handoff.md): the
  result replaces the screen.
- **Offer notice.** On `offer_received`, `offer_accepted`,
  `offer_declined` or `offer_lapsed`: re-read the state and the
  listing; switch no tab.
- **Watching, Waiting for its player, Ended or Game left.** No answer
  buttons and no confirmation; the cards and "Read the offer" work.
- **Reconnecting or server unreachable.** Accept, Decline and the
  confirmation's buttons are `aria-disabled` with "Reconnecting…";
  reading works on the last data.
- **Game ends.** An open confirmation closes without sending.
