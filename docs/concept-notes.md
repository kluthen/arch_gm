# Concept notes

What the owner has said about arch_gm so far, and the open questions. This
is a discussion record, not a spec: nothing here is final until a spec
says so. Research lives in [research/](research/README.md).

## Settled in discussion

| # | Point | Date |
|---|---|---|
| C1 | A game plus teaching environment on service architecture and SRE, a sibling of db_audit_gm. It is simulated, with no real nodes. | 2026-12-07 |
| C2 | An LLM game master writes the scenario: the initial architecture, the objectives and the event schedule. Everything after that is deterministic. | 2026-12-07 |
| C3 | Factorio-like view: labelled boxes, lines with moving dots (volume, latency), gauges on each box, and groups for networks and regions. Actions start from a click on a box or a line. There is a cost panel (total, and one box's share highlighted on selection) and a revenue / customer-happiness panel. | 2026-12-07 |
| C4 | Progression: a single server plus database for 10 customers → backups, observability, policies → scaling (load balancer, more instances) → global users → SLI/SLO/SLA, cloud vs bare metal, CDN, third parties, random incidents. | 2026-12-07 |
| C5 | **Policies are a large option space.** Each option has a cost (money, plus consumed resources such as disk, bandwidth and CPU) and the failure modes it brings. Example: hourly backups cost disk space. Going off-site costs traffic to an external system, and that system can fail too. Not every service needs a tight policy. | 2026-12-07 |
| C6 | **Game speed** goes from x1 to x10, x100 and x1000, and drops back to x1 on an alert. *Extended by C22.* | 2026-12-07 |
| C7 | **Audience:** the owner, students, and possibly the public. The game may be put online. | 2026-12-07 |
| C8 | **The LLM is needed only to generate a scenario.** A generated scenario restores to its initial state exactly. | 2026-12-07 |
| C9 | **Publishing:** scenarios are written here, with the GM in this repository, and pushed to the website. Later, if it works and a suitable LLM exists, an online GM may be offered: limited, and for paying users. | 2026-12-07 |
| C10 | **An LLM playtests every scenario before publication.** Through an API, it plays the scenario and tries to resolve the situation. It checks only that the scenario is **viable**: a player can resolve it. It does not exercise the website. That options can be reached in the UI whenever they apply is the job of end-to-end (E2E) tests. Judging a player's game afterwards is not part of this decision. | 2026-12-07 |
| C11 | **The game is lost to cash flow.** A failing service loses customers, and losing customers loses cash. The game ends at bankruptcy, when the money runs out. A crash is not a failure in itself: a server down at night that no customer notices costs nothing. Only the impact customers perceive counts. | 2026-12-07 |
| C12 | **Customers are varied and reactive.** A service has several kinds of customer, each with its own objectives and expectations. Their behaviour, and the metrics it produces, needs a good reactive model. | 2026-12-07 |
| C13 | **Cyber attacks come later in development.** | 2026-12-07 |
| C14 | **For now, demonstrate the system; no online product.** There are no user accounts and no login, and the game has one active player. | 2026-12-07 |
| C15 | **When the game goes online:** still one active player per game, but **observers** can be attached to a game to watch it. Observers watch **live**, and replaying a game later is wanted too (Q5 settled). | 2026-12-07 |
| C16 | **Stack preference:** Go for the back end, Vue for the front end, Tailwind optional, PostgreSQL if a database is needed. Better suggestions are welcome. | 2026-12-07 |
| C17 | **The GM acts only at creation (Q2 settled).** It writes the scenario, including its win condition. It is not involved at all during play: the game runs the scenario it was given, and nothing else. | 2026-12-07 |
| C18 | **Fixed and randomised events coexist (Q3 settled).** | 2026-12-07 |
| C19 | **The product evolves (after v1.0).** The service itself changes during a game: new features bring new requirements, and new customer profiles and business opportunities appear. Until v1.0 the service stays the same for a whole game. | 2026-12-07 |
| C20 | **Open-ended scenarios come after v1.0.** They make sense only once the product evolves (C19). Before that, every scenario has a defined end. | 2026-12-07 |
| C21 | **Planned maintenance is part of the game.** Services must be updated, and planning the downtime this needs carefully is a game action. | 2026-12-07 |
| C22 | **Time model (Q4 settled, option A of research/time-model.md).** One tick is one game second, on an integer clock. **x1 is real time.** The speeds are x1, x10, x100, x1000 and **x10,000**, plus a **"run until"** mode: run as fast as possible until the next alert, a chosen date, or the end of the month. Slower layers run inside the tick: customers and traffic tables every game minute, the ledger daily, billing per calendar month. The calendar is real (Gregorian, UTC), starting on a date set by the scenario. Cash is booked at realistic times: cloud usage is billed the next month, payroll at month end, self-serve customers pay monthly or yearly upfront, enterprise customers on invoices at net 30/60, and hardware is paid in full at order (with depreciation in the P&L view). Money is stored as integer minor units. | 2026-12-07 |
| C23 | **Objective types (Q1 settled).** The set proposed in P12 is accepted. The system must let more types be added as the game grows. | 2026-12-07 |
| C24 | **Options depend on context.** Which options exist depends on the business. A small business with 10 customers may have no SLI, SLO or SLA defined at all. A scenario therefore states which mechanics and options are available in its world. | 2026-12-07 |
| C25 | **Unavailable options are invisible.** Options that are not available in a scenario are hidden. A single inert "more options locked" entry signals that more exist. | 2026-12-07 |
| C26 | **Marketing events.** An ad campaign, a conference, a forum post: these temporarily boost usage and in the end bring a few more customers, so capacity must handle the peak. | 2026-12-07 |
| C27 | **Without monitoring, the dots are decorative.** On an unmonitored line they move at a fixed rate and carry no information about traffic. | 2026-12-07 |
| C28 | **Time never runs slower than x1.** There is no slow motion. (Pause: see C31.) | 2026-12-07 |
| C29 | **UI style: the owner leans towards A, Control Room,** and is waiting for opinions from the people they shared it with (ui_ux/explorations). | 2026-12-07 |
| C30 | **Foundation first.** The first work establishes, before any theme: the engine set up correctly, the API, a hardened scenario schema (the contract), the GM and its skills, API access for a test agent with its own skills, the most basic tools for the simplest possible scenario, and a first, most basic customer behaviour model. The roadmap is to be reordered around this once the hardware research is in. **The foundation is headless:** the UI comes in a later version. | 2026-12-07 |
| C31 | **The player cannot pause.** x1 is the minimum speed. The only pause is leaving the game: it stops while nobody plays it, and resumes where it was left. This applies to human players and the test agent alike. A pause may become necessary someday, but the owner dislikes it: dropping back to x1 is pressure enough. | 2026-12-08 |
| C32 | **An alert, by default, notifies the player and sets the speed to x1.** How the player is notified is a separate question. Later, alert policies may say what to do when an alert fires, including keeping the speed as it is instead of dropping to x1. The test agent sets its own alerts like any player: running fast means trusting the system or having alerts in place, and missing an event is a player failure. | 2026-12-08 |
| C33 | **An alert has a state** (industry terms, owner's choice). An *alert rule* is the trigger the player defines; the *alert* is its state. It is **firing** from the moment the trigger becomes true, for as long as it holds; it is **resolved** when the trigger goes false, and can fire again. The player can **acknowledge** it: it keeps firing but sends no more notifications, and cannot fire again until it has resolved. The player can **delete** the rule, which resolves the alert; setting it again is up to the player. While any alert is firing and unacknowledged, the speed stays at x1. A timed **silence** (pausing a rule for a while) is a feature of bought monitoring tools, not of basic alerts. | 2026-12-08 |
| C34 | **Tests stay to the point.** Full scenarios are not run at every milestone: dedicated runs check the game as a whole every few milestones, and automated tests target what changed. | 2026-12-08 |
| C35 | **A scenario must be solvable, not solved perfectly on the first try.** Learning from one game to the next is part of the game, for players and for the playtester: a scenario is viable if it can be won within the allowed attempts. | 2026-12-08 |
| C36 | **The product vision** (recorded as the ATD Vision atom) is self-sufficient and bound to no version: it links to no other document and names no version. Eras get only a short mention there; their detail lives in the roadmap and specs. | 2026-12-08 |
| C37 | **Eras (after v1.0).** Scenarios may start in the past, with fewer tools and options and other categories of problems, such as slow or costly long-distance networks, or a network not scaled for global traffic. The earliest era is the start of the commercial web (mid-1990s). | 2026-12-08 |
| C38 | **Post-mortem.** A finished game may end with a blameless post-mortem: what happened, when, why, what customers felt. It is generated procedurally from the replay; no LLM is part of the game engine (for now). | 2026-12-08 |
| C39 | **Audience, in order: students, then CS teachers, then players at large.** When needs conflict, the student's win. Teachers will not grade with the game. | 2026-12-08 |
| C40 | **ARM (arm64) tests run only with the whole-game checks**, like full scenarios (C34): not per change, not per push. The arithmetic checker guards every change; a one-off check confirms at the first build that the compiler behaves as expected on ARM. The owner installs the ARM emulator on the build machine for these runs. v0.1 also gets one ARM run early, as a kickstart, to prove the setup works end to end. *Superseded by C41.* | 2026-12-08 |
| C41 | **No ARM support.** The game will be hosted on a server that will not change processor type, replays are read from that server, and local builds are for development only. The engine is built and supported for x86-64 Linux only, with Go's default x86-64 target level pinned (`GOAMD64=v1`) so the compiler never merges multiplies and adds. The cross-architecture arithmetic discipline (explicit rounding, in-house exponential, its code checker) and every ARM test are dropped. Determinism is promised for one engine version on that platform. Supersedes C40 and the cross-architecture part of P6. | 2026-12-08 |
| C42 | **A devcontainer describes the development environment, and every release ships a Dockerfile** that builds a complete image with the full game set up inside, ready to run. The image is built locally and never published to a registry. Building and starting the game on the host is for development only. | 2026-12-08 |

## Consequences drawn (proposals, to confirm)

- **P1: every mitigation is a new dependency.** Everything the player buys
  (a backup target, a load balancer, a CDN, a monitoring service) costs
  money and resources and brings its own ways to fail. This is the core
  trade-off loop. (Follows from C5.)
- **P2: services have tiers.** The scenario gives each service its
  requirements: RPO and RTO, and later SLOs. Matching each policy to its
  tier is part of the skill, and over-protecting costs money. (Follows
  from C5.)
- **P3: slowing down depends on alerting.** The game drops to x1 only on
  an alert the player has configured. Without monitoring, there is no
  slowdown: the player learns about a problem from customer complaints and
  churn, possibly after many game days. (Follows from C6.)
- **P4: the simulation ticks on its own clock.** The simulation advances
  in fixed game-time steps, independent of frame rate and speed. Speed
  only sets how many ticks run per real second. It never changes the step,
  and player actions are stamped with the tick they apply at (C22). Requests
  are modelled as flows (rates), not as individual requests. The moving
  dots are only a picture of those rates. (Follows from C6: at x1000, one
  game day passes in about 86 s.)
- **P5: a scenario is a static file.** A scenario is a self-contained file
  holding the seed, the architecture, the objectives and the event
  schedule. A saved game is that file plus the log of the player's
  actions, replayed. Online players get pre-generated scenarios, so no LLM
  is needed at play time. (Follows from C7 and C8. The earlier idea of a
  static site with no back end is superseded by P11.)
- **P6: determinism across machines.** The engine seeds its own PRNG. In
  Go, the spec lets the compiler fuse `x*y + z` into one FMA instruction
  on some architectures (arm64, not amd64), and that changes the
  rounding. A replay recorded on one architecture could then diverge on
  another. The fix: put an explicit `float64(...)` conversion around
  products in the simulation core (the spec says that forces rounding), or
  use fixed-point integers for state. Golden replay tests run on both
  architectures. Elementary functions (`exp`, `pow`) get the same care.
  (Follows from P5 and C16.)

- **P7: the scenario format is the contract.** The GM never talks to the
  engine directly. It produces a scenario file that a validator accepts or
  rejects. The validator checks the schema first. It then runs a
  simulation: is the scenario winnable within its budget, and are its
  events actually felt? (This is the role of db_audit_gm's `fit` /
  `validate`.) An online GM would go through the same gate, so an LLM
  mistake cannot ship a broken game. (Follows from C9.)

- **P8: the engine runs headless; the UI is one client among others.**
  The engine is driven through an API that takes actions and returns
  state as structured data: advance time, read a box's metrics, add or
  change a component, set a policy. The UI, the LLM playtester, the
  scenario tests and action-log replay all use that same API. Anything a
  player can see or do on screen is available through it, with no more
  and no less. That parity can be tested: the API states which actions
  are available in a given state, and E2E tests check that the UI offers
  each of them, and only them. (Follows from C10.)
- **P9: three checks, each with its own scope.**
  1. The deterministic validator (P7): the scenario file is well-formed,
     it runs, and its events fire.
  2. The LLM playtest: the scenario is viable. The playtester resolves it
     and records how and at what cost. The report is kept beside the
     scenario as a reference solution, from which scoring bands could
     later be set.
  3. E2E tests of the UI: every option is reachable whenever it applies.
     These test the game, not a scenario.

  Judging difficulty or teaching value is not in scope for now.
  (Follows from C10.)
- **P10: the playtester sees what a player sees.** The playtester gets
  only the information a player would get: if a box has no monitoring,
  its metrics are hidden from the playtester too. Otherwise the scenario
  is validated with knowledge no player has. An optional "omniscient" run
  could check that the scenario is solvable at all. (Follows from C10.)

- **P11: the engine is a Go program, on the server.** One Go engine
  serves every client:
  - a CLI, for the GM, the validator and the LLM playtester;
  - an HTTP/WebSocket API, for the Vue UI.

  The engine owns the game clock, so x1000 runs at server speed rather
  than browser speed. The UI receives state snapshots or deltas and
  animates the dots on its own. Observers (C15) are extra read-only
  WebSocket subscribers, or replays of the action log. A database is not
  needed before going online: scenarios, saves and playtest reports are
  files. (Follows from C14, C15, C16.)

- **P12: win conditions are scenario data, built from a fixed set of
  objective types.** The GM combines them per scenario (C17). Candidate
  types:
  - survive until a date;
  - reach N customers, or a revenue level (MRR);
  - stay profitable for K consecutive months;
  - meet an SLO for a period;
  - reach a milestone under a budget;
  - any of these "without falling below X cash".

  A scenario may also carry a score: ending cash, customer satisfaction,
  incidents customers felt. Scores can be compared with the playtest's
  reference solution. Any debrief must then be computed by the engine,
  since the GM is gone at play time. (Narrows Q1.)
- **P13: four kinds of event.**
  1. **Fixed:** at a given time ("disk failure, day 32").
  2. **Windowed:** at a seeded random time inside a window ("one disk
     failure between days 20 and 40").
  3. **Background:** seeded rates, such as hardware failure rates or
     deploys that sometimes go wrong.
  4. **Conditional:** triggered by the game state ("if traffic exceeds X",
     "if the player uses a CDN, the CDN may fail").

  **Each event source draws from its own seeded PRNG stream.** With a
  single shared stream, a player action that draws one more random number
  would reshuffle every later event. Replays would still match, but two
  players on the same scenario would meet different incidents, and the
  playtest's reference solution would no longer describe the game the
  player faces. (Follows from C18.)

- **P14: business opportunities are choices, not just events.** An
  opportunity is offered with its requirements and its reward. The player
  accepts or declines it. Examples:
  - an enterprise deal that requires a 99.95% SLA;
  - customers in a new country who need data to stay in that region;
  - a partner integration that adds a third-party dependency.

  Accepting brings revenue and new constraints. In open-ended play, the
  GM is gone (C17), so the flow of opportunities and features must come
  from a pool the GM writes in advance, or from a deterministic generator
  in the engine. A few scheduled opportunities could appear in bounded
  scenarios before v1.0, as a lighter form. (Follows from C19, C20.)

- **P15: maintenance is a debt that grows when deferred.**
  - **What needs maintenance:** OS and security patches (some need a
    reboot), software and database version upgrades before end of life,
    schema migrations, hardware replacement, certificate renewals.
  - **The player's tool is a maintenance window:** choose a time (ideally
    when the affected segments are inactive, C11), a duration, and
    whether to announce it ahead of time.
  - **Contracts usually exclude announced maintenance from SLA
    measurement.** It costs no credits, but customers who were active
    still feel it (see customer-model §7: credits vs perceived churn).
  - **Zero-downtime techniques remove the window,** at the price of
    redundancy: rolling updates behind a load balancer, blue/green,
    replica promotion for the database.
  - **Deferring is allowed.** Unpatched software raises the odds of
    security events (v0.12), end-of-life versions lose support, and
    expired certificates fail outright.
  (Follows from C21.)

- **P16: extensible registries.** Objective types, event kinds,
  components, policy options and customer-segment traits are all
  registries. Each entry has:
  - a name and typed parameters;
  - an engine implementation;
  - a schema entry;
  - a line in the GM's catalogue skill, so the GM knows it exists and how
    to use it.

  Adding a type means adding one entry, never changing the format's
  structure. Scenario files carry a format version. The validator rejects
  unknown types, so a scenario written for a newer engine fails loudly on
  an older one. (Follows from C23.)
- **P17: availability has three layers.**
  1. **Engine:** what exists in this version of the game.
  2. **Scenario:** what this business can use. The GM enables mechanics
     and catalogue entries, for example no SLO mechanics and no
     multi-region for a 10-customer shop (C24).
  3. **Game state:** what applies right now, for example no replica
     promotion without a replica.

  The API's list of available actions (P8) is the intersection of the
  three. A scenario can also **unlock** a mechanic during play, through a
  scheduled event or an accepted opportunity (P14): signing the first
  enterprise customer brings SLAs into the game. Concepts then appear when
  the story needs them, which is also the teaching order. Whether the UI
  hides unavailable concepts entirely or shows them locked is a UX
  question for later. (Follows from C24.)

- **P18: marketing pushes are inorganic growth.** The SRE book separates
  organic growth (steady adoption) from inorganic growth (launches,
  campaigns, events) [SRE-01].
  - **What a push is:** a traffic peak with a shape (ramp, plateau,
    decay), a visitor mix (new prospects trying the service, not only
    existing customers), and a conversion into customers.
  - **Conversion depends on the experience during the peak.** Prospects
    who meet errors or slowness don't convert. They become negative word
    of mouth (customer-model §7). Failing during a campaign wastes the ad
    money and hurts reputation.
  - **Advance notice is the GM's lever.** With notice ("the marketing
    team launches on the 14th"), the player can add capacity ahead of time
    or prepare elastic capacity. Without notice (an unplanned flash crowd,
    a viral post), they need headroom or autoscaling. Lead time is where
    cloud elasticity and bare metal differ (v0.9).
  - **It can come as an event or as an opportunity.** As an event,
    marketing runs it and the player is told. As an opportunity (P14), the
    player decides to buy the campaign, pays for it, and owns the
    capacity risk.
  (Follows from C26.)

- **P19: the hosting site is a property of a box or a group.** Sites are
  the office (on-premises), **shared premises** (an incubator, coworking
  space or business centre, where someone else runs the network), a
  colocation facility, a rented dedicated
  server, a VPS or cloud, or a managed service. Each site decides which
  physical risks exist and who deals with them. **The office is the
  richest site:**
  - power cuts (a UPS helps, for a while);
  - air-conditioning failure in summer;
  - a single business internet line, slow upload, a changing IP address;
  - disk and power-supply failures (RAID helps, until the second disk);
  - theft, fire, flood;
  - and the player as "remote hands": someone has to be on site to fix
    it.

  **Local network gear is part of it** (owner, 2026-12-07): a single
  switch or router as a single point of failure, switching loops,
  unplugged cables, firmware bugs. **Shared premises add risks the player
  cannot control:**
  - bandwidth shared with other tenants;
  - no say over the firewall, port forwarding or a static IP;
  - a shared public IP blacklisted because of another tenant;
  - the building's IT rebooting the router without notice.

  The GM can schedule these landlord-caused events.

  It is a natural starting point for a small business. Leaving it, for
  colocation and then cloud, is a lesson in itself. Hardware risks come
  as background failure rates per component, seeded (P13), backed by
  real data (Backblaze drive statistics, power reliability figures). The
  research is pending. (Follows from Q8.)

## Open questions

- ~~Q1: What is the win condition?~~ Settled: bankruptcy is the loss
  (C11); the GM sets the win condition per scenario (C17) from an
  extensible set of objective types (P12, C23). Open-ended play comes
  after v1.0 (C20).
- ~~Q2: Is the GM involved after setup?~~ Settled in C17: only at
  creation.
- ~~Q3: Are events fixed or random?~~ Settled in C18: both coexist (see
  P13).
- ~~Q4: What are the time units for the simulation tick, growth and
  billing?~~ Settled in C22 (research/time-model.md, option A).
- ~~Q5: Do observers watch live, replay later, or both?~~ Settled in C15:
  live watching is the main need, and replay is wanted too.
- ~~Q6: Does "never slower than x1" (C28) rule out **pause** too?~~
  Settled in C31: no pause; leaving the game is the only pause.
- Q7: After an alert drops the game to x1 and the player speeds back up,
  what does that alert do while it stays active? It could block speeding
  up until it clears, drop the speed again if it fires again, or stay
  quiet. (ui_ux Q5.) *Settled in C32 and C33:* on firing, notify and drop
  to x1; an unacknowledged alert holds the speed at x1; an acknowledged
  alert stays quiet until it resolves. Still open: how the player is
  notified (UI, v0.2).
- ~~Q8: Should hardware be simulated for on-premises servers?~~ Settled:
  yes, together with local networking and shared premises (owner,
  2026-12-07). Research: research/on-prem-hardware.md. Roadmap v0.4.
