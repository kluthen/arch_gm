# Backup policy: intent

> **Changes since v0.5**
> - *Changed:* two points the spec has settled ([The Estimate Is the Server's](#the-estimate-is-the-servers); [Delete](#delete))
> - *Removed:* nothing

The policy editor, where the player says what to copy, when, where and
for how long, and sees what that costs and protects before saving. The
buildable structure is in [handoff.md](handoff.md); the flow is
[flows/protect-and-restore](../../flows/protect-and-restore/intent.md);
it opens from the Box tab's backups part
([screens/box-details](../box-details/intent.md#backups)).

## Whose Screen It Is

**U1, the Learner** first, for U1.G2 (practise trade-offs under money,
time and incomplete information). A backup policy is the purest
trade-off the game has: every setting buys protection with money, disk
time or line time, and the learner cannot see whether it was enough
until something is lost. The editor is where that trade is made with
open eyes. **U3, the Curious Player** (U3.G1) has no teacher to say
what "incremental" or "RPO" means, so each setting carries one hint
in plain words and its term marked. **U2, the Teacher-Author**,
projecting a game (U2.G3), can open the editor in front of a class and
change one setting at a time while the estimate answers.

## The Focal Point

The estimate, set beside the service tier. The question the player
brings is "does this protect Orders well enough, and what does it
cost?", and only the two together answer it: "Worst-case RPO 1 d ·
target 1 h · △ over the target" says at once that a nightly copy does
not meet an hourly tier, and the money line says what meeting it would
cost. Over-protection is not a warning: a policy far inside its
targets simply shows its price, because paying for safety is a choice,
not a mistake.

## A Wide Dialog, Not a Page or a Drawer

The settings are many (twelve, of which a few are absent at a time)
and the estimate must stay beside whichever one is being changed. The
rail is too narrow for two columns, and a drawer over the map would
cover the architecture the player is protecting without stopping the
game's actions behind it. A modal dialog, wider than the resize
confirmation, keeps the settings at the left and the estimate at the
right, sticky. On a compact screen the two do not fit side by side, so
the estimate follows the settings, and the foot's strip (worst-case
RPO, restore time, money) keeps the answer in view wherever the
player has scrolled.

## Settings That Cannot Apply Are Absent

A lock on a database, a carrying site without removable disks, a
method for an image: none of these means anything, so none is shown,
not even disabled. A disabled control asks "why can't I?", and the
honest answer, "because it does not exist here", is better given by
its absence. Each setting appears in its fixed place when it starts to
apply, so the form grows downward and nothing jumps sideways.

## The Offer, Exactly

Every choice, bound and preset the editor shows is the listing's
policy offer: what the server would accept in the game's state now,
so the editor never offers a destination the server would refuse nor
holds a rule of its own that could drift from the engine's. Only the
prefills are the design's (14 days kept, 02:00, every day, a full copy
weekly, a weekly test): they are a starting point the player sees and
sends, never something the server assumes behind the player's back.

A saved value off the presets, such as a scenario's policy running
every 5 hours, shows as it is, as one more option in its place. Snapping
it to the nearest preset would change the policy on the next save
without the player having chosen to, and an empty select would hide
what the game is running. The player can pick a preset; the old value
stays there to come back to.

## Empty Means the Disk's Rate

The throttle starts empty, its placeholder the source disk's rate, and
an empty throttle sends nothing: the server reads at whatever the disk
gives. A prefilled figure would be frozen into the policy, so a policy
set before a disk resize would keep reading at the old disk's speed
without the player ever having chosen that. Empty follows the disk;
a number is the player's own limit. The hint says it in words, since
a placeholder alone is easy to miss and not every screen reader
reads it.

The object lock, likewise, is one setting of the policy, not one per
destination: a single checkbox names every object storage it covers,
rather than offering separate choices the policy cannot hold.

## The Estimate Is the Server's

The UI computes no game figure, and an estimate is a game figure: it
uses the data's size behind the DISK gauge, past runs and the lines'
rates. So the editor asks the server for it as the settings change,
after a short rest so that typing a number does not send a request per
digit, and shows each line marked "≈ estimate". While an answer is
awaited, the old lines stay, greyed, rather than vanish: the player
keeps their bearings. A failed estimate never blocks Save: the player
may have good reasons to save anyway, and the reports will say what
really happened. **[v0.6 changed]** The UI asks for the estimate of an
unsaved policy by a read-only request with the draft: no game time moves
and nothing is saved.

## Destinations, in Order

Where copies go is the 3-2-1 rule in practice: how many copies, on
how many kinds of media, how many off site. So each destination row
says, in words from the boxes' sites, what that copy survives: "off
site", "in the same cloud", "on the same site", "lost with the box",
"offline once carried". A cloud source copied to a cloud destination
reads "in the same cloud", never "off site": a region's outage reaches
both, and the 3-2-1 rule's off-site copy is not met by it. The player
builds the rule by reading the rows, without the
editor scoring it. Order matters (the first is written from the
source, the others copied from it), so the rows are numbered and move
up and down with buttons rather than by dragging, which the keyboard
and a projector both handle badly. The word is "destination", not
"target": "target" belongs to the tier's RPO and RTO, and one dialog
never uses one word for two things.

## Save Is Always Enabled

Saving a policy unchanged is how a revealed broken backup is fixed, as
the trade's lesson is that the fault lay in the tool's configuration.
So Save never greys out for "nothing changed", and when the policy
carries the mark, a note at the top of the dialog says that saving,
even unchanged, is the fix.

## Delete

**[v0.6 changed]** Deleting a policy stops its runs; the confirmation
says so and says what becomes of its copies (kept until their retention,
and any lock, ends), because a player deleting a
policy to start over should not believe their old copies vanished,
or that they still protect.

## What Was Left Out

- **No scoring of the policy** against the 3-2-1 rule: the
  destinations' fact words and the tier checks show it; a grade would
  be the UI judging.
- **No live cost while typing every key:** the estimate waits for the
  settings to rest.
- **No unsaved-changes prompt on Cancel:** nothing was saved, and the
  policy as it was still runs.
