# Alerts: intent

Why the alerts flow is shaped the way it is: from a player writing a rule
to the game waking them, and what they do then. The steps and routing
are in [handoff.md](handoff.md).

## Whom It Serves

- **U1, the Learner, first.** U1.G1 (see why a service fails: the cause,
  and what customers felt) and U1.G2 (practise trade-offs under time and
  incomplete information). The game shows only what the player can see,
  and a crashed box shows only "no data". Alert rules are how the player
  turns seeing into being told: the first scenario is won by a player
  whose rule on the server's metrics going blank wakes them in time to
  restart it, at any speed. The flow has to make that loop (set a rule,
  run fast, be woken, act, carry on) quick enough to become a habit.
- **U3, the Curious Player.** U3.G1 (a game that explains itself): every
  step says what it does in words: the rule's sentence, the strip's
  "Holds speed at x1", the delete question's consequence.
- **U2, the Teacher-Author.** U2.G3 (show a game to a group): in a
  projected or watched game, a firing alert is visible from the back of
  the room by shape and word as well as colour, and the alert log tells
  the class what happened while the teacher talked.

## The Loop It Teaches

Real on-call work is: decide in advance what should wake you, then trust
it and stop watching. The game makes speed the reward for that trust.
The player cannot pause; they can run at x10,000 only because a firing
alert drops the game to x1 and holds it there until they say they have
seen it. So the flow is built around the moment of firing, and
everything else is shaped to make that moment trustworthy:

- **Setting a rule is cheap.** One form, reachable from the Alerts tab
  and from the box the player is looking at, with the common case (that
  box's CPU) already chosen. A rule the player thought of but did not
  set because it was tedious is a crash they will miss.
- **Firing is unmissable and the same every time.** It always arrives in
  the same place (the strip under the top bar, never covered), with the
  same shape (the solid amber row, the "▲ ALERT" tag), the same three
  answers (which rule, what value, when), and the same consequence
  stated (the speed is held). Anything the player has learnt to trust
  must not vary.
- **Acknowledging is one action from wherever the player is.** The
  strip, the rule in the Alerts tab, and the speed control's held
  explanation (where a player who only wanted to speed up again ends
  up) all offer it, and none asks for confirmation: acknowledging loses
  nothing.

## Released, Not Restored

Acknowledging (or deleting the rule, or the alert resolving) releases
the speed but leaves it at x1. The player must choose a speed again.
That is the engine's rule, and the flow does not soften it with a
"resume at x10,000" button: the moment after an alert is when the player
should look at what happened before going fast again. The speed
control's reason line keeps naming the alert that dropped the speed, so
the x1 never looks like a fault of the game.

## Three Ways an Alert Stops Holding

An alert stops holding the speed when the player acknowledges it, when
the player deletes its rule, or when it resolves by itself. The flow
treats the three the same way for the speed (released, still x1) and
differently for the record:

- **Acknowledged:** the alert is still firing, and the interface keeps
  saying so (the chip, the dashed edge on the box, the amber gauge),
  because an acknowledged problem is not a solved one. It cannot fire
  again until it has resolved, so the player is not woken twice for the
  same problem.
- **Deleted:** the rule is gone and its alert with it. Delete asks
  first, in place, and says what will happen, because the rule itself
  is lost.
- **Resolved by itself:** the condition stopped holding: a box came back
  by itself, a figure recovered. The strip row leaves, since a resolved
  alert is not something to acknowledge. What remains for a player who
  was away is the speed's reason line, the rule's "● RESOLVED" with when
  it resolved, and the log. A night crash that recovers in 25 minutes
  is exactly this case, and finding it in the log the next morning is a
  lesson about what customers did and did not feel.

## Why the Server Judges

The UI composes a condition and sends it; it does not check thresholds,
ranges or ids, and it does not predict whether a rule will fire. Every
rule about alerts stays in the engine, where the save and the replay can
reproduce it. A rule whose condition already holds fires as soon as it
is set: the flow lets that happen rather than warning, because it is the
truth of the game and the player learns it once.

Refusals come back in words, under the field or beside the button that
caused them, and are never retried. A refusal that arrives after the
screen already shows why (the alert resolved between the player's look
and their click) is dropped: saying "not firing" over a row that has
already turned "● RESOLVED" adds nothing.

## Alerts and Notices Stay Apart

A notice is the game reporting (customers lost, a bill); an alert is the
player's own rule. The flow never routes one into the other: a notice
never drops the speed, never enters the strip, never takes a solid tag.
A player who wants to be woken when customers leave sets a rule on
customers. The difference is part of the lesson (U1.G1): the notice of
customers lost is a lagging indicator, and the alert the player chose is
the leading one.

## What Was Left Out

- **Editing a rule.** The engine has none; a rule's id stays taken
  until it is deleted. Change is delete then set, stated plainly.
- **Re-arming or snoozing an acknowledged alert.** Silences are a
  feature of bought monitoring in a later version.
- **Sound and desktop notifications.** Ruled out by the spec: a class
  of beeping laptops, and a permission prompt to explain.
- **A "resume previous speed" shortcut after acknowledging.** See
  Released, Not Restored.
