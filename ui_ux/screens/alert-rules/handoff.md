# Alert rules: handoff

> **Changes since v0.5**
> - *Changed:* the screen is the observability window's Alerts section, no longer a rail tab ([Layout Tree](#layout-tree); [Opening the Section](#opening-the-section))
> - *Changed:* the new-rule form becomes the alert form, with levels and averages, used on each graph too ([Alert Form](#alert-form))
> - *New:* acknowledging every critical alert at once, and the count of rules whose figure stopped ([Header and View Switch](#header-and-view-switch): Acknowledge all; Stopped count; Rule count; New alert button; States key)
> - *Changed:* the chips carry the level and a stopped figure ([Rule List](#rule-list): State chip; Condition line; Observed line; Hold line; Graph button; Acknowledge button; Delete confirmation; Rules empty text)
> - *Changed:* the log's words for levels and stopped figures ([Log](#log): Log table)
> - *Changed:* a box's disk usage among the box metrics, whose words come from the server; backups and monitoring's figures ([Composing the Condition](#composing-the-condition): Observable kinds; Described by the server; Observable words; Value words; Segments not yet active; Hardware observables; Average; Default condition; Raw condition; Condition in words; Proposed rule id)
> - *Changed:* focus for the form, the section and Acknowledge all ([Focus and Keyboard](#focus-and-keyboard))
> - *Changed:* states of a figure in the rules ([States](#states): No data; No requests; Many figures stopped at once; No reading yet; Not monitored; Held; Limit reached; Watching; Reconnecting; Busy)
> - *Changed:* words that follow from the above ([Alert rules: handoff](#alert-rules-handoff); [Layout Tree](#layout-tree): One panel, two views; Scrolling; [Rule List](#rule-list): Action results announced; [Log](#log): Log cell wrapping; New log entries; Log empty text; [Composing the Condition](#composing-the-condition); [Focus and Keyboard](#focus-and-keyboard): Submitting; After a refusal; [Responsive Behavior](#responsive-behavior): Compact; Wide; Short; Projection mode; [States](#states): Empty; Loading; Error; Other edge cases)
> - *Removed:* the rail's Alerts tab and its [opening requests](../../versions/v0.5/screens/alert-rules/handoff.md#opening-the-tab), and the form's [single condition with one value](../../versions/v0.5/screens/alert-rules/handoff.md#new-rule-form)

**[v0.6 changed]** The "Alerts" section of the observability window
([screens/observability](../observability/handoff.md)): the player's
alert rules with their alerts' states, the form that sets an alert, which
each graph also opens, and the alert log. Why it is shaped this way:
[intent.md](intent.md). The sequence of setting, firing, acknowledging
and deleting is [flows/alerts](../../flows/alerts/handoff.md).

Every visual value below is a token or class of
[ui_common.css](../../ui_common.css). Every string is given verbatim;
`{braces}` are filled by the UI. Game terms marked with a `.term` follow
[screens/glossary](../glossary/handoff.md).

## Layout Tree

```
alerts-section (div.obs-content of the window, data-nav="none"; v0.6 changed)
  view-bar (.panel .spread)
    view-switch (.seg-control .view-switch, role=group "Alerts view")
      view-rules (.seg-option, aria-pressed) "Rules"
      view-log (.seg-option, aria-pressed) "Log"
  rules-view (shown when "Rules" is pressed)
    rules-top (.panel .stack)
      rules-head (.panel-head)
        h3 "Alert rules" (.term on "Alert rules"; tabindex=-1)
        rules-count (.panel-figure .data) "3 of 128"
        new-rule (.btn .btn-sm) "New alert"
      stopped-count (.ink-2; one rule or more whose figure stopped; v0.6 new)
      ack-all (.cluster; two or more critical alerts unacknowledged; v0.6 new)
        words "5 critical alerts hold the speed at x1." + .btn .btn-alert .btn-sm "Acknowledge all 5"
        or .inline-confirm-neutral naming them
      limit-note (.field-hint; only when the limit is reached)
      reconnect-hint (.field-hint; while reconnecting or unreachable "Reconnecting…"; while connecting, with a failed read shown, "Connecting…")
      states-key (.ink-2; two lines, their .term)
    alert-form (form.alert-form; only while open; v0.6 changed; also in a graph card)
      h4.bold "New alert", or "New alert on App server CPU" from a graph
      field-watch (.field) .select with optgroups (absent when opened from a graph)
      measure-row (.cluster)
        field-measure (.field) .select   (a figure that has averages)
        field-condition (.field) .select
      level-row "Warning"  (.level-row: name, .input-suffix > .input, what it does)
      level-row "Critical" (.level-row: the same)
      level-choice (fieldset, two .choice; "has no data" only, in place of the level rows)
      preview (.stack) one sentence per level filled, now line (.data .ink-2)
      rule-ids (details; summary "Rule ids") one .field > .input .data per level filled
      form-error (.field-error; only for a refusal tied to no field)
      form-actions (.cluster)
        set-rule (.btn .btn-primary) "Set alert" | "Set 2 alerts"
        cancel (.btn .btn-quiet) "Cancel"
    rule-list (ul, role=list)
      rule-item (li, .list-row), one per rule, sorted by rule id
        rule-top (.list-row-head)
          .cluster: state-chip (.chip …) · rule-id (h4, .data, tabindex=-1)
          rule-actions (.cluster)
            graph (.btn .btn-quiet .btn-sm) "Graph"
            acknowledge (.btn .btn-alert .btn-sm critical, .btn .btn-sm warning; only while firing and unacknowledged)
            delete (.btn .btn-danger .btn-sm)
        rule-condition (words, then raw in .data .ink-2)
        rule-observed (.data .ink-2) "Observed {value} · since {time}"
        rule-hold (.ink-2; a critical alert firing and unacknowledged) "‖ Holds speed at x1"
        inline-confirm (.inline-confirm; replaces rule-actions while asking)
        rule-error (.field-error; only after a refusal)
    rules-empty (.empty-state; when there are no rules)
    rules-loading (.skeleton items, then p.loading-line) / rules-error (.load-error)
  log-view (shown when "Log" is pressed)
    log-top (.panel .stack)
      log-head (.panel-head) h3 "Alert log" (.term on "Alert log")
      reconnect-hint (.field-hint; while reconnecting or unreachable "Reconnecting…"; while connecting, with a failed read shown, "Connecting…")
    log-table (.data-table) Time (UTC) | Rule | Change | Observed
    log-more (.btn .btn-sm) "Show {n} more"
    log-empty (.empty-state)
    log-loading (.skeleton rows, then p.loading-line) / log-error (.load-error)
  status (.visually-hidden, aria-live=polite): results of this section's own actions
```

- **Order of the rules.** Rules are sorted by rule id, in code-point
  order, and never move when their state changes. A rule set elsewhere
  (before a reload) takes its place in that order.
- **[v0.6 changed]** **One panel, two views.** The Rules and Log views share the section;
  only one is shown. The view chosen is kept while the game screen is
  open; the section opens on Rules the first time.
- **[v0.6 changed]** **Scrolling.** The whole section scrolls inside `.obs-content`;
  nothing in it is sticky.

## Components and Content

### Header and View Switch

- **View switch.** `.seg-control .view-switch` with two `.seg-option` buttons,
  "Rules" and "Log", each with `aria-pressed`; the pressed one is the
  view shown. Group label for assistive technology: "Alerts view".
- **Rules heading.** `h3` "Alert rules", the words wrapped in a `.term`
  (glossary key "alert rule").
- **[v0.6 changed]** **Rule count.** `.panel-figure .data`: "{n} of {limit}", e.g. "3 of
  128". Its accessible text: "{n} of {limit} alert rules set". `{limit}`
  is the rules endpoint's `limit` (see the States item Limit reached).
- **[v0.6 changed]** **New alert button.** `.btn .btn-sm` "New alert".
  Opens the alert form at the top of the list, nothing chosen. While the
  form is open the button is absent.
- **[v0.6 new]** **Acknowledge all.** With two or more critical alerts
  firing and unacknowledged, a line under the heading: "5 critical alerts
  hold the speed at x1." and `.btn .btn-alert .btn-sm` "Acknowledge all
  5". Pressing it asks in place, `.inline-confirm .inline-confirm-neutral`,
  naming every one: "Acknowledge app-nodata, db-nodata and gw-nodata?
  They keep firing; they stop holding the speed.", "Acknowledge all" and
  "Cancel". Confirmed, the UI sends one acknowledgement per alert named;
  an alert that fires meanwhile is not among them. A refusal shows on its
  own rule. Warnings are not counted: they hold nothing.
- **[v0.6 new]** **Stopped count.** While the figure of one rule or more
  has stopped: "■ 12 of 20 rules cannot be judged: their figures
  stopped." ("■ 1 of 20 rules cannot be judged: its figure stopped.").
  A "has no data" rule is never counted: it was judged, and fired.
  The UI counts the rules listed, nothing more. It is not announced.
- **[v0.6 changed]** **States key.** Under the heading, `.ink-2`, two
  lines: "An alert is ● resolved, firing, or △ firing and acknowledged.
  ■ Its figure stopped: nothing can be said." and "▲ A critical alert
  drops the speed to x1 and holds it. ! A warning alert leaves the speed
  alone." The words "alert", "resolved", "firing", "acknowledged",
  "critical alert" and "warning alert" are each a `.term`. Shown in every
  state of the section, empty included.

### Alert Form

- **[v0.6 changed]** **Form frame.** A `form.alert-form` labelled by its
  `h4`. Inline, never a dialog, in two places: at the top of the rules
  view ("New alert"), and in a graph card ("New alert on App server CPU",
  [screens/observability](../observability/handoff.md#alerts-on-a-graph)).
  The same form: from a graph, what to watch is settled, so Watch is
  absent. A figure without a graph (a hardware status, the outside check's
  answer, a backup's figure) uses the first place: its "Set an alert"
  opens the Alerts section ([Opening the
  Section](#opening-the-section): Open the form on a figure).
- **[v0.6 changed]** **Watch field.** `.field`, label "Watch", a
  `.select` of the observables the player can watch, worded and grouped
  as in [Composing the Condition](#composing-the-condition). First
  option, selected when the form opens empty: "Choose…".
- **[v0.6 new]** **Measure field.** `.field`, label "Measure", a
  `.select`: "each minute" (the default), "average over 5 min", "average
  over 15 min", "average over 60 min". Present for a
  figure that has averages, as the server says; absent for a status, for
  customers, money and backups, and while "has no data" is chosen.
- **[v0.6 changed]** **Condition field.** `.field`, label "Condition", a
  `.select` with "is above", "is at or above", "is below", "is at or
  below", and, for a figure that can stop, "has no data". One comparison
  for both levels. Its default is Composing the Condition's.
- **[v0.6 new]** **Level rows.** Two `.level-row`s, always both shown,
  in this order:
  - "! Warning", its value, "Notifies you. The speed does not change.";
  - "▲ Critical", its value, "Notifies you, drops the speed to x1 and
    holds it."
  Each value is an `.input` (`inputmode` "decimal", `.data`) in
  `.input-suffix` with the figure's unit, labelled "Warning value" and
  "Critical value". Either may stay empty; one at least is needed. A row
  left empty has `data-empty="true"` and is not sent.
- **[v0.6 new]** **One rule per level.** A rule carries one
  level: filling both sets two rules, and "Set alert" reads "Set 2
  alerts". Each is then a rule of its own: listed, acknowledged and
  deleted apart.
- **[v0.6 new]** **Order of the two values.** When the critical value
  would be reached before the warning's, a `.field-hint` under the rows
  says "The critical alert would fire before the warning." The form still
  sends.
- **[v0.6 new]** **Has no data.** No value to give: `level-choice`, two
  `.choice` radios "Warning" and "Critical", the words above beside them,
  replaces the rows; "Critical" is chosen at first, as every rule acted
  before levels. Its hint: "Fires while the figure has stopped arriving,
  whatever stopped it."
- **[v0.6 changed]** **Value hint.** Under the rows, `.field-hint`, what
  the unit expects: "A whole number of percent, as the graphs show it.",
  "A percentage, with one decimal at most: 0.5 is half a percent." (an
  error rate), "Requests a second, with one decimal at most.", "A whole
  number a minute." (logged errors, logged warnings),
  "A whole number of customers.", "A whole number of support tickets in
  the last hour.", "A whole number of mentions in the last hour.", "An
  amount, such as 100.00.", "A whole number of milliseconds.", "A
  whole number of minutes: 1560 is 26 h." (a copy's age), and a
  status's values in words (Composing the Condition: Value words). Absent
  until a figure is chosen.
- **[v0.6 changed]** **Preview.** One sentence per level filled, `.ink-1`:
  "! Warning when App server CPU, average over 5 min, is above 80%." and
  "▲ Critical when App server CPU, average over 5 min, is above 95%."
  Nothing filled: "Give a warning or a critical value." in `.ink-2`. Then
  the now line, `.data .ink-2`: "Latest minute: 84%", or the figure's
  state in words ("Latest minute: ■ stopped"). It never says whether a
  rule would fire, nor computes the average.
- **[v0.6 changed]** **Rule ids.** A closed `details`, "Rule ids", with
  one `.input .data` per level filled, prefilled (Composing the
  Condition: Proposed rule id). Hint: "Lowercase letters, digits and
  hyphens, starting with a letter. Proposed from the condition; you may
  change it." A refusal on an id opens it.
- **[v0.6 changed]** **Set button.** `.btn .btn-primary` "Set alert" or
  "Set 2 alerts", the one primary button of the view. It checks only that
  what is required is filled, sends one request per level, and turns busy
  until each rule is listed or refused.
- **Cancel button.** `.btn .btn-quiet` "Cancel". Closes the form and
  discards what it held, without asking.
- **[v0.6 changed]** **Required.** Watch, Condition and one level's value.
  A missing one gets `aria-invalid="true"` and a `.field-error`: "Choose
  what to watch.", "Choose a condition.", "Give a warning value, a
  critical value or both." (under the rows), "Enter a rule id." Nothing
  else is checked in the browser: the server judges.
- **[v0.6 new]** **One set, one refused.** The level accepted is set: its
  row reads "Set", its input read-only. The refused one keeps its value
  with the refusal under it, and the button sends that one alone. Cancel
  then closes the form and leaves the rule already set.
- **[v0.6 changed]** **Refusal under its field.** A `.field-error` with
  `aria-invalid`, in the words of
  [flows/connection](../../flows/connection/handoff.md) (Refusals in
  Words), placed by code:
  - `unknown_observable` and `not_monitored`: under Watch, or in
    `form-error` from a graph;
  - `invalid_params` with `path` `rule`, and `rule_exists`: under that
    level's rule id;
  - `invalid_condition`: under that level's value, or under Condition for
    "has no data";
  - every other code: in `form-error`, above the buttons.
  It clears when the player changes what it sits under, or sends again.
- **[v0.6 changed]** **Draft kept.** What the form holds survives a
  switch to another view of the map region, another item or section of
  the window, and is discarded by Cancel, by every rule set, or by
  leaving the game screen.

### Rule List

- **Rule item.** One `li` per rule, `.list-row`; its first line,
  `rule-top`, is a `.list-row-head`.
- **Rule id heading.** `h4`, `.data`, the rule id as the server holds
  it; `tabindex="-1"` so focus can be placed on it.
- **[v0.6 changed]** **State chip.** Before the rule id, its level always
  in the words:
  - resolved: `.chip .chip-ok` "● RESOLVED", then "critical" or "warning"
    in `.ink-2`;
  - critical, firing: `.chip .chip-alert` "▲ CRITICAL · FIRING";
  - warning, firing: `.chip .chip-warning` "! WARNING · FIRING";
  - either, acknowledged: `.chip .chip-warning` "△ CRITICAL · ACKNOWLEDGED",
    "△ WARNING · ACKNOWLEDGED";
  - not firing when its figure stopped: `.chip .chip-stopped` "■ FIGURE
    STOPPED", then the level. Never "● RESOLVED": nobody can tell;
  - firing when its figure stopped: its firing or acknowledged chip, then
    "■ FIGURE STOPPED" beside it. It keeps holding the speed until
    acknowledged. A "has no data" rule has its firing or acknowledged chip
    alone: the stop is what it watches for;
  - its figure not read yet: `.chip .chip-neutral` "○ NO READING YET";
  - an average in its first period: `.chip .chip-neutral` "○ NOT JUDGED
    YET".
  The chip is static text; screen readers read its words.
- **[v0.6 changed]** **Condition line.** The condition in words, `.ink-1`
  ("App server CPU, average over 5 min, is above 95%"), then the raw
  condition in `.data .ink-2`, as the server writes it. A condition the
  UI cannot word shows its raw form only.
- **[v0.6 changed]** **Observed line.** `.data .ink-2`: "Observed {value}
  · since {time}", e.g. "Observed 92% · since 10:41:00 UTC". `{value}` is
  formatted in the figure's unit, a hardware status's with its word; a
  rule on an average reads "Observed 92% on average over 5 min · since
  …". With its figure stopped: "No reading since 14:20:00 UTC · last
  observed 92%". `{time}` is a Short time
  ([screens/game](../game/handoff.md#formats)), when the alert entered
  its state.
- **[v0.6 changed]** **Hold line.** Only for a critical alert firing and
  not acknowledged, `.ink-2`: "‖ Holds speed at x1", the alert strip's
  words. On the first item that shows it, "Holds" is a `.term` (glossary
  key "held").
- **[v0.6 new]** **Graph button.** `.btn .btn-quiet .btn-sm` "Graph",
  accessible name "Graph of {figure}": the window's Graphs section on
  that figure. Absent for a figure without a graph (a hardware status, the
  outside check's answer, a backup's figure).
- **[v0.6 changed]** **Acknowledge button.** "Acknowledge", only while the
  alert is firing and not acknowledged: `.btn .btn-alert .btn-sm` on a
  critical one, `.btn .btn-sm` on a warning. It does not ask. It turns
  busy until the stream reports the alert acknowledged or a refusal
  arrives. Accessible name "Acknowledge {id}".
- **Delete button.** `.btn .btn-danger .btn-sm` "Delete", on every rule.
  It asks first (Delete confirmation). Accessible name "Delete {id}".
- **[v0.6 changed]** **Delete confirmation.** `.inline-confirm` replaces
  the rule's actions, with the question, then "Delete" (`.btn .btn-danger
  .btn-sm`) and "Cancel" (`.btn .btn-quiet .btn-sm`):
  - critical, firing, not acknowledged: "Delete rule {id}? Its alert
    resolves and stops holding the speed.";
  - any other firing: "Delete rule {id}? Its alert resolves.";
  - otherwise: "Delete rule {id}?"
  Confirming sends the deletion; the confirm's Delete turns busy until
  the rule leaves the list or a refusal arrives. If the alert's state
  changes while the question is shown, its words change with it; the
  buttons stay where they are.
- **Rule refusal.** A refused acknowledgement or deletion shows under
  the rule's actions as a `.field-error`, in the words of Refusals in
  Words (`not_firing`, `no_such_rule`, `already_pending`, `not_joined`,
  `game_ended`, or an unknown code's message). It clears on the rule's
  next state change or the player's next action on it.
- **[v0.6 changed]** **Action results announced.** The `status` live region (polite)
  announces only the results of actions taken here: "Rule {id} set.",
  "Alert {id} acknowledged.", "5 alerts acknowledged.", "Rule {id}
  deleted." A firing or a resolution is never announced here: the alert
  strip announces it, and saying it twice would bury it.
- **[v0.6 changed]** **Rules empty text.** `.empty-state`: "No alert rules
  yet. Set one to be told when something changes. A warning alert
  notifies you; a critical alert also drops the speed to x1 and holds it
  there until you acknowledge it, delete its rule, or it resolves."

### Log

- **Log heading.** `h3` "Alert log", the words wrapped in a `.term`
  (glossary key "alert log").
- **Log table.** `.data-table`, newest first, columns:
  - "Time (UTC)": the entry's game time, written per
    [screens/game](../game/handoff.md#formats) (Formats: Row time),
    "01-12 14:20:05";
  - "Rule": the rule id, `.data`, plain text (a deleted rule no longer
    exists, so ids are never links);
  - **[v0.6 changed]** "Change": "▲ critical fired", "! warning fired",
    "● resolved", "△ acknowledged", "■ figure stopped" (the entry
    `stopped`), "figure read again" (`read_again`) or "rule deleted",
    glyph and word in `.ink-1 .nowrap`, never a chip (the solid tag
    belongs to a live firing alert only);
  - **[v0.6 changed]** "Observed" (head `th.num`, cell `td.num`): the observed value as on the observed line,
    "■ no reading" for no data, and an empty cell when the entry carries
    no value; a hardware observable's value with its
    word, "1, degraded".
  Entries with the same tick keep the server's order, reversed.
- **[v0.6 changed]** **Log cell wrapping.** The Time cell is `.nowrap`, as is Change;
  Observed (`td.num`) is one short value. The Rule cell may wrap: an id
  can be 40 characters, so a long one breaks (at its hyphens, where the
  browser breaks it).
- **Log rows not interactive.** Rows have no hover, no selection and
  no focus.
- **Log length.** The table shows the newest 200 entries; when there are
  more, `log-more` "Show {n} more" (`{n}` the smaller of 200 and what is
  left) adds the next 200 below.
- **[v0.6 changed]** **New log entries.** A new entry is added at the top without
  animation; the content keeps the rows the player is reading in place
  (scroll anchoring), so nothing jumps under the pointer.
- **[v0.6 changed]** **Log empty text.** `.empty-state`: "No alert changes
  yet. Every firing, resolution, acknowledgement and deleted rule is listed
  here, newest first, and every time a rule's figure stops or is read
  again."

## Composing the Condition

The UI turns the player's choices into v0.1's condition syntax and into
words; it decides nothing about the condition. The server judges it.

- **[v0.6 changed]** **Observable kinds.** Each figure is one of these
  kinds, by its description (Described by the server); the names show
  which figures each kind holds and are never taken apart:
  - **[v0.6 changed]** box metric: `<box>.cpu`, `<box>.mem` or
    `<box>.disk`, where `<box>` is a box of the game's architecture;
    unit percent; "has no data" allowed. Monitoring's figures of a box
    are of this kind, each with its own unit;
  - **[v0.6 new]** a journey's figure: its requests, error rate and
    response time, and its outside check's; each with its own unit, the
    check's answer in words (Value words); "has no data" allowed;
  - **[v0.6 new]** backup: `data.<id>.backup_age`, unit minutes, and the
    other `data.<id>.backup_*` figures, in words; they never stop, so no
    "has no data";
  - customers: `customers`, or `<segment>.customers` for a segment of
    the game; unit customers;
  - signal: `<segment>.tickets` for a segment of the game, unit
    tickets; `social`, unit mentions; both count what arrived in the
    last hour;
  - hardware: `<part>.status`, `<box>.array`,
    `<site>.power`, the hardware sensor's (Hardware observables); no
    unit, its values in words; "has no data" allowed, as on a box
    metric (the part, the array or the site cannot be reached, or is
    not known);
  - money: `mrr`, `cash`, `unbilled`; unit the scenario's currency;
  - a segment's money: `<segment>.mrr` for a segment of
    the game; unit the scenario's currency, worded and defaulted as
    money;
  - other: any other name (a later version's observable); shown by its
    raw name, no unit, no "has no data".
- **[v0.6 new]** **Described by the server.** Each figure comes with its
  label, unit, group, place in the order, whether it can stop and whether
  it has averages; the form uses them as sent and never reads a name's
  shape. The kinds and words below are what those descriptions must say;
  a figure sent without one falls under "other".
- **[v0.6 changed]** **Segments not yet active.** The list also holds
  the figures of a segment the game has not activated yet, its journeys'
  and their outside checks' included. A figure whose description names a
  segment the game's state does not list is such a segment's: it is not
  offered in Watch, nor in Other, and appears nowhere in the window. Once
  the state lists the segment (it is
  re-read on `segment_activated`), its observables are offered in their
  kinds' groups, at their `hello` place. A listed rule on such an
  observable (set outside the UI) shows its raw `condition`, per
  Wording a listed rule, until then.
- **[v0.6 changed]** **Hardware observables.** Only when the game lists
  them. The description says whether the figure watches a part, a box's
  array or a site's power, and which one; one the state does not hold is
  "Other". Labels come from the state:
  the part's label, whole, which already names the box it sits in, or
  its site when it sits in none ("Disk d1 of App server", "Internet
  line line1 at The office"), so the UI adds no place of its own; the
  box's label; the site's label.
- **Observable words.** Option text and condition
  words, from the game's box, part, site and segment labels:

  | Observable | Option and words | Group |
  |---|---|---|
  | `<box>.cpu` | "{box label}: CPU"; words "{box label} CPU" | one group per box, labelled "{box label}", in the map's left-to-right order |
  | `<box>.mem` | "{box label}: memory"; words "{box label} memory" | the box's group, after CPU |
  | `<box>.disk` | "{box label}: disk usage"; words "{box label} disk usage" | the box's group, after memory; a database or a NAS |
  | **[v0.6 new]** a box's figure from monitoring | "{box label}: response time", and so on by [Figure Words](../observability/handoff.md#figure-words); words "{box label} response time" | the box's group, after disk usage, in the server's order |
  | **[v0.6 new]** a journey's figure, its outside check | "Log in: response time", "Log in: outside check" | "Service", before the box groups |
  | **[v0.6 new]** `data.<id>.backup_age` | "{data label}: age of the newest copy"; words "the age of {data label}'s newest copy" | "Backups", after "Hardware" |
  | **[v0.6 new]** `data.<id>.backup_run` | "{data label}: last backup run"; words the same | "Backups" |
  | **[v0.6 new]** `data.<id>.backup_shipping` | "{data label}: shipping"; words the same | "Backups"; a data with a continuous backup |
  | `customers` | "Customers, all segments" | "Customers", the group's first option |
  | `<segment>.customers` | "Customers: {segment label}" | "Customers", in `hello` order |
  | `<part>.status` | "{part label} status", e.g. "Disk d1 of App server status", "Internet line line1 at The office status" | "Hardware", after the box groups, in `hello` order |
  | `<box>.array` | "{box label} array", e.g. "App server array" | "Hardware", in `hello` order |
  | `<site>.power` | "{site label} power", e.g. "The office power" | "Hardware", in `hello` order |
  | `<segment>.tickets` | "Support tickets: {segment label}" | "Signals", after "Customers", in `hello` order |
  | `social` | "Social mentions" | "Signals", after the segments' tickets |
  | `mrr` | "MRR" | "Money" |
  | `<segment>.mrr` | "MRR: {segment label}" | "Money", after "MRR", in `hello` order |
  | `cash` | "Cash" | "Money" |
  | `unbilled` | "Unbilled hosting" | "Money" |
  | other | the raw name | "Other", last |

  **[v0.6 changed]** The groups stand in this order: "Service", the box
  groups, "Hardware", "Backups", "Customers", "Signals", "Money",
  "Other".
  Example, a game with two segments that both have signals, Bakeries
  and Accounting firms, and a site, The office, holding App server:
  App server: CPU, App server: memory, Database: CPU, Database:
  memory; Disk d1 of App server status, App server array, The office
  power; Customers, all segments, Customers: Bakeries,
  Customers: Accounting firms; Support tickets: Bakeries, Support
  tickets: Accounting firms, Social mentions; MRR, MRR: Bakeries, MRR:
  Accounting firms, Cash, Unbilled hosting. A game whose
  `hello` lists no signal has no "Signals" group, nor one whose only
  signals are a segment's not yet active (Segments not yet active).
  A game whose `hello` lists no hardware observable has no "Hardware"
  group.
- **Value words.** Each hardware observable's values,
  as the hardware sensor defines them, in words:
  - `<part>.status`: 0 "working", 1 "failed";
  - `<box>.array`: 0 "ok", 1 "degraded", 2 "rebuilding", 3 "lost";
  - **[v0.6 changed]** `<site>.power`: 0 "on", 1 "on battery", 2 "off";
  - **[v0.6 new]** a data's last backup run: 0 "reported succeeded", 1
    "reported failed" (any policy's last run failed). "Reported" stays: a
    run that succeeded is not a copy that restores;
  - **[v0.6 new]** a data's shipping: 0 "shipping", 1 "stopped";
  - **[v0.6 new]** an outside check: 0 "answered", 1 "no answer".
  A value is written "{value}, {word}" ("1, degraded"); a value with
  no word (outside the list, or not a whole number) is written alone.
  In a condition, the words of the listed values the comparison takes
  in follow the threshold in parentheses, joined by ", " and a last
  " or ": "is at or above 1 (degraded, rebuilding or lost)", "is above
  0 (failed)"; when it takes in none, "(no value)". The UI lists the
  values the comparison takes in; it never judges which is worse.
- **[v0.6 new]** **Average.** A rule may compare the average of the last
  5, 15 or 60 one-minute readings, on the figures the server says can be
  averaged (a box's or a journey's quantities). Minutes with no reading or
  no requests are left out; with none left, the threshold does not hold.
  Its figure is stopped only when its last minute did not arrive. Its
  words add ", average over 5 min," after the figure's. It is first judged
  once its period has passed since it was set: until then its chip is "○
  NOT JUDGED YET" and its observed line "Judged from 14:07:00 UTC, after 5
  min of readings". Its value may differ from what the graph shows.
- **[v0.6 changed]** **Default condition.** When an observable is first
  chosen, Condition takes its kind's default: "is above" for a box
  metric, a journey's figure with a unit, a copy's age, unbilled hosting and a
  signal, "is at or above" for any figure read in words, "is below" for
  customers, MRR (a segment's included) and cash, "is at or above"
  for hardware, "is above" for other.
  Choosing another observable later keeps the player's condition, unless
  it was "has no data" and the new observable cannot stop: then the
  kind's default.
- **Operators.** "is above" `>`, "is at or above" `>=`, "is below" `<`,
  "is at or below" `<=`, "has no data" `=nodata`.
- **[v0.6 changed]** **Raw condition.** `{observable}{operator}{value}`, on an
  average `avg({observable},5m){operator}{value}`
  (`avg(app.cpu,5m)>80`), with the value as
  typed, spaces trimmed from its ends and nothing else changed (e.g.
  `app.cpu>80`, `bakeries.customers<9`, `cash<100.00`); for "has no data",
  `{observable}=nodata` (e.g. `app.cpu=nodata`).
- **[v0.6 changed]** **Condition in words.** Used in the preview
  sentences ("! Warning when {words}.", "▲ Critical when {words}.") and
  on each rule's condition line:
  - box metric: "{box label} CPU is above 80%", "{box label} memory has
    no data";
  - customers, all segments: "there are more than 9 customers" (`>`),
    "at least 9" (`>=`), "fewer than 9" (`<`), "at most 9" (`<=`),
    e.g. "there are fewer than 9 customers";
  - a segment: the same, followed by " in {segment label}", e.g. "there
    are fewer than 9 customers in Bakeries";
  - a segment's support tickets: "there are more
    than 5 support tickets in the last hour from {segment label}"
    (`>`), "at least 5" (`>=`), "fewer than 5" (`<`), "at most 5"
    (`<=`), e.g. "there are at least 5 support tickets in the last
    hour from Bakeries";
  - hardware: the option text, the operator in words,
    the threshold and its values' words (Value words): "App server
    array is at or above 1 (degraded, rebuilding or lost)", "Disk d1
    of App server status is at or above 1 (failed)", "The office power
    is above 0 (on battery or off)"; "has no data" as on a box metric:
    "App server array has no data", "The office power has no data";
  - social mentions: the same with "social mentions" and no segment,
    e.g. "there are more than 3 social mentions in the last hour";
  - money: "{MRR | cash | unbilled hosting} is above $500.00", with the
    figure formatted as the game screen formats money; capitalised only
    at the start of a sentence ("MRR" always upper case);
  - a segment's MRR: "MRR in {segment label} is below
    $500.00";
  - other: "{raw name} is above {value}".
  On the condition line the words start with a capital ("There are
  fewer than 9 customers").
- **[v0.6 changed]** **Proposed rule id.** One per level filled, the two
  told apart by their values (with an average, `avg5`, `avg15` or `avg60`
  after the observable: `app-cpu-avg5-above-80`, `app-cpu-avg5-above-95`).
  Built from the observable, the operator and the
  value, all lower case:
  - the observable with each `.` and `_` replaced by `-` (`app-cpu`,
    `bakeries-customers`, `customers`, `bakeries-tickets`, `social`,
    `data-orders-backup-age`);
  - then `above`, `at-or-above`, `below`, `at-or-below`, or `nodata`;
  - then the value (none for `nodata`), with a trailing `.00` or `.0`
    dropped and any other `.` replaced by `-` (`100.00` gives `100`,
    `99.50` gives `99-50`);
  - joined by `-`: `app-cpu-above-80`, `app-cpu-nodata`,
    `customers-below-9`, `bakeries-customers-at-or-below-8`,
    `cash-below-100`, `bakeries-tickets-above-5`, `social-above-3`;
  - **[v0.6 changed]** at most 40 characters: a longer id loses the end of
    its observable part, then any `-` left at that part's end, never its
    average, operator or value, which tell two levels apart:
    `journey-bakeries-login-la-avg5-above-300` and
    `journey-bakeries-login-la-avg5-above-800`.
  It follows the condition as the player composes it. Once the player
  types in the Rule id field, it stops following; emptying the field
  makes it follow again.
- **Wording a listed rule.** A listed rule is worded from its parts as
  the rules endpoint gives them (`observable`, `op`, `value`), with the
  same table; the UI does not parse `condition`. A rule whose parts do
  not word (an observable the game no longer has, an operator this
  version does not know) shows its raw `condition` only.

## Opening the Section

**[v0.6 changed]** The game screen switches the map region's view
([screens/game](../game/handoff.md#map): View switch); the window opens
this section with one of these requests.

- **[v0.6 changed]** **Open on the firing rules.** From the strip's "+n
  more critical", the held explanation's "See alerts" and the warnings
  line's "See alerts": the Rules view, focus on the rule id of the first
  rule, in list order, whose alert is firing and not acknowledged (for
  the warnings line, the first warning on the line); if none is, on the
  "Alert rules" heading.
- **[v0.6 changed]** **Open on a box's rules.** From the Box tab's "Alert
  rules on this box": the window's Graphs section on that box, whose
  graphs list its rules
  ([screens/observability](../observability/handoff.md#alerts-on-a-graph)).
- **[v0.6 changed]** **Open on a rule.** From the strip's "Rule": the Rules
  view, that rule's item in view, focus on its rule id; if it is gone, on
  the "Alert rules" heading.
- **[v0.6 changed]** **Open the form on a figure.** From "Set an alert" on
  a figure without a graph: the Rules view, the form at its top with Watch
  already on that figure and the condition at its default, focus on the
  warning value.
- **[v0.6 changed]** **Open by the section switch.** The view last shown;
  focus stays on the switch.

## Focus and Keyboard

- **View switch keys.** Each `.seg-option` is a button and a tab stop;
  Enter or Space presses it. Focus stays on it after the view changes.
- **[v0.6 changed]** **Opening the form.** Focus moves to Watch, or, from
  a graph, to the warning value, the condition already at its default.
- **[v0.6 changed]** **Submitting.** Enter in any input of the form submits it, as the set
  button does. With something required missing, focus moves to the first
  missing field.
- **[v0.6 changed]** **After a rule is set.** The form closes. In this
  section the new rule's item is scrolled into view and focus goes to its
  rule id heading (the critical one of two); on a graph, focus goes back
  to "Set an alert" and the new line shows above it.
- **[v0.6 changed]** **After a refusal.** Focus moves to the field the error sits under, or
  stays on the set button for an error in `form-error`; the error is the
  field's `aria-describedby`.
- **[v0.6 changed]** **Cancel and Escape in the form.** "Cancel", or
  Escape anywhere in the form while no `.select` is open, closes it and
  returns focus to the button that opened it, or to "New alert" when that
  button is in another section. Escape in an open `.select`
  only closes the select.
- **[v0.6 new]** **Acknowledge all asks.** Focus moves to "Acknowledge
  all" in the question; "Cancel" or Escape returns it to the button;
  after the answers, to the "Alert rules" heading.
- **[v0.6 changed]** **After acknowledging.** The Acknowledge button disappears; focus goes
  to the rule's id heading, or on a graph to the line's Delete.
- **Delete asks.** "Delete" replaces the actions with the inline
  confirmation and moves focus to its "Cancel". "Cancel", or Escape
  inside the confirmation, restores the actions and returns focus to
  "Delete".
- **[v0.6 changed]** **After a rule is deleted.** Focus goes to the next rule's id heading,
  else the previous one's, else "New alert" (or the "Alert rules"
  heading when "New alert" is absent); on a graph, to "Set an alert".
- **When a focused control disappears.** If the alert changes state and
  removes the focused control (Acknowledge on an alert that resolved by
  itself), focus goes to the rule's id heading. If the rule itself
  disappears, as After a rule is deleted.
- **Waiting controls stay focusable.** A control made `aria-disabled`
  while reconnecting or at the limit keeps its tab stop; its reason is
  its `aria-describedby`.

## Responsive Behavior

- **[v0.6 changed]** **Compact.** As standard: the window is wide enough
  at every range. A long condition wraps; the actions wrap under the rule
  id when both do not fit.
- **Standard.** The log has its four columns.
- **[v0.6 changed]** **Wide.** As standard.
- **[v0.6 changed]** **Short.** Opening the form scrolls it into view at
  the top of the content.
- **[v0.6 changed]** **Projection mode.** Tokens only. The raw conditions
  stay visible.

## States

- **[v0.6 changed]** **Empty.** No rules: `rules-empty` replaces the list; the heading, the
  count ("0 of 128"), "New alert" and the states key stay. No log entries:
  `log-empty` replaces the table.
- **[v0.6 changed]** **Loading.** On the first load of the game screen, before the rules
  are read (the rules endpoint, `GET /v1/games/{id}/alerts`), the rule
  list shows three `.skeleton` rule items, and after
  `--skeleton-label-after` a `p.loading-line` "Loading…"; the count
  reads "…" and "New alert" is absent until the rules and their `limit`
  are read. The log loads from the alert log journal the same way, with
  three skeleton rows. Each rule's observed value and "since" come with
  the rule. A refresh (after a reconnection) keeps what is shown.
- **[v0.6 changed]** **Error.** The rules cannot be read: the list's place holds a
  `.load-error`, "The alert rules could not be loaded." with "Try
  again" (`.btn .btn-sm`), and "New alert" is absent until they load.
  The log cannot be read: a `.load-error`, "The alert log could not be
  loaded." with "Try again" (`.btn .btn-sm`). The rest of the game
  screen keeps working.
- **Refused.** Shown in words next to what caused it, never retried:
  for the form, Refusal under its field; for a rule, Rule refusal.
  `not_joined` and `game_ended` are also handled by the game screen
  (Game left, Ended) as [flows/alerts](../../flows/alerts/handoff.md)
  routes them.
- **[v0.6 changed]** **No data.** A rule whose figure stopped: "■ FIGURE
  STOPPED", its observed line "No reading since … · last observed …"
  ([Rule List](#rule-list): State chip; Observed line). Never "●
  RESOLVED", never "0", never the cause. A "has no data" rule fires then,
  as any alert, with its firing chip alone.
- **[v0.6 new]** **No requests.** For a rule on each minute, the minute
  was read and no request came; for a rule on an average, no request came
  in its whole period. A threshold does not hold, so the rule reads as any
  that does not fire, and one that fired resolves; its observed line "No
  requests". One quiet minute changes nothing for an average: its
  observed line keeps "Observed … on average over 5 min". "Has no data"
  does not fire on a minute without requests.
- **[v0.6 new]** **Many figures stopped at once.** Monitoring software
  watches every box it has a path to, so its loss stops many figures
  in the same minute. Each rule but a "has no data" one says "■ FIGURE
  STOPPED" for itself, in its place in the list; `stopped-count` under the heading adds them up
  ([Header and View Switch](#header-and-view-switch): Stopped count). No
  words, order or grouping says that they stopped together, or why.
- **[v0.6 new]** **No reading yet.** The rule's figure has not been read
  yet, its monitoring's setup included: "○ NO READING YET", observed line
  "No reading yet". "Has no data" does not fire on it.
- **[v0.6 new]** **Not monitored.** The player cancelled what read the
  rule's figure. The rule stays and is not judged: `.chip .chip-neutral`
  "⊘ NOT MONITORED", then its level; its observed line "Not monitored
  since 14:20:00 UTC · last observed 92%". Firing before, it keeps its
  firing chip and "⊘ NOT MONITORED" beside it, and its Acknowledge; a
  critical one holds the speed until acknowledged or deleted. A new rule
  cannot be set on such a figure.
  Not counted in `stopped-count`: the player chose it.
- **[v0.6 changed]** **Held.** Each rule whose critical alert is firing
  and not acknowledged shows its hold line and its Acknowledge button; a
  warning holds nothing; the speed control's held state is the game
  screen's.
- **[v0.6 changed]** **Limit reached.** At 128 rules, "New alert" is `aria-disabled="true"`
  and `limit-note` under the heading reads "128 of 128 rules: delete one
  to set another." (the button's `aria-describedby`). An open form
  stays open; a `too_many_rules` refusal shows in `form-error`. The
  limit is the server's: the rules endpoint's `limit`, and the "128" in
  these words is that figure. With one rule left, filling both levels
  sets one and refuses the other (Alert Form: One set, one refused).
- **[v0.6 changed]** **Watching.** New alert, the form, Acknowledge, Delete and the inline
  confirmation are absent. The heading, count, states key, rules with
  their states, observed lines and hold lines, and the log stay. Empty
  text: "No alert rules in this game yet."
- **Ended.** As Watching. Empty text: "No alert rules were set in this
  game." A failed rules or log read's "Try again" stays enabled and
  reads, with no hint
  ([screens/game](../game/handoff.md#a-failed-parts-try-again): Ended).
- **Game left.** As Watching until the player joins again. A failed
  rules or log read's "Try again" stays enabled and reads, with no hint
  ([screens/game](../game/handoff.md#a-failed-parts-try-again): Game
  left).
- **Connecting.** The "Try again" of a failed rules or log read is
  `aria-disabled="true"`, described by `reconnect-hint` with the words
  "Connecting…", in the same place as in Reconnecting; nothing else
  here is disabled for it (the controls that change the game follow the
  screen's mode)
  ([screens/game](../game/handoff.md#a-failed-parts-try-again):
  Connecting).
- **[v0.6 changed]** **Reconnecting.** "New alert", "Set alert", "Acknowledge", "Delete",
  the confirmation's "Delete", and the "Try again" of a failed rules or
  log read (in every mode, Watching included) stay in place as
  `aria-disabled="true"`,
  each described by "Reconnecting…", shown as `reconnect-hint` (a
  `.field-hint`) under the shown view's heading: under "Alert rules" in
  the Rules view, under "Alert log" in the Log view (one line per view).
  The form's fields stay editable.
  After `--stale-after`, each observed line gains "last known · " at its
  start. On reconnection the rules and the log are read again, and the
  hint and the marks go.
- **Server unreachable.** As Reconnecting, the hint "Reconnecting…"
  included: the banner says the server is unreachable.
- **[v0.6 changed]** **Busy.** "Set alert", "Acknowledge" or a confirmation's "Delete"
  waiting for its answer: `aria-busy="true"`, label kept, no second
  send.
- **Lost request.** The connection drops while a set, acknowledge or
  delete waits for its answer: the button stops being busy; after the
  reconnection re-reads the rules, the outcome shows by itself (the rule
  listed, acknowledged or gone). If it did not happen, the form or the
  rule shows "Not sent: the connection dropped. Try again." as a
  `.field-error` (in `form-error`, or as the rule refusal). The UI never
  sends it again by itself.
- **[v0.6 changed]** **Other edge cases.** Action in progress does not
  arise in this section.
