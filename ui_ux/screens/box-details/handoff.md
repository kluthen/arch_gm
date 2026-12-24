# Box details: handoff

> **Changes since v0.5**
> - *New:* up to three pinned graphs at the top of the tab ([Pinned Graphs](#pinned-graphs))
> - *Changed:* the layout loses its gauges and its history part ([Layout Tree](#layout-tree))
> - *Changed:* the alert rules line and its button open the observability window ([Components and Content](#components-and-content): Alert rules line; Set an alert)
> - *Changed:* the history chart is used by the window; new kinds of value; thresholds by level; the time before monitoring ([History Chart](#history-chart); [History Chart](#history-chart): Data; Gaps; Coarse ranges; Y axis; Series starts later; No requests; Thresholds; Cursor; Summary; Value words)
> - *Changed:* the dialog's alert slot holds critical alerts only ([Resize Confirmation](#resize-confirmation): Alert slot)
> - *Changed:* the restore bar's accessible text ([Components and Content](#components-and-content): Restore bar's text)
> - *Changed:* keyboard and states follow ([Focus and Keyboard](#focus-and-keyboard): Set an alert; Alert rules line; Pinned graphs stops; Tab order; [States](#states): No data; No reading yet; Disk full; Not monitored; Watching; Encrypted; Reconnecting; Limit reached)
> - *Changed:* words that follow from the above ([Box details: handoff](#box-details-handoff); [Responsive Behavior](#responsive-behavior): Short; Projection mode; [Layout Tree](#layout-tree): Order; Site box; [Components and Content](#components-and-content): Pinned graphs part; Data sources; No box selected; Cloud or NAS; Hardware; Disk in use; [Resize Confirmation](#resize-confirmation): Disk in use row; [Modes](#modes): While reconnecting; [States](#states): Empty; Loading; Action in progress; Restoring; Partial restore; Not known; No data on a site box)
> - *Removed:* the [CPU, memory and disk gauges](../../versions/v0.5/screens/box-details/handoff.md#components-and-content) and the full [history charts](../../versions/v0.5/screens/box-details/handoff.md#components-and-content) from the tab: they are the window's graphs

**[v0.6 changed]** The rail's "Box" tab panel in `rail-tabs` ([screens/game](../game/handoff.md)):
the selected box's header, the player's action in progress, its pinned
graphs, actions, backups, alert rules, size and price, and share of the
monthly cost; and the resize confirmation dialog. The backups
part opens two dialogs specified on their own:
[screens/backup-policy](../backup-policy/handoff.md) (the policy
editor) and [screens/restore](../restore/handoff.md) (the restore
dialog). The game screen owns
selection and tab switching; this panel shows whatever box is selected.
The [History Chart](#history-chart) section is the one specification of
the history chart, used by
[screens/observability](../observability/handoff.md),
[screens/costs](../costs/handoff.md)
and [screens/customers-and-cash](../customers-and-cash/handoff.md).
Reasoning: [intent.md](intent.md).

## Layout Tree

```
tabpanel "Box"                    (rail-tabs; scrolls in .layout-rail-scroll)
├─ box-none                       (.empty-state; only when no box is selected)
└─ box-details                    (section, aria-labelledby box-title)
   ├─ box-header                  (.panel .spread)
   │  ├─ .cluster
   │  │  ├─ kind-tag              (.kind-tag)
   │  │  ├─ box-title             (h2, .panel-figure)
   │  │  └─ box-id                (.data .ink-2)
   │  ├─ deselect                 (.btn .btn-quiet .btn-sm)
   │  └─ encrypted-line           (.encrypted-line, a full-width row under the title;
   │                              only on an encrypted box; see Encrypted)
   ├─ box-progress                (.panel .stack; only while the player's action is in progress;
   │                              a restore's or a test's too)
   │  ├─ progress-text            (p .data, tabindex -1)
   │  └─ .progress > .progress-fill
   ├─ box-pins                    (.panel .stack; v0.6 new, in place of the gauges; see Pinned Graphs)
   ├─ box-hardware                (.panel .stack-lg; only for a box with a site; see Hardware)
   │  ├─ .panel-head "Hardware"
   │  ├─ site-line                (.cluster: p "Site: The office · office" + Open site .btn .btn-quiet .btn-sm)
   │  ├─ .array-summary           (level, disk count, state chip; a rebuild's .progress and end from the box's action)
   │  ├─ part rows                (.part-row each: the disks, then the power supplies; screens/site Part Row)
   │  ├─ free bay row             (.part-row of its own, after the power supplies; only when the listing offers install_part on this box)
   │  ├─ rebuild                  (.stack: .btn + .field-hint; only when the listing offers rebuild_array on this box)
   │  └─ hardware-status          (div role="status", .visually-hidden: the Hardware part's answers)
   ├─ box-actions                 (.panel .stack-lg; absent in Watching, Ended, Game left)
   │  ├─ .panel-head "Actions"
   │  ├─ reconnect-hint           (.field-hint; while reconnecting or unreachable "Reconnecting…"; while connecting, with a failed listing shown, "Connecting…")
   │  ├─ refusal-orphan           (.field-error, tabindex -1; only when a refused action left the listing)
   │  ├─ action-restart           (.stack)          one per listing entry,
   │  ├─ action-resize            (.stack .field)   in the listing's order
   │  ├─ action-other             (.stack)
   │  ├─ actions-none             (.empty-state; when the listing has none for this box)
   │  ├─ actions-loading          (.skeleton rows, then p.loading-line) / actions-error (.load-error)
   │  └─ action-locked            (p .ink-2; only when more_locked)
   ├─ box-backups                 (.panel .stack-lg; every box kind; see Backups)
   │  ├─ .panel-head h3 "Backups" (tabindex -1, a focus target)
   │  ├─ tier lines               (.tier-line each; only for a data with targets)
   │  ├─ policy rows              (.policy-row each: head, summary, run lines, buttons, Copies and runs)
   │  ├─ no-policy                (.empty-state; only when no policy has its source here)
   │  ├─ part-actions             (.cluster: Restore… .btn, New policy… .btn .btn-quiet)
   │  ├─ policy-limit             (.field-hint; only while the policy cap is reached)
   │  ├─ held-here                (.stack: h4.group-head + .media-list; only on a destination box)
   │  ├─ removable-disks          (.stack: h4.group-head + .media-list; only on a site box with removable disks)
   │  ├─ last-restore             (.stack: h4.group-head + dl.facts.data; only after a restore on this box)
   │  └─ backups-status           (div role="status", .visually-hidden: the part's answers)
   ├─ box-alert-rules             (.panel .spread)
   │  ├─ rules-line               (a .link, or p when no rule)
   │  └─ set-alert                (.btn .btn-quiet .btn-sm "Set an alert"; absent in Watching, Ended, Game left; v0.6 changed)
   ├─ box-size                    (.panel)
   │  ├─ .panel-head "Size" + .panel-figure (monthly price)
   │  └─ specs                    (dl.facts.data)
   ├─ box-data                    (.panel .stack; database and object storage, cloud or NAS; see Data)
   │  ├─ .panel-head "Data" + .panel-figure (capacity)
   │  └─ data list                (ul.stack: one li per data the box holds, by name)
   └─ box-share                   (.panel .stack)
      ├─ .panel-head "Share of monthly cost"
      ├─ share-text               (p .data)
      └─ .share-bar               (aria-hidden)
resize-confirmation               (.dialog, modal; see Resize Confirmation)
```

- **[v0.6 changed]** **Order.** The order above is fixed: what the box is, what the player's
  action is doing to it, how it is doing, its hardware when it stands on
  a site, what can be done, then the slower reading. For a box without a
  site, in the default display mode, the actions sit above
  the fold at `bp-min` × `bp-short` whenever no action is in progress.
  In Projection mode at compact, with a firing alert row in the strip,
  the actions may need a scroll; the panel's one scroll keeps them
  next after the pinned graphs.
  - **[v0.6 changed]** **Site box.** For a box on a site, the Hardware part sits between
    the pinned graphs and the actions, so restart may need a scroll at
    `bp-min` when short: a site box's incident is often a
    part, and its repair starts in the Hardware part.
  - **Data and backups.** The Data part is slower
    reading, after the size; the backups part follows the actions,
    as a policy and its two buttons are things the player does.
- **One scroll.** The whole panel scrolls inside `.layout-rail-scroll`;
  no part of it scrolls on its own, and the dialog is outside the rail.

## Components and Content

- **[v0.6 changed]** **Data sources.** Kind, label, id, size and specs from the state's
  boxes (`GET /v1/games/{id}`); the monthly price and the total monthly
  cost from the state's costs block; pinned values from the stream's frames;
  the action in progress from the state's actions in progress; actions
  from the listing (`GET /v1/games/{id}/actions`), its entries whose
  `target_kind` is `box` and whose `target` is this box's id (the
  entries targeting an offer are the Offers tab's,
  [screens/offers](../offers/handoff.md)); alert rules from the alert rules
  (`GET /v1/games/{id}/alerts`). The panel holds no figure the server
  did not send.
  - **Hardware data.** For a box with a `site`: the site's label and
    kind from the player view's sites; from the asset inventory, this
    box's array (`level`, `state` or null, and the rebuild's
    progress and end when given; the view lists no disks on the
    array, so its disks are the box's disk parts) and the parts whose `box` is this
    box's id (id, model, label, kind, the model's facts, `installed`,
    `retires`, `status` or null, and `pending` for a swap waiting for
    the player's arrival); the box's `action` for a rebuild or a
    reinstall; the listing's entries whose `target_kind` is `part` and
    whose `target` is one of those parts (each on its part row), and
    its `rebuild_array` and `install_part` entries on this box, shown
    in the Hardware part, not under "Actions".
- **[v0.6 changed]** **No box selected.** `box-none`, `.empty-state`: "No box selected.
  Select a box on the map to see its graphs, its actions and its
  history." The word "box" in "No box selected." is a `.term` (box).
- **Kind tag.** `.kind-tag` with the box's kind in
  words: `server` "server", `database` "database", `object_storage`
  "object storage" in the cloud and "NAS" on a site (the words "object
  storage" and "NAS" each a `.term`); any other kind shows its id. The
  uppercase comes from `.kind-tag`, not the string.
  - **[v0.6 changed]** **Cloud or NAS.** Object storage is a NAS when the
    asset inventory places a part or an array on the box (its site),
    and cloud object storage otherwise, as the map tells them apart;
    the same reading chooses the size, the Data part's
    capacity and its hint.
- **Title.** `h2` in `.panel-figure`: the box's label ("App server").
- **Encrypted.** On a box the state marks encrypted
  (ransomware), `encrypted-line`, a row of its own under the title:
  `.chip .chip-crit` "◆ ENCRYPTED", then `p` "Ransomware encrypted this
  box. A restart does not undo it: restore its image or reinstall it."
  ("Ransomware" a `.term`). The line is the box's `aria-describedby`
  in the tab panel's section. It stays until the image restore or the
  reinstall ends; while one runs, the progress line says so beside it.
  The backups part's Restore… becomes its `.btn-primary`
  ([Backups](#backups): Restore button).
- **Box id.** `.data .ink-2`: the box's id ("app"), as alert rules name
  it.
- **Deselect.** `.btn .btn-quiet .btn-sm` "Deselect", `aria-label`
  "Deselect App server". Deselects the box (the game screen's
  deselection), which shows `box-none`.
- **Progress line.** `progress-text`, `.data`, from the box's action in
  progress (`kind`, `started_tick`, `done_tick`, and `size` for a
  resize; in the state and the `action` message): restart "Restarting ·
  up at 10:42:30 UTC"; resize "Resizing to vm-2 · up at 10:44:00 UTC";
  `boot` "Booting · up at 22:44:00 UTC"; `reinstall` (the box is down
  while it runs) "Reinstalling · ends 22:40:00 UTC · 11 h 58 min left",
  in the rail's wait form of
  [screens/game](../game/handoff.md#formats) (Formats: Wait), as the
  Site tab writes it. A restore, a test and a reinstall started by
  Restore… add their own words ([Backups](#backups): Restore progress
  line). A `rebuild` has no progress line: the box serves
  during it, and its bar is the Hardware part's (Rebuild progress).
  A boot the player did not start (power returning) shows only when
  the state gives it, which it does where the site's state is known.
  The up-at time is `done_tick`'s instant, written per
  [screens/game](../game/handoff.md#formats) (Formats: Short time),
  which also gives it its weekday and month-day when it falls on another
  game day than the clock's: "up at Wed 01-13 00:12:00 UTC". Same words
  as the box on the map.
- **Progress bar.** `.progress` with `.progress-fill`, `role="progressbar"`,
  `aria-valuetext` "Up at 10:42:30 UTC" ("Reinstall ends 22:40:00 UTC"
  for a reinstall). Its fill is the share of game time
  elapsed between `started_tick` and `done_tick`, drawn from those two
  server ticks (presentation); it moves only as game time moves.
  - **Restore bar.** For a restore or a test, the fill is
    the server's progress as sent (its share moved), drawn, never
    computed from rates or ticks; while the restore is paused,
    `data-paused="true"` (its fill in ink-3) and the words say so
    ([Backups](#backups): Restore progress line).
    - **[v0.6 changed]** **Restore bar's text.** `aria-valuetext` "Restore 45%, expected
      end about 14:20:00 UTC"; a test "Test 45%, expected end about 14:20:00 UTC";
      a partial restore "Partial restore 45%, expected end about 14:20:00
      UTC"; paused, "Restore paused at 45%" ("Test paused at 45%",
      "Partial restore paused at 45%"); with no end given yet, the
      words stop after the percentage.
- **[v0.6 new]** **Pinned graphs part.** `box-pins`, in the gauges'
  place: the graphs the player pinned for this box, or the default's,
  three at most ([Pinned Graphs](#pinned-graphs)).
- **[v0.6 changed]** **Hardware.** `box-hardware`, a `.panel .stack-lg`
  shown only when the box has a `site` in the player view, after the
  pinned graphs and before the actions. Its `.panel-head` "Hardware". Every
  status, date, delay and cost in it is the server's; none is filled.
  - **Site line.** `site-line`, `.cluster`: `p` "Site: The office ·
    office" (never "On site", which is the player's location), the site's label then its kind in words (`office`
    "office", `shared` "shared premises"), the kind marked as a `.term`
    (office; shared premises). Then `.btn .btn-quiet .btn-sm` "Open
    site", `aria-label` "Open site The office".
  - **Open site.** Selects the box's site on the map, the game screen's
    selection: the first rail tab becomes "Site" and shows that site
    ([screens/game](../game/handoff.md#tab-switching);
    [screens/site](../site/handoff.md)).
  - **Array summary.** `.array-summary`, `tabindex="-1"`; its first line
    a `.spread`: the level in
    words (`single` "Single disk", `raid1` "RAID 1", `raid5` "RAID 5"),
    marked as a `.term` (RAID, array); the disk count, the box's disk
    parts counted ("2 disks", "1 disk"); then the state chip: `ok` "● OK" `.chip-ok`, `degraded` "△
    DEGRADED" `.chip-warn`, `rebuilding` "○ REBUILDING" `.chip-info`,
    `lost` "◆ LOST" `.chip-crit`, null "? NOT KNOWN" `.chip-unknown`.
    The words "degraded", "rebuilding" and "lost" are the lexicon's;
    the chip carries no term (a status, not a label).
    - **Chip source.** The chip reads the inventory's array `state`
      alone; the work on the array reads the box's `action`, so the
      map, the Site tab and this tab never disagree on an end.
    - **Rebuild progress.** For the box's `action` of kind `rebuild`:
      `.progress` with `.progress-fill`, `role="progressbar"`, its fill
      the game time elapsed from the action's start to its `up_at`,
      `aria-valuetext` "Rebuild ends 18:20:00 UTC"; under it
      `.array-summary-end` "Rebuilding · ends 18:20:00 UTC · 7 h 38 min
      left", the wait in the rail's form of
      [screens/game](../game/handoff.md#formats) (Formats: Wait), as the
      Site tab writes the same rebuild. The player's own rebuild shows
      even when the chip says "? NOT KNOWN". With no `rebuild` action
      and a `rebuilding` state, the array's own progress and end when
      the inventory gives them. When the chip says "◆ LOST" the bar
      and line go: a known loss outranks the rebuild's scheduled end.
    - **Reinstall.** For the box's `action` of kind `reinstall`: the
      chip stays what the state says ("◆ LOST", or "? NOT KNOWN"), and
      the reinstall's bar and end are the Progress line's at the
      panel's top, the box being down; the array summary repeats
      neither.
  - **Parts.** One `.part-row` per part of this box, the disks in the
    inventory's order, then the power supplies, then any other kind,
    each exactly as
    [screens/site](../site/handoff.md#part-row) (Part Row: Status; More
    info; Disclosed data; Actions; Swap; Open repair ticket) specifies
    it, with the same listing entries and the same repair form
    ([screens/site](../site/handoff.md#repair-form)). This tab adds
    nothing to a part row and changes nothing in it. As in the Site
    tab, at most one repair form is open in the Hardware part, the
    free bay row's included: opening another closes the open one as
    its Cancel does.
  - **Hardware status.** `hardware-status`, a `.visually-hidden` `div`
    with `role="status"`, last in the Hardware part: an accepted swap
    or install says there what the Site tab's `site-status` says
    ("Swap of Disk d1 sent.", "Install sent."). Emptied when another
    box is selected. A rebuild's start is the notice's to say.
  - **Install a part.** For the listing's `install_part` entry
    targeting this box (a power supply into a free bay): the free bay
    is a `.part-row` of its own, "Free power supply bay in App server",
    right after the power supplies' rows and before Rebuild array, with
    its "Install a part…" button and its repair form ("Install a part
    in App server") as [screens/site](../site/handoff.md#part-row)
    (Part Row: Install a part) specifies them, the form the row's last
    part. Without the entry, no row. In Watching the row stays with
    its name alone, no button: a free bay is a fact about the box.
    This item stands alone, so a game
    without installing during play drops it and nothing else.
  - **Rebuild array.** For the listing's `rebuild_array` entry targeting
    this box: one `.btn` "Rebuild array", worded by the UI as the part
    rows' "Swap…" is, never the entry's `label`; its accessible name
    "Rebuild array of App server" (starting with its visible words),
    and under it `.field-hint` "A rebuild takes hours and reads every
    other disk: a failure or an unreadable sector during it can lose
    the array." (its `aria-describedby`). Pressing it sends `POST
    /v1/games/{id}/actions` `{kind: "rebuild_array", target, params:
    {}}` at once, with no confirmation; the button is `aria-busy` until
    the answer. Its outcome comes as a notice in the notices feed
    ([screens/game](../game/handoff.md#notice-wording)):
    `rebuild_started`, or `action_failed` with its reason (`array_ok`,
    `no_replacement`, or `unreachable` when, from afar, the box cannot
    be reached or has no power: "Could not reach App server."); this
    panel words none of them. The button shows whenever the listing
    offers the entry, which never depends on whether the box can be
    reached, so it never hints at it. A refusal is worded
    under the button (Action refusal). Without the entry, no button and
    no hint.
- **Actions heading.** `.panel-head` "Actions", "Actions" marked as a term
  (action).
- **Restart.** For a listing entry of kind `restart`: one `.btn` with the
  entry's `label` ("Restart App server"), and under it `.field-hint`
  "The box is down while it restarts." (its `aria-describedby`). Pressing
  it sends `POST /v1/games/{id}/actions` `{kind: "restart", target, params: {}}`
  at once, with no confirmation; the button is `aria-busy` until the
  answer.
  - **Site box.** The same button and the same hint: nothing in either
    tells a box that cannot be reached from a box that is down. A
    remote restart the box cannot answer is accepted, then fails: the
    notices feed says "Could not reach App server."
    ([screens/game](../game/handoff.md#notice-wording)), and this panel
    words no cause.
- **Resize.** For a listing entry of kind `resize`: a `.field` whose
  `.field-label` is the entry's `label` ("Resize App server"), then a
  `.select` labelled "New size" (`aria-label`) whose options are the
  entry's `params.size` enum values in the listing's order, each worded
  "vm-2 · 2 vCPU · 4 GB · $30.00/mo"; the first is chosen by default.
  Then `.btn` "Review resize…", which opens the
  [Resize Confirmation](#resize-confirmation) for the chosen size. When
  the enum is empty: `.field-hint` "No other size is available for this
  box." and no button.
  - **[v0.6 changed]** **Disk in use.** On a box with a disk usage, the
    offer shows its disk in use (copies kept on the box included), as
    the server gives it from its last minute: a `.field-hint`
    between the label and the select, "Disk in use: 31 GB of 50 GB
    (62%)". Each option adds its disk before its price, "db-2 · 2 vCPU
    · 4 GB · 80 GB disk · $30.00/mo". The UI computes neither figure.
    When that figure has stopped: "Disk in use: ■ stopped", and nothing
    is marked.
  - **Too small.** A size the server marks as unable to
    hold the disk in use stays in the select, `disabled`, its words
    its mark right after its size id, "db-1 · too small for 31 GB in
    use · 1 vCPU · 2 GB · 20 GB disk · $15.00/mo", so a select too
    narrow for the option cuts the price, never the mark; the select's
    `aria-describedby` is the Disk in use hint. The default is
    the first size not marked. CPU and memory are not annotated.
    - **Every size too small.** When every size is marked, the select
      itself is `disabled` (no tab stop), showing the first size;
      "Review resize…" is absent and a `.field-hint` says "No size
      offered has a disk that holds the data in use."
  - **Site box.** The listing never offers resize for a box on a site,
    so a site box shows no resize control: nothing to draw.
  - **More sizes.** For a cloud box, when the game's shop lists, in
    its `sizes`, sizes marked `more`: under the select, a
    `.shop-more-toggle` "More: 2 sizes not available now"
    (`aria-expanded`, closed by default) opening a `.shop-more-list`
    under the select, in this panel, never in the
    [Resize Confirmation](#resize-confirmation),
    one `.shop-item[data-mark="more"]` per size, "vm-4 · 4 vCPU · 8 GB
    · $60.00/mo", and its `.shop-reason` (the server's reason, as
    sent). Text only: not an option of the select, no control, no
    order; the resize listing never holds a `more` size, so the two
    never overlap. This item stands alone, so a shop without the marks
    drops it and nothing else.
- **Other action.** A listing entry targeting a box, of a kind this version does not know
  (none in v0.2; in v0.3 only an action kind an offer unlocks could
  be one): with empty `params`, a `.btn` with its `label` that
  sends it like restart; with parameters, its `label` as text and
  `.field-hint` "This interface cannot set this action's parameters yet."
- **Unlocked in place.** When an accepted offer unlocks
  actions or sizes, the listing re-read that follows the
  `offer_accepted` notice ([screens/game](../game/handoff.md#stream-to-screen):
  Listing re-read) brings them, and they appear where the listing puts
  them: a new action as its own control in the listing's order, a new
  size as one more option of the resize select, in the entry's order.
  Nothing marks them as new (no chip, no highlight, no motion): the
  offer's effects already said what it unlocks. A size the player had
  chosen in the select stays chosen while it is still offered; focus
  stays where it was. An open
  [Resize Confirmation](#resize-confirmation) is not changed by the
  re-read.
- **No actions.** `actions-none`, `.empty-state`, when the listing has no
  entry for this box: "Actions return when the box is up." while the
  player's action is in progress on it; otherwise "No actions are
  available on this box."
  - **Restoring or encrypted.** The listing offers no
    restart or resize on a restoring or encrypted box, so nothing is
    drawn for them. While a restore or a test runs into the box, an
    image restore included: "Actions return when the restore ends." A
    reinstall running: "Actions return when the box is up.", as any
    action in progress. On an encrypted box with nothing running:
    "Restart cannot undo the encryption. Bring the box back with
    Restore… under Backups."
- **Locked entry.** When the listing's `more_locked` is true, last in
  `box-actions`: `p .ink-2` "⋯ More actions locked", the words "More
  actions locked" a `.term` for "locked action". Inert: no button, no
  link; the term is its only focusable part. `more_locked` is the
  server's, against the current availability, which accepted offers
  widen: the line follows each re-read listing, and goes when the
  listing says nothing is locked any more.
- **Action refusal.** A refused action shows its words in `.field-error`
  under that action's control (its `aria-describedby`), worded from the
  refusal's code per
  [flows/connection](../../flows/connection/handoff.md#refusals-in-words)
  (Refusals in Words). It stays until the player sends another action
  on this box, or another box is selected. Never retried.
  - **Control gone.** When the re-read listing no longer offers the
    refused action (after `action_unavailable`, say), its control
    leaves and the words stay: `refusal-orphan`, a `.field-error` with
    `data-refusal="<kind>"` and `tabindex="-1"`, directly under the
    actions' head (after the "Reconnecting…" hint when it shows). If
    the listing offers the action again while the words stand, they
    return under its control.
- **[v0.6 changed]** **Alert rules line.** `rules-line`, counting the
  player's rules on this box's figures, its data and parts excepted:
  - **No rule.** `p .ink-2` "No alert rules on this box.", the words
    "alert rules" marked as a term (alert rule).
  - **Rules.** `.link` "Alert rules on this box: 2", then, when any
    applies, " · ▲ 1 critical", " · ! 1 warning" (firing,
    unacknowledged), " · △ 1 acknowledged" and " · ■ 1 stopped". It opens
    the window on this box, whose graphs list the rules
    ([screens/observability](../observability/handoff.md#alerts-on-a-graph)). A link's own
    words carry no term (`screens/glossary`, The Marking Rules: Never
    on a control's own label).
- **[v0.6 changed]** **Set an alert.** `.btn .btn-quiet .btn-sm` "Set an
  alert", accessible name "Set an alert on App server": opens the window
  on this box with the alert form open on its first pinned figure that is
  monitored, else its first graph whose figure is. Absent on a box with
  none (cloud object storage).
- **Data.** `box-data`, on a database and on object
  storage, cloud or NAS alike, after the size: `.panel-head` "Data" (a `.term`:
  data size) with the capacity in `.panel-figure`: "50 GB", "8 TB" on a
  NAS, "No limit" on cloud object storage. Then one `li` per data the
  box holds, as the player view lists it, in its order: its label,
  "Orders", then " · " and `span.data .ink-2` "data.orders" (as policies and
  observables name it), and `.field-hint` under the list: "Each data
  grows with every write. When the disk is full, writes fail and reads
  go on." (on a cloud box: "Billed per GB stored, on the 1st."). A
  data's own size is not shown to the player. A box holding no data:
  "No data stored yet."
- **Backups.** `box-backups`, on every box kind (a
  server, a database, object storage), right after the actions: the
  box's service tiers, the policies whose source is here, Restore…,
  New policy…, the copies held here, the removable disks and the last
  restore, specified in [Backups](#backups).
- **Size and price.** `.panel-head` "Size" (marked as a term), with the
  box's monthly price from the costs block in `.panel-figure`:
  "$15.00/mo".
  - **Billed per GB.** Cloud object storage has no
    monthly price of its own: the `.panel-figure` reads "$0.023 per
    GB-month", from the costs block, and the server's month-to-date
    estimate, before the 1st, follows as `.stat-sub` "$9.48 so far
    this month ≈ estimate", per the Estimate state.
  - **Owned hardware.** A box on a site is owned, not billed hosting:
    the costs block gives its entry hosting `0` labelled `owned`, and
    the `.panel-figure` reads "Owned, no hosting charge" in place of a
    monthly price. The specs keep the box's size.
- **Specs.** `dl.facts.data`, two columns: "Size" vm-1, "vCPU" 1, "Memory"
  2 GB, "Disk" 40 GB; the "vCPU" label is marked as a `.term` (vCPU).
  Memory is `ram_mb` written per
  [screens/game](../game/handoff.md#formats) (Formats: Memory): 2048 →
  "2 GB", 512 → "512 MB".
  - **Storage specs.** Object storage has no size:
    in the cloud "Kind" object storage, "Capacity" no limit; a NAS
    "Size" its size id, "Array" its level and disks, "Capacity" the
    array's usable capacity. No "vCPU" or "Memory" row.
- **Share.** `.panel-head` "Share of monthly cost"; `share-text` "$15.00
  of $80.00 a month": the box's monthly hosting price and the total
  monthly cost, both from the costs block. `.share-bar`, `aria-hidden`:
  one `i` per box in map order, then one for the recurring expenses
  total, each sized by its own costs-block amount (as a flex-grow
  factor: the lengths are presentation, not a figure), the selected box's `i`
  `data-selected="true"`. The bar is the Costs tab's
  ([screens/costs](../costs/handoff.md), Components and Content: Share
  bar).
  - **Owned box.** For a box whose costs block entry is labelled
    `owned`, `share-text` reads "No hosting charge, of $80.00 a month";
    its `i` takes no length, as the Costs tab's.
- **Figures.** Money is written per
  [screens/game](../game/handoff.md#formats) (Formats: Amount):
  "$1,250.00", "−$12.00"; a figure is never rounded or recomputed.

## Pinned Graphs

> **[v0.6 new]** The part that replaces the gauges and the history
> charts. Choosing the pins is the observability window's
> ([screens/observability](../observability/handoff.md#pins)).

```
box-pins                   (.panel .stack)
├─ pins-head               (.panel-head: h3 "Pinned graphs" (.term) · pins-range (.data .ink-2 "24 h") · all-graphs (.btn .btn-quiet .btn-sm "All graphs"))
├─ pinned-graph ×0–3       (.pinned-graph)
│  ├─ .pinned-graph-head   pin-name (.link button) · .figure
│  └─ svg.chart            (role="img", no axis labels; --pin-chart-h)

└─ pins-none               (p .ink-2; nothing pinned, or nothing monitored)
```

- **Pinned graph.** Its name ("CPU", "Response time"), its value in its
  state's words
  ([screens/observability](../observability/handoff.md#states-of-a-figure)),
  then a small history chart: the line, the gaps' hatch, the thresholds'
  lines, no axis, no cursor, no summary shown. A share's plot still runs
  0 to 100%.
- **Value now.** "84%"; while an alert on it fires "▲ 96%" (critical) or
  "! 84%" (warning), "△ 96%" once acknowledged, in `.figure`'s alert
  state. Neutral otherwise: no value is judged, a disk at 100% included.
- **Disk capacity.** A pinned disk usage adds the capacity: "62% · of 50
  GB" (the size's disk, or the array's usable capacity), "■ stopped · of
  50 GB". The UI computes no GB in use.
- **Opens its graph.** The name is a button, accessible name "Open the
  graph of App server CPU": the window on this box, on that card.
- **All graphs.** Opens the window on this box, at the top.
- **One range.** The pinned graphs show the window's range, "24 h" at
  first ([screens/observability](../observability/handoff.md#graphs-of-a-box):
  One range); `pins-range` writes it, and the window changes it.
- **In words.** Each chart's `aria-label` is the history chart's summary
  ([History Chart](#history-chart): Summary).
- **Following the pins.** A pin or unpin in the window changes this part
  at once, without motion.
- **Not monitored pin.** A default pin nothing reads on this box, or a
  pin whose monitoring was cancelled: its name, "⊘ not monitored", no
  chart.
- **Nothing pinned.** `pins-none` "No graph pinned on this box." with
  "All graphs" in the head, `pins-range` absent.
- **Nothing to pin.** Cloud object storage, for which no figure exists:
  "Nothing is measured on this box.", no "All graphs", no "not
  monitored": nothing is missing.
- **NAS.** The default gives a NAS its disk usage alone: it has no CPU or
  memory to monitor, whatever its state carries.

## Resize Confirmation

**[v0.6 changed]** The `.dialog` (modal, `showModal`) opened by "Review resize…". Its
backdrop covers the alert strip, so it carries the firing critical alerts itself.

```
resize-confirmation  (.dialog, aria-labelledby its head)
├─ .dialog-alert-slot     (critical alerts firing, unacknowledged; empty: hidden; v0.6 changed)
├─ .dialog-head           "Resize App server"
├─ .dialog-body
│  ├─ comparison          (table .data-table: Now | New size)
│  └─ downtime sentence   (p)
└─ .dialog-foot           Cancel (.btn) · Resize (.btn-primary)
```

- **Title.** `.dialog-head`: the listing entry's `label` ("Resize App
  server").
- **Comparison.** `.data-table` with a header row "", "Now", "New size"
  and the rows "Size" (vm-1 | vm-2), "vCPU" (1 | 2), "Memory" (2 GB |
  4 GB), "Disk" (40 GB | 80 GB), "Monthly price" ($15.00 | $30.00). "Now"
  is the box's current size and its costs-block price; "New size" is the
  chosen enum value's specs and `price_per_month`. No difference, no
  percentage, no total.
  - **[v0.6 changed]** **Disk in use row.** On a box with a disk usage, a
    row "Disk in use" after "Disk": "Now" "31 GB of 40 GB", "New size"
    "31 GB of 80 GB", the server's figure beside each disk; "■ stopped"
    in both cells when the offer has none. A marked size never reaches
    the dialog.
- **Downtime sentence.** `p`: "The box will be down while it restarts at
  its new size. It is billed at the new size from now."
- **Buttons.** `.btn` "Cancel" and `.btn-primary` "Resize", in
  `.dialog-foot`. Cancel closes and sends nothing.
- **Sending.** "Resize" sends `POST /v1/games/{id}/actions`
  `{kind: "resize", target, params: {size: "<id>"}}`; it is `aria-busy`
  until the answer, and Cancel stays usable (closing does not withdraw
  a request already sent).
- **Accepted.** The dialog closes; the panel shows the progress line
  "Resizing to vm-2 · up at 10:44:00 UTC" once the state carries it.
- **Refused.** The dialog closes and the refusal's
  words show under the resize action ([Components and
  Content](#components-and-content): Action refusal). A size whose disk
  is smaller than the data (grown since the offer, or not marked for
  want of data) is refused in words
  ([flows/connection](../../flows/connection/handoff.md#refusals-in-words):
  Data larger than the disk), the server's backstop behind the marks.
- **[v0.6 changed]** **Alert slot.** `.dialog-alert-slot` holds one
  `.alert-row` per critical alert firing and unacknowledged, as in the
  alert strip ([screens/game](../game/handoff.md)), each with its
  `.btn-alert` "Acknowledge" and without the strip's "Graph" (it would
  switch the view behind the modal). A warning never enters it: the
  strip's warnings line keeps it until the dialog closes. A row's parts wrap and its condition is shown whole
  (ui_common.css 4.15); beyond `--alert-rows-max` rows, a
  `div.alert-more` holding the plain text "+n more critical", not a
  button, for the same reason. An
  alert that fires while the dialog is open enters it with the strip's
  entering and attention motion; an acknowledged row leaves it.
- **Game ends while open.** The dialog closes without sending; the game
  screen's Ended mode takes over.
- **Selection changes while open.** It cannot: the dialog is modal, and
  Escape closes the dialog before it can deselect.

## Backups

The `box-backups` part (`.panel .stack-lg`, ui_common.css
4.43), on every box kind, after the actions. It reads one box's side
of backups: the tiers of the data here, the policies whose source is
here, the copies and runs they made as the backup tool reports them,
the one way in to a restore, and what this box holds for others.
Example data: the box "Main database" (`db`, a database in the cloud,
50 GB disk) holding "Orders" (`data.orders`, RPO target 1 h, RTO
target 4 h); the policies `orders-nightly` (incremental, every day at
02:00 UTC, a full copy every 7 days, to "Backups" then the removable
disks of "Office server", kept 14 days, carried to "Home") and
`db-image` (Main database's image, full, weekly); the clock Mon
2027-02-08 10:42:00 UTC.

### Sources and Words

- **Backup data.** From the state, the backup tool's own reports as
  the player view grants them (master spec §21.1): each policy with its settings, its last run, its run
  in progress, its next run, its runs and copies; a continuous
  policy's restorable window and shipping state (the view's policy
  `shipping`); a policy's broken mark (its `broken`); each removable disk's
  copy and place; each box's last restore and its achieved RPO and
  RTO; each data's tier targets. From the listing: its `backup` entry
  per policy, its `restore` entry on this box, its `set_policy` entry.
  The part holds no figure the server did not send.
- **Instants.** Every instant is a Short time
  ([screens/game](../game/handoff.md#formats), Formats: Short time):
  "02:00:00 UTC" on the clock's game day, "Sun 02-07 02:00:00 UTC" on
  another; a courier's arrival is a Wait in the rail's form (Formats:
  Wait). A measured span (a test's restore time, an achieved RPO or
  RTO) is a Duration, "1 h 50 min"; a run's or a copy's size, or data
  lost, a Data size, "1.2 GB" (Formats: Duration; Data size). A
  policy's settings in the editor's words: "every day", "7 days".
- **Terms.** Marked once each in the part, never on a control's own
  label: "Backups" in the head (backup), "RPO" and "RTO" in the first
  tier line, "restorable window", "removable disks" in its group head,
  "service tier" in the tier lines' description. A chip carries no
  term (a status, as the array's).
- **Part head.** `.panel-head` holding `h3` "Backups" (`tabindex="-1"`,
  a focus target).

### Tiers

- **Tier line.** One `.tier-line` per data on this box that has
  targets, in the player view's data order: the data's label, then
  `span.data` "RPO target 1 h · RTO target 4 h". Its description
  (`.field-hint` once under the lines, only when one shows): "The
  service tier: how much recent data, and how much time, the business
  can afford to lose." A data without targets has no line; a box with
  no tier shows none.

### Policy Rows

- **Which policies.** One `.policy-row` per policy whose source is this
  box: its `what` is a data held here, this box's image, or
  `copies.<policy>` of a policy whose first destination is this box.
  In the order the state lists them. A policy shows on its source's
  box only; its destinations show it under Copies held here.
- **Row head.** `.policy-row-head`: `span.policy-id` "orders-nightly"
  (`tabindex="-1"`, a focus target), and at the right, for a continuous
  policy, its shipping chip (Continuous).
- **Summary sentence.** `p.policy-summary`, composed by the UI from the
  policy's settings, in the editor's words, parts joined in this order:
  - the kind, "Full", "Incremental" or "Continuous"; for a database's
    data with the logical method, ", logical (dump)" after it;
  - the schedule, ", every day at 02:00 UTC" ("every hour", "every
    6 h", "every 7 days"; none for continuous, which reads ", log
    segments shipped every minute");
  - for an incremental, ", a full copy every 7 days";
  - " → " and the destinations by label in their order, the second
    and third after ", then ": "Backups, then the removable disks of
    Office server"; the source's own box as "Main database itself (a
    local copy)" (the editor's "This box (a local copy)" seen from
    outside the dialog);
  - " · kept 14 days"; with a lock, " · locked 30 days"; with
    carrying, " · carried to Home"; with testing, " · tested every 7
    days into Replica database".

  The example reads: "Incremental, every day at 02:00 UTC, a full copy
  every 7 days → Backups, then the removable disks of Office server ·
  kept 14 days · carried to Home". An image's: "Full, every 7 days at
  03:00 UTC → Backups · kept 28 days".
- **Last run.** `p.policy-line`: "Last run 02:00:00 UTC · reported
  succeeded · 1.2 GB" (on another game day than the clock's: "Last
  run Sun 02-07 02:00:00 UTC · …"), the start, the word "reported", the
  tool's result and its size. None for a continuous policy
  (Continuous).
  - **Failed run.** `data-result="failed"`: "Last run 02:00:00 UTC ·
    ◆ reported failed: Backups is full", the glyph in `span.glyph`.
    The reasons in words, as the notices word them: target full
    "{destination} is full"; unreachable "{destination} could not be
    reached"; line down "a line on the way to {destination} is down";
    source down "{box} did not answer" (never whether it was down or
    out of reach); skipped "skipped: the previous run still ran"
    (no glyph: nothing failed). An unknown reason, as sent.
  - **Stopped run.** A run stopped because its policy was changed:
    "Last run 02:00:00 UTC · reported stopped: the policy was
    changed", no glyph (the player's own change, nothing failed; no
    notice tells of it).
  - **No run yet.** "No run yet."
- **Run in progress.** While the state carries one: `p.policy-line`
  "Running since 02:00:00 UTC · copying to Backups" (then "copying to
  the removable disks of Office server" for the next destination), and
  under it `.progress` with `.progress-fill`, `role="progressbar"`,
  the fill the server's share moved as sent, drawn not computed,
  `aria-valuetext` "orders-nightly running, 40%". The share is the KB
  moved over the run's expected size; a transfer's line share and rate
  are never shown.
- **Next run.** `p.policy-line` "Next run Tue 02-09 02:00:00 UTC", the
  server's instant. None for a continuous policy.
- **Continuous.** For a continuous policy, in place of the last and
  the next run (its shipping state and restorable window stand for
  them):
  `p.policy-line` "Restorable window: from Mon 02-01 02:00:00 UTC to
  10:41:00 UTC" (the words "restorable window" a `.term`); none yet:
  "Restorable window: none yet: it starts with a full copy of Orders."
  The head's chip from the policy's `shipping`: "● SHIPPING"
  `.chip-ok` while it reads "shipping"; "△ STOPPED" `.chip-warn` while
  it reads "stopped", from the `shipping_stopped` notice until the
  `shipping_caught_up` one, the catch-up included, and a
  `p.policy-line` "Shipping stopped: log segments wait on Main
  database's disk." (no time: the notice holds it). The window's end
  stays the last segment shipped. The catch-up's notice is the feed's.
- **Broken backup revealed.** While the policy carries the broken mark
  (its `broken`): the row gets `data-broken="true"` and, above its
  buttons, `p.policy-broken`, one sentence whether a test or a restore
  revealed it: "◆ A copy of Orders was found unusable: save this
  policy again to fix its runs" (an image: "A copy of Main database's
  image"), the row's Edit…'s `aria-describedby`. Every policy of the
  revealed data or image carries it, and it goes from all of them when
  the re-read state shows any one saved; a policy of another policy's
  copies never carries it.
- **Back up now.** For the listing's `backup` entry on this policy:
  `.btn .btn-sm` "Back up now", accessible name "Back up now:
  orders-nightly". It sends `POST /v1/games/{id}/actions` `{kind:
  "backup", target: "orders-nightly", params: {}}` at once, with no
  confirmation (a run costs a run, and the estimate said what); the
  button is `aria-busy` until the answer. Accepted: `backups-status`
  says "Backup of orders-nightly started."; the row shows its run once
  the state carries it. Without the entry (a run in progress, a
  continuous policy), no button.
- **Edit.** For the listing's `set_policy` entry: `.btn .btn-sm`
  "Edit…", accessible name "Edit policy orders-nightly". Opens
  [screens/backup-policy](../backup-policy/handoff.md) on this policy.
- **Row refusal.** A refused Back up now shows its words in
  `.field-error` under `.policy-row-actions`, per
  [flows/connection](../../flows/connection/handoff.md#refusals-in-words)
  (Refusals in Words: On a box action, with the policy's id in the
  place of the box label), until the row's buttons are used again or
  another box is selected.
- **Copies and runs toggle.** `.part-more-toggle` "Copies and runs"
  (`aria-expanded`, `aria-controls` its body; closed by default, and
  each row's own; kept open while the box stays selected). Its body,
  `.part-more-body` (ui_common.css 4.26), holds the two tables below.
- **Deleted policy.** A deleted policy whose copies the state still
  lists (kept until their retention, and any lock, ends) keeps a
  `.policy-row` of its own after the others: its id then `span.ink-2`
  "deleted", the line "Runs stopped · its copies are kept until they
  expire", no summary, no run lines, no buttons, and its Copies and
  runs toggle with the copies table only. The row goes with its last
  copy. The No policy sentence still shows when no live policy has its
  source here: the copies are restorable through Restore….

### Copies and Runs

- **Copies table.** `table.data-table.backup-table` in a `.table-scroll`,
  caption "Copies", newest first, columns "Point in time" | "Size" |
  "Where" | "State" | "Locked until":
  - **Point in time cell.** The row's `th scope="row"` (kept in view
    when the table scrolls): the copy's instant, then `span.ink-2`
    "full" or "incremental" (an image's copies say "image").
  - **Where cell.** The destination's label, "Backups"; a removable
    disk's "Removable disk r1 · at Home (offline)", "· in its box
    (online)" while it stays in its box.
  - **State cell.** The copy's chip: "● PROVED" `.chip-ok`, with
    `span.stat-sub` "restores in 1 h 50 min" (the test's measured
    time); "○ UNTESTED" `.chip-neutral`; "◆ FAILED TEST" `.chip-crit`.
    An untested copy is never "OK", and no cell says whether it is
    usable.
  - **Locked until cell.** The lock's end instant, or "not locked".
  - **Long tables.** Beyond `--backup-rows-initial` rows, `.btn
    .btn-quiet .btn-sm` "Show all 14 copies" under the table shows the
    rest (the count is the list's, counted).
  - **No copy.** "No copy yet." in place of the table.
- **Runs table.** `table.data-table.backup-table` in a `.table-scroll`,
  caption "Runs", newest first, columns "Start" | "End" | "Size" |
  "Reported":
  - **Reported cell.** The tool's result as it reported it:
    "succeeded"; "◆ failed: Backups is full" (the run reasons of Last
    run); "skipped: the previous run still ran"; "stopped: the policy
    was changed". The column
    is named "Reported" because the tool may report success for a copy
    that is unusable; the cell never says more than the tool did.
  - **Start cell.** The row's `th scope="row"`: the run's start.
  - **Running row.** End "running", Size "—" until the run ends.
  - **Failed row.** Start, End the instant it failed, Size "—",
    Reported "◆ failed: Backups is full" with the cell
    `data-result="failed"` and the "◆" in `span.glyph`, in crit, as a
    failed Last run's line.
  - **Skipped row.** Start its scheduled time, End "—", Size "—",
    Reported "skipped: the previous run still ran" (no glyph).
  - **Stopped row.** Start, End the instant the change stopped it,
    Size "—" (no copy made), Reported "stopped: the policy was
    changed" (no glyph).
  - **Long runs table.** As the copies, "Show all 30 runs".
  - **No run.** "No run yet." in place of the table.

### Restore and New Policy

- **Restore button.** For the listing's `restore` entry on this box:
  one `.btn` "Restore…" in `part-actions`, for the whole box, whatever
  its policies; accessible name "Restore Main database". It opens
  [screens/restore](../restore/handoff.md). On an encrypted box, or one
  down for a lost array, it is `.btn-primary` and its accessible
  description is the header's encrypted sentence or the array's chip.
  Without the entry, no button.
- **New policy.** For the listing's `set_policy` entry: `.btn .btn-quiet`
  "New policy…" in `part-actions`; it opens
  [screens/backup-policy](../backup-policy/handoff.md) with What preset
  to this box's first data, or its image on a server.
  - **Limit reached.** While the offer's `limit_reached` is true (the
    entry's `ListedAction.policy`): New policy… is `aria-disabled`
    (focusable, opening nothing), described by a `.field-hint` under
    `part-actions`: "This game holds {max_policies} policies, the most
    it can. Delete one to set another." ("This game holds 8 policies,
    …"). Edit… stays.
- **No policy.** When no policy has its source here: `no-policy`,
  `.empty-state`, "No backup policy protects this box." then, when
  the listing offers `set_policy` and the limit is not reached, "New
  policy… sets one." It sits before `part-actions`.

### Held Here, Removable Disks, Last Restore

- **Copies held here.** On a box that is a destination of a policy
  whose source is elsewhere: `h4.group-head` "Copies held here", then
  a `.media-list`, one `.media-row` per such policy, one line per
  source: `span.media-name` "orders-nightly", then " · " and what it
  copies with its count (the reports' list, counted; no size is
  summed), then `.btn .btn-quiet .btn-sm` "Open Main database", which
  selects that box as a map click does:
  - a data's policy: "orders-nightly · Orders from Main database: 5
    copies";
  - an image's: "db-image · Main database's image: 4 copies";
  - a copy policy's: "orders-offsite · copies of orders-nightly: 5
    copies".

  A site box's removable disks show under Removable disks, not here.
- **Removable disks.** On a site box with removable disks:
  `h4.group-head` "Removable disks" (a `.term`, removable disk), then a
  `.media-list`, one `.media-row` per disk in the inventory's order:
  `span.media-name` "Removable disk r1", then " · " and its copy,
  "copy of orders-nightly from Sun 02-07 02:00:00 UTC" or "empty", then
  " · " and where it is:
  - "in its box (online)";
  - "at Home (offline)";
  - "with the courier to Home, arrives Tue 02-09 09:00 UTC · 22 h 18
    min left" (or "back to The office" on a restore's fetch), the
    rail's Wait with its `.wait-left`.

  "online" and "offline" are the lexicon's words, in words, never a
  colour. The disks' part rows stay the Hardware part's.
- **Last restore.** After a restore into this box: `h4.group-head`
  "Last restore", then `dl.facts.data`: "Restored" "Orders from the
  copy of 02:00:00 UTC", "Ended" its instant, "Achieved RPO" "8 h
  20 min · 0.9 GB lost", "Achieved RTO" "3 h 5 min" ("RPO" and "RTO"
  `.term`s). A restore that met an unusable copy: "Outcome" "copy
  unusable: the data is still lost", and no achieved figures. A test
  writes none here: its result is the copy's chip.

### Restore Progress

- **Restore progress line.** A restore, a test or a reinstall running
  into this box shows in `box-progress` ([Components and
  Content](#components-and-content): Progress line), its words from
  the restore's phase, progress, `test`, copy (`policy`, `from`, `at`)
  and expected end, as the
  latest state read or frame gives them, the end worked out again by
  the server on each read, so it moves with the restore
  ([screens/game](../game/handoff.md#stream-to-screen): Durability
  re-read: Expected end):
  - **Phases.** "Restoring Orders from the copy of 02:00:00 UTC ·
    copying · 45% · expected end ≈ 14:20:00 UTC"; the phase words
    "starting", "the courier is bringing the disk back", "copying",
    "replaying the log"; a point-in-time restore names its time: "to
    09:30:00 UTC". The percentage and the end are the server's; the
    end carries "≈", the server's projection, and the line takes each
    new figure as it comes, earlier or later, never counting down on
    its own.
  - **Paused.** "Restore paused: waiting for Backups or a line ·
    copying · 45%" (the copy's destination named, never which of the
    two is down), the bar `data-paused="true"`, no end: the server's
    figure while paused is the end if the way came back now, which
    slides with every frame and promises nothing. It goes back to the
    phase line, with the frame's end, later than before the pause,
    when the restore carries on. A test: "Test paused: waiting for
    Backups or a line · …".
  - **Partial.** "Partial restore of Orders from the copy of
    02:00:00 UTC · copying · 45% · expected end ≈ 14:20:00 UTC"; the
    box is not restoring: it keeps serving, its actions as listed
    (paused: "Partial restore paused: waiting for Backups or a line ·
    …").
  - **No end given.** A read whose restore carries no expected end
    leaves the line stopping after the percentage.
  - **No copy given.** A read whose restore carries no copy leaves
    out "from the copy of …" and keeps the rest of the line:
    "Restoring Orders · copying · 45% · expected end ≈ 14:20:00 UTC".
    The copy is never taken from a notice.
  - **Test.** The restore's `test` true, into this box: "Testing a
    copy of Orders from Main database · copying · 45% · expected end
    ≈ 14:20:00 UTC"; the box keeps serving its own data (an image
    test excepted: it is restoring).
  - **Image.** "Restoring Main database's image from the copy of Sun
    02-07 03:00:00 UTC · copying · 70% · expected end ≈ 11:05:00 UTC",
    then "Booting · up at …" as after a reinstall.
  - **Reinstall.** As v0.4's: "Reinstalling · ends 14:40:00 UTC · 3 h
    58 min left", then the boot.
- **Restore ends.** The restore's notice is the feed's
  ([screens/game](../game/handoff.md#notice-wording)); the state and
  the listing are re-read on it, as on every durability notice that
  starts or ends a run, a test or a restore
  ([screens/game](../game/handoff.md#stream-to-screen): Durability
  re-read): `box-progress` leaves, Last restore shows the outcome, and
  the box's actions come back as listed.

### What the Part Never Shows

- **Hidden without monitoring.** No disk busy share, no write rate, no
  line share, no transfer rate and no untested copy's usability, on
  any line of the part: the reports, copies, estimates and notices
  are the tool's own, and nothing else is drawn.

### Modes

- **Read-only modes.** In Watching, Ended and Game left: no Back up
  now, Edit…, Restore… or New policy… (and no Open of another box's
  dialog); the tiers, rows, tables, held copies, disks and last
  restore stay, the Copies and runs toggle included.
- **[v0.6 changed]** **While reconnecting.** Back up now, Edit…, Restore… and New policy…
  are `aria-disabled`, each described by `reconnect-hint` under the
  actions' head (as Set an alert); the rows keep the last
  state, marked nothing.
- **Selection changes.** `backups-status` empties and each row's toggle
  closes when another box is selected.

## History Chart

**[v0.6 changed]** **Where used.** The one history chart of the UI: every
graph of the observability window
([screens/observability](../observability/handoff.md#graphs-of-a-box)),
without its chart head there, the
unbilled hosting in [screens/costs](../costs/handoff.md), and customers,
each segment's customers, MRR and cash in
[screens/customers-and-cash](../customers-and-cash/handoff.md). Each
use names its caption, observable and value kind (percent, count, money,
duration, rate); everything else is here.

Two more uses, in
[screens/customers-and-cash](../customers-and-cash/handoff.md): each
segment's tickets and the company's social mentions, counts.

```
history-chart          (figure .stack, aria-labelledby the caption's id)
├─ chart-head          (figcaption .chart-head: caption and range switch)
│  ├─ caption          (span data-part="caption", with an id: e.g. "CPU utilisation", term marked by the using screen)
│  └─ range            (.seg-control .view-switch, role="toolbar", aria-label "Range for CPU utilisation")
│     └─ .seg-option ×4   "1 h" · "6 h" · "24 h" · "14 d"   (aria-pressed)
├─ cursor-readout      (.data .ink-2; only while a cursor is shown)
├─ plot                (svg .chart, tabindex 0, role="slider"; data-stale while not current;
│                       in Empty and Error, a div.chart-message in its place)
│  ├─ .chart-plot, .chart-gridline, .chart-axis-label
│  ├─ .chart-zero      (money that goes below zero)
│  ├─ .chart-gap       (each gap)
│  ├─ .chart-line      (the series)
│  ├─ .chart-point     (a lone valued minute between two gaps)
│  ├─ .chart-threshold + .chart-threshold-label  (each player rule)
│  └─ .chart-cursor
└─ summary             (p .chart-summary, id referenced by the plot's aria-describedby)
```

- **[v0.6 changed]** **Data.** `GET /v1/games/{id}/history/{observable}?from=&to=`: one
  sample per game minute, its value if any and how it arrived, by the
  names of
  [screens/observability](../observability/handoff.md#states-of-a-figure),
  from the start
  of the range to the game's current time. The chart draws samples as
  they are; it computes no game figure.
- **Chart head.** `.chart-head` is the figure's `figcaption`, its first
  child (a `figcaption` is a direct child of its `figure`): the caption
  on the left, in a `span`, the range switch on the right. The figure
  is labelled by the caption's `span` (`aria-labelledby`), so its
  accessible name is the caption alone, without the range options.
- **Range.** `.seg-control .view-switch` of four `.seg-option`: "1 h",
  "6 h", "24 h", "14 d"; "24 h" pressed by default. Each chart keeps its own range for
  as long as the game screen is open. Choosing a range re-reads the
  series for it.
- **Y axis.** Two labels, `.chart-axis-label`, at the top and bottom of
  the plot, in a gutter at its left, and a `.chart-gridline` at each
  (placement: ui_common.css 6).
  - **[v0.6 changed]** **Percent.** Always 0% to 100%, but for an error
    rate, a share expected near zero: as a count, from 0% to its rounded
    top, at most 100%.
  - **[v0.6 new]** **Duration and rate.** As a count, from "0 ms" or
    "0/s"; a duration's step in milliseconds.
  - **Count.** From 0 to the top: the larger of the range's highest
    sample and the highest threshold drawn, rounded up to a multiple of
    a step, the step being the largest of 1, 2, 5, 10, 20, 50… (1, 2 or
    5 × a power of ten) that is at most a fifth of that value, and never
    below 1 (presentation). 11 customers give a step of 2 and a top of
    12; a top is never below 1.
  - **Money.** As a count, from $0: $539.00 gives a step of $100 and a
    top of $600.00; $1,262.87 a step of $200 and a top of $1,400.00.
    When a sample or a threshold in the range is below zero, the axis
    runs from that lowest value, rounded down to a multiple of the same
    step, and `.chart-zero` is drawn at $0 with the label "$0".
- **X axis.** `.chart-axis-label` at the left and right ends, under the
  plot, written
  per [screens/game](../game/handoff.md#formats): for 1 h, 6 h and 24 h
  a Short time, "10:42:00 UTC" ("Mon 01-11 10:42:00 UTC" on an earlier
  game day than the clock's); for 14 d a Date, "Mon 2027-01-04". The
  right end is the game's current minute.
- **Series.** `.chart-line`, one point per minute, joined; a `null`
  breaks the line.
- **[v0.6 new]** **Series starts later.** Minutes before the figure was
  first read, which the server tells apart from a gap, are a
  `.chart-before` band with "not monitored before 14:00"
  (`.chart-before-label`): never a `.chart-gap`. The summary says "Read
  since 14:00:00 UTC." Monitoring cancelled ends the series the same way:
  "not monitored since 14:20", and the summary "Not monitored since
  14:20:00 UTC."
- **[v0.6 new]** **No requests.** A minute read with no request breaks the
  line, with no band and no words in the plot. The readout there: "03:10:00
  UTC · no requests". The summary, after the figures: "No requests for 3 h
  20 min in all."; when the last minute is one, "last no requests"; when
  every minute read is one, "Last 24 h to 10:42:00 UTC: no requests."
  Where the words differ (no answer, no policy) the server's are used.
- **Lone minute.** A valued minute between two gaps is a `.chart-point`,
  so it shows although no segment joins it.
- **[v0.6 changed]** **Gaps.** Each gap, a run of consecutive `stopped` minutes, is a
  `.chart-gap` band, the plot's full height, from half a minute before
  the gap's first minute to half a minute after its last (a one-minute gap is
  one minute wide): a gap, hatched, never a line at zero. Every chart
  draws the stopped minutes its series holds, whatever its value kind;
  money and counts hold none. A minute without a value for another reason
  is open ground, never hatched (Series starts later; No requests).
- **[v0.6 changed]** **Coarse ranges.** When a range has more minutes than the plot has
  pixel columns (6 h and up at rail width), each column draws the
  lowest and highest sample of its minutes as a vertical stroke of the
  line, so a one-minute spike survives; a column holding any stopped
  minute also draws its `.chart-gap` band, so a short gap is never
  averaged away.
- **Thresholds.** For each of the player's alert rules whose condition
  compares this observable with a number (`app.cpu>80`, `customers<9`,
  `cash<100.00`), a `.chart-threshold` dashed line at that number across
  the plot, with `.chart-threshold-label` at its right end.
  **[v0.6 changed]** The line is dashed for a critical rule, dotted for a warning
  (`data-level="warning"`); the label is the level's glyph and the value,
  "▲ 95%" or "! 80%", with "avg 5 min" when the rule watches an average.
  Two labels that would overlap: the lower one goes under its line.
  A `=nodata` rule draws no line. Lines follow the
  rules as they are set and deleted.
- **[v0.6 changed]** **Cursor.** Hovering the plot, or moving the keyboard cursor, shows
  `.chart-cursor` at that minute and `cursor-readout` "03:10:00 UTC ·
  23%" (the minute as a Short time,
  [screens/game](../game/handoff.md#formats)), or "· stopped" in a gap.
  Leaving the plot with the pointer
  hides the hover cursor; a keyboard cursor stays until the plot loses
  focus.
- **Keys.** The plot is one tab stop, `role="slider"`, `aria-valuetext`
  the readout's words. On focus the cursor is on the last minute. Left
  and Right move one minute; Shift+Left and Shift+Right one hour; Home
  the first minute of the range; End the last. The range toolbar is one
  tab stop; Left and Right move between its options, Enter or Space
  chooses.
- **[v0.6 changed]** **Summary.** `summary`, `.chart-summary`, visible under the plot and
  the plot's `aria-describedby`: "Last 24 h to 10:42:00 UTC: min 12%,
  max 88%, last 23%." then each gap, newest first: "Stopped
  from 03:00:00 UTC to 03:25:00 UTC." Every time in it is a Short time
  ([screens/game](../game/handoff.md#formats)), so one on an earlier
  game day than the clock's gains its weekday and month-day: "Stopped
  from Mon 01-11 23:50:00 UTC to 00:10:00 UTC." Min, max and last
  are samples of the series, picked, not computed. Over five gaps, the
  five newest, then "And 3 earlier gaps." ("And 1 earlier gap.") When the
  last minute is no data, the summary opens "Stopped. Last reading 23% at
  10:20:00 UTC." and leaves "last" out. When no minute in the range has a
  value: "Stopped for the last 24 h." and nothing else.
- **[v0.6 changed]** **Value words.** Per [screens/game](../game/handoff.md#formats)
  (Formats: Percentage; Amount; Duration of a request; Rate): percent
  "23%"; count "10"; money "−$12.00"; duration "240 ms"; rate "41.2/s".
  The readout, the summary and the axis use the same words.
- **Following the game.** While the chart is on screen and the game
  runs, it re-reads the series from its last minute to the game's
  current minute whenever a frame closes a new minute, at most once per
  real second; the range's left edge moves with it. A cursor on the last
  minute stays on the last minute; a cursor elsewhere stays on its
  minute, and goes to the first minute when its minute leaves the range.
  A chart that is not displayed (another tab) does not re-read until it
  is shown. A failed follow-up read keeps the series shown and changes
  nothing on screen; the next minute reads again. Only a failed full
  read (the first, a range change, Try again) shows Error.
- **Loading.** The first read shows the chart frame with a `.skeleton`
  block the size of the plot and the range toolbar usable; after
  `--skeleton-label-after`, the summary reads "Loading…". A range change
  keeps the old series until the new one arrives.
- **Error.** A `div.chart-message` in the plot's place holds a
  `p.ink-1` "Could not load the CPU utilisation
  history." (the caption's words, lower case but for "CPU", "MRR" and
  a box's or segment's label: "the cash history", "the customers in
  Bakeries history") and under it `.btn .btn-sm` "Try again"; the
  range toolbar stays usable. That "Try again" waits while a connection
  is on its way, and reads in Game left and Ended
  ([screens/game](../game/handoff.md#a-failed-parts-try-again)); while
  it waits, a `.field-hint` under it says why: "Connecting…" or
  "Reconnecting…".
- **Younger than the range.** When the game began after the range's
  start, the x axis starts at the game's first minute and its left label
  is "start"; the pressed range stays; the summary opens "Since the
  start, Mon 2027-01-04 · 00:00:00 UTC:" (Formats: Game instant). Before the game, nothing is drawn: it
  is not a gap.
- **Empty.** Before the game's first minute has a sample: a
  `div.chart-message` in the plot's place holds "No history yet: the
  first minute is recorded at 00:01:00 UTC." (the game's first minute,
  as a Short time).
- **Not current.** While reconnecting, after `--stale-after` without a
  frame, the plot has `data-stale="true"` (`.chart[data-stale="true"]`:
  its line in ink-3), the summary gains "Not current: reconnecting.",
  and the chart stops re-reading until the state has been read again.
  While Reconnecting or Server unreachable, a chart's Error "Try again"
  is `aria-disabled="true"`, described by its `.field-hint`
  "Reconnecting…", as a failed journal's
  ([screens/game](../game/handoff.md#a-failed-parts-try-again)); the
  chart is read again once the state has been.

## Omniscient Readings

> (proposed) What this panel adds when the UI gains an
> omniscient view for an author; not in the player's game.

- **IO gauge.** On a box with disk I/O (a database, object storage),
  `gauge-io` labelled "IO", the disk's busy share, after DISK, with
  its range line and its I/O backlog: "Range 40 to 97% · backlog 212
  calls".
- **Data sizes.** Each data's `li` adds its size: "Orders ·
  data.orders · 31.4 GB".
- **Lanes through it.** The Lanes view's filter on this box shows each
  lane's offered and admitted calls per second
  ([screens/lanes](../lanes/handoff.md#omniscient-readings)); the panel
  repeats none of them.
- **No state colour.** Every omniscient figure is neutral, as the
  player's gauges.

## Focus and Keyboard

- **Selecting a box.** Focus stays where the player selected it (the box
  on the map); the game screen announces the selection and opens this
  tab.
- **Deselect.** Activating "Deselect" moves focus to the box on the map
  that was selected.
- **Escape.** Escape in the panel deselects (the game screen's rule),
  except when a select is open, a term tip is open, the dialog is
  open, or focus is in an open repair form: those close first. Its
  deselection moves focus to the box on the map, as Deselect: the
  panel it was in is replaced by `box-none`.
- **Restart accepted.** Focus moves to `progress-text`, since the restart
  button leaves with the re-read listing.
  - **No progress line.** When the state carries no action in progress
    after an accepted restart (a remote restart on a site box that
    could not reach it), focus stays on the restart button while the
    listing offers it, else moves to the `.array-summary`
    (`tabindex="-1"`), so it is never dropped to the page.
- **Restart refused.** Focus stays on the restart button; its
  `.field-error` is read through `aria-describedby` and announced in the
  game screen's polite live region.
- **Refused control gone.** When the re-read listing removes the control
  that holds focus (or "Review resize…", focus's place after a refused
  resize), focus moves to the refusal's words under the actions' head
  ([Components and Content](#components-and-content): Action refusal),
  so it is never dropped to the page. If the player has moved focus
  elsewhere by then, it stays there. When a later re-read offers the
  action again while focus is on those words, focus moves to the
  returned control, which the words now sit under and describe.
- **Dialog opens.** Initial focus on "Cancel"; tab order: the alert
  slot's Acknowledge buttons, Cancel, Resize; focus stays in the dialog.
- **Dialog closes.** On Cancel or Escape, focus returns to "Review
  resize…"; on an accepted resize, to `progress-text`; on a refused
  resize, to "Review resize…".
- **Acknowledge in the dialog.** After the row leaves, focus moves to
  "Cancel". A new row never takes focus.
- **[v0.6 changed]** **Set an alert.** Opens the observability window on
  this box with the form open on the figure Components and Content names
  (Set an alert); focus in the
  form's warning value. With an unfinished form open in the window, the
  window opens on it instead and asks its discard question
  ([screens/observability](../observability/handoff.md#focus-and-keyboard):
  Discard question).
- **[v0.6 changed]** **Alert rules line.** Opens the window on this box;
  focus on the first card with a rule.
- **[v0.6 changed]** **Pinned graphs stops.** All graphs, each graph's
  name; the charts are images, not stops.
- **Open site.** Selects the site and shows the Site
  tab; focus moves to the rail's tab panel (`tabindex="0"`, named by
  its tab, "Site"), at the panel's top, as the Site tab's "Open box"
  does the other way; never left on a control that has gone.
- **Rebuild accepted.** Focus stays on "Rebuild array"
  while the re-read listing still offers it; when the button leaves,
  focus moves to the `.array-summary` (`tabindex="-1"`), whose chip
  then reads what the view gives.
- **Rebuild refused.** As Restart refused: focus stays
  on the button, its `.field-error` read through `aria-describedby`;
  when the button leaves, Refused control gone applies.
- **Part rows.** Their tab order, "More info", their
  actions and their repair form's focus are
  [screens/site](../site/handoff.md#part-row)'s (Part Row;
  [Repair Form](../site/handoff.md#repair-form)). Escape inside an open
  repair form acts on the form (its Cancel), not on the selection.
- **Back up now.** Accepted: focus stays on the button
  while the re-read listing offers it; when it leaves (the run in
  progress), focus moves to the row's `.policy-id`
  (`tabindex="-1"`). Refused: focus stays on it, its `.field-error`
  read through `aria-describedby`.
- **Editor closes.** On Cancel or Escape, focus returns
  to the button that opened it (Edit… or New policy…). On a save
  accepted, to the saved policy's `.policy-id` once the re-read state
  shows its row (a new policy's row included). On a delete accepted, to
  the part's `h3` "Backups" (`tabindex="-1"`).
- **Restore dialog closes.** On Cancel or Escape, focus
  returns to Restore…. On a restore into this box accepted, to
  `progress-text` once the state carries it. On a test accepted, to
  Restore…, and `backups-status` says "Test started on Replica
  database."
- **Copies and runs toggle.** Enter or Space opens and
  closes it; focus stays on it. "Show all 14 copies" moves focus to
  the first row it added (`tabindex="-1"`).
- **Open a source box.** "Open Main database" under
  Copies held here selects that box; focus moves to the rail's tab
  panel, as Open site does.
- **[v0.6 changed]** **Tab order.** Header, the pinned graphs, then the
  Hardware part (Open site, each part row, the free bay row's Install
  a part, Rebuild array), then the actions, then the backups part
  (each policy row's term, Back up now, Edit…, Copies and runs and its
  tables' Show all; Restore…, New policy…; Open buttons of Copies held
  here), in the layout tree's order.

## Responsive Behavior

- **Compact.** `--rail-w` narrows; the specs `dl` keeps two columns; the
  resize `.select` takes the field's full width; the dialog keeps
  `--dialog-w`. The site line's "Open site" wraps under its text; the
  `.array-summary`'s chip wraps under the level and count; the part
  rows per [screens/site](../site/handoff.md#part-row).
  - **Backups at compact.** The policy row's head chip
    wraps under the id; its buttons wrap; the copies and runs tables
    scroll sideways in their `.table-scroll`, the point in time kept in
    view; a `.media-row` wraps after its name.
- **Standard.** As designed.
- **Wide.** `--rail-w` widens; nothing reflows.
- **[v0.6 changed]** **Short.** Each pinned graph is one line, its name
  (`--pin-name-w`), its chart (`--pin-chart-h`) and its value, so that a
  cloud box with three pinned graphs keeps Restart in view with one critical
  row in the strip (measured on the specimens at `bp-min`); with
  more above the tab, a short scroll reaches it.
- **[v0.6 changed]** **Projection mode.** Tokens only: type,
  `--pin-chart-h`, `--stroke-chart` and the focus ring grow.
  - **Backups projected.** Tokens only; the run lines
    and tables use ink-2, kept legible. The tables scroll sideways at
    every width in Projection.

## States

- **No box selected.** `box-none` only; the dialog cannot be open.
- **[v0.6 changed]** **Empty.** The actions show `actions-none`; the alert rules line shows
  "No alert rules on this box."; nothing pinned per
  [Pinned Graphs](#pinned-graphs).
- **[v0.6 changed]** **Loading.** The header, size, share and pinned values come from data the
  game screen already holds and show at once; the actions show two
  `.skeleton` rows until the listing arrives, with a `p.loading-line`
  "Loading…" after `--skeleton-label-after`; each chart per its Loading.
  The Hardware part's site line, array summary and part rows show at
  once; its listing controls (Rebuild array, Install a part, the part
  rows' actions) appear when the listing arrives.
- **Error.** A failed listing read: `box-actions` holds a `.load-error`,
  "Could not load the actions for this box." with `.btn .btn-sm` "Try
  again"; the rest of the panel keeps working. Charts per their Error.
  The Hardware part keeps its rows without their listing controls; the
  one "Try again" reads the listing for both.
- **Refused.** The refusal's words under the action that caused it, or
  under the actions' head when the re-read listing no longer offers it
  ([Components and Content](#components-and-content): Action refusal).
- **[v0.6 changed]** **No data.** Each pinned graph says "■ stopped" and
  its chart draws the gap. Nothing else changes: the actions stay
  as listed.
- **[v0.6 new]** **No reading yet.** "○ no reading yet", an empty plot.
- **[v0.6 changed]** **Disk full.** Nothing marks it beyond a pinned disk
  usage at "100% · of 50 GB": the panel
  draws no warning the player did not set. A rule on `<box>.disk`
  shows it as any alert.
- **[v0.6 changed]** **Not monitored.** Per
  [Pinned Graphs](#pinned-graphs) (Not monitored pin; Nothing to pin).
- **[v0.6 changed]** **Action in progress.** `box-progress` shown, under the header; the
  actions are as listed (normally `actions-none` "Actions return when
  the box is up."); the pinned graphs show what the frames carry, usually no
  data while the box is down. On the `action_completed` notice
  `box-progress` leaves, and the panel re-reads the state (the new size
  and price) and the listing.
- **[v0.6 changed]** **Restoring.** A full, point-in-time or image restore
  into the box runs: the progress line and bar show its phase,
  progress and expected end ([Backups](#backups): Restore progress
  line); the box serves
  nothing, and its pinned graphs show what the frames carry; restart and resize are
  not offered, and `actions-none` says "Actions return when the
  restore ends." In the backups part, Restore… is not offered while
  it runs (one restore or test per box); Back up now and Edit… stay
  as the listing offers them.
- **[v0.6 changed]** **Partial restore.** A partial restore into the box
  runs: its progress line ([Backups](#backups): Restore progress line:
  Partial); the box keeps serving, pinned graphs and actions as usual; only
  Restore… is not offered while it runs.
- **[v0.6 changed]** **Encrypted.** The header's `encrypted-line`; the box
  is down, so its pinned graphs show "■ stopped"; restart
  and resize not offered, `actions-none` says how to bring it back;
  Restore… is the part's `.btn-primary`. Once an image restore runs,
  Restoring applies beside the line; a reinstall shows as Action in
  progress, "Actions return when the box is up."; at its end the
  line goes, and a database comes back empty: its data is restored next
  ([flows/protect-and-restore](../../flows/protect-and-restore/handoff.md)).
- **Testing.** A test into this box runs: the progress
  line "Testing a copy of Orders from Main database · …"; a data test
  leaves the box serving and its actions as listed; an image test makes
  it restoring until the test ends. The source box's panel shows
  nothing of the test but its copy's chip when it ends.
- **No policy.** The backups part shows its
  `no-policy` sentence ([Backups](#backups): No policy); Restore…
  shows only if the listing offers it.
- **Held.** Nothing changes here: holding concerns the speed only, and
  the actions stay usable.
- **[v0.6 changed]** **Not known.** A part's status or the array's state the
  player cannot see reads "? NOT KNOWN" in `.chip-unknown`: never
  "working", never "ok", never blank, never a stopped figure's
  hatch. A rebuild's bar and end follow the box's `action`, the
  player's own rebuild included, whatever the chip says.
- **Waiting on a supplier.** A repair ticket open on one
  of this box's parts, or a part awaited, shows on its part row as
  [screens/site](../site/handoff.md#part-row) says; the repair ticket
  rows themselves are the Site tab's. A swap waiting for the player's
  arrival shows on its part row from the part's `pending`
  ([screens/site](../site/handoff.md#part-row): Pending swap).
- **[v0.6 changed]** **No data on a site box.** "■ stopped" is the
  same whether the box is down or cannot be reached; the Hardware part
  shows what the view knows, and nothing in the panel says which.
- **[v0.6 changed]** **Watching.** `box-actions`, `set-alert` and the dialog are absent; the
  rest is complete, the progress line included. The Hardware part is
  read-only: "Rebuild array", "Install a part" and the part rows'
  actions and repair forms are absent; "Open site" and "More info"
  stay, and the free bay row keeps its name. The backups part is
  read-only ([Backups](#backups): Read-only modes); the editor and the
  restore dialog cannot open, and one open when the mode begins closes
  without sending.
- **Ended.** As Watching; charts stop following. A failed actions
  listing is not shown (the actions are absent); a chart's "Try again"
  reads ([screens/game](../game/handoff.md#a-failed-parts-try-again):
  Ended).
- **Game left.** As Watching, until the game is joined again. The
  charts read their history as in Ended, with no connection to wait
  for, and a chart's "Try again" reads
  ([screens/game](../game/handoff.md#a-failed-parts-try-again): Game
  left).
- **[v0.6 changed]** **Reconnecting.** Every control that changes the game (restart, the
  resize select and "Review resize…", Other action's button, "Set an
  alert", the dialog's Resize and Acknowledge; in the Hardware part,
  "Rebuild array", "Install a part", the part rows' actions and an open
  repair form's confirm; in the backups part, Back up now, Edit…,
  Restore… and New policy…), and the "Try again"
  of a failed actions listing, is `aria-disabled`, described by
  `reconnect-hint`, one `.field-hint` "Reconnecting…" under the
  "Actions" head (the "Set an alert" button, in another panel,
  points to the same hint). A control keeps its own hint as well:
  Restart's description is "Reconnecting…" then "The box is down while
  it restarts."; after
  `--stale-after` the pinned values and the size's monthly price go stale
  (`data-stale="true"` on each `.figure`, "last known 84%", and on the
  price's `.panel-figure`); the charts per their Not current.
- **Server unreachable.** As Reconnecting.
- **Connecting.** The controls follow the screen's mode. A failed
  actions listing's "Try again", when `box-actions` is shown, is
  `aria-disabled="true"`, described by `reconnect-hint` with the words
  "Connecting…"; nothing else in the actions is disabled for it. A
  chart's "Try again" waits with "Connecting…"
  ([screens/game](../game/handoff.md#a-failed-parts-try-again):
  Connecting).
- **[v0.6 changed]** **Limit reached.** "Set an alert" is `aria-disabled` exactly
  when the alert rules screen's "New alert" is, with the same
  reason as its `.field-hint`
  ([screens/alert-rules](../alert-rules/handoff.md), States: Limit
  reached).
