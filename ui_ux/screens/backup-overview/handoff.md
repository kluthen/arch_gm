# Backup overview: handoff

> **New in v0.6.**

The "Backups" section of the observability window
([screens/observability](../observability/handoff.md)): every data of the
game, the policies protecting it, their last runs and copies and where
those stand. Read only: acting stays in the Box tab
([screens/box-details](../box-details/handoff.md#backups)), whose words
and chips are used here. Why: [intent.md](intent.md).

Every visual value is a token or class of
[ui_common.css](../../ui_common.css); strings are verbatim.

## Layout Tree

```
backups-section (div.obs-content of the window, data-nav="none")
├─ overview-head      (.panel .panel-head: h3 "Backups" (.term; tabindex -1) · .panel-figure "2 data · 3 policies")
├─ overview-note      (.panel .field-hint)
├─ section.panel.stack × data   (aria-labelledby its h4)
│  ├─ div.spread      h4 "Orders" · .data .ink-2 "on Main database" · open-box (.btn .btn-quiet .btn-sm)
│  ├─ .tier-line      "RPO target 1 h · RTO target 4 h"
│  ├─ newest          (.data) "Newest copy 02:00:00 UTC, 12 h 20 min old · ○ UNTESTED"
│  ├─ rule-321        (.data) "Copies 2 of 3 · Kinds of media 2 of 2 · Off site 0 of 1"
│  ├─ div.table-scroll > table.data-table.backup-table
│  │     Policy | Last run | Next run | Copies | Where | Proved
│  └─ alerts          (rules on this data, and set-alert .btn .btn-sm)
├─ section.panel.stack "Server images"   (the image policies, one table)
└─ overview-empty     (.empty-state)
```

## Components and Content

- **Sources.** The backup data the player view already carries, as the
  Box tab reads it
  ([screens/box-details](../box-details/handoff.md#sources-and-words)).
  The UI counts rows and compares nothing.
- **Note.** "What the backup tool reports. A copy is proved only by a
  test or a restore."
- **Order.** Data in the player view's order; never by state.
- **A data.** Its label, its box, its tier targets when it has some.
- **Newest copy.** The newest copy's point in time, its chip. A
  continuous policy: "Restorable to 10:41:00 UTC". None: "◆ No copy." in
  crit, a fact.
- **Newest copy's age.** "12 h 20 min old" after the instant: the server's
  figure, the one an alert watches. A continuous policy: "1 min behind".
  A copy known to be bad does not count; the age says nothing of whether
  the copy restores.
- **Unprotected data.** No policy: "No policy copies Orders." in `.ink-1`,
  no table. A fact, not a warning: no glyph, no colour.
- **Policy cell.** `th scope="row"`: the policy's id, its kind under it
  ("incremental"). "broken" policies add the Box tab's mark, "◆ a copy
  was found unusable".
- **Last run cell.** "02:00:00 UTC · reported succeeded", "◆ reported
  failed: Backups is full", "running, 40%", "No run yet."; a continuous
  policy "● SHIPPING" or "△ STOPPED".
- **Next run cell.** The server's instant; "–" for a continuous policy.
- **Copies cell.** The number the state lists: "14".
- **Where cell.** The destinations by label, in order, each with its
  place in `.ink-2`: "Backups, in the cloud", "Removable disk r1, at
  Home (offline)".
- **Proved cell.** The newest proved copy: "● Sun 02-07 · restores in 1
  h 50 min"; else "○ never tested"; or "◆ failed test" when the newest
  test failed.
- **Server images.** One table for the image policies of every box, its
  first column the box, under the note "A database's image holds no
  data."
- **Deleted policies.** Their row keeps "deleted", its copies and where,
  until the last copy goes.
- **Rule 3-2-1.** `rule-321`: the server's three counts beside the rule's:
  "Copies 2 of 3 · Kinds of media 2 of 2 · Off site 0 of 1", ("3-2-1
  rule" a `.term` before them). The same ink whatever they are: no glyph,
  no colour, no verdict. More than the rule asks reads as it is, "4 of 3".
  A `.field-hint` under the section's note, once: "Copies count the live
  data and each place holding a copy. The cloud is one place." Absent on
  the server images.
- **Alerts.** "Set an alert" on a data opens the alert form at
  the top of the Alerts section with Watch on the age of its newest copy
  ([screens/alert-rules](../alert-rules/handoff.md#opening-the-section):
  Open the form on a figure);
  the data's rules are listed as on a graph. Its last run and its shipping
  are in Watch too.
- **Open box.** "Open Main database": selects the box; the Box tab shows
  its Backups part, focus on its `h3`. The overview stays.
- **Nothing to act on.** No Back up now, no Edit, no Restore here.

## Focus and Keyboard

- **Section opened.** Focus stays on the section switch.
- **Tab order.** Each data's Open box, its table's scroller when it
  overflows, its alerts and Set an alert.
- **Tables.** Real tables with row and column headers; each caption is
  its data's name.
- **Open box focus.** To the Backups heading in the Box tab.

## Responsive Behavior

- **Compact.** The table scrolls sideways in its `.table-scroll`, the
  policy kept in view.
- **Standard.** Every column shows.
- **Wide.** As standard.
- **Short.** The section scrolls sooner.
- **Projection mode.** Tokens only; as compact below wide.

## States

- **Empty.** The game stores no data: "This game stores no data to back
  up."
- **Loading.** The state is already on screen; nothing loads apart.
- **Untested.** "○ never tested", "○ UNTESTED": never "OK".
- **No data.** Never: these are the backup tool's reports, not readings
  of a box. A data without a policy reads "No policy copies Orders."
- **Limit reached.** Set an alert is `aria-disabled`, described as on a
  graph ([screens/observability](../observability/handoff.md#states):
  Limit reached).
- **Watching.** Everything reads; Set an alert is absent.
- **Ended.** As Watching.
- **Game left.** As Watching.
- **Reconnecting.** The last data stays under "Last known, reconnecting."
  in `.field-hint`; Set an alert is `aria-disabled`.
- **Server unreachable.** As Reconnecting.
