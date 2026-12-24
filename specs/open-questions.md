# Open questions

Only questions still open. New numbers come from `doc-ids next spec O`.
A resolved question moves to [decisions.md](decisions.md). Archived, with
their IDs kept: O1 and O2 (closed in v0.1) in
[archive/v0.1/open-questions-O1-O2.md](archive/v0.1/open-questions-O1-O2.md). Closed on
branch `v0.2-prep` before the merge: O4 (by D86) and O8 (by D85). Closed
at v0.2's wave 1 and archived once v0.2 was built: O11 (by D180), O18
(by D179) and O19 (by D177), one file each in
[archive/v0.2-built/](archive/v0.2-built/README.md). Closed on branch
`v0.3-prep` by D216 and archived once v0.3 was built: O5, in
[archive/v0.3-built/open-questions-O5.md](archive/v0.3-built/open-questions-O5.md).
Closed on branch `v0.4-prep` by the owner's rulings of 2026-12-10: O22
(by D266) and O23 (by D267). O29 was reserved there and never used.
O30 closed there by the owner's ruling D293; O24–O28 by the owner's rulings D296–D300; O31, O32 and O34 by D303–D305; O33 and O35 by D307 and D306; O37–O41 by D328–D333; O42 by D327; O49 and O50 (the roadmap's v0.8) by D409 and D411. Closed in
v0.5 and archived once it was built (D547), in
[archive/v0.5-built/](archive/v0.5-built/README.md): O56 (by D423) in
[open-questions-O56.md](archive/v0.5-built/open-questions-O56.md);
O58–O63 (by D424–D429) in
[open-questions-O58-O63.md](archive/v0.5-built/open-questions-O58-O63.md);
O65 (by D433–D435), O67–O76 (by D439, D440, D442, D444, D445–D452),
O78 (by D523) and O79 (by D524) in
[open-questions-O65-O79.md](archive/v0.5-built/open-questions-O65-O79.md).
O66 and O77 were never used. Closed in v0.5.2 and archived at its
release (D658), in [archive/v0.5.2/](archive/v0.5.2/README.md): O89 (by
D589) in [open-questions-O89.md](archive/v0.5.2/open-questions-O89.md);
O92 and O93 (by D603, D602) in
[open-questions-O92-O93.md](archive/v0.5.2/open-questions-O92-O93.md).
Closed in v0.5.1 and v0.5.2, archived with v0.5.1 (D660): O87 (by D655)
and O88 (by D576), in
[open-questions-O87-O88.md](archive/v0.5.1/open-questions-O87-O88.md).
Closed for v0.6: O6 (by D668), O45 (by D673), O96 (by D690), O97 (by
D672), O101 (by D685), O102 (by D694), O104 (by D695), O105 (by D693),
O106 (by D697), O107 (by D705) and, by calls the owner accepted (D686), O52, O64, O98, O99, O100 (by D677, D676, D678,
D679, D680).
Concept-note
IDs (C#, P#, Q#) refer to [docs/concept-notes.md](../docs/concept-notes.md);
`ux Q#` to [ui_ux/open-questions.md](../ui_ux/open-questions.md).

- **O7 (2026-12-07) — keeping scenarios from students who have the
  files.** v0.1 has one branch and no sealing (D31). When scenarios are
  handed to students as files, do they need a game-only distribution (as
  db_audit_gm's `main`), a sealed event block, or only the website? At
  the latest for v1.0.
- **O12 (2026-12-08) — the omniscient view in the UI, for authors.** An
  author's overlay (hidden states, rates, the event schedule) would help
  a teacher explain a game afterwards and an author tune one. Out of
  v0.2; for v1.0's post-mortem at the latest. Owner.
- **O21 (2026-12-09) — newcomer cohorts and a churned-customer pool.**
  v0.1's extension points foresaw customers brought by a marketing push
  keeping their own satisfaction for a while, and churned customers
  going to a pool rather than back to the market. v0.3 does neither
  (D209): converts join the segment's stock. Revisit if v0.3's
  playtests show pushes teaching the wrong lesson. Owner, any later
  version.
- **O13 (2026-12-08) — watching a playtest live.** The playtest server
  serves no UI in v0.2 (D87). A read-only UI there would let the owner
  watch the playtester play; it must then offer nothing that changes a
  game. Owner, any later version.
- **O51 (2026-12-11) — taking out or cancelling a support contract in
  play.** v0.4 places a support contract from the scenario only (D390);
  office-server's brief wanted the trade-off "spares up front or a
  monthly contract" as the player's choice. An action or an offer
  effect that adds (or ends) one, with its vendor, fee and tickets?
  Meanwhile the view's shop block lists a scenario's support model
  marked `shown` with its price (the author's state prints "shown,
  25.00"), though nothing buys it; the UI's shop shows only the five
  kinds sold (D390), so no player screen shows it. Settle the mark with
  this question. Raised by chunk 24 (D413). Owner, a later version.
- **O53 (2026-12-11) — a scripted failure of the part installed at the
  start only.** A `part_failure` event targets a slot, so it also
  strikes a part the player swapped in before it fires, punishing the
  pre-emptive replacement a lesson on worn parts rewards. power-cut
  used the model's own draw with a use-level failure override instead.
  A parameter (`original_only`) or that as the event's meaning? Raised
  by chunk 24 (D413). Owner, a later version.
- **O54 (2026-12-11) — a UPS's battery as a part of its own, its
  runtime shrinking with age.** In v0.4 a UPS is one part with a fixed
  `runtime`: a worn battery fails outright, never shortens the cover.
  A battery that ages (shorter runtime, replaceable alone) would teach
  "the UPS that held last year may not hold now". Raised by chunk 24
  (D413). Owner, a later version.
- **O55 (2026-12-11) — does a landlord check its whole network on any
  ticket?** A ticket names one part: on the coworking space, a ticket
  on the landlord's switch while the line failed closes "no fault
  found", and the player loses a day. Accepted in coworking-space as
  its lesson (name the right part, or open both). Should a landlord's
  ticket cover its whole network on the site, as a real landlord's
  technician would look? Raised by chunk 24 (D413). Owner.
- **O57 (2026-12-12) — can an account end its contract early after
  repeated SLA breaches?** Today an account leaves only at renewal
  (`logistic_renewal`, no churn between renewals), so in big-deal
  Kestrel Foods, whose 12-month term renews in March 2028 while the
  game ends 8 May 2027, cannot be lost once accepted: a server not
  resized in time costs only tickets and a lower satisfaction nothing
  reads before the end. v0.13 plans SLA penalties as service credits
  only (ledger kinds) and error-budget burn as alert rules. Real
  contracts often carry a termination-for-breach clause, which would
  make "lose an accepted contract mid-term" a lesson. Options: credits
  only (as planned); termination after N breached SLA windows in a
  row or within a period, on top of credits; termination as a
  GM-set clause per account (absent by default). Each must say how it
  sits with `logistic_renewal` (does a breach also weigh on the
  renewal, does an ended contract count as lost in the result) and
  with the account manager's outlook (a warning before termination,
  as 30 days before a renewal). For the v0.13 master spec. Owner.
- **O95 (2026-12-23) — automated remediation: which actions, and in which
  version?** Alerts that act by themselves (restart a server, flush a
  cache or logs) are out of v0.6 (D664). Which actions, what each costs
  or risks, and when? Nothing waits for it. Owner, a later version.

- **O103 (2026-12-23) — who checks v0.6's new screens with a screen
  reader?** The keyboard, Firefox and what each control announces can be
  checked by the team; how it sounds needs a person listening. v0.2's
  same check (its H2) is still open. Recommended: the owner, or someone
  they ask, listens for about 15 minutes at the build's second stop; if
  nobody does, the release notes say it was not checked. v0.6's plan, H2.
  Asked with the plan on 2026-12-24, not answered; it blocks nothing before
  that stop. Owner.
- **O108 (2026-12-24) — may `sim/monitoring`, the engine's code for figures
  and alerts, grow a little past its planned size?** The architect's new
  estimates, functions / lines: 66 / 1120 after cut 5 (planned 62 / 1060),
  82 / 1410 after cut 6 (78 / 1350), 86 / 1480 after cut 9 (82 / 1420): 4
  and 60 more each time, and the margin is 2 functions. Not raised, the
  gate would fail on the estimate. Recommended: yes, these three figures
  and no other. v0.6's plan, G10; blocks chunk 12. Owner.
- **O109 (2026-12-24) — does an author's run (`archgm author run`) stop by
  itself when the player is told data was lost?** MS v0.6 §11 ends a "run
  until" there, which is clear for a live game. An author's run stops
  today on what it was asked to stop on, never on an alert or an offer by
  itself (`rule_run_stop_conditions`, `rule_stepping_runs_past_alerts`,
  both STABLE), and design §3.4 models the loss on the offer. Recommended:
  only when asked. v0.6's plan, G17; blocks that part of chunk 20. Owner.


- **O94 (2026-12-22) — which failures halt a rebuild when the array
  survives?** The owner ruled that a rebuild halts when the disk it
  copies onto fails (D656). Two readings built with it are not
  confirmed: with two replacements copied onto at once (3- and 4-disk
  raid1 only), either one's failure halts the whole rebuild; and a
  member in sync failing within the tolerance leaves the rebuild
  running (D652). Recommended: keep both. In
  [sites-and-hardware.md](sites-and-hardware.md) §5. Owner.


## v0.6's questions, closed, kept here for their IDs until its archive

- **O6** (basic alerts free?): by D668. **O45** (the list of figures
  growing in play): by D673.
- **O96 (2026-12-23) — does changing the default pinned graphs overwrite a
  box's own choice?** Closed by D690: no.
- **O97 (2026-12-23) — what bought monitoring watches.** Closed by D672.
- **O52** (the hardware sensor for sale): by D677. **O64** (which source
  shows what): by D676. Both calls accepted by the owner (D686), as are the next three:
- **O98 (2026-12-23) — the details of alert levels.** Closed by D678.
- **O99 (2026-12-23) — logged errors and warnings.** Closed by D679.
- **O100 (2026-12-23) — the 3-2-1 rule's terms.** Closed by D680.
- **O101 (2026-12-23) — the history file's limit.** Closed by D685: 128 MiB.
- **O102 (2026-12-23) — the names other programs will read in v0.6.** Closed
  by D694: as recommended. The list of figures' short names, units and
  groups is still to be shown (v0.6's plan, G5).
- **O104 (2026-12-23) — is it enough to see about two whole graphs at
  1440 × 900?** Closed by D695: kept, judged at stop 2.
- **O105 (2026-12-23) — three corrections to v0.6's size plan.** Closed by
  D693: yes to all three.
- **O106 (2026-12-24) — an offer opens and a data loss is told on the same
  tick: which reason is given?** Closed by D697: the data loss.
- **O107 (2026-12-24) — a warning fires and a data loss is told on the same
  tick: which reason does a `wait` give?** Closed by D705: the data loss.

## The roadmap's questions, closed, kept here for their IDs until their version's archive

v0.7's (O37–O42) closed on `v0.4-prep`; v0.8's (O49, O50) on
`roadmap-v0.8-architecture`.

v0.4's closed questions O24–O28 and O31–O36 are archived in
[archive/v0.4-built/open-questions-O24-O36.md](archive/v0.4-built/open-questions-O24-O36.md).

- **O37 (2026-12-10) — v0.7's name.** Closed by D328.
- **O38 (2026-12-10) — how a roll picks its target.** Closed by D329.
- **O39 (2026-12-10) — a competitor's incident and the player.** Closed by D331.
- **O40 (2026-12-10) — the frequency budget and quiet periods.** Closed by D330, D332.
- **O41 (2026-12-10) — placeholders in an entry's wording.** Closed by D333.
- **O42 (2026-12-10) — a network delay for internet-wide events.** Closed by D327 (revised by D412: a hop between machines adds one from v0.8).
- **O49 (2026-12-11) — where the network and data traffic milestone goes.** Closed by D409: folded into v0.8.
- **O50 (2026-12-11) — the word for a unit of the service's software, and v0.8's name.** Closed by D411: *module*.
