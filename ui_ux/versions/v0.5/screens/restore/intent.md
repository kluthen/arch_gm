# Restore: intent

> **New in v0.5.**

The restore dialog: the one way to put data or a box back, and the one
way to test a copy by hand. The buildable structure is in
[handoff.md](handoff.md); the flow is
[flows/protect-and-restore](../../flows/protect-and-restore/intent.md);
it opens from the Box tab's backups part
([screens/box-details](../box-details/intent.md#backups)).

## Whose Screen It Is

**U1, the Learner** first, at the worst moment of a game: data is lost
(an operator's mistake, ransomware, a region gone) and customers feel
it. The dialog serves U1.G1 (see why a service fails) by saying, before
the send, what the restore will cost in data and in time, and U1.G2
(trade-offs under pressure) by putting the choices that trade them
side by side: an older proved copy against a newer untested one, a
full restore against a partial one that keeps serving, a recovery now
against a test first. **U3, the Curious Player** (U3.G1) reads the
consequence sentence instead of needing to know what "point in time"
or "partial" implies. **U2, the Teacher-Author**, projecting (U2.G3),
can stop on the dialog and ask the class which copy they would pick.

## One Form, Not a Wizard

What, which copy, which mode, into where: four choices that depend on
each other (a point in time makes the mode; a test box removes it).
A wizard would hide the later consequence behind earlier steps and
make a learner under pressure click Next three times before seeing
that the restore loses six hours of orders. One form shows every
choice and the sentence that sums them up at once, and each change
rewrites the sentence in place.

## The Consequence Sentence

The dialog's focal point is one or two plain sentences: what the box
will do while it runs ("it serves nothing until the restore ends"),
and what is lost ("What was written after 02:00:00 UTC is lost").
A restore is the rare action where the player trades data for
service, and the trade must be read in words before the button, not
learned from a notice after. An untested copy adds that it takes 50%
longer; a proved one adds the time its test measured; a carried disk
adds the courier's trip. No figure is computed: every instant and
duration is the server's.

## Recovery Is Danger, a Test Is Not

Into this box, the button is "Restore" in the danger style: it
replaces the data and loses what was written since. Into another
box, it is "Start test" in the primary style: it changes nothing in
play and proves a copy. The two are the same action on the server,
and the dialog keeps them apart by words and weight, because a learner
who has not yet tested a copy should find the safe choice as easy to
press as the risky one.

## Copies as the Box Tab Shows Them

The copy list uses the Box tab's chips: "● PROVED", "○ UNTESTED",
"◆ FAILED TEST". Each copy is a two-line row, its point in time and
its state on the first line, so what the player chooses a copy by is
read first and never needs a sideways scroll in the dialog's width;
its size, place and lock follow on the second line. A copy a test found unusable stays in the list,
disabled with its reason, so the player sees why the newest copy is
not the one to pick. The dialog shows what the restore offer and the
backup reports give, and nothing more; how much the offer lists is
still being settled with the spec, so the dialog is drawn to degrade
to fewer choices, each fieldset becoming text when it has one option
and vanishing when it has none.

## Bringing a Box Back

An encrypted box, or one whose array is lost, cannot take a data
restore: it must first come back by its image, or by a reinstall when
no usable image is left. The same dialog does it, titled "Bring Main
database back", with the one choice the offer gives, so the player
never hunts for another button. Its consequence sentence says the part
a learner misses: a database brought back by its image is empty, and
its data is restored next.

## What Was Left Out

- **No placement:** data cannot be restored into another box as a
  recovery (call trees name boxes); another box is always a test.
- **No preview of the achieved RPO and RTO:** they are outcomes, the
  server's at the end, shown on the box's last restore and in the
  notice.
- **No restore of several data at once:** one restore per box at a
  time, as the game runs them.
