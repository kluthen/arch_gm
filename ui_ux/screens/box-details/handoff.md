# Box details: handoff

> **Changes since v0.4**
> - *Changed:* the Data part, the backups' place, the disk chart in the order ([Layout Tree](#layout-tree): Order; Data and backups)
> - *Changed:* object storage's and a NAS's kind words ([Components and Content](#components-and-content): Kind tag)
> - *Changed:* the DISK gauge and its capacity line ([Components and Content](#components-and-content): Gauges)
> - *New:* the Data part ([Components and Content](#components-and-content): Data)
> - *New:* the backups' place on every box ([Components and Content](#components-and-content): Backups place)
> - *Changed:* cloud object storage's size and price ([Components and Content](#components-and-content): Size and price; Specs)
> - *Changed:* the disk usage history chart ([Components and Content](#components-and-content): History charts)
> - *New:* the disk in use on the resize offer, and the sizes too small for it marked ([Components and Content](#components-and-content): Resize)
> - *New:* the disk in use beside a resize, and a resize below the data refused ([Resize Confirmation](#resize-confirmation): Comparison; Refused)
> - *New:* the omniscient readings, proposed ([Omniscient Readings](#omniscient-readings))
> - *Changed:* the states of a box whose disk is full or holds no data ([States](#states): Disk full)
> - *Removed:* nothing

The rail's "Box" tab panel in `rail-tabs` ([screens/game](../game/handoff.md)):
the selected box's header, the player's action in progress, gauges,
actions, alert rules, size and price, share of the monthly cost, and
history; and the resize confirmation dialog. The game screen owns
selection and tab switching; this panel shows whatever box is selected.
The [History Chart](#history-chart) section is the one specification of
the history chart, used here and by [screens/costs](../costs/handoff.md)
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
   │  └─ deselect                 (.btn .btn-quiet .btn-sm)
   ├─ box-progress                (.panel .stack; only while the player's action is in progress)
   │  ├─ progress-text            (p .data, tabindex -1)
   │  └─ .progress > .progress-fill
   ├─ box-gauges                  (.panel .stack)
   │  ├─ .panel-head "Utilisation"
   │  ├─ gauge-cpu                (.gauge) + range line (.stat-sub)
   │  ├─ gauge-mem                (.gauge) + range line (.stat-sub)
   │  └─ gauge-disk               (v0.5 new; .gauge) + range line and capacity (.stat-sub);
   │                              each gauge only for a metric the player view grants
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
   ├─ box-backups                 (v0.5 new; .panel; every box kind: kept for the durability part, not drawn in this part)
   ├─ box-alert-rules             (.panel .spread)
   │  ├─ rules-line               (a .link, or p when no rule)
   │  └─ new-rule                 (.btn .btn-quiet .btn-sm; absent in Watching, Ended, Game left)
   ├─ box-size                    (.panel)
   │  ├─ .panel-head "Size" + .panel-figure (monthly price)
   │  └─ specs                    (dl.facts.data)
   ├─ box-data                    (v0.5 new; .panel .stack; database and object storage only; see Data)
   │  ├─ .panel-head "Data" + .panel-figure (capacity)
   │  └─ data list                (ul.stack: one li per data the box holds, by name)
   ├─ box-share                   (.panel .stack)
   │  ├─ .panel-head "Share of monthly cost"
   │  ├─ share-text               (p .data)
   │  └─ .share-bar               (aria-hidden)
   └─ box-history                 (.panel .stack-lg)
      ├─ history chart: CPU       (see History Chart)
      ├─ history chart: memory
      └─ history chart: disk      (v0.5 new; database and NAS only)
resize-confirmation               (.dialog, modal; see Resize Confirmation)
```

- **Order.** The order above is fixed: what the box is, what the player's
  action is doing to it, how it is doing, its hardware when it stands on
  a site, what can be done, then the slower reading. For a box without a
  site, in the default display mode, the actions sit above
  the fold at `bp-min` × `bp-short` whenever no action is in progress.
  In Projection mode at compact, with a firing alert row in the strip,
  the actions may need a scroll; the panel's one scroll keeps them
  next after the gauges.
  - **Site box.** For a box on a site, the Hardware part sits between
    the gauges and the actions, so restart may need a scroll at
    `bp-min` × `bp-short` (proposed): a site box's incident is often a
    part, and its repair starts in the Hardware part.
  - **[v0.5 new]** **Data and backups.** The Data part is slower
    reading, after the size; the backups' place follows the actions,
    as a policy and its two buttons are things the player does.
- **One scroll.** The whole panel scrolls inside `.layout-rail-scroll`;
  no part of it scrolls on its own, and the dialog is outside the rail.

## Components and Content

- **Data sources.** Kind, label, id, size and specs from the state's
  boxes (`GET /v1/games/{id}`); the monthly price and the total monthly
  cost from the state's costs block; gauges from the stream's frames;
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
- **No box selected.** `box-none`, `.empty-state`: "No box selected.
  Select a box on the map to see its gauges, its actions and its
  history." The word "box" in "No box selected." is a `.term` (box).
- **[v0.5 changed]** **Kind tag.** `.kind-tag` with the box's kind in
  words: `server` "server", `database` "database", `object_storage`
  "object storage" in the cloud and "NAS" on a site (the words "object
  storage" and "NAS" each a `.term`); any other kind shows its id. The
  uppercase comes from `.kind-tag`, not the string.
- **Title.** `h2` in `.panel-figure`: the box's label ("App server").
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
  Site tab writes it. A `rebuild` has no progress line: the box serves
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
- **Gauges.** `gauge-cpu` labelled "CPU" and `gauge-mem` labelled "MEM",
  `.gauge`, with the same data and states as the box's gauges on the map
  ([screens/game](../game/handoff.md)): last value "23%", the whisker
  from the frame's min to max, "⊘ no data" on a hatched track for no
  data, `data-state="alert"` while one of the player's rules on that
  metric is firing, with "▲" before the value while its alert is
  unacknowledged and "△" once acknowledged. The panel head
  "Utilisation" is marked as a term.
  - **[v0.5 new]** **Disk gauge.** `gauge-disk` labelled "DISK" on a
    database or a NAS (`<box>.disk`: the share of its capacity its
    data fills), the same gauge: neutral at any value, 100% included
    (a full disk fails writes; the game shows it only through what
    customers feel and the player's own rules). Its range line adds
    the capacity: "Range 61 to 62% · of 50 GB" (the size's disk, or
    the array's usable capacity); with no data, "No data · of 50 GB".
    The UI computes no GB in use. "DISK"
    is marked as a term (disk usage) on its first gauge.
  - **[v0.5 new]** **No metric.** Cloud object storage has no gauge:
    `box-gauges` holds `p.ink-2` "⊘ not monitored: no basic sensor
    reads object storage." ("not monitored" a `.term`).
  - **Range line.** Under each gauge, `.stat-sub`: "Range 18 to 31%"
    from the frame's min and max, per
    [screens/game](../game/handoff.md#formats) (Formats: Percentage);
    "No data" when the value is no data. It is the gauge's accessible
    description.
- **Hardware.** `box-hardware`, a `.panel .stack-lg`
  shown only when the box has a `site` in the player view, after the
  gauges and before the actions. Its `.panel-head` "Hardware". Every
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
- **[v0.5 changed]** **Resize.** For a listing entry of kind `resize`: a `.field` whose
  `.field-label` is the entry's `label` ("Resize App server"), then a
  `.select` labelled "New size" (`aria-label`) whose options are the
  entry's `params.size` enum values in the listing's order, each worded
  "vm-2 · 2 vCPU · 4 GB · $30.00/mo"; the first is chosen by default.
  Then `.btn` "Review resize…", which opens the
  [Resize Confirmation](#resize-confirmation) for the chosen size. When
  the enum is empty: `.field-hint` "No other size is available for this
  box." and no button.
  - **[v0.5 new]** **Disk in use.** On a box with a DISK gauge, the
    offer shows its disk in use (copies kept on the box included), as
    the server gives it from the gauge's last minute: a `.field-hint`
    between the label and the select, "Disk in use: 31 GB of 50 GB
    (62%)". Each option adds its disk before its price, "db-2 · 2 vCPU
    · 4 GB · 80 GB disk · $30.00/mo". The UI computes neither figure.
    When the gauge shows no data: "Disk in use: no data", and nothing
    is marked.
  - **[v0.5 new]** **Too small.** A size the server marks as unable to
    hold the disk in use stays in the select, `disabled`, its words
    ending "· too small for 31 GB in use"; the select's
    `aria-describedby` is the Disk in use hint. The default is
    the first size not marked; when every size is marked, the select
    stays (showing them), "Review resize…" is absent and a
    `.field-hint` says "No size offered has a disk that holds the data
    in use." CPU and memory are not annotated.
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
- **Alert rules line.** `rules-line`, counting the player's rules whose
  condition names this box's `cpu` or `mem`:
  - **No rule.** `p .ink-2` "No alert rules on this box.", the words
    "alert rules" marked as a term (alert rule).
  - **Rules.** `.link` "Alert rules on this box: 2", then, when any
    applies, " · ▲ 1 firing" (firing, unacknowledged) and " · △ 1
    acknowledged". It opens the Alerts tab
    ([screens/alert-rules](../alert-rules/handoff.md)). A link's own
    words carry no term (`screens/glossary`, The Marking Rules: Never
    on a control's own label).
- **New rule on this box.** `.btn .btn-quiet .btn-sm` "New rule on this
  box": opens the Alerts tab's new-rule form with the observable
  prefilled to this box's CPU (`app.cpu`).
- **[v0.5 new]** **Data.** `box-data`, on a database and on object
  storage only, after the size: `.panel-head` "Data" (a `.term`:
  data size) with the capacity in `.panel-figure`: "50 GB", "8 TB" on a
  NAS, "No limit" on cloud object storage. Then one `li` per data the
  box holds, as the player view lists it, in its order: its label,
  "Orders", then `span.data .ink-2` "data.orders" (as policies and
  observables name it), and `.field-hint` under the list: "Each data
  grows with every write. When the disk is full, writes fail and reads
  go on." (on a cloud box: "Billed per GB stored, on the 1st."). A
  data's own size is not shown to the player. A box holding no data:
  "No data stored yet."
- **[v0.5 new]** **Backups place.** `box-backups`, on every box kind
  (a server, a database, object storage), right after the actions: the
  place the durability part fills with the box's backup policy in one
  summary line and its two actions, "Back up now" and "Restore".
  Nothing is drawn there in this part; the order keeps the place so
  the panel's order never changes when it arrives.
- **Size and price.** `.panel-head` "Size" (marked as a term), with the
  box's monthly price from the costs block in `.panel-figure`:
  "$15.00/mo".
  - **[v0.5 new]** **Billed per GB.** Cloud object storage has no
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
  - **[v0.5 new]** **Storage specs.** Object storage has no size:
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
- **[v0.5 changed]** **History charts.** One history chart
  ([History Chart](#history-chart)) per metric the box has, in the
  gauges' order: "CPU utilisation" (`<box>.cpu`), "Memory utilisation"
  (`<box>.mem`), "Disk usage" (`<box>.disk`, a database or a NAS),
  percentages. Cloud object storage has none: `box-history` is absent.
- **Figures.** Money is written per
  [screens/game](../game/handoff.md#formats) (Formats: Amount):
  "$1,250.00", "−$12.00"; a figure is never rounded or recomputed.

## Resize Confirmation

The `.dialog` (modal, `showModal`) opened by "Review resize…". Its
backdrop covers the alert strip, so it carries the firing alerts itself.

```
resize-confirmation  (.dialog, aria-labelledby its head)
├─ .dialog-alert-slot     (firing, unacknowledged alerts; empty: hidden)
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
  - **[v0.5 new]** **Disk in use row.** On a box with a DISK gauge, a
    row "Disk in use" after "Disk": "Now" "31 GB of 40 GB", "New size"
    "31 GB of 80 GB", the server's figure beside each disk; "no data"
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
- **[v0.5 changed]** **Refused.** The dialog closes and the refusal's
  words show under the resize action ([Components and
  Content](#components-and-content): Action refusal). A size whose disk
  is smaller than the data (grown since the offer, or not marked for
  want of data) is refused in words
  ([flows/connection](../../flows/connection/handoff.md#refusals-in-words):
  Data larger than the disk), the server's backstop behind the marks.
- **Alert slot.** `.dialog-alert-slot` holds one `.alert-row` per firing,
  unacknowledged alert, as in the alert strip
  ([screens/game](../game/handoff.md)), each with its `.btn-alert`
  "Acknowledge" and without the strip's "Rules" (it would switch a tab
  behind the modal); its parts wrap and its condition is shown whole
  (ui_common.css 4.15); beyond `--alert-rows-max` rows, a
  `div.alert-more` holding the plain text "+n more firing", not a
  button, for the same reason. An
  alert that fires while the dialog is open enters it with the strip's
  entering and attention motion; an acknowledged row leaves it.
- **Game ends while open.** The dialog closes without sending; the game
  screen's Ended mode takes over.
- **Selection changes while open.** It cannot: the dialog is modal, and
  Escape closes the dialog before it can deselect.

## History Chart

The one history chart of the UI: a box's `cpu` and `mem` here, the
unbilled hosting in [screens/costs](../costs/handoff.md), and customers,
each segment's customers, MRR and cash in
[screens/customers-and-cash](../customers-and-cash/handoff.md). Each
use names its caption, observable and value kind (percent, count or
money); everything else is here.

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

- **Data.** `GET /v1/games/{id}/history/{observable}?from=&to=`: one
  sample per game minute, a value or `null` for no data, from the start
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
  - **Percent.** Always 0% to 100%.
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
- **Lone minute.** A valued minute between two gaps is a `.chart-point`,
  so it shows although no segment joins it.
- **Gaps.** Each gap, a run of consecutive no-data minutes, is a
  `.chart-gap` band, the plot's full height, from half a minute before
  the gap's first minute to half a minute after its last (a one-minute gap is
  one minute wide): a gap, hatched, never a line at zero. Every chart
  draws the `null`s its series holds, whatever its value kind; money
  and counts normally hold none.
- **Coarse ranges.** When a range has more minutes than the plot has
  pixel columns (6 h and up at rail width), each column draws the
  lowest and highest sample of its minutes as a vertical stroke of the
  line, so a one-minute spike survives; a column holding any no-data
  minute also draws its `.chart-gap` band, so a short gap is never
  averaged away.
- **Thresholds.** For each of the player's alert rules whose condition
  compares this observable with a number (`app.cpu>80`, `customers<9`,
  `cash<100.00`), a `.chart-threshold` dashed line at that number across
  the plot, with `.chart-threshold-label` at its right end: the rule id
  ("app-cpu-high"). A `=nodata` rule draws no line. Lines follow the
  rules as they are set and deleted.
- **Cursor.** Hovering the plot, or moving the keyboard cursor, shows
  `.chart-cursor` at that minute and `cursor-readout` "03:10:00 UTC ·
  23%" (the minute as a Short time,
  [screens/game](../game/handoff.md#formats)), or "· no data" in a gap.
  Leaving the plot with the pointer
  hides the hover cursor; a keyboard cursor stays until the plot loses
  focus.
- **Keys.** The plot is one tab stop, `role="slider"`, `aria-valuetext`
  the readout's words. On focus the cursor is on the last minute. Left
  and Right move one minute; Shift+Left and Shift+Right one hour; Home
  the first minute of the range; End the last. The range toolbar is one
  tab stop; Left and Right move between its options, Enter or Space
  chooses.
- **Summary.** `summary`, `.chart-summary`, visible under the plot and
  the plot's `aria-describedby`: "Last 24 h to 10:42:00 UTC: min 12%,
  max 88%, last 23%." then each gap, newest first: "No data
  from 03:00:00 UTC to 03:25:00 UTC." Every time in it is a Short time
  ([screens/game](../game/handoff.md#formats)), so one on an earlier
  game day than the clock's gains its weekday and month-day: "No data
  from Mon 01-11 23:50:00 UTC to 00:10:00 UTC." Min, max and last
  are samples of the series, picked, not computed. Over five gaps, the
  five newest, then "And 3 earlier gaps." ("And 1 earlier gap.") When the
  last minute is no data, "last no data". When no minute in the range
  has a value, each figure is "no data": "Last 24 h to 10:42:00 UTC:
  min no data, max no data, last no data." then the gaps as usual.
- **Value words.** Per [screens/game](../game/handoff.md#formats)
  (Formats: Percentage; Amount): percent "23%"; count "10"; money
  "−$12.00". The readout, the summary and the axis use the same words.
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

> **New in v0.5.** (proposed) What this panel adds when the UI gains an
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
- **New rule on this box.** Switches to the Alerts tab; the alert rules
  screen places focus in its form.
- **Alert rules line.** Switches to the Alerts tab; the alert rules
  screen places focus.
- **Charts.** Two tab stops per chart: its range toolbar and its plot
  ([History Chart](#history-chart): Keys).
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
- **Tab order.** Header, the gauges' parts, then the
  Hardware part (Open site, each part row, the free bay row's Install
  a part, Rebuild array), then the actions, in the layout tree's order.

## Responsive Behavior

- **Compact.** `--rail-w` narrows; the specs `dl` keeps two columns; the
  resize `.select` takes the field's full width; the dialog keeps
  `--dialog-w`. The site line's "Open site" wraps under its text; the
  `.array-summary`'s chip wraps under the level and count; the part
  rows per [screens/site](../site/handoff.md#part-row).
- **Standard.** As designed.
- **Wide.** `--rail-w` widens; nothing reflows.
- **Short.** `--chart-h` shrinks; the order keeps the actions above the
  history.
- **Projection mode.** Tokens only: type, `--gauge-h`, `--chart-h`,
  `--stroke-chart` and the focus ring grow; the range line and the
  summary use ink-2, which Projection keeps at full legibility.

## States

- **No box selected.** `box-none` only; the dialog cannot be open.
- **Empty.** The actions show `actions-none`; the alert rules line shows
  "No alert rules on this box."; each chart per
  [History Chart](#history-chart): Empty.
- **Loading.** The header, size, share and gauges come from data the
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
- **No data.** Each gauge: hatched track, "⊘ no data", range line "No
  data"; the charts draw the gap. Nothing else changes: the actions stay
  as listed.
- **[v0.5 new]** **Disk full.** Nothing marks it beyond the DISK gauge
  at 100% (its range line "Range 100 to 100% · of 50 GB"): the panel
  draws no warning the player did not set. A rule on `<box>.disk`
  shows it as any alert.
- **[v0.5 new]** **Not monitored.** Cloud object storage: per
  [Components and Content](#components-and-content) (Gauges: No
  metric), no history.
- **Action in progress.** `box-progress` shown, under the header; the
  actions are as listed (normally `actions-none` "Actions return when
  the box is up."); the gauges show what the frames carry, usually no
  data while the box is down. On the `action_completed` notice
  `box-progress` leaves, and the panel re-reads the state (the new size
  and price) and the listing.
- **Held.** Nothing changes here: holding concerns the speed only, and
  the actions stay usable.
- **Not known.** A part's status or the array's state the
  player cannot see reads "? NOT KNOWN" in `.chip-unknown`: never
  "working", never "ok", never blank, never the gauges' "no data"
  hatch. A rebuild's bar and end follow the box's `action`, the
  player's own rebuild included, whatever the chip says.
- **Waiting on a supplier.** A repair ticket open on one
  of this box's parts, or a part awaited, shows on its part row as
  [screens/site](../site/handoff.md#part-row) says; the repair ticket
  rows themselves are the Site tab's. A swap waiting for the player's
  arrival shows on its part row from the part's `pending`
  ([screens/site](../site/handoff.md#part-row): Pending swap).
- **No data on a site box.** The gauges' "no data" is the
  same whether the box is down or cannot be reached; the Hardware part
  shows what the view knows, and nothing in the panel says which.
- **Watching.** `box-actions`, `new-rule` and the dialog are absent; the
  rest is complete, the progress line included. The Hardware part is
  read-only: "Rebuild array", "Install a part" and the part rows'
  actions and repair forms are absent; "Open site" and "More info"
  stay, and the free bay row keeps its name.
- **Ended.** As Watching; charts stop following. A failed actions
  listing is not shown (the actions are absent); a chart's "Try again"
  reads ([screens/game](../game/handoff.md#a-failed-parts-try-again):
  Ended).
- **Game left.** As Watching, until the game is joined again. The
  charts read their history as in Ended, with no connection to wait
  for, and a chart's "Try again" reads
  ([screens/game](../game/handoff.md#a-failed-parts-try-again): Game
  left).
- **Reconnecting.** Every control that changes the game (restart, the
  resize select and "Review resize…", Other action's button, "New rule on
  this box", the dialog's Resize and Acknowledge; in the Hardware part,
  "Rebuild array", "Install a part", the part rows' actions and an open
  repair form's confirm), and the "Try again"
  of a failed actions listing, is `aria-disabled`, described by
  `reconnect-hint`, one `.field-hint` "Reconnecting…" under the
  "Actions" head (the "New rule on this box" button, in another panel,
  points to the same hint). A control keeps its own hint as well:
  Restart's description is "Reconnecting…" then "The box is down while
  it restarts."; after
  `--stale-after` the gauges and the size's monthly price go stale
  (`data-stale="true"` on each `.gauge` and on the price's
  `.panel-figure`); the charts per their Not current.
- **Server unreachable.** As Reconnecting.
- **Connecting.** The controls follow the screen's mode. A failed
  actions listing's "Try again", when `box-actions` is shown, is
  `aria-disabled="true"`, described by `reconnect-hint` with the words
  "Connecting…"; nothing else in the actions is disabled for it. A
  chart's "Try again" waits with "Connecting…"
  ([screens/game](../game/handoff.md#a-failed-parts-try-again):
  Connecting).
- **Limit reached.** "New rule on this box" is `aria-disabled` exactly
  when the alert rules screen's own new-rule control is, with the same
  reason as its `.field-hint`
  ([screens/alert-rules](../alert-rules/handoff.md), States: Limit
  reached).
