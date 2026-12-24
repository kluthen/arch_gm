# Backup policy: handoff

> **Changes since v0.5**
> - *Changed:* the dialog's alert slot holds critical alerts only ([Layout Tree](#layout-tree); [Components and Content](#components-and-content): Alert slot)
> - *Removed:* nothing

The policy editor: the modal dialog opened by "New policy…" and
"Edit…" in the Box tab's backups part
([screens/box-details](../box-details/handoff.md#backups)). It sets
one backup policy (`set_policy`: create, change, delete) with the
server's estimate of what it will cost and protect beside the data's
service tier, before anything is saved. The steps around it are
[flows/protect-and-restore](../../flows/protect-and-restore/handoff.md);
why it is shaped this way: [intent.md](intent.md).

Every visual value is a token or class of
[ui_common.css](../../ui_common.css) (4.15's dialog, 4.44, 4.9, 4.21);
every string is given verbatim and goes into the message file. Example
data: the box "Main database" (`db`, a database in the cloud, 50 GB
disk at 125 MB/s) holding "Orders" (`data.orders`, RPO target 1 h, RTO
target 4 h); the object storage "Backups" (`backups-1`, cloud); the
site box "Office server" on "The office", with removable disks; the
site "Home" (`home`); the policy `orders-nightly`.

## Layout Tree

```
backup-policy                  (.dialog .dialog-wide, modal, showModal; aria-labelledby its head)
├─ .dialog-alert-slot          (critical alerts firing, unacknowledged; empty: hidden; v0.6 changed)
├─ .dialog-head                "New backup policy for Main database" | "Edit policy orders-nightly"
├─ .dialog-body                (scrolls; the head and the foot do not)
│  ├─ broken-note              (p .policy-broken; edit only, when the policy carries the mark)
│  └─ .policy-editor           (grid: settings | estimate; one column at compact)
│     ├─ policy-settings       (form .policy-settings, novalidate; the fields in this order:)
│     │  ├─ field-name         (.field: .input, or p.data on edit)
│     │  ├─ field-what         (.field: .select with optgroups)
│     │  ├─ field-kind         (.field: .seg-control .view-switch role="radiogroup", or p)
│     │  ├─ field-full-every   (.field: .select; incremental only)
│     │  ├─ field-method       (.field: .seg-control role="radiogroup"; a database's data only)
│     │  ├─ field-when         (.cluster of two .field: Every .select, At .input type="time"; not for continuous)
│     │  ├─ field-destinations (fieldset .field: legend, ol.dest-list, Add a destination, hint)
│     │  ├─ field-retention    (.field: .input type="number" + .input-suffix "days")
│     │  ├─ field-lock         (.field: .choice checkbox + .input days; an object storage destination only)
│     │  ├─ field-throttle     (.field: .input type="number" + .input-suffix "MB/s")
│     │  ├─ field-testing      (.field: .choice checkbox, then Every .select and Into .select when checked)
│     │  ├─ field-carry        (.field: .select; a removable destination only)
│     │  └─ delete             (edit only: .btn .btn-danger .btn-sm, or its .inline-confirm)
│     └─ policy-estimate       (aside .policy-estimate, aria-labelledby its h3; see Estimate)
│        ├─ h3.block-head      "Estimate" + .estimate
│        ├─ tier checks        (.stack: two p.tier-check, or "No tier set for this data")
│        ├─ estimate lines     (dl.facts.data; dd each ending in .estimate)
│        └─ estimate-status    (p.estimate-status, aria-live="polite")
└─ .dialog-foot                (wraps; see Foot rows)
   ├─ save-error               (.field-error; only for a refusal with no field; a full row)
   ├─ estimate-strip           (.estimate-strip, aria-hidden="true"; see Estimate)
   └─ .cluster                 Cancel (.btn) · Save (.btn-primary)
```

- **Fixed order.** The settings follow the spec's order (what, kind,
  method, when, where, retention, lock, throttle, testing, carrying),
  which is also the order a sentence about a backup takes. A setting
  that cannot apply is absent, never disabled; when it appears it
  takes its place in the order, so nothing else moves sideways.
- **Two columns.** At standard and wide the estimate sits at the
  right, sticky at the body's top, so it stays beside whichever
  setting the player is changing; at compact it follows the settings
  (Responsive Behavior).
- **Foot in view.** The foot never scrolls: the estimate strip and
  Save stay in view at every range, the body scrolling between head
  and foot (`.dialog-wide`, ui_common.css 4.44).
- **Foot rows.** The foot wraps: `save-error`, when shown, takes a
  full row above the strip and the buttons; the strip sits left of
  the buttons on one row, and takes a full row above them at compact
  (Responsive Behavior). Cancel and Save always stay side by side.

## Components and Content

- **Data sources.** The listing's `set_policy` entry holds the policy
  offer, and the editor offers exactly it: no choice, bound or preset
  of the editor's own.
  - **The offer.** `ListedAction.policy`: the whats, in its order,
    each with the kinds, the methods, the destinations and the test
    boxes it may take, and its source disk's rate (`source_mb_s`); the
    sites a removable destination may be carried to; the policy cap
    (`max_policies`) and whether the game holds that many
    (`limit_reached`). The settings offer the chosen what's choices:
    changing What changes them.
  - **The params.** `set_policy`'s params: each number field's `min`,
    `max` and `unit` (Kept for, the lock's days, Read at most);
    `where`'s `max_items`, the most destinations; `presets` on
    `every`, `full_every` and `test_every`, the values their selects
    offer.
  - **The state.** The policy being edited, the boxes' labels, kinds
    and sites, the data's tiers. The estimate is the server's
    ([Estimate](#estimate)).
  - **Prefills.** The design's own figures, not the offer's: Kept for
    14 days, At 02:00, Every 1 day, A full copy every 7 days, the
    test's Every 7 days, the lock's days the retention's. The UI sends
    each one explicitly, as any setting; the server assumes none of
    them. A prefill not among its field's presets takes the first
    preset above it, else the last; one outside a number field's
    bounds takes the nearer bound.
  - **Saved off the presets.** On edit, a saved Every, Full every or
    test Every that is not a preset (a scenario's `every: 5h`) shows
    as it is: one more option in its select, at its place in the
    order, worded as the others ("5 h"), selected. It stays offered
    while the dialog is open, so the player can come back to it, and
    is sent as saved. The server takes any value within the bounds.
- **Title.** `.dialog-head`: new, "New backup policy for Main
  database" (the box it was opened from); edit, "Edit policy
  orders-nightly".
- **Broken note.** On edit, while the policy carries the broken mark
  (the view's policy `broken`): `p.policy-broken` first in the body,
  one sentence whether a test or a restore revealed it: "◆ A copy of
  Orders was found unusable. Its backup is misconfigured: save this
  policy again, even unchanged, and its runs are good from the next
  one. Copies already made stay unusable." (an image: "A copy of Main
  database's image"). It is Save's `aria-describedby`. The mark is on
  every policy of the revealed data or image and goes from all of them
  when any one is saved; a policy of another policy's copies never
  carries it.
- **Name.** New: `.field` "Name", `.input` prefilled with the data's id
  and the kind, "orders-incremental" (an image: "db-image"), following
  What and Kind until the player types in it. `.field-hint` "Letters,
  digits and hyphens. Alert rules and notices use it." Edit: `p.data`
  "orders-nightly" and the hint "A policy's name cannot change."
- **What.** `.field` "What", a `.select` with three `optgroup`s, the
  offer's whats in its order: "Data" ("Orders (data.orders) on Main
  database"), "Box images" ("Main database's image"), "Copies of
  another policy" ("Copies of orders-nightly, held on Backups").
  Preset on new to the opening box's first data, or its image on a
  server. Changing it shows and hides the settings that depend on it.
  `.field-hint` under a copies choice: "A second copy elsewhere: the
  3-2-1 rule's other medium or off-site copy." ("3-2-1 rule" a `.term`).
- **Kind.** `.field` "Kind" (a `.term`, full backup / incremental
  backup): `.seg-control .view-switch`, `role="radiogroup"`, its
  `.seg-option`s `role="radio"` with `aria-checked`: "Full" ·
  "Incremental" · "Continuous", the kinds the offer gives this what.
  Default on new: Incremental for a data, Full otherwise (when not
  offered, the first offered). A what offered only full (an image):
  the control is absent and `p` "Full: an image is always copied
  whole." stands in its place. `.field-hint` for
  continuous: "Ships every write as log segments, closed every minute.
  It needs a full or incremental policy on the same data for its full
  copies." ("log segments" a `.term`).
- **Full every.** Incremental only: `.field` "A full copy every",
  `.select` of `full_every`'s presets, "7 days" by default (Prefills), and
  `.field-hint` "A restore needs the last full copy and every
  incremental after it."
- **Method.** When the offer gives the what methods (a database's
  data): `.field` "Method", a
  radiogroup `.seg-control` "Physical" · "Logical (dump)", Physical by
  default ("physical", "logical" `.term`s in the hint), `.field-hint`
  "Physical copies the disk's files, fast both ways. Logical exports
  the data: cheap to take, slow to restore."
- **When.** Not for continuous: a `.cluster` of `.field` "Every"
  (`.select`: `every`'s presets, "1 h" to "7 days"; "1 day" by
  default) and `.field` "At (UTC)" (`.input type="time"`, to the
  minute; "02:00" by default; Prefills). `.field-hint` under them: "A run that
  would start while the previous one still runs is skipped."
- **Destinations.** `fieldset.field`, legend "Destinations" (a
  `.term`, backup destination), then `ol.dest-list` of 1 to `where`'s
  `max_items` (3) `li.dest-row`, then the hint and the add button:
  - **Destination row.** `span.dest-num` "1", a `.select` labelled
    "Destination 1" (`aria-label`): the offer's destinations for the
    chosen what, each
    worded by kind: "Backups (object storage)", "Replica database
    (database)", "This box (a local copy)", "Removable disks of Office
    server". A destination already chosen in another row is not
    offered again.
  - **Fact words.** `span.dest-facts` after the select, from the boxes'
    sites (the UI compares the destination's site with the source's,
    computing nothing): "off site" (from a site to another site or to
    the cloud, from the cloud to a site), "in the same cloud" (a cloud
    source to a cloud destination: a region's outage reaches both),
    "on the same site", "lost with the box" (this box), and for
    removable disks "offline once carried" when Carry to is set,
    "online in its box" when not. Words, never colour.
  - **Order buttons.** `.dest-buttons`: `.btn .btn-quiet .btn-sm` "Move
    up" (absent on the first row), "Move down" (absent on the last),
    "Remove" (absent while one row remains); accessible names "Move
    up destination 2", "Move down destination 2", "Remove destination
    2": the visible words first, so the name holds them (WCAG 2.5.3,
    label in name). Order matters: the
    first is written from the source, each next is copied from it.
  - **Row alignment.** Every row shares one column layout, the
    buttons' column `--dest-buttons-w` wide whatever buttons the row
    holds, so every row's select has the same width.
  - **Destinations hint.** `.field-hint`: "The first is written from
    the source; each next is copied from the first."
  - **Add a destination.** `.btn .btn-sm` "Add a destination" while
    fewer rows than `max_items`, at its own width at the field's start, never
    stretched across it; it adds a row with the first destination not
    yet chosen. Absent at `max_items`, and absent for continuous.
  - **First destination.** New: one row, preset to the first object
    storage box other than the source (the usual home of copies),
    else the first other destination offered, else this box (a local
    copy).
  - **Continuous, one destination.** A continuous policy ships to one
    destination: while Kind is Continuous only the first row shows,
    the legend reads "Destination", no Remove, no order buttons, and
    the hint is "A continuous policy ships its log to one
    destination." Rows 2 and 3 are hidden, not discarded, and not
    sent: back to Full or Incremental, they show again. The rule is the
    design's wording, not the offer's (the offer gives destinations
    per what, not per kind); the server's refusal of a second target
    is the backstop, worded as any refusal on `where` (Field refusal).
  - **Log kept or dropped.** Edit of a continuous policy only: when
    What or the destination differs from the saved policy's, a
    `.field-hint` under Destinations says "Saved this way, its log
    is dropped: the restorable window starts again from the next full
    copy." ("restorable window" a `.term`). Any other change keeps
    the log and the window.
- **Retention.** `.field` "Kept for" (a `.term`, retention), `.input
  type="number"` with `.input-suffix` "days", `min` and `max` the
  params', "14" by default (Prefills); `.field-hint` "Older copies are deleted,
  a whole chain at once, unless a lock holds them."
- **Object lock.** Only while a destination is object storage:
  `.field` with `.choice` checkbox "Lock the copies on Backups" ("Lock"
  a `.term`, object lock) and, when checked, `.input type="number"`
  with `.input-suffix` "days" (default the retention's value);
  `.field-hint` "A locked copy cannot be deleted before its lock ends:
  not by retention, not by anyone, not by ransomware."
  - **Several object storages.** The lock is one setting of the
    policy, `object_lock`, for every object storage destination at
    once: one checkbox and one days field, the checkbox naming them
    all, joined with ", " and a final " and ": "Lock the copies on
    Backups and Archive".
- **Throttle.** `.field` "Read at most", `.input type="number"` with
  `.input-suffix` "MB/s", empty by default: empty sends no
  `throttle_mb_s`, and the server reads at the source disk's rate. Its
  placeholder is that rate, the chosen what's `source_mb_s` in the
  offer ("125"); `min` and `max` the params'. `.field-hint` "Empty reads at the source
  disk's full rate. Fast holds the disk at its peak; slow lasts
  longer." (the meaning in words, not left to the placeholder). A
  logical method adds "A dump reads at most 100 GB an hour."
- **Testing.** `.field` with `.choice` checkbox "Test the latest copy"
  (a `.term`, restore test); when checked, a `.cluster` of `.field`
  "Every" (`.select`, `test_every`'s presets, "7 days" by default) and
  `.field` "Into" (`.select` of the offer's test boxes for the chosen
  what, "Replica database"); `.field-hint` "A test restores
  into that box and proves the copy, or finds it unusable. It changes
  nothing in play." With no test box in the offer: the checkbox is absent
  and `p.field-hint` "A test needs another box of this kind."
- **Carry to.** Only while a destination is removable disks: `.field`
  "Carry the disks to" (a `.term`, courier), `.select`: "Not carried:
  they stay in their box, online", then each site the offer gives,
  "Home"; `.field-hint` "A courier carries each written disk away;
  there it is offline, safe from ransomware and from the site's loss.
  Each trip is billed."
- **Field refusal.** A refusal naming a setting (`path`
  `where.1`, `retention`, `target`…) shows its words in `.field-error`
  under that field, the field `aria-invalid="true"` and its
  `aria-describedby`, worded per
  [flows/connection](../../flows/connection/handoff.md#refusals-in-words)
  (invalid_params: On an action's settings). Two codes the listing's
  bounds cannot prevent, both with `path` `target` (the policy's name,
  sent as the action's target), so both under Name:
  `policy_exists`, "A policy called {policy} already exists. Choose
  another name."; `too_many_policies`, "This game already has {limit}
  policies, the most it can hold. Delete one to set another." It
  stays until that field changes.
- **Number fields.** A number field empty (Throttle excepted) or
  outside the params' `min` and `max` is marked by the browser's own validity: `aria-invalid`, and
  `.field-error` "Enter a number of days from 1 to 365." ("… MB/s from
  1 to 125."), its figures and unit the params'. No other client-side check: the server checks the rest.
- **Delete.** Edit only, last in the settings: `.btn .btn-danger
  .btn-sm` "Delete policy…". It turns into `.inline-confirm`: "Delete
  policy orders-nightly? Its runs stop. Its copies are kept until their
  retention, and any lock, ends, then deleted." For a continuous
  policy: "Delete policy orders-log? Shipping stops and its log goes
  with it, shipped and waiting: its restorable window ends. The full
  copies of its companion policy stay." Both with `.btn .btn-danger .btn-sm` "Delete" and `.btn
  .btn-sm` "Keep it". Delete sends `{kind: "set_policy", target:
  "orders-nightly", params: {delete: true}}` (the parameter's name is
  the build's), `aria-busy` until the answer; accepted, the dialog
  closes and the Box tab re-reads (Applied); the copies stay in Copies
  and runs until they expire.
- **Cancel.** `.btn` "Cancel": closes and sends nothing; no
  confirmation, even with changes (nothing was saved, and the policy
  as it was still runs).
- **Save.** `.btn-primary` "Save", enabled whenever the settings are
  valid, with nothing changed too: re-saving is the fix of a revealed
  broken backup. It sends `POST /v1/games/{id}/actions` `{kind:
  "set_policy", target: "<name>", params: {what, kind, full_every,
  method, every, at, where, retention, object_lock, throttle_mb_s,
  test_every, test_into, carry_to}}` (the settings present; names as
  the spec's policy). New adds `create: true` to the params, so a name
  that already has a policy is refused `policy_exists` (Field
  refusal) rather than replacing it; Edit sends no `create`.
  `aria-busy` until the answer; Cancel stays
  usable. Accepted: the dialog closes, the Box tab re-reads (Applied)
  and `backups-status` says "Policy orders-nightly saved."
- **Applied.** A saved or deleted policy is an action the game applies
  at its next tick, and the answer is stamped with the tick it was
  sent at ([flows/connection](../../flows/connection/handoff.md#connecting):
  Apply). Accepted, the state and the listing are re-read at once,
  then again once a frame arrives with a later tick than the
  answer's: the second read is the one that shows the new row, or
  no row after a delete.
- **[v0.6 changed]** **Alert slot.** `.dialog-alert-slot`, as the resize
  confirmation's
  ([screens/box-details](../box-details/handoff.md#resize-confirmation):
  Alert slot): critical alerts only, each with its Acknowledge, no
  "Graph", "+n more critical" as plain text.

## Estimate

What the policy will cost and protect, as the server projects it from
what the player can see. The UI computes none of it.

- **Request.** After any setting changes and the settings have rested
  for `--estimate-delay`, the UI sends the draft, the same params as
  Save (`create` included on New; it changes nothing there), to `POST /v1/games/{id}/policies/estimate` (read-only: no game
  time moves, nothing is saved; it answers the lines below). A newer
  draft supersedes an answer still awaited: only the
  latest draft's answer is shown. On opening, the draft as preset is
  sent at once.
- **Estimating.** While an answer is awaited, `.policy-estimate`
  `data-pending="true"`: the last lines stay, in ink-3, the tier
  verdicts in ink-3 and regular weight too (a stale verdict never
  looks current), and
  `estimate-status` says "Estimating…" (after
  `--skeleton-label-after`, so a fast answer does not flash it). On
  opening, before any answer: the lines' `.skeleton` rows.
- **Not estimated.** While a field is invalid or refused: no request;
  the lines go and `estimate-status` says "Fix the settings marked to
  see the estimate."
  - **Estimate refused.** The request refused `invalid_params` marks
    the field its `path` names, as a Field refusal does, and Not
    estimated applies until that field changes.
- **Estimate error.** A failed request: a `.load-error` in place of the
  lines, "Could not estimate this policy." and `.btn .btn-sm` "Try
  again", which sends the current draft. Save stays usable: the
  estimate informs, it does not gate.
  - **Targets kept.** For a data with targets, the two `p.tier-check`
    stay above the error, showing the targets alone, "RPO target 1 h"
    and "RTO target 4 h", no attribute and no verdict.
- **Lines.** `dl.facts.data`, each `dd` the server's figure then
  `.estimate` (ui_common.css 4.21, "≈ estimate"), then, for a
  destination over its free space, its mark (Over the free space), in
  this order:
  - "Space on Backups" "14.2 GB · no limit"; on a NAS or a disk, "of
    1.8 TB free"; one line per destination;
  - "Storage" "$0.33 a month" ("none: owned disks" on a site); with
    several destinations, one line each, "Storage on Backups";
  - "Egress" "$0.18 per run" ("none" when nothing leaves the cloud for
    a site);
  - "Source disk" "125 MB/s of 125 MB/s · a run takes about 2 min";
  - "Line" "Office line: 12.5 MB/s of 12.5 MB/s · about 14 min" (none
    for a local copy);
  - "Restore time" "about 1 h 5 min from the latest copy";
  - "Worst-case RPO" "1 d" (continuous: "about 2 min").

  Every duration is in [screens/game](../game/handoff.md#formats)'s
  Duration form, zero parts dropped: 86,400 s reads "1 d", not
  "24 h".
  ("Egress" and "RPO" `.term`s.)
- **Over the free space.** A destination whose space exceeds its free
  space: its `dd` ends, after the figure and its "≈ estimate", with
  `span.estimate-over` "◆ more than the free space", which may wrap
  inside the estimate's column. Runs to it would fail "is full".
- **Tier checks.** Above the lines, for a data with targets, two
  `p.tier-check`:
  - **RPO check.** "Worst-case RPO 1 d · target 1 h · " then
    `span.tier-verdict` "△ over the target" (`data-meets="false"`) or
    "✓ within the target" (`data-meets="true"`).
  - **RTO check.** "Restore time 1 h 5 min · target 4 h · ✓ within the
    target", against the RTO target.

  The verdict compares the two server durations, no arithmetic. A
  policy far under its targets shows it in the money line, not as a
  warning. No tier: `p.tier-check` "No tier set for this data" ("for
  this image", "for these copies"), no attribute.
- **Estimate strip.** In the foot, left of the buttons, `aria-hidden`
  (the aside holds the same words for a screen reader): three `span`s
  joined by " · ": the worst-case RPO and the restore time, each a
  `span.tier-check` with its `data-meets`, the figure then " · " and
  its `span.tier-verdict`; then the money, a `span` with `.estimate`.
  It reads "RPO 1 d · △ over the target · Restore 1 h 5 min · ✓
  within the target · $0.33 a month ≈ estimate". Without a tier, the
  two figures without verdicts.
  - **Money.** The destinations' monthly storage amounts as the server
    sends them, those that cost, joined with " + " then " a month":
    "$0.33 + $0.12 a month"; none costs: "no storage cost". The UI
    adds no prices. It follows the aside's states
  (`data-pending`, empty while not estimated).
- **Announced.** When an answer arrives, `estimate-status` says the
  verdicts in one sentence: "Worst-case RPO 1 d, over the target 1 h.
  Restore time 1 h 5 min, within the target 4 h." (or "Estimate
  updated." with no tier).

## Focus and Keyboard

- **On open.** New: focus on Name. Edit: on What (the name is text).
  Focus stays in the dialog.
- **Tab order.** The alert slot's Acknowledge buttons, the settings in
  their order (each destination row's select then its buttons, Add a
  destination), Delete, the estimate's Try again when shown, Cancel,
  Save.
- **Radiogroups.** Kind and Method are one tab stop each; Left and
  Right (Up and Down) move and check, as native radios do.
- **Setting appears.** A setting that appears after a change (Full
  every, Object lock, Carry to, Testing's fields) takes no focus;
  focus stays on the control the player changed.
- **Move up and down.** Focus stays on the same button of the moved
  row; when that button left (the row is now first or last), it moves
  to the row's other move button.
- **Remove.** Focus moves to the next row's select, else the previous
  row's.
- **Add.** Focus moves to the new row's select.
- **Delete confirm.** "Delete policy…" opens the confirm with focus on
  "Keep it"; "Keep it" or Escape closes it, focus back on "Delete
  policy…".
- **Escape.** Closes an open select or the delete confirm first;
  otherwise closes the dialog as Cancel.
- **Refused.** Focus moves to the first field marked, in the settings'
  order, or to `save-error`.
- **On close.** Focus returns as
  [screens/box-details](../box-details/handoff.md#focus-and-keyboard)
  (Editor closes) says.

## Responsive Behavior

- **Compact.** `--dialog-w-wide` narrows to one column: the estimate
  follows the settings, not sticky; the foot's strip takes a full row
  above the buttons (Foot rows). A destination row puts its fact
  words and buttons on a second line.
- **Standard.** As designed: two columns, the estimate sticky at the
  right.
- **Wide.** As standard; the dialog keeps its width.
- **Short.** The body scrolls between the head and the foot; the foot's
  strip and Save stay in view.
- **Projection mode.** Tokens only: `--dialog-w-wide` and
  `--estimate-col-w` grow with the type; at compact in Projection, one
  column as at compact.

## States

- **Loading.** The dialog opens on the data already held (the listing
  and the state); only the estimate loads ([Estimate](#estimate):
  Estimating).
- **Error.** The estimate's ([Estimate](#estimate): Estimate error);
  the settings stay usable.
- **Refused.** Under the field the refusal's `path` names, else in
  `save-error` above the strip and the buttons; the dialog stays open
  as it was.
- **Estimate.** Every estimate line carries "≈ estimate"; none is shown
  as a fact.
- **Not monitored.** The estimate shows nothing hidden: no write rate,
  no copy's usability, no other transfer's share of a line.
- **Reconnecting.** Save, Delete and the alert slot's Acknowledge are
  `aria-disabled`, described by a `.field-hint` "Reconnecting…" in the
  foot; estimate requests wait, the lines kept and pending, and are
  sent when the connection is back.
- **Server unreachable.** As Reconnecting.
- **Game ends while open.** The dialog closes without sending; the
  game screen's Ended mode takes over.
- **Watching.** No editor: Edit… and New policy… are absent. One open
  when the mode begins (Game left, Ended) closes without sending.
- **Limit reached.** While the offer's `limit_reached` is true: New
  policy… in the Box tab is `aria-disabled`, described by a
  `.field-hint` "This game holds {max_policies} policies, the most it
  can. Delete one to set another." ([screens/box-details](../box-details/handoff.md#restore-and-new-policy):
  New policy); Edit… stays.
