# Alert rules: handoff

The rail's "Alerts" tab on the game screen
([screens/game](../game/handoff.md), region `rail-tabs`): the player's
alert rules with their alerts' states, the form that sets a rule, and the
alert log. Why it is shaped this way: [intent.md](intent.md). The
sequence of setting, firing, acknowledging and deleting is
[flows/alerts](../../flows/alerts/handoff.md).

Every visual value below is a token or class of
[ui_common.css](../../ui_common.css). Every string is given verbatim;
`{braces}` are filled by the UI. Game terms marked with a `.term` follow
[screens/glossary](../glossary/handoff.md).

> **Changes since v0.3**
> - *New:* the hardware sensor's observables, a "Hardware" group in Watch ([Composing the Condition](#composing-the-condition): Hardware observables)
> - *New:* the values' words beside the threshold, on the now line, the observed line and in the log ([Composing the Condition](#composing-the-condition): Value words)
> - *Changed:* "has no data" offered on a hardware observable as on a box metric ([Components and Content](#components-and-content): Condition field)
> - *Changed:* the Value field's unit and hint for a hardware observable and for support tickets ([Components and Content](#components-and-content): Value field)
> - *Changed:* the now line for a hardware observable ([Components and Content](#components-and-content): Preview)
> - *Changed:* the observable kinds, their words, their default condition, the condition in words ([Composing the Condition](#composing-the-condition): Observable kinds; Observable words; Default condition; Condition in words)
> - *Changed:* a segment's tickets are worded "support tickets" ([Composing the Condition](#composing-the-condition): Observable words; Condition in words)
> - *Changed:* the observed line and the log's Observed column for a hardware observable ([Components and Content](#components-and-content): Observed line; Log table)
> - *Removed:* nothing

## Layout Tree

```
alerts-panel (role=tabpanel, labelled by the "Alerts" tab; lives in .layout-rail-scroll)
  view-bar (.panel)
    view-switch (.seg-control .view-switch, role=group "Alerts view")
      view-rules (.seg-option, aria-pressed) "Rules"
      view-log (.seg-option, aria-pressed) "Log"
  rules-view (shown when "Rules" is pressed)
    rules-top (.panel .stack)
      rules-head (.panel-head)
        h3 "Alert rules" (.term on "Alert rules"; tabindex=-1)
        rules-count (.panel-figure .data) "3 of 32"
        new-rule (.btn .btn-sm) "New rule"
      limit-note (.field-hint; only when the limit is reached)
      reconnect-hint (.field-hint; while reconnecting or unreachable "Reconnecting…"; while connecting, with a failed read shown, "Connecting…")
      states-key (.ink-2; one line, four .term)
    rule-form (form, .panel .stack; only while open)
      h4.bold "New alert rule"
      field-watch (.field) .select with optgroups
      condition-row (.stack)
        field-condition (.field) .select
        field-value (.field) .input-suffix > .input (absent for "has no data")
      field-rule-id (.field) .input .data
      preview (.stack) sentence, raw condition (.data .ink-2), now line (.data .ink-2)
      form-error (.field-error; only for a refusal tied to no field)
      form-actions (.cluster)
        set-rule (.btn .btn-primary) "Set rule"
        cancel (.btn .btn-quiet) "Cancel"
    rule-list (ul, role=list)
      rule-item (li, .list-row), one per rule, sorted by rule id
        rule-top (.list-row-head)
          rule-id (h4, .data, tabindex=-1)
          state-chip (.chip …)
        rule-condition (words, then raw in .data .ink-2)
        rule-observed (.data .ink-2) "Observed {value} · since {time}"
        rule-hold (.ink-2; only while firing and unacknowledged) "‖ Holds speed at x1"
        rule-actions (.cluster)
          acknowledge (.btn .btn-alert .btn-sm; only while firing and unacknowledged)
          delete (.btn .btn-danger .btn-sm)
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
  status (.visually-hidden, aria-live=polite): results of this tab's own actions
```

- **Order of the rules.** Rules are sorted by rule id, in code-point
  order, and never move when their state changes. A rule set elsewhere
  (before a reload) takes its place in that order.
- **One panel, two views.** The Rules and Log views share the tab; only
  one is shown. The view chosen is kept while the game screen is open;
  the tab opens on Rules the first time.
- **Scrolling.** The whole tab scrolls inside the rail's scroll area;
  nothing in it is sticky.

## Components and Content

### Header and View Switch

- **View switch.** `.seg-control .view-switch` with two `.seg-option` buttons,
  "Rules" and "Log", each with `aria-pressed`; the pressed one is the
  view shown. Group label for assistive technology: "Alerts view".
- **Rules heading.** `h3` "Alert rules", the words wrapped in a `.term`
  (glossary key "alert rule").
- **Rule count.** `.panel-figure .data`: "{n} of {limit}", e.g. "3 of
  32". Its accessible text: "{n} of {limit} alert rules set". `{limit}`
  is the rules endpoint's `limit`, 32 in v0.2 (see the States item
  Limit reached).
- **New rule button.** `.btn .btn-sm` "New rule". Opens the rule form at
  the top of the list, empty. While the form is open the button is
  absent (the form is the one place a rule is being written).
- **States key.** One line under the heading, `.ink-2`: "An alert is
  ● resolved, ▲ firing, or △ firing and acknowledged." The words
  "alert", "resolved", "firing" and "acknowledged" are each a `.term`
  (glossary keys "alert", "resolved", "firing", "acknowledge"). Shown
  in every state of the tab, empty included.

### New Rule Form

- **Form frame.** A `form` element, `.panel .stack`, labelled by its
  `h4` "New alert rule". It opens inline at the top of the rules view,
  under the states key and above the rule list, never as a dialog.
- **Watch field.** `.field`, label "Watch", a `.select` whose options
  are the observables the stream's `hello` lists, worded and grouped as
  in [Composing the Condition](#composing-the-condition): Observable
  words. First option, selected when the form opens empty: "Choose…"
  with an empty value.
- **[v0.4 changed]** **Condition field.** `.field`, label "Condition", a `.select` with
  "is above", "is at or above", "is below", "is at or below", and, for
  a box metric or a hardware observable only, "has no data". Its default when an observable is
  first chosen is given in Composing the Condition: Default condition.
  Before an observable is chosen, its first option, "Choose…" with an
  empty value, is selected, as Watch's is; that option goes once an
  observable is chosen.
- **[v0.4 changed]** **Value field.** `.field`, label "Value", an
  `.input` (`inputmode` "decimal", `.data`) inside `.input-suffix` with
  the unit: "%" after the input for a box metric, "customers" after it
  for a customer count, "support tickets" after it for a segment's
  support tickets, "mentions" after it for social mentions, the
  scenario's currency symbol before it for money (as the rest of the
  game screen formats money), none for a hardware observable. Hint
  under it, `.field-hint`:
  - box metric: "A whole number of percent, as the gauges show it."
  - customers: "A whole number of customers."
  - support tickets: "A whole number of support tickets in the last
    hour."
  - social mentions: "A whole number of mentions in the last hour."
  - money: "An amount, such as 100.00."
  - hardware: the observable's values in words, beside the threshold
    (Composing the Condition: Value words): "0 working, 1 failed."; "0
    ok, 1 degraded, 2 rebuilding, 3 lost."; "0 on, 1 on battery, 2
    off."
  The field is removed, not disabled, while "has no data" is chosen.
  Before an observable is chosen it has no unit and no hint.
- **Condition and Value.** `condition-row` is a `.stack`: Condition
  above Value, at every rail width (side by side, the hint would not
  leave Value room).
- **Rule id field.** `.field`, label "Rule id", an `.input .data`,
  prefilled from the condition (Composing the Condition: Proposed rule
  id). Hint: "Lowercase letters, digits and hyphens, starting with a
  letter. Proposed from the condition; you may change it."
- **[v0.4 changed]** **Preview.** Under the fields, three lines:
  - the sentence, `.ink-1`: "Fires when {condition in words}." (e.g.
    "Fires when App server CPU is above 80%."); until both an
    observable and a condition are chosen: "Choose what to watch and a
    condition." in `.ink-2`; once both are, while the value is empty:
    "Enter a value to complete the condition." in `.ink-2`;
  - the raw condition, `.data .ink-2`, prefixed "Condition: " (e.g.
    "Condition: app.cpu>80"); absent until the condition is complete;
  - the now line, `.data .ink-2`: "Now: {value}" with the observable's
    latest value from the stream's frames, always with its unit, a
    count worded per [screens/game](../game/handoff.md#formats)
    (Formats: Counts) (e.g. "Now: 23%", "Now: 10
    customers", "Now: 4 support tickets", "Now: 3 mentions", "Now: $512.40",
    "Now: ⊘ no data"); a signal no frame has carried yet reads "Now:
    not yet known", never "Now: 0"; absent until an observable is
    chosen. It reports the value; it never says whether
    the rule would fire. A hardware observable's value is followed by
    its word (Composing the Condition: Value words): "Now: 1,
    degraded", "Now: 0, on"; while it has no data (the part, the array
    or the site cannot be reached, or is not known): "Now: ⊘ no data".
- **Set rule button.** `.btn .btn-primary` "Set rule", the one primary
  button of the view. It first checks only that the required fields are
  filled (Required fields, below); then it sends the rule and turns busy
  (`aria-busy="true"`) until the rule appears in the rule list or a
  refusal arrives.
- **Cancel button.** `.btn .btn-quiet` "Cancel". Closes the form and
  discards what it held, without asking.
- **Required fields.** Watch, Condition, Value (unless "has no data")
  and Rule id must be filled. An empty one gets `aria-invalid="true"`
  and a `.field-error` under it: "Choose what to watch.", "Choose a
  condition.", "Enter a value.", "Enter a rule id." Nothing else is
  checked in the browser: the server judges the value, the id and the
  condition.
- **Refusal under its field.** A refusal of the rule shows under the
  field it concerns, as a `.field-error` with `aria-invalid` on the
  field, in the words of
  [flows/connection/handoff.md](../../flows/connection/handoff.md)
  (Refusals in Words), placed by code:
  - `unknown_observable`: under Watch;
  - `invalid_params` with `path` `rule` (a malformed id): under Rule
    id;
  - `invalid_condition`: under Value, or under Condition when "has no
    data" is chosen;
  - `rule_exists`: under Rule id;
  - any other refusal whose `path` names a field of the form (`rule` or
    `condition`): under Rule id, or under Value;
  - every other code (`too_many_rules`, `already_pending`, `not_joined`,
    `game_ended`, `invalid_request`, an unknown code with the server's
    message): in `form-error`, above the buttons.
  The error clears when the player changes the field it sits under, or
  sends again.
- **Draft kept.** What the form holds survives a switch to the Log view
  or to another rail tab, and is discarded by Cancel, by a rule set, or
  by leaving the game screen.

### Rule List

- **Rule item.** One `li` per rule, `.list-row`; its first line,
  `rule-top`, is a `.list-row-head`.
- **Rule id heading.** `h4`, `.data`, the rule id as the server holds
  it; `tabindex="-1"` so focus can be placed on it.
- **State chip.** At the right of the rule id (`.list-row-head`):
  - resolved: `.chip .chip-ok` "● RESOLVED";
  - firing, not acknowledged: `.chip .chip-alert` "▲ FIRING";
  - firing, acknowledged: `.chip .chip-warn` "△ FIRING · ACKNOWLEDGED".
  The chip is static text; screen readers read its words.
- **Condition line.** The condition in words, `.ink-1` (e.g. "App
  server CPU is above 80%"), then the raw condition in `.data .ink-2`
  (e.g. "app.cpu>80"). A condition the UI cannot word (Composing the
  Condition: Wording a listed rule) shows its raw form only.
- **[v0.4 changed]** **Observed line.** `.data .ink-2`: "Observed
  {value} · since {time}", e.g. "Observed 92% · since 10:41:00 UTC".
  `{value}` is formatted as the Value field's unit says, a hardware
  observable's with its word ("Observed 1, degraded · since 10:41:00
  UTC"); no data is "⊘ no data". `{time}` is
  the game time written per [screens/game](../game/handoff.md#formats)
  (Formats: Short time), so one on an earlier game day than the clock's
  reads "since Mon 01-11 10:41:00 UTC". "Since" is when the alert
  entered its state: when it fired, for a firing alert, acknowledged or
  not; when it resolved, or the rule was set, for a resolved one. Both
  come from the rule as the rules endpoint gives it (`observed`, `null`
  for no data; `since`, the game time it entered its state) and from the
  `alert` messages.
- **Hold line.** Only while the alert is firing and not acknowledged,
  `.ink-2`: "‖ Holds speed at x1", the same words as the alert strip's
  row. On the first rule item in the list that shows it, the word
  "Holds" is a `.term` (glossary key "held"); on the others it is plain
  text.
- **Acknowledge button.** `.btn .btn-alert .btn-sm` "Acknowledge", only
  while the alert is firing and not acknowledged. It does not ask. It
  sends the acknowledgement and turns busy until the stream reports the
  alert acknowledged or a refusal arrives. Accessible name
  "Acknowledge {id}".
- **Delete button.** `.btn .btn-danger .btn-sm` "Delete", on every rule.
  It asks first (Delete confirmation). Accessible name "Delete {id}".
- **Delete confirmation.** `.inline-confirm` replaces the rule's
  actions, with the question, then "Delete" (`.btn .btn-danger
  .btn-sm`) and "Cancel" (`.btn .btn-quiet .btn-sm`). The question
  depends on the alert's state:
  - firing, not acknowledged: "Delete rule {id}? Its alert resolves and
    stops holding the speed."
  - firing, acknowledged: "Delete rule {id}? Its alert resolves."
  - resolved: "Delete rule {id}?"
  Confirming sends the deletion; the confirm's Delete turns busy until
  the rule leaves the list or a refusal arrives. If the alert's state
  changes while the question is shown, the question's words change with
  it; the buttons stay where they are.
- **Rule refusal.** A refused acknowledgement or deletion shows under
  the rule's actions as a `.field-error`, in the words of Refusals in
  Words (`not_firing`, `no_such_rule`, `already_pending`, `not_joined`,
  `game_ended`, or an unknown code's message). It clears on the rule's
  next state change or the player's next action on it.
- **Action results announced.** The `status` live region (polite)
  announces only the results of actions taken in this tab: "Rule {id}
  set.", "Alert {id} acknowledged.", "Rule {id} deleted." A firing or a
  resolution is never announced here: the alert strip and the speed
  control announce it (screens/game), and saying it twice would bury it.
- **Rules empty text.** `.empty-state`: "No alert rules yet. Set one to
  be woken when something changes: when its alert fires, the speed
  drops to x1 and is held there until you acknowledge the alert,
  delete its rule, or it resolves."

### Log

- **Log heading.** `h3` "Alert log", the words wrapped in a `.term`
  (glossary key "alert log").
- **Log table.** `.data-table`, newest first, columns:
  - "Time (UTC)": the entry's game time, written per
    [screens/game](../game/handoff.md#formats) (Formats: Row time),
    "01-12 14:20:05";
  - "Rule": the rule id, `.data`, plain text (a deleted rule no longer
    exists, so ids are never links);
  - "Change": "▲ fired", "● resolved", "△ acknowledged" or "rule
    deleted", glyph and word in `.ink-1`: the cell carries `.ink-1
    .nowrap`, overriding the table's default ink-2 for its cells; never a chip
    (the solid tag belongs to a live firing alert only);
  - "Observed" (head `th.num`, cell `td.num`): the observed value as on the observed line,
    "⊘ no data" for no data, and an empty cell when the entry carries
    no value; **[v0.4 changed]** a hardware observable's value with its
    word, "1, degraded".
  Entries with the same tick keep the server's order, reversed.
- **Log cell wrapping.** The Time cell is `.nowrap`, as is Change;
  Observed (`td.num`) is one short value. The Rule cell may wrap: an id
  can be 40 characters, wider than the rail, so a long one breaks (at
  its hyphens, where the browser breaks it).
- **Log rows not interactive.** Rows have no hover, no selection and
  no focus.
- **Log length.** The table shows the newest 200 entries; when there are
  more, `log-more` "Show {n} more" (`{n}` the smaller of 200 and what is
  left) adds the next 200 below.
- **New log entries.** A new entry is added at the top without
  animation; the rail keeps the rows the player is reading in place
  (scroll anchoring), so nothing jumps under the pointer.
- **Log empty text.** `.empty-state`: "No alert changes yet. Every
  firing, resolution, acknowledgement and deleted rule is listed here,
  newest first."

## Composing the Condition

The UI turns the player's choices into v0.1's condition syntax and into
words; it decides nothing about the condition. The server judges it.

- **Observable kinds.** Each name in the `hello`'s
  list of observables is one of:
  - box metric: `<box>.cpu` or `<box>.mem`, where `<box>` is a box of
    the game's architecture; unit percent; "has no data" allowed;
  - customers: `customers`, or `<segment>.customers` for a segment of
    the game; unit customers;
  - signal: `<segment>.tickets` for a segment of the game, unit
    tickets; `social`, unit mentions; both count what arrived in the
    last hour;
  - **[v0.4 new]** hardware: `<part>.status`, `<box>.array`,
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
- **Segments not yet active.** The `hello` also lists
  the observables of a segment the game has not activated yet, with no
  data until then. A name `<id>.customers`, `<id>.tickets` or
  `<id>.mrr` whose `<id>` is neither a box of the architecture nor a
  segment in the game's state is such a segment's: it is not offered
  in Watch, nor in Other. Once the state lists the segment (it is
  re-read on `segment_activated`), its observables are offered in their
  kinds' groups, at their `hello` place. A listed rule on such an
  observable (set outside the UI) shows its raw `condition`, per
  Wording a listed rule, until then.
- **[v0.4 new]** **Hardware observables.** Only when the stream's
  `hello` lists them. A name is the hardware kind when its suffix is
  `.status` and its prefix is a part of the asset inventory, `.array`
  and a box of the architecture, or `.power` and a site of the game's
  state; any other such name is "Other". Labels come from the state:
  the part's label, whole, which already names the box it sits in, or
  its site when it sits in none ("Disk d1 of App server", "Internet
  line line1 at The office"), so the UI adds no place of its own; the
  box's label; the site's label.
- **[v0.4 changed]** **Observable words.** Option text and condition
  words, from the game's box, part, site and segment labels:

  | Observable | Option and words | Group |
  |---|---|---|
  | `<box>.cpu` | "{box label}: CPU"; words "{box label} CPU" | one group per box, labelled "{box label}", in the map's left-to-right order |
  | `<box>.mem` | "{box label}: memory"; words "{box label} memory" | the box's group, after CPU |
  | `customers` | "Customers, all segments" | "Customers", the group's first option |
  | `<segment>.customers` | "Customers: {segment label}" | "Customers", in `hello` order |
  | `<part>.status` | "{part label} status", e.g. "Disk d1 of App server status", "Internet line line1 at The office status" | "Hardware", after the box groups, in `hello` order (v0.4 new) |
  | `<box>.array` | "{box label} array", e.g. "App server array" | "Hardware", in `hello` order (v0.4 new) |
  | `<site>.power` | "{site label} power", e.g. "The office power" | "Hardware", in `hello` order (v0.4 new) |
  | `<segment>.tickets` | "Support tickets: {segment label}" (v0.4 changed) | "Signals", after "Customers", in `hello` order |
  | `social` | "Social mentions" | "Signals", after the segments' tickets |
  | `mrr` | "MRR" | "Money" |
  | `<segment>.mrr` | "MRR: {segment label}" | "Money", after "MRR", in `hello` order |
  | `cash` | "Cash" | "Money" |
  | `unbilled` | "Unbilled hosting" | "Money" |
  | other | the raw name | "Other", last |

  The groups stand in this order: the box groups, "Hardware",
  "Customers", "Signals", "Money", "Other".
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
- **[v0.4 new]** **Value words.** Each hardware observable's values,
  as the hardware sensor defines them, in words:
  - `<part>.status`: 0 "working", 1 "failed";
  - `<box>.array`: 0 "ok", 1 "degraded", 2 "rebuilding", 3 "lost";
  - `<site>.power`: 0 "on", 1 "on battery", 2 "off".
  A value is written "{value}, {word}" ("1, degraded"); a value with
  no word (outside the list, or not a whole number) is written alone.
  In a condition, the words of the listed values the comparison takes
  in follow the threshold in parentheses, joined by ", " and a last
  " or ": "is at or above 1 (degraded, rebuilding or lost)", "is above
  0 (failed)"; when it takes in none, "(no value)". The UI lists the
  values the comparison takes in; it never judges which is worse.
- **[v0.4 changed]** **Default condition.** When an observable is first
  chosen, Condition takes its kind's default: "is above" for a box
  metric, for unbilled hosting and for a signal, "is below" for
  customers, MRR (a segment's included) and cash, "is at or above"
  for hardware, "is above" for other.
  Choosing another observable later keeps the player's condition, unless
  it was "has no data" and the new observable is neither a box metric
  nor hardware: then the kind's default.
- **Operators.** "is above" `>`, "is at or above" `>=`, "is below" `<`,
  "is at or below" `<=`, "has no data" `=nodata`.
- **Raw condition.** `{observable}{operator}{value}`, with the value as
  typed, spaces trimmed from its ends and nothing else changed (e.g.
  `app.cpu>80`, `bakeries.customers<9`, `cash<100.00`); for "has no data",
  `{observable}=nodata` (e.g. `app.cpu=nodata`).
- **Condition in words.** Used in the preview sentence ("Fires when
  {words}.") and on each rule's condition line:
  - box metric: "{box label} CPU is above 80%", "{box label} memory has
    no data";
  - customers, all segments: "there are more than 9 customers" (`>`),
    "at least 9" (`>=`), "fewer than 9" (`<`), "at most 9" (`<=`),
    e.g. "there are fewer than 9 customers";
  - a segment: the same, followed by " in {segment label}", e.g. "there
    are fewer than 9 customers in Bakeries";
  - **[v0.4 changed]** a segment's support tickets: "there are more
    than 5 support tickets in the last hour from {segment label}"
    (`>`), "at least 5" (`>=`), "fewer than 5" (`<`), "at most 5"
    (`<=`), e.g. "there are at least 5 support tickets in the last
    hour from Bakeries";
  - **[v0.4 new]** hardware: the option text, the operator in words,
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
- **Proposed rule id.** Built from the observable, the operator and the
  value, all lower case:
  - the observable with `.` replaced by `-` (`app-cpu`,
    `bakeries-customers`, `customers`, `bakeries-tickets`, `social`);
  - then `above`, `at-or-above`, `below`, `at-or-below`, or `nodata`;
  - then the value (none for `nodata`), with a trailing `.00` or `.0`
    dropped and any other `.` replaced by `-` (`100.00` gives `100`,
    `99.50` gives `99-50`);
  - joined by `-`: `app-cpu-above-80`, `app-cpu-nodata`,
    `customers-below-9`, `bakeries-customers-at-or-below-8`,
    `cash-below-100`, `bakeries-tickets-above-5`, `social-above-3`;
  - cut to its first 40 characters, then any trailing `-` removed.
  It follows the condition as the player composes it. Once the player
  types in the Rule id field, it stops following; emptying the field
  makes it follow again.
- **Wording a listed rule.** A listed rule is worded from its parts as
  the rules endpoint gives them (`observable`, `op`, `value`), with the
  same table; the UI does not parse `condition`. A rule whose parts do
  not word (an observable the game no longer has, an operator this
  version does not know) shows its raw `condition` only.

## Opening the Tab

The game screen owns tab switching
([screens/game](../game/handoff.md), region `rail-tabs`); it opens this
tab with one of these requests, and the tab does the rest.

- **Open on a rule.** From the alert strip's "Rules" on a row: the
  Rules view is shown, the rule is scrolled into view, and focus goes to
  its rule id heading.
- **Open on the firing rules.** From the strip's "+n more firing" and
  from the held explanation's "See rules": the Rules view is shown and
  focus goes to the rule id of the first rule, in list order, whose
  alert is firing and not acknowledged; if none is, to the "Alert rules"
  heading (`tabindex="-1"`).
- **Open the form with an observable.** From the Box tab's "New rule on
  this box" ([screens/box-details](../box-details/handoff.md)): the
  Rules view is shown and the form opens with Watch set to that box's
  CPU (`<box>.cpu`), Condition at its default and the rule id
  proposed; focus goes to Condition. If a draft is already open, its
  Watch is replaced and the rest kept. When the limit is reached, or
  the game cannot be changed (Watching, Ended), the form does not open:
  the tab opens on the Rules view with focus on the "Alert rules"
  heading, and the limit note or the absent controls say why.
- **Open by the tab.** The player choosing the "Alerts" tab: the view
  last shown, focus on the tab itself as the tabs pattern does.

## Focus and Keyboard

- **View switch keys.** Each `.seg-option` is a button and a tab stop;
  Enter or Space presses it. Focus stays on it after the view changes.
- **Opening the form.** "New rule" opens the form and moves focus to
  Watch. The "New rule" button disappears while the form is open.
- **Submitting.** Enter in any input of the form submits it, as "Set
  rule" does. With a required field empty, focus moves to the first
  empty one.
- **After a rule is set.** The form closes, the new rule's item is
  scrolled into view, and focus goes to its rule id heading.
- **After a refusal.** Focus moves to the field the error sits under, or
  stays on "Set rule" for an error in `form-error`; the error is the
  field's `aria-describedby`.
- **Cancel and Escape in the form.** "Cancel", or Escape anywhere in the
  form while no `.select` is open, closes it and returns focus to "New
  rule". Escape in an open `.select` only closes the select.
- **After acknowledging.** The Acknowledge button disappears; focus goes
  to the rule's id heading.
- **Delete asks.** "Delete" replaces the actions with the inline
  confirmation and moves focus to its "Cancel". "Cancel", or Escape
  inside the confirmation, restores the actions and returns focus to
  "Delete".
- **After a rule is deleted.** Focus goes to the next rule's id heading,
  else the previous one's, else "New rule" (or the "Alert rules"
  heading when "New rule" is absent).
- **When a focused control disappears.** If the alert changes state and
  removes the focused control (Acknowledge on an alert that resolved by
  itself), focus goes to the rule's id heading. If the rule itself
  disappears, as After a rule is deleted.
- **Waiting controls stay focusable.** A control made `aria-disabled`
  while reconnecting or at the limit keeps its tab stop; its reason is
  its `aria-describedby`.

## Responsive Behavior

- **Compact.** Rail at its compact `--rail-w`. On a rule item, the state
  chip moves under the rule id when both do not fit on one line. In the
  log, the Observed column is dropped and its value is shown under the
  Change word in the same cell.
- **Standard.** The log has its four columns.
- **Wide.** As standard, in the wider rail.
- **Short.** Nothing in the tab changes; the rail's scroll area is
  shorter, so opening the form scrolls it into view at the top of the
  scroll area.
- **Projection mode.** Tokens only: larger type and the inks of
  Projection. The raw conditions stay visible (`.ink-2` is legible in
  Projection). In the compact rail, the log folds Observed under Change
  as in Compact; in the standard and wide rails it keeps four columns.

## States

- **Empty.** No rules: `rules-empty` replaces the list; the heading, the
  count ("0 of 32"), "New rule" and the states key stay. No log entries:
  `log-empty` replaces the table.
- **Loading.** On the first load of the game screen, before the rules
  are read (the rules endpoint, `GET /v1/games/{id}/alerts`), the rule
  list shows three `.skeleton` rule items, and after
  `--skeleton-label-after` a `p.loading-line` "Loading…"; the count
  reads "…" and "New rule" is absent until the rules and their `limit`
  are read. The log loads from the alert log journal the same way, with
  three skeleton rows. Each rule's observed value and "since" come with
  the rule. A refresh (after a reconnection) keeps what is shown.
- **Error.** The rules cannot be read: the list's place holds a
  `.load-error`, "The alert rules could not be loaded." with "Try
  again" (`.btn .btn-sm`), and "New rule" is absent until they load.
  The log cannot be read: a `.load-error`, "The alert log could not be
  loaded." with "Try again" (`.btn .btn-sm`). The rest of the game
  screen keeps working.
- **Refused.** Shown in words next to what caused it, never retried:
  for the form, Refusal under its field; for a rule, Rule refusal.
  `not_joined` and `game_ended` are also handled by the game screen
  (Game left, Ended) as [flows/alerts](../../flows/alerts/handoff.md)
  routes them.
- **No data.** An observed value of no data is "⊘ no data", on the
  observed line, in the log, and on the form's now line; never "0" and
  never blank.
- **Held.** Each rule whose alert is firing and not acknowledged shows
  its hold line and its Acknowledge button; the speed control's held
  state is the game screen's.
- **Limit reached.** At 32 rules, "New rule" is `aria-disabled="true"`
  and `limit-note` under the heading reads "32 of 32 rules: delete one
  to set another." (the button's `aria-describedby`). An open form
  stays open; a `too_many_rules` refusal shows in `form-error`. The
  limit is the server's: the rules endpoint's `limit` (32 in v0.2), and
  the "32" in these words is that figure.
- **Watching.** New rule, the form, Acknowledge, Delete and the inline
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
- **Reconnecting.** "New rule", "Set rule", "Acknowledge", "Delete",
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
- **Busy.** "Set rule", "Acknowledge" or a confirmation's "Delete"
  waiting for its answer: `aria-busy="true"`, label kept, no second
  send.
- **Lost request.** The connection drops while a set, acknowledge or
  delete waits for its answer: the button stops being busy; after the
  reconnection re-reads the rules, the outcome shows by itself (the rule
  listed, acknowledged or gone). If it did not happen, the form or the
  rule shows "Not sent: the connection dropped. Try again." as a
  `.field-error` (in `form-error`, or as the rule refusal). The UI never
  sends it again by itself.
- **Other edge cases.** Action in progress and Not monitored do not
  arise in this tab.
