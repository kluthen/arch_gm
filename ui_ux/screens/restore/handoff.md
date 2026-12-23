# Restore: handoff

> **Changes since v0.5**
> - *Changed:* the dialog's alert slot holds critical alerts only ([Layout Tree](#layout-tree))
> - *Removed:* nothing

The restore dialog: the modal opened by "Restore…" in the Box tab's
backups part ([screens/box-details](../box-details/handoff.md#backups)).
One form, not steps: what to restore, from which copy (or a point in
time), in which mode, into which box, then what that will do in one
sentence, then the send. Into this box it is a recovery; into another
box, a restore test. On a box down for a lost array or encrypted, it
brings the box back by its image or a reinstall. The steps around it
are [flows/protect-and-restore](../../flows/protect-and-restore/handoff.md);
why it is shaped this way: [intent.md](intent.md).

Every visual value is a token or class of
[ui_common.css](../../ui_common.css) (4.15's dialog, 4.45, 4.10, 4.4);
every string is given verbatim and goes into the message file. Example
data: the box "Main database" (`db`, a database in the cloud) holding
"Orders" (`data.orders`); the policies `orders-nightly` (to "Backups",
then the removable disks of "Office server" on "The office", carried
to "Home") and `db-image`; the spare database "Replica database"
(`db-2`); the clock Mon 2027-02-08 10:42:00 UTC.

## Layout Tree

```
restore                     (.dialog .restore-dialog, modal, showModal; aria-labelledby its head)
├─ .dialog-alert-slot       (critical alerts firing, unacknowledged; empty: hidden; v0.6 changed)
├─ .dialog-head             "Restore Main database"
├─ .dialog-body             (form; scrolls, the head and the foot do not)
│  ├─ fs-what               (fieldset .restore-fieldset: .choice radios, or p when one)
│  ├─ fs-copy               (fieldset .restore-fieldset: ul.copy-pick of two-line label.copy-row;
│  │                         then, for a continuous policy, the point-in-time .choice and its fields;
│  │                         absent for a reinstall)
│  ├─ fs-mode               (fieldset .restore-fieldset: .choice radios, or p when one; absent for a
│  │                         test, an image or a reinstall)
│  ├─ fs-into               (fieldset .restore-fieldset: .choice radios, or p when one)
│  ├─ consequence           (p .restore-consequence, aria-live="polite")
│  └─ restore-error         (.field-error; only for a refusal that names no fieldset)
└─ .dialog-foot             Cancel (.btn) · Restore (.btn-danger) | Start test (.btn-primary) | Reinstall (.btn-danger)
```

- **One form.** Every choice shows at once, in the order a sentence
  about a restore takes; changing one updates the others' offers and
  the consequence in place. No step, no Next.
- **Absent, not disabled.** A fieldset with nothing to choose is
  absent; one with a single choice shows it as text (`p`), not as a
  lone radio.

## Components and Content

- **Data sources.** The listing's `restore` entry on this box gives
  what the dialog may offer, as its parameters' choices: the copies of
  each what on the box (point in time, size, destination, locked
  until, proved, failed test or untested, on a carried disk and its
  site), each continuous policy's restorable window, the modes that
  apply (partial only for a data with a lost share the player was told
  of; a silent corruption offers none), the boxes that can take a test
  (same kind, up, with room, not the source), and, on a box down for a
  lost array or encryption, an image restore (when a usable-looking
  image copy exists) and the reinstall. The backup reports in the
  state add a proved copy's measured restore time. The dialog shows
  nothing more than those two give.
- **Title.** `.dialog-head`: "Restore Main database"; on a box down for
  a lost array or encrypted, "Bring Main database back".
- **What.** `fieldset.restore-fieldset`, legend "What": one `.choice`
  radio per what the offer lists, "Orders (data.orders)", "Main
  database's image" (an image only for a test, on a box that is up).
  The first is chosen by default. A single what: `p` "Orders
  (data.orders)" in place of the radios.
  - **Bringing a box back.** On a box down for a lost array or
    encrypted, the legend is "Bring it back by" and the one choice the
    offer gives is text: "Its image" (then its copies under Copy), or
    "Reinstall (no image: takes about 4 h)" (the box's reinstall time
    as the offer gives it) when no usable image is left. No data
    restore is offered there: the box must be up first.
- **Copy.** `fieldset.restore-fieldset`, legend "Copy", then
  `ul.copy-pick`, newest first, one `li` per copy of the chosen what,
  each a two-line `label.copy-row` (no table, no columns): it fits
  `--dialog-w` with no sideways scroll at any range.
  - **Copy row.** A radio (`name="copy"`), then two lines. The whole
    row is the label, so the whole row is the hit area. The radio's
    `aria-labelledby` is its point in time, its `aria-describedby` the
    rest of the row by id: the kind, the state chip, a disabled row's
    reason, and line two's facts, so the state is heard with the copy.
  - **Line one.** `span.copy-when`: the point in time, a Short time
    ([screens/game](../game/handoff.md#formats), Formats: Short time),
    "02:00:00 UTC" ("Sun 02-07 02:00:00 UTC" on another game day),
    then `span.ink-2` "incremental · orders-nightly", then the copy's
    state chip (Copy state).
  - **Line two.** `span.copy-facts`, in ink-2, its parts joined by
    " · ", none breaking inside: the size as sent, "1.2 GB"; where,
    "Backups" or "Removable disk r1 · at Home (offline)"; the lock,
    "locked until Mon 03-08 02:00:00 UTC" or "not locked". It reads
    "1.2 GB · Backups · not locked".
  - **Copy state.** The Box tab's chips
    ([screens/box-details](../box-details/handoff.md#backups): State
    cell): "● PROVED" `.chip-ok` with `span.stat-sub` "restores in 1 h
    50 min", "○ UNTESTED" `.chip-neutral`, "◆ FAILED TEST"
    `.chip-crit`. A copy the offer does not list, a failed test among
    them, is a row with its radio `disabled`, its reason after its chip:
    "a test found it unusable", "its chain is incomplete", or the
    server's words. A disabled row is all in the disabled ink, its
    chip and spans included.
  - **Default copy.** The newest copy the offer lists.
  - **Point in time.** For a what a continuous policy protects, after
    the list: a `.choice` radio in the same group, "A point in time",
    and, when chosen, a `.cluster` of `.field` "Date (UTC)" (`.input
    type="date"`) and `.field` "Time (UTC)" (`.input type="time"`, to
    the minute), as the run-until popover's
    ([flows/control-speed](../../flows/control-speed/handoff.md)),
    their min and max the restorable window; `.field-hint` "Restorable
    window: from Mon 02-01 02:00:00 UTC to 10:41:00 UTC" ("restorable
    window" a `.term`). A time outside it: the browser's validity,
    `aria-invalid` and `.field-error` "Choose a time in the restorable
    window."
  - **No copy.** When the chosen what has no copy: `p` "No copy of
    Orders to restore yet." in place of the list. Mode and the
    consequence are absent, and so is the foot's send button: Cancel
    alone.
- **Mode.** `fieldset.restore-fieldset`, legend "Mode", the modes the
  offer lists for the chosen copy, as `.choice` radios:
  - "Full: everything back as at the copy" (default);
  - "Partial: only the share of Orders that was lost" (only when the
    offer lists it: a loss the player was told of);
  - "Point in time: everything back as at the chosen time" (the only
    mode, shown as text, when "A point in time" is chosen).

  Absent for a test, an image and a reinstall: they restore the whole
  copy.
- **Into.** `fieldset.restore-fieldset`, legend "Into": `.choice`
  radios, "Main database (a recovery)" (default), then each box the
  offer lists for a test, "Replica database (a test: changes nothing in
  play)". Choosing a test box hides Mode. Bringing a box back: `p`
  "Main database" alone.
- **Consequence.** `p.restore-consequence`, composed from the choices,
  updated in place (`aria-live="polite"`), its sentences in this order:
  - **Recovery.** Full: "Main database will be restoring: it serves
    nothing until the restore ends. What was written after
    02:00:00 UTC is lost." Point in time: the same with the chosen
    time. Partial: "Main database keeps serving. The lost share of
    Orders comes back as at the copy when the restore ends."
  - **Test.** "Replica database keeps serving its own data. A test
    changes nothing in play: it tells whether this copy is usable and
    how long a restore takes." An image test: "Replica database will be
    restoring during the test, then comes back as it was."
  - **Image.** "Main database will be restoring from its image, then
    boots. A database brought back by its image is empty: restore its
    data after." (a server: "…then boots and serves as installed.")
  - **Reinstall.** "Main database is reinstalled, then boots: about 4
    h. A reinstalled database is empty: restore its data after."
  - **Untested copy.** Added for an untested copy: "An untested copy
    takes 50% longer to restore." For a proved one: "A test restored
    this copy in 1 h 50 min." A point in time takes the sentence of
    the full copy it starts from.
  - **Carried disk.** Added for a copy on a carried disk: "The courier
    first brings the disk back from Home to The office; the trip is
    billed."
- **Cancel.** `.btn` "Cancel": closes, sends nothing.
- **Send button.** One `.btn` in the foot after Cancel, its words and
  weight by the choice: into this box, `.btn-danger` "Restore" (a
  recovery loses what was written since); into another box,
  `.btn-primary` "Start test"; a reinstall, `.btn-danger` "Reinstall".
  Its accessible description is the consequence. Absent while the
  chosen what has no copy (No copy).
- **Sending.** `POST /v1/games/{id}/actions` `{kind: "restore", target:
  "db", params: {what: "data.orders", copy: "<copy id>", mode: "full",
  into: "db"}}`; a point in time, `{…, at: "<instant>", mode:
  "point_in_time"}`; a reinstall, `{what: "image.db", source:
  "reinstall"}` (the parameters' names are the build's). The button is `aria-busy`
  until the answer; Cancel stays usable (closing does not withdraw a
  request already sent).
- **Accepted.** The dialog closes; the Box tab re-reads the state and
  the listing; the progress line shows the restore on its box
  ([screens/box-details](../box-details/handoff.md#backups): Restore
  progress line).
- **Refused.** The dialog stays open as it was. The refusal's words go
  under the fieldset its `path` names (`copy`, `at`, `mode`, `into`),
  else (`path` `box`) in `restore-error` above the foot, worded per
  [flows/connection](../../flows/connection/handoff.md#refusals-in-words)
  (invalid_params: On an action's settings; an unknown code, the
  server's message). The codes and their words:
  - **Box down.** `box_down`: "Main database is down, so it cannot
    take a restore of its data now. Restore once it is up." (A box
    down for a lost array or encryption is offered its image or a
    reinstall instead, so this refusal names no remedy it cannot
    offer.)
  - **No room.** `no_room`: with `path` `into`, under Into, "Replica
    database has no room for this copy. Choose another box."; with
    `path` `box`, in `restore-error`, "Main database has no room for
    this copy." (no remedy named: none is sure to exist).
  - **Already running.** `restore_running`: "A restore or a test
    already runs on Main database. Wait for it to end."
  - **Own work.** `hardware_work`: "A rebuild or a reinstall runs on
    Main database. Restore once it ends."
- **Alert slot.** `.dialog-alert-slot`, as the resize confirmation's
  ([screens/box-details](../box-details/handoff.md#resize-confirmation):
  Alert slot).
- **Listing re-read while open.** The dialog keeps the choices it
  opened with; the server refuses what is no longer possible, in
  words.

## Focus and Keyboard

- **On open.** Focus on the What fieldset's checked radio; with What as
  text, on the checked copy row's radio. Focus stays in the dialog.
- **Tab order.** The alert slot's Acknowledge buttons, What, the copy
  list's radio group (one tab stop: Up and Down move and check, as
  native radios), the point-in-time fields when shown, Mode, Into,
  Cancel, the send button.
- **Choice changes.** Focus stays on the radio the player moved; a
  fieldset that appears takes no focus.
- **Escape.** Closes a date or time picker first; otherwise the dialog,
  as Cancel.
- **Refused.** Focus moves to the refusal's words (`tabindex="-1"`).
- **On close.** Focus returns as
  [screens/box-details](../box-details/handoff.md#focus-and-keyboard)
  (Restore dialog closes) says.

## Responsive Behavior

- **Compact.** `--dialog-w` stays; the copy rows keep their two lines,
  a line wrapping between its parts, never sideways; the date and
  time fields wrap under each other.
- **Standard.** As designed.
- **Wide.** As standard.
- **Short.** The body scrolls between the head and the foot; the
  consequence and the send button stay reachable, the foot always in
  view.
- **Projection mode.** Tokens only; the copy rows wrap between their
  parts as at compact, never sideways.

## States

- **Loading.** None of its own: the dialog opens on the listing and the
  reports the Box tab holds. Without the listing's `restore` entry,
  Restore… is absent and the dialog cannot open.
- **Empty.** A what with no copy ([Components and
  Content](#components-and-content): No copy).
- **Refused.** [Components and Content](#components-and-content):
  Refused.
- **Not monitored.** Whether an untested copy is usable is never shown:
  "○ UNTESTED" says only that no test has run.
- **Reconnecting.** The send button and the alert slot's Acknowledge
  are `aria-disabled`, described by a `.field-hint` "Reconnecting…" in
  the foot; the choices stay usable.
- **Server unreachable.** As Reconnecting.
- **Game ends while open.** The dialog closes without sending; the game
  screen's Ended mode takes over.
- **Watching.** No dialog: Restore… is absent. One open when the mode
  begins (Game left, Ended) closes without sending.
