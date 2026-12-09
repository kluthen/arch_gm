# Act on a box: handoff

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
  rules["alert-rules: Alerts tab, new-rule form prefilled"]

  none -->|"click a box, or Enter / Space on a focused box"| sel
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
  sel -->|"New rule on this box"| rules
```

## Selecting a Box

- **By pointer.** A click on a box on the map selects it.
- **By keyboard.** Enter or Space on the focused box selects it; how
  focus moves between boxes is the map's ([screens/game](../../screens/game/handoff.md)).
- **What selecting does.** At once and without motion: the box gets
  `data-selected` on the map, its hosting row in the Costs tab gets
  `data-selected`, its share-bar segment is marked, and the rail switches
  to the Box tab showing it. Focus stays on the map box.
- **Another box.** Selecting a different box replaces the selection; any
  refusal shown for the previous box is cleared.
- **On entry.** No box is selected when the game screen opens, resumed
  games included.
- **In every mode.** Selecting works in Watching, Ended and Game left, and
  while reconnecting: it is a read.

## Reading the Box

- **Details.** The Box tab shows the header, the gauges, the actions, the
  alert rules on the box, its size, price and share, and its history
  ([screens/box-details](../../screens/box-details/handoff.md), Layout
  Tree).
- **History.** The CPU and memory charts open at 24 h and follow the game
  ([screens/box-details](../../screens/box-details/handoff.md#history-chart),
  History Chart).
- **Rules on the box.** "Alert rules on this box" opens the Alerts tab;
  "New rule on this box" opens its new-rule form with the observable set
  to this box's CPU.

## Restarting

- **Send.** The restart button sends the action at once; no
  confirmation. The button is busy until the answer.
- **Accepted.** The panel re-reads the state and the listing; the
  progress line and bar appear in the Box tab and on the map box, and
  focus moves to the progress line.
- **Refused.** See [Refusals](#refusals).

## Resizing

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
- **Alert while reviewing.** An alert that fires while the dialog is open
  appears in the dialog's alert slot with its Acknowledge (and no
  "Rules": the slot cannot switch the tab behind the modal); the dialog
  stays open.

## Progress and Completion

- **Started.** The server's `action` stream message and the
  `action_started` notice (in the notices strip, `○ INFO`, the server's
  words) mark the start. The progress comes from the `action` message's
  action in progress (`kind`, `started_tick`, `done_tick`, `size`), or
  from the state's when the state is read first; the notice carries no
  such fields. The UI re-reads the listing on either, and for a resize
  the state too, so the box's price and the costs show the new size
  from the tick the resize applies, for a watcher as for the player.
- **In progress.** "Restarting · up at 10:42:30 UTC" (or "Resizing to
  vm-2 · up at 10:44:00 UTC") in the Box tab, and the action's word
  alone, "Restarting" (or "Resizing to vm-2"), on the map box
  (`data-busy`), each with the progress bar. The listing omits the box's actions meanwhile, and
  the Box tab says "Actions return when the box is up." The gauges show
  what the frames carry, normally "no data" while the box is down.
- **Completed.** The `action_completed` notice (`○ INFO`) arrives; the
  progress line and bar leave the map box and the Box tab at once; the UI
  re-reads the state (size, price and costs) and the listing; the
  actions return as listed. Gauges show
  values again from the first minute with a sample.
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

- **Box clicked or activated.** No box selected, or another selected:
  select it and open the Box tab.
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
- **Action started or completed.** On the `action` message, show the
  progress from its fields; on it or the `action_started` notice,
  re-read the listing (and the state, for a resize); on the
  `action_completed` notice, remove the progress and re-read the state
  and the listing.
- **Game ends.** Close the dialog without sending; the game screen's
  Ended mode removes every action.
- **Watching, Ended or Game left.** No actions, no dialog, no "New rule
  on this box"; selection and reading work.
- **Reconnecting or server unreachable.** Every control that changes the
  game is `aria-disabled` with "Reconnecting…"; selection and reading
  work on the last data.
- **New rule on this box.** Open the Alerts tab's new-rule form with the
  observable set to this box's CPU (`<box>.cpu`).
