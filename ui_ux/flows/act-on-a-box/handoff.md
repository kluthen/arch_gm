# Act on a box: handoff

> **Changes since v0.5**
> - *Changed:* the Box tab shows pinned graphs, and its alert links open the window ([Flow](#flow); [Reading the Box](#reading-the-box): Details; History; Rules on the box; [Routing Rules](#routing-rules): Set an alert)
> - *Changed:* only a critical alert enters the resize dialog ([Resizing](#resizing): Alert while reviewing), and the pinned graphs show the action ([Progress and Completion](#progress-and-completion): In progress)
> - *Changed:* words that follow from the above ([Routing Rules](#routing-rules): Watching, Ended or Game left)
> - *Removed:* the tab's [CPU and memory charts](../../versions/v0.5/flows/act-on-a-box/handoff.md#reading-the-box)

Select a box, read it, restart or resize it, follow the action to its
end, deselect. Screens: [screens/game](../../screens/game/handoff.md)
(the map, the rail's tabs, the notices strip) and
[screens/box-details](../../screens/box-details/handoff.md) (the Box tab
and the resize confirmation). Reasoning: [intent.md](intent.md).

## Flow

```mermaid
flowchart TD
  none["game: no box selected<br/>(on entry)"]
  sel["box-details: box selected<br/>(Box tab open; box marked on map and in Costs)"]
  restart["POST actions: restart"]
  dialog["box-details: resize confirmation (modal)"]
  resize["POST actions: resize"]
  progress["Action in progress<br/>(map box: 'Restarting'; box-details: 'Restarting · up at …')"]
  refused["Refused: words under the action"]
  rules["observability: this box, alert form open (v0.6 changed)"]

  site["site: site selected<br/>(first tab 'Site'; see flows/repair-hardware)"]
  failed["action_failed notice: 'Could not reach …' (a site box from afar)"]
  none -->|"click a box, or Enter / Space on a focused box"| sel
  sel -->|"site head activated"| site
  site -->|"click a box"| sel
  progress -->|"restart from afar fails"| failed
  failed -->|"state and listing re-read"| sel
  sel -->|"click another box"| sel
  sel -->|"Deselect, Escape, or click the same box"| none
  sel -->|"Restart (one click)"| restart
  sel -->|"Review resize…"| dialog
  dialog -->|"Cancel or Escape"| sel
  dialog -->|"Resize"| resize
  restart -->|accepted| progress
  resize -->|accepted| progress
  restart -->|refused| refused
  resize -->|refused| refused
  refused -->|"listing re-read"| sel
  progress -->|"action_completed notice"| sel
  sel -->|"Set an alert"| rules
```

## Selecting a Box

- **By pointer.** A click on a box on the map selects it.
- **By keyboard.** Enter or Space on the focused box selects it; how
  focus moves between boxes is the map's ([screens/game](../../screens/game/handoff.md)).
- **What selecting does.** At once and without
  motion: the box gets `data-selected` on the map, its hosting row in
  the Costs tab gets `data-selected`, its share-bar segment is marked,
  and the rail shows its first tab, labelled "Box", showing it
  ([screens/game](../../screens/game/handoff.md#tab-switching), Tab
  Switching). Focus stays on the map box.
- **Another box.** Selecting a different box
  replaces the selection, a box's or a site's; any refusal shown for
  the previous box is cleared.
- **A site instead.** The selection holds a box or a
  site, one at a time. A click, Enter or Space on a site frame's head
  (`.map-site-hit`) selects the site: the box loses its marks, and the
  first tab, labelled "Site", shows the site
  ([screens/site](../../screens/site/handoff.md)). What follows is
  [flows/repair-hardware](../repair-hardware/handoff.md); deselecting a
  site works as deselecting a box.
- **On entry.** No box is selected when the game screen opens, resumed
  games included.
- **In every mode.** Selecting works in Watching, Ended and Game left, and
  while reconnecting: it is a read.

## Reading the Box

- **[v0.6 changed]** **Details.** The Box tab shows the header, the pinned graphs, the actions, the
  alert rules on the box, its size, price and share
  ([screens/box-details](../../screens/box-details/handoff.md), Layout
  Tree).
- **[v0.6 changed]** **History.** The pinned graphs open at 24 h and follow the game;
  each one's name opens its full graph in the observability window
  ([flows/watch-and-pin](../watch-and-pin/handoff.md)).
- **[v0.6 changed]** **Rules on the box.** "Alert rules on this box" and
  "Set an alert" open the window on this box.

## Restarting

- **Send.** The restart button sends the action at once; no
  confirmation. The button is busy until the answer.
- **Accepted.** The panel re-reads the state and the listing; the
  progress line and bar appear in the Box tab and on the map box, and
  focus moves to the progress line.
- **Refused.** See [Refusals](#refusals).
- **Could not reach.** On a site box, a restart sent
  while the player is not on its site is accepted, and may then end
  with the `action_failed` notice (`△ WARNING`): "Could not reach App
  server." ([screens/game](../../screens/game/handoff.md#notice-wording),
  Notice Wording: action_failed), whatever the reason (the box
  unreachable, unpowered, without a working power supply, or its array
  lost). Nothing on screen says which. The progress, if shown, leaves;
  the state and the listing are re-read; the box stays as it was. On
  its site, the player restarts it by hand: a box down for a failed
  part boots and goes back down. A rebuild sent from afar fails the
  same way when the box cannot be reached or has no power
  ([flows/repair-hardware](../repair-hardware/handoff.md#rebuilding),
  Rebuilding: From afar).

## Resizing

- **Not for a site box.** Resize is never offered for a
  site box: the listing has no `resize` for it, so the "New size"
  select and "Review resize…" are absent.

- **Choose.** The player chooses a size in the "New size" select (the
  listing's sizes for this box; the first chosen by default).
- **Review.** "Review resize…" opens the resize confirmation: both sizes
  side by side, the downtime and billing sentence, Cancel focused.
- **Cancel.** Cancel or Escape closes the dialog; nothing is sent; focus
  returns to "Review resize…".
- **Send.** "Resize" sends the action; busy until the answer.
- **Accepted.** The dialog closes; the panel re-reads the state, the
  listing and the costs block; the progress line reads "Resizing to vm-2
  · up at 10:44:00 UTC"; the box's price, share and the Costs tab show the
  new size's figures as soon as the state carries them (billed at the new
  size from now).
- **[v0.6 changed]** **Alert while reviewing.** A critical alert that
  fires while the dialog is open appears in the dialog's alert slot with
  its Acknowledge (and no "Graph": the slot cannot switch the view behind
  the modal); the dialog stays open. A warning waits in the strip.

## Progress and Completion

- **Started.** The server's `action` stream message and the
  `action_started` notice (in the notices strip, `○ INFO`, the server's
  words) mark the start. The progress comes from the `action` message's
  action in progress (`kind`, `started_tick`, `done_tick`, `size`), or
  from the state's when the state is read first; the notice carries no
  such fields. The UI re-reads the listing on either, and for a resize
  the state too, so the box's price and the costs show the new size
  from the tick the resize applies, for a watcher as for the player.
- **[v0.6 changed]** **In progress.** "Restarting · up at 10:42:30 UTC" (or "Resizing to
  vm-2 · up at 10:44:00 UTC") in the Box tab, and the action's word
  alone, "Restarting" (or "Resizing to vm-2"), on the map box
  (`data-busy`), each with the progress bar. The listing omits the box's actions meanwhile, and
  the Box tab says "Actions return when the box is up." The pinned graphs show
  what the frames carry, normally "stopped" while the box is down.
- **Completed.** The `action_completed` notice (`○ INFO`) arrives; the
  progress line and bar leave the map box and the Box tab at once; the UI
  re-reads the state (size, price and costs) and the listing; the
  actions return as listed. Gauges show
  values again from the first minute with a sample.
- **Hardware work.** On a site box the state's `action`
  also takes the kinds `rebuild`, `reinstall` and `boot`, each with its
  `up_at`: the map box reads "○ Rebuilding · ends 18:20", "○
  Reinstalling · ends 22:40" or "Booting", and the Box tab as
  [screens/box-details](../../screens/box-details/handoff.md#components-and-content)
  says (Components and Content: Progress line; Hardware). The player's
  own rebuild and reinstall, and the boot after the player's swap,
  always show; a boot the player did not start (power returning) shows
  only where the site's state is known. A rebuild leaves the box
  serving; the listing says what can be done meanwhile. Each leaves when
  a re-read state no longer carries it (on its notice,
  `rebuild_finished`, `rebuild_failed` or `reinstall_finished`, or when
  the frame's `hardware_rev` moves, which it does whenever a shown
  action starts or ends, so a boot needs no notice); their steps are
  [flows/repair-hardware](../repair-hardware/handoff.md#rebuilding)'s
  (Rebuilding).
- **Unselected box.** An action in progress shows on its map box whether
  or not the box is selected; selecting it later shows the progress in
  the Box tab.
- **Speed.** Nothing here changes the speed; an action runs at whatever
  speed the game runs.

## Refusals

- **Where.** The refusal's words show under the control that sent it, in
  `.field-error`, worded per
  [flows/connection](../connection/handoff.md#refusals-in-words)
  (Refusals in Words); an unknown code shows the server's message.
- **Then.** The UI re-reads the listing, so an action the server no
  longer offers disappears; it never resends. Its words then stay under
  the Box tab's actions head, and focus, if it was on the control that
  left, moves to them (`screens/box-details`, Action refusal: Control
  gone).
- **Codes this flow meets.** `action_unavailable`, `already_pending`,
  `invalid_params`, `not_joined`, `game_ended`.
- **Game ended.** On `game_ended`, the game screen also switches to its
  Ended mode, which removes the actions.

## Deselecting

- **How.** "Deselect" in the Box tab's header, Escape (when no select,
  tip or dialog is open), or a click on the selected box.
- **What it does.** The map box, the cost row and the share-bar segment
  lose their mark at once; the Box tab shows "No box selected." and stays
  the open tab.
- **Focus.** After "Deselect", focus moves to the map box that was
  selected; after Escape or a click, it stays where it was.

## Routing Rules

- **Box clicked or activated.** Nothing selected,
  another box or a site selected: select it and show the first tab,
  labelled "Box".
- **Site head activated.** Select the site; the first
  tab reads "Site"; see [flows/repair-hardware](../repair-hardware/handoff.md#routing-rules)
  (Routing Rules).
- **Selected box clicked again.** Deselect; the Box tab stays open.
- **Escape.** Closes the innermost open thing first (select, term tip,
  dialog); with none open and a box selected, deselects.
- **Restart pressed.** Send `restart` for the box; no dialog.
- **Review resize pressed.** Open the resize confirmation for the chosen
  size.
- **Resize confirmed.** Send `resize` with the chosen size; close the
  dialog on the answer.
- **Answer accepted.** Re-read the state and the listing; show the
  progress; focus to the progress line.
- **Answer refused.** Show the words under the control; re-read the
  listing; close the dialog if it was open; focus to the control that
  sent it, or to "Review resize…" for a resize; to the words when the
  re-read listing removes that control, and back to the control if a
  later re-read returns it while focus is on the words.
- **Restart could not reach.** On `action_failed` for
  the box, remove any progress and re-read the state and the listing;
  the notice is the outcome, nothing is shown under the button.
- **Action started or completed.** On the `action` message, show the
  progress from its fields; on it or the `action_started` notice,
  re-read the listing (and the state, for a resize); on the
  `action_completed` notice, remove the progress and re-read the state
  and the listing.
- **Game ends.** Close the dialog without sending; the game screen's
  Ended mode removes every action.
- **[v0.6 changed]** **Watching, Ended or Game left.** No actions, no dialog, no "Set an
  alert"; selection and reading work.
- **Reconnecting or server unreachable.** Every control that changes the
  game is `aria-disabled` with "Reconnecting…"; selection and reading
  work on the last data.
- **[v0.6 changed]** **Set an alert.** Open the window on this box, the
  alert form open on its first monitored pinned figure
  ([flows/watch-and-pin](../watch-and-pin/handoff.md#routing-rules)).
