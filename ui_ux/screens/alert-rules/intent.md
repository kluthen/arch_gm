# Alert rules: intent

The rail's "Alerts" tab: where the player writes the conditions that will
wake them, sees which of them hold now, and reads what happened while
they were away. The buildable structure is in [handoff.md](handoff.md);
the sequence from setting a rule to its alert resolving is
[flows/alerts](../../flows/alerts/intent.md).

> **Changes since v0.3**
> - *New:* the hardware sensor's observables, grouped and worded ([Setting a Rule Without Knowing the Syntax](#setting-a-rule-without-knowing-the-syntax): Hardware, named by what it is; Codes in words)
> - *Changed:* a segment's tickets are support tickets ([Setting a Rule Without Knowing the Syntax](#setting-a-rule-without-knowing-the-syntax): Signals, watchable like customers)
> - *Changed:* "has no data" offered on hardware too ([Setting a Rule Without Knowing the Syntax](#setting-a-rule-without-knowing-the-syntax): "has no data" for box metrics and hardware)
> - *Removed:* nothing

## Whom It Serves

- **U1, the Learner, first.** U1.G1 (see why a service fails) and U1.G2
  (practise trade-offs under time and incomplete information) both run
  through this tab. Alert rules are the one tool the player has against
  not seeing: a crashed box shows only "no data", and nothing in the
  game says so unless the player asked to be told. The tab is where the
  lesson of the first scenario is either learnt or not: a rule on the
  server's metrics going blank is what lets a player run at speed and
  still react in minutes.
- **U3, the Curious Player.** U3.G1 (a game that explains itself): the
  preview sentence says in plain words what the rule will do, the states
  key defines resolved, firing and acknowledged in one line, and every
  term opens its definition.
- **U2, the Teacher-Author.** U2.G3 (show a game to a group): a watched
  or projected game shows the rules, their states and the log read-only,
  with the raw condition visible, so a teacher can point at
  `app.cpu=nodata` and say what it means. U2 writes the same conditions
  on the command line; the raw form is the one they know.

## The Focal Point

The rule list, and in it the alert state of each rule. The tab answers
"what am I watching, and is any of it happening now?" before anything
else. A firing, unacknowledged alert is already the loudest thing on the
screen in the alert strip; here it is one rule among the others, marked
by the solid "▲ FIRING" chip (the solid tag marks a live, unacknowledged
alert wherever it appears, and this is the same alert as the strip's)
and the amber Acknowledge button. The tab does not repeat the strip's attention: no
pulse, no tinted row, no announcement. One loud place is enough, and a
second would compete with it.

The rules stay in order of their id and never move when their state
changes. At speed, alerts fire and resolve while the player reads; a
list sorted by state would reorder under the pointer, and a click meant
for one rule's Delete would land on another's. The strip already puts
firing alerts first; the list's job is to be where the player left it.

## Setting a Rule Without Knowing the Syntax

The server speaks v0.1's condition syntax (`app.cpu>80`); U1 and U3 do
not. So the form asks the three questions a person would answer ("watch
what?", "when it is…?", "how much?") with the trade's words, and shows
the syntax back as the result, beside a sentence in plain English. The
player learns the notation by seeing it, which serves U1 at work later,
and never has to type it.

- **Observables from the stream, not from a list the UI keeps.** The
  form offers exactly the observables the stream's `hello` lists, so the
  UI can never offer something the player cannot see, and a later
  version's sensors appear without a UI change ("Other", raw, until the
  UI learns to word them).
- **A segment not yet active is not offered.** The
  stream names a dormant segment's observables from the start, but the
  game has not shown that segment: it has no label in the state, and
  offering "hartley.customers" would announce the offer that opens it,
  as the briefing's segment list avoids doing. Once the segment is
  active, its figures are watchable like any other's; before then they
  have no data.
- **Grouped by box, then customers, then money.**
  The groups follow the game screen's mental model: the map is the
  architecture, the rail is the business. Boxes come in the map's
  left-to-right order, so "App server" is where the player's eye
  already puts it. Signals sit between customers and money (below).
- **[v0.4 changed]** **Signals, watchable like customers.** Support
  tickets and social mentions are business figures, not monitoring: the game hears
  them without any sensor, and a business with no monitoring at all is
  woken by them. So the form offers them as it offers customers, in
  their own "Signals" group right after "Customers", worded as counts
  "in the last hour" so the player knows the figure is a window, not a
  total. A rule on a segment's tickets is the realistic first alert of
  a company that has bought nothing, and the lesson is in its lag:
  set beside a rule on a box's CPU, it fires half an hour later. They
  read "support tickets" in every game, never a bare "tickets", so a
  rule on them is never mistaken for one on a repair ticket.
- **[v0.4 new]** **Hardware, named by what it is.** When the scenario
  grants the hardware sensor, the RAID controller's and the UPS's own
  alerts become watchable: each part's status, each box's array, each
  site's power. They get their own "Hardware" group after the boxes,
  each named by the part, box or site it watches ("Disk d1 of App
  server status", "App server array", "The office power"), because the
  player thinks "the App server's disk", not `d1.status`. A rule on an
  array going degraded is the alert that turns a failed disk into a
  calm swap instead of a lost array on the second failure, which is
  the lesson of a v0.4 scenario.
- **[v0.4 new]** **Codes in words.** The sensor reports codes (0 ok, 1
  degraded, 2 rebuilding, 3 lost), and a threshold on a code means
  nothing without its scale. So the scale sits beside the threshold as
  the hint, the now line says the word with the number ("Now: 1,
  degraded"), and a condition lists the states it takes in ("at or
  above 1 (degraded, rebuilding or lost)"). The UI only lists which
  codes a comparison takes in; it never ranks states as better or
  worse, which would be a judgement of its own. "Has no data" is
  offered on these as on a box metric: a site that drops off the
  sensor (its line down, its switch dead) is as worth an alert as a
  crashed box, and the rule says nothing about which it is.
- **Operators in words.** "is at or above" rather than `>=`: the
  difference between above and at-or-above is the kind of thing a
  student gets wrong once and remembers, if it is spelled out.
- **[v0.4 changed]** **"has no data" for box metrics and hardware.** It is the condition that wins
  the first scenario, and the API allows it on a box metric and on a
  hardware observable. It is offered
  plainly in the same list as the thresholds, not hidden or suggested:
  finding it is the lesson. The empty state deliberately does not
  propose a rule.
- **A value with its unit, and the value now.** The unit (%, customers,
  the currency) sits on the field so nobody types 0.8 for 80%. The "Now"
  line shows the observable's latest value so the player picks a
  threshold against reality: 80% CPU means something different on a
  server at 20% and on one at 75%. It never says "this would fire": that
  judgement is the server's, and a rule whose condition already holds
  simply fires when it is set, which is the game's rule and worth seeing.
- **A proposed rule id.** Naming things is a chore the first time and a
  convention later. `app-cpu-above-80` is readable in the alert strip,
  the log and the chart's threshold label, and the player can change it.
- **The server validates.** The UI checks only that the fields are
  filled. Whether 120% is a valid threshold or `9.5` customers a valid
  count is the server's to say, in words, under the field concerned.
  That keeps the game's rules in one place and teaches nothing false
  when they change.

## Why the Form Is Inline

The game runs while the player writes a rule: there is no pause. A modal
dialog would cover the map's gauges the player is choosing a threshold
against, and the strategy keeps the one modal for the resize. Inline at
the top of the tab, the form leaves the map, the strip and the speed
control in view, and a rule that fires while the player types is seen at
once. The draft survives a look at another tab, since the player will
check the Box tab's history before choosing a number.

The Box tab's "New rule on this box" opens the same form with that
box's CPU chosen: the most common rule starts where the player was
looking, without a second form to keep in step.

## Acknowledge Does Not Ask; Delete Does

Acknowledging is the incident response: it must be one action, from the
strip, from this tab or from the held explanation, and it loses
nothing: the alert keeps firing and the rule stays. Deleting loses the
rule, resolves its alert and, for an unacknowledged one, releases the
speed: the inline question names exactly that, in place, without a
dialog that would cover the strip.

There is no "edit": the API has none (a rule's id is taken until it is
deleted). To change a threshold the player deletes the rule and sets a
new one, which also resolves the old alert. Offering "edit" as a hidden
delete-and-set would hide that consequence.

## The Log Behind a Switch

The alert log answers "what happened while I wasn't looking", which
matters to a student back from an interruption, but less often than the
rules. It shares the tab behind a "Rules | Log" switch rather than
taking a tab of its own, which the rail at 1280×720 cannot afford.

The rail now holds five tabs (Box, Costs, Customers,
Offers, Alerts) and has no room for a sixth, so the switch stays.

Its entries are plain glyph-and-word rows, not chips: the solid alert
tag means "firing now", and a log full of them would wear that meaning
out.

## What Was Left Out

- **Ordering by state, and grouping firing rules first.** The strip does
  this; the list stays still (see The Focal Point).
- **Client-side validation of values and ids.** The server's rules, in
  one place.
- **Suggested rules or a "recommended" rule.** It would give away the
  scenario's lesson.
- **Sound, desktop notifications, or a blinking tab.** The spec rules
  them out; the drop to x1 already guarantees nothing runs fast past a
  firing alert.
- **Silences and alert policies.** A later version's bought monitoring;
  the tab has room for them below the rules.
