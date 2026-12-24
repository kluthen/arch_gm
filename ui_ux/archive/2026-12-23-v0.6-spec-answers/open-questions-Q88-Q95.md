# Questions Q88, Q89 and Q91 to Q95, as asked

Verbatim, their links repointed. Q90 is still open.

- **Q88 — may the rail's Alerts tab move into the observability window?**
  **Recommended:** yes; the alert strip still shows and acknowledges what
  fires, everywhere. Against: the rules and the graphs then replace the
  map while read. Costly to reverse once built. See
  [screens/alert-rules](../../screens/alert-rules/intent.md#why-it-left-the-rail).
- **Q89 — what the server says of each figure.** Its label, short name,
  question, unit, group, order, whether it can stop and has averages; its
  state (never read, no reading yet, reading, stopped) and, in history,
  since when it is read; which figures exist for a box and are not
  monitored. The UI must not infer them. See
  [screens/observability](../../screens/observability/handoff.md#states-of-a-figure).
- **Q91 — the Monitoring section.** Where monitoring runs, how it is
  bought and stopped, what its failure shows, what happens to past
  readings, pins and rules once it stops (with spec O64 and O97). Nothing
  of the section is designed before. See
  [screens/observability](../../screens/observability/handoff.md#monitoring-section).
- **Q92 — figures on backups.** Named by data or by policy? The design
  assumes by data: the age of its newest copy, its last run, its shipping
  stopped. With the 3-2-1 rule's terms (spec O100). See
  [screens/backup-overview](../../screens/backup-overview/handoff.md).
- **Q93 — two small rules of "has no data".** Does it fire on a figure
  with no reading yet, and are logged errors counted per minute or per
  hour? The design assumes no, and per minute. See
  [screens/alert-rules](../../screens/alert-rules/handoff.md#alert-form).
- **Q95 — what a "path along the map's lines" excludes.** The map draws
  only calls. Read literally, a box nothing calls (a spare box kept for
  monitoring, the choice the trade recommends) has no path and watches
  nothing, and two boxes called by the same customers have one through
  the customers. The design takes the server's answer as it comes and
  assumes customers and third parties do not count; the spare box is a
  rule to settle, with the architect. See
  [screens/monitoring](../../screens/monitoring/handoff.md) (Coverage before
  buying).
- **Q94 — what the Monitoring section assumes.** A service watches
  the boxes the player ticks, all at first, and bills to the month's end;
  a tool is not moved, only cancelled and installed elsewhere; an upfront
  price is not returned; a rule and a pin may be set during setup; a
  critical alert firing on a cancelled figure holds the speed until
  acknowledged; "has no data" does not fire when there is nothing to
  measure. Prices, load and which figure comes from which source are the
  master spec's. See [screens/monitoring](../../screens/monitoring/handoff.md).
