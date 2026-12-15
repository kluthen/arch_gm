# Connection: intent

Why the game screen behaves as it does when the connection to the
server drops, when the server cannot be reached, and when the server
refuses something. The steps and the words are in
[handoff.md](handoff.md).

## Whom It Serves

U1, the Learner, first. Each student plays on their own machine, the
browser talking to a game server on the same machine, so the network
between them rarely fails: what breaks the connection is mostly the
server stopping or restarting, because the student stopped it, it
crashed, or it was updated, and sometimes a laptop that went to sleep.
None of that is the lesson, and none of it may cost the student their
game or their trust in what the screen shows. This protects U1.G1 (see
why a service fails): a screen that silently showed stale figures would
teach the wrong cause; and U1.G2 (practise trade-offs under incomplete
information): the incompleteness must be the game's, never the UI's.

U2, the Teacher-Author, runs their own server like each student,
projecting their screen to the class. Every one of these screens needs
to say plainly when its server is gone ("Is the game server still
running?"), so neither a student nor the class watching the projector
is stuck guessing. U3, the Curious
Player, alone at home, needs every refusal in words, since there is no
teacher to decode an error code.

## Never Show Stale as Live

The worst failure of a monitoring console is to keep showing the last
good numbers after the feed died: the operator believes all is well.
arch_gm teaches exactly that lesson about a box's own metrics ("no
data" when the box dies), so the UI must not commit it itself. The
banner appears the moment the stream drops; the figures stay, because
the last known value is still useful, but after two seconds they are
marked "last known" and the banner says from when. The controls that
change the game wait, marked unavailable with the reason: a speed
change sent into a dead connection would either fail or land later on
a game the player can no longer see.

## Re-read on Every Connection

The stream can resume from where it stopped, but the UI does not rely on
it: on every connection, the first included, it reads the state and the
journals (notices, alert log, ledger) since the last tick it holds. One
path for every case (first load, reload, a short drop, a server
restart) is simpler to build and test than a fast path with a fallback,
and it guarantees the notice that two customers left, which may have
arrived while the laptop slept, is in the strip when the student looks.

Alerts that fired while the connection was down appear steady, without
the attention pulse, but are named once when the connection comes
back. The pulse means "this is happening now"; replaying it for
something that happened a minute ago would mislead, while saying
nothing would hide it from a screen-reader user.

## Retrying, and When to Stop

Reconnection is automatic, at once and then with a growing delay up to
every ten seconds, without end: a server that is restarted or updated
and comes back after five minutes should find the screen still trying.
When the
server does not answer at all, the banner turns from "Reconnecting" to
"Server unreachable", naming the address and the next try, with a
"Retry now" for the student who has just restarted it. Attempts stop
only when retrying cannot help: the game is gone, it has ended, or the
page's address is refused.

## Game Left Is Not an Error

A server restart leaves every game, and a connection down for more than
30 seconds lets the lease expire; either way the game is stopped,
saved, and resumable. The screen says so in the neutral information
style, not the critical one, explains the possible causes in one
sentence, and offers "Join again" in place. The student loses no more
than the time since the last save, and the screen does not suggest a
failure they caused.

## Refusals in Words

The server's refusals have stable codes; the UI turns each into a
sentence that says what happened and what the player can do, next to
the control that caused it. The words avoid blame and avoid the code:
"This alert is no longer firing, or was already acknowledged" rather
than "not_firing". An unknown code still shows the server's own
message and the code, so nothing is swallowed, and a fault in the
interface itself (an unreadable request) asks to be reported rather
than pretending to be the player's doing.

The UI never retries a refused operation by itself: a refusal is the
server's decision about the game, and repeating the request would be
the UI acting for the player. Where a refusal means the screen's
picture is out of date (an action no longer available, a rule already
deleted), the UI re-reads, which is a read, not a retry, so the next
choice the player makes is against the current game.

All the screens share this one table, so a refusal reads the same in
the Box tab, the rules, the alert strip and the banners.
