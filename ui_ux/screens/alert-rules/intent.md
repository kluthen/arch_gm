# Alert rules: intent

> **Changes since v0.5**
> - *Changed:* the rules live in the observability window, no longer in the rail ([Why It Left the Rail](#why-it-left-the-rail))
> - *New:* a warning and a critical level, written in one form ([Two Levels, One Form](#two-levels-one-form))
> - *New:* a rule whose figure stopped is neither resolved nor explained ([A Rule Gone Blind](#a-rule-gone-blind))
> - *New:* acknowledging every critical alert at once ([Acknowledge Does Not Ask; Delete Does](#acknowledge-does-not-ask-delete-does))
> - *Changed:* the solid tag is critical's alone ([The Focal Point](#the-focal-point)); why the form is inline ([Why the Form Is Inline](#why-the-form-is-inline)); the log's switch ([The Log Behind a Switch](#the-log-behind-a-switch)); new sensors are described by the server ([Setting a Rule Without Knowing the Syntax](#setting-a-rule-without-knowing-the-syntax)); what was left out ([What Was Left Out](#what-was-left-out))
> - *Changed:* words that follow from the above ([Alert rules: intent](#alert-rules-intent); [Whom It Serves](#whom-it-serves): U1, the Learner, first; [Two Levels, One Form](#two-levels-one-form); [Setting a Rule Without Knowing the Syntax](#setting-a-rule-without-knowing-the-syntax): Codes in words; "has no data" for what can stop; A value with its unit, and the value now; Observables from the stream, not from a list the UI keeps; [Acknowledge Does Not Ask; Delete Does](#acknowledge-does-not-ask-delete-does))
> - *Removed:* the [rail tab](../../versions/v0.5/screens/alert-rules/intent.md#the-log-behind-a-switch)

**[v0.6 changed]** The observability window's "Alerts" section: where the
player sees which conditions will wake them, which of them hold now, and
what happened while they were away; and the form that sets one, which
every graph also opens. The buildable structure is in [handoff.md](handoff.md);
the sequence from setting a rule to its alert resolving is
[flows/alerts](../../flows/alerts/intent.md).

## Whom It Serves

- **[v0.6 changed]** **U1, the Learner, first.** U1.G1 (see why a service fails) and U1.G2
  (practise trade-offs under time and incomplete information) both run
  through this section. Alert rules are the one tool the player has against
  not seeing: a crashed box shows only "stopped", and nothing in the
  game says so unless the player asked to be told. The section is where the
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

## Why It Left the Rail

**[v0.6 new]** An alert is set on a figure, and the figures now have a
window of their own. Setting it where the graph is lets the player draw
the line against what the figure did, with the average beside it. Keeping
a second home for rules in the rail would have meant two lists to keep in
step. The rail gives up a tab it could hardly hold, and the alert strip,
which never leaves the screen, keeps the urgent part: reading what fired
and acknowledging it still needs no window.

## Two Levels, One Form

**[v0.6 new]** The first question about an alert is "does this deserve to
wake me?". Every alert used to answer yes, by holding the speed, so a
player who wanted to know about 80% was interrupted as for a crash, and
learnt to set few alerts. A warning says it and lets the game run.

**[v0.6 changed]** The two levels are two rows of one form because they are one thought:
"tell me at 80, stop me at 95". Each row says what it does, so the
difference is learnt while setting it. They become two rules, each with
its own state, because each is acknowledged and deleted for its own
reason. A rule set as before is critical, so nothing the
player relied on got weaker.

**[v0.6 changed]** An average is offered beside "each minute" because one busy minute is
not a problem, and an alert that cries at each one teaches the player to
ignore it. "Each minute" stays the default: the simplest reading first.

## A Rule Gone Blind

**[v0.6 new]** When a figure stops arriving, the alert on it can no longer
be judged. "Resolved" would be a lie that costs money: the CPU alert goes
green because the server died. So the rule says its figure stopped, and
no more: whether the box, the network or the monitoring failed is the
player's to find out. Only a "has no data" rule wakes the player for it,
which stays the lesson of the first scenario.

## The Focal Point

**[v0.6 changed]** The rule list, and in it the alert state of each rule. The section answers
"what am I watching, and is any of it happening now?" before anything
else. A critical, unacknowledged alert is already the loudest thing on the
screen in the alert strip; here it is one rule among the others, marked
by the solid "▲ CRITICAL · FIRING" chip (the solid tag marks a live, unacknowledged
critical alert wherever it appears, and nothing else)
and the amber Acknowledge button. The section does not repeat the strip's attention: no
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
  UI can never offer something the player cannot see. **[v0.6 changed]**
  Its name, unit and place come with it, so a later sensor reads as well
  as today's without the UI learning about it.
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
- **Signals, watchable like customers.** Support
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
- **Hardware, named by what it is.** When the scenario
  grants the hardware sensor, the RAID controller's and the UPS's own
  alerts become watchable: each part's status, each box's array, each
  site's power. They get their own "Hardware" group after the boxes,
  each named by the part, box or site it watches ("Disk d1 of App
  server status", "App server array", "The office power"), because the
  player thinks "the App server's disk", not `d1.status`. A rule on an
  array going degraded is the alert that turns a failed disk into a
  calm swap instead of a lost array on the second failure, which is
  the lesson of a v0.4 scenario.
- **[v0.6 changed]** **Codes in words.** The sensor reports codes (0 ok, 1
  degraded, 2 rebuilding, 3 lost), and a threshold on a code means
  nothing without its scale. So the scale sits beside the threshold as
  the hint, the form says the word with the number ("Latest minute: 1,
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
- **[v0.6 changed]** **"has no data" for what can stop.** It is the condition
  that wins the first scenario, and the API allows it on every figure that
  can stop. It is offered
  plainly in the same list as the thresholds, not hidden or suggested:
  finding it is the lesson. The empty state deliberately does not
  propose a rule.
- **[v0.6 changed]** **A value with its unit, and the value now.** The unit (%, customers,
  the currency) sits on the field so nobody types 0.8 for 80%. The "Latest minute"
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

**[v0.6 changed]** The game runs while the player writes a rule: there is
no pause, and the strategy keeps modals for what cannot be undone. Open
in the graph's own card, the form leaves in view the very line the
threshold is drawn on, and the strip and the speed control above it. The
draft survives a look at the map or another graph.

**[v0.6 changed]** The same form opens at the top of this section for a
figure without a graph, or for a player who starts from the rule: one
form in two places, never two forms to keep in step.

## Acknowledge Does Not Ask; Delete Does

**[v0.6 changed]** Acknowledging is the incident response: it must be one action, from the
strip, from the window or from the held explanation, and it loses
nothing: the alert keeps firing and the rule stays. Deleting loses the
rule, resolves its alert and, for an unacknowledged one, releases the
speed: the inline question names exactly that, in place, without a
dialog that would cover the strip.

**[v0.6 new]** When a switch or a power cut fires a dozen critical alerts,
acknowledging them one by one is a chore, not a lesson. "Acknowledge all"
names every one before it acts, so nothing is silenced unread; that is
also why it asks, when a single acknowledgement does not.

There is no "edit": the API has none (a rule's id is taken until it is
deleted). To change a threshold the player deletes the rule and sets a
new one, which also resolves the old alert. Offering "edit" as a hidden
delete-and-set would hide that consequence.

## The Log Behind a Switch

The alert log answers "what happened while I wasn't looking", which
matters to a student back from an interruption, but less often than the
rules. **[v0.6 changed]** It shares the section behind a "Rules | Log"
switch: a second level inside the window's own sections, for a view
opened now and then.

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
- **[v0.6 changed]** **Sound, desktop notifications, or a blinking tab.** The spec rules
  them out; the drop to x1 already guarantees nothing runs fast past a
  critical alert, and the warnings line keeps what passed at speed.
- **[v0.6 changed]** **Silences, and alerts that act.** Later versions'.
  The level rows leave room for "and then do…" under each.
- **[v0.6 new]** **Saying that many figures stopped together.** The game
  would be reading the evidence for the player.
