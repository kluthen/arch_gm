# Lexicon

The words this project uses, one per idea. Use them in the discussion, the
docs, the spec, the code, the API and the game itself. Where the industry
has a word, the game uses it: players should leave knowing the words
they will meet at work (owner's ruling, 2026-12-08).

**How it is kept.** Whenever a new idea gets a name, or an everyday word
turns out to mean something else in the trade, the entry is added or
corrected here in the same change. The spec's glossary
([master-spec §4](../specs/versions/v0.1/master-spec.md)) follows this
page; where the two differ, this page wins and the spec is corrected.
The "Instead of" column lists words that have come up and should be
replaced, with no blame implied: they are the natural first guesses.

Marks: **(game)** a term of this game, not of the trade; **(engine)** a
term of the engine's code and its API, not shown to the player;
**(later)** not in the game yet, named so that it is named once.

## Playing the game

| Term | Meaning | Instead of |
|---|---|---|
| scenario | One game's setup, written by the game master: the company, its customers, the starting architecture, the budget, the objectives and the scheduled events. A YAML file. | level, mission |
| game master (GM) **(game)** | The LLM agent that writes scenarios. It takes no part once the game is running. | |
| playtester **(game)** | The LLM agent that plays a scenario as a player would, to check that it can be won. | test agent |
| author **(game)** | Whoever writes and checks scenarios: the owner or the game master. Only an author may see the omniscient view or a save. | |
| player character **(game)** | Who the player plays in the fiction: the technical co-founder of a small software company, who runs its platform, pays for it and approves the deals it must carry; the briefing's "you". Described in [specs/player-character.md](../specs/player-character.md). | persona (a real person who plays: a student, a teacher, see [specs/personas.md](../specs/personas.md)), player role (the access model's roles are its actors, `player` and `author`) |
| RACI | Who does what about a decision: **R**esponsible does the work, **A**ccountable (the approver) decides and answers for it, **C**onsulted gives an opinion before, **I**nformed is told after. On every offer the player is accountable: their accept or decline binds. | "owns", "in charge of" (say which of the four) |
| validator **(game)** | The deterministic program that checks a scenario is well formed, runs, and that its events have the effect they declare. | |
| reference solution **(game)** | The playtest's won game kept as the baseline: anyone can replay it. The first win in which no event was dodged; if every win dodged one, the first win, flagged as such. | |
| dodged event **(game)** | An event that fired without effect because the player, knowing it was coming from an earlier game, acted just before it. Playtests flag it. | |
| objective | A condition the scenario sets for winning, e.g. "keep at least 8 of your 10 customers, judged on 2027-03-01". Judged at an instant (`on`) or held over a period (`during`). Worded by the player character's rule: only what is theirs, customer counts as floors ([specs/player-character.md](../specs/player-character.md) §6). | goal, win condition (fine in conversation); target (a target is someone's aim, often marketing's or the investors') |
| offer **(game)** | A deal or a proposal put to the player, with its terms, its requirements and a deadline to answer: accept or decline. Accepting can bring an account, a segment, a push, an objective, or unlock actions and sizes. Unanswered, it lapses. | opportunity (on screen; *opportunity* is the event kind's name in a scenario, and in sales a deal still being negotiated) |
| opportunity **(engine)** | The event kind that puts an offer to the player. Business opportunities bring customers and deals; tech opportunities bring tools, discounts or free tiers. | |
| objective status | Where an objective stands: *pending* during play, then *met* or *failed*, or *unresolved* when the game ended before it could be judged. | |
| bankruptcy | The loss: cash below the allowed overdraft. | game over (fine in conversation) |
| speed | How many game seconds pass per real second: x1, x10, x100, x1000, x10,000. x1 is the minimum. The *target speed* is the one set; the *achieved speed* is what the machine delivered, lower when it cannot keep up. | |
| held (speed) **(game)** | The speed kept at x1 by a firing alert nobody has acknowledged: faster speeds and run until cannot be chosen until the alert is acknowledged, its rule deleted, or it resolves. | locked, frozen |
| behind (speed) **(game)** | Shown beside the achieved speed once it has stayed under 90% of the target speed for 2 seconds: the machine cannot keep up. | lagging (a lagging indicator is something else) |
| released (speed) **(game)** | The end of a hold: the alert acknowledged, its rule deleted, or the alert resolved. The speed stays at x1 until the player chooses another. | unlocked, unfrozen |
| run until | The fastest speed: as fast as the machine allows, until an alert fires or its bound is reached (the end of the month, or a chosen instant); then back to x1 (concept notes C22; kept, global review G1). | max speed |
| bound (run until) **(game)** | Where run until stops if no alert fires first: the end of the month, or a chosen instant. Never past the game's end. | limit, deadline |
| instant | One point in time: a date and a time of day, to the second, in UTC unless said otherwise. A date alone names a whole day. | moment; date (for a point in time) |
| briefing | The scenario's opening text: the company, its situation and what is expected of the player. Shown before the game starts and reachable during it. | intro |
| result | What the engine reports when a game ends: won or lost and why, the objectives' status; per segment customers won (by acquisition, a push or an offer), lost by cause, not won, and MRR; per contract segment the accounts renewed, lost and pending; cash. The raw material of the post-mortem. | score |
| joining a game | Taking a game as its one player: the clock starts, at x1. | |
| game status **(game)** | Where a game stands for the player: *waiting for its player* (nobody is playing it; API `stopped`), *being played* (`running`), or *ended*. | paused (a game nobody plays is not paused: its clock is stopped) |
| game time **(game)** | The date and time inside the game, in UTC, as opposed to real time. At x100, a minute of real time is 100 minutes of game time. | |
| review (a game) **(game)** | Opening an ended game's result and its final game screen, read-only. | replay (a replay re-runs a save) |
| lease | A claim that lasts only while its holder keeps renewing it. The UI holds its game through a lease kept alive by its stream; once the stream has been gone for 30 seconds, the lease expires and the game is left. | heartbeat (the renewal, not the claim) |
| watching **(game)** | Opening, read-only, a game another client is playing on the same machine. The local form of an observer. | spectating |
| leaving the game | The only way to stop the clock: nobody plays, nothing happens, and the game resumes where it was left. The player cannot pause. | pause |
| stepping **(game)** | Moving a game forward by a set duration, or until a stop condition (a date, a notice, a metric), on a save file: the authors' and the tests' way to reproduce a game. Never offered to a player. | advance, run (as player commands) |
| author path **(game)** | The `archgm author` commands, which step a save file at full speed, with no server and no wall clock, for the game master, the validator and the tests; the other way a game moves is live play in the server. Never offered to a player. | offline mode, simulation mode |
| stop condition **(game)** | What ends an author's `run`: a date, a duration, the end of a day or month, a notice, an alert, or a threshold on an observable. A threshold is checked where alert rules are evaluated (at each minute's end, and for money also after each cash batch), and is *level-triggered*: one that already holds stops the run at the next check, without waiting for the value to cross it. An alert rule is the other kind, *edge-triggered*: it fires when its condition becomes true. | until, break condition |
| observer **(later)** | Someone who watches a game, live or as a replay, without playing it, over the network (the online stage). Watching (above) is its local form, from v0.2. In the code, an observer is also the hook a replay or the live driver calls after every tick (the observer pattern), on which the state stream is built; a person watching is one of the stream's subscribers. | spectator |
| subscriber **(engine)** | One reader of a game's state stream (a client's live stream, later an observer's), with a bounded buffer: one that falls behind is dropped and must reconnect, and the game never waits for it. | listener, consumer (fine in conversation) |
| save | The scenario plus the player's accepted actions, each stamped with the second it applied at. Replaying it reproduces the game exactly. | |
| replay | Re-running a save to reproduce a game. | |
| snapshot | A copy of a game's whole state at the end of a game day, kept beside its save so the game loads without replaying from the start. A cache: the save stays the authority. | |
| seed | The number that fixes every random draw of a scenario, so a game is the same each time it is played the same way. | |
| tick **(game)** | One game second: the engine's step. | |
| idle run **(game)** | The scenario played with no player action at all. | |
| healthy run **(game)** | The scenario played with no player action and no event: how the service does when nothing goes wrong. | |
| era **(later)** | The period a scenario is set in, from the start of the commercial web (mid-1990s) on. It decides which tools exist, what they cost and how the world's networks behave. | "in the past" |
| post-mortem | The write-up after an incident, or here after a game: what happened, when, why, what customers felt, what could have been done. *Blameless*: it looks at causes, not at whom to blame. | debrief (fine in conversation) |
| event | Something the scenario makes happen at a given time or by chance: a crash, a marketing push, an offer. Its timing is fixed, windowed (drawn in a window), background (recurring at random, at a mean interval) or conditional (once a condition on the game has held). | "dumb event" (a simple scheduled event) |
| background rate | An event's timing that makes it recur at random, a mean interval apart (a Poisson process). | |
| conditional trigger | An event's timing that makes it happen once a condition on the game holds, e.g. "when the company reaches 50 customers". | |
| felt / unnoticed **(game)** | What an event declares about itself: whether customers should notice it. | |
| action | Something the player does: restart a box, resize it, set an alert rule. An action's settings (resize's new size) are its *parameters*. | option (an *available action* is what the player can do now) |
| locked action **(game)** | An action that exists in the game but is not available in this scenario or not yet; shown only as "More actions locked". | more options |

## The map

| Term | Meaning | Instead of |
|---|---|---|
| box **(game)** | One component on the map: a server, a database, later a load balancer, a cache… | node (fine for a server in a cluster), instance (see below) |
| server | A box that runs the service's code and answers the customers' requests: an application server (*app server*). From v0.5 a map may hold several, each one part of the service (the owner's "service A, B, C"); from v0.8 what runs on one is a *module* (spec D417). | backend (fine in conversation), service (*the service* is what the company sells) |
| API gateway | From v0.5: the box the customers' requests enter by, which passes each on to the boxes that answer it (often checking who is asking first). In the game a box of kind server with that role; not a load balancer, which spreads requests over instances of one thing. | front door, entry point |
| topology | The shape of the map: which boxes and lines a scenario has. The *topology rule* is what the engine accepts: one server and one database until v0.4, any map of boxes and lines from v0.5 (spec D415). | layout (where the UI draws them) |
| database | A box that stores the service's data and answers the server's queries. A slow or stopped database makes the whole service slow or stopped. | DB (fine in conversation) |
| CPU | A box's processor, counted in vCPUs. "CPU" on a gauge or in an alert rule is its CPU utilisation: the share of its vCPUs in use. | processor (fine in conversation) |
| memory / RAM | A box's working memory, which holds the requests in flight; part of its size. Its utilisation shows as MEM on the map; a box that runs out restarts by itself (OOM). | |
| disk | A box's storage, part of its size. v0.2 shows its capacity, not its use. From v0.4, on a site, also a part: a drive that can fail, alone or in an array. From v0.5: a database's data fills it, shown as *disk usage*; full, writes fail (spec D429). | |
| data size | How much data a database holds; it grows with every write. From v0.5: declared on a database as `data: {id, gb}` and named by its id, never by the box (D407); grown by `writes_kb` per write call (spec D429, D432). | database size (fine) |
| disk usage | The share of a box's disk capacity in use, a basic host metric. From v0.5: `<box>.disk` (spec D429). | disk fill |
| IOPS | Input/output operations per second: how many reads and writes a disk can do; a disk saturates on them before it fills. From v0.5: with its throughput (MB/s), a database's I/O capacity, met by each call's `io_ops` in a queue of its own; each operation costs whichever limit binds (spec D422, D429, D431). | disk speed (fine in conversation) |
| disk throughput (MB/s) | How many megabytes a disk can read or write per second: the limit for large sequential reads, such as a backup's, where IOPS limits small random ones. A general-purpose cloud volume gives about 125 MB/s (spec D431). | bandwidth (that is a line's) |
| USE method | Brendan Gregg's check for every resource of a machine: its **U**tilisation, **S**aturation (queueing) and **E**rrors. It finds the resource that limits, such as a busy disk under a calm CPU. | |
| heavy hitter | A journey or job that is a small share of the requests and a large share of a box's load, so a few of its calls saturate the box or blow its memory and every other journey on it suffers: a month-end export, an admin bulk job, an *expensive query*. From v0.5: per-step costs on every resource of the box (spec D422, D429). | big request, "monster call" |
| resource profile | The resources a kind of box has and where their capacities come from: a server CPU and memory, a database also disk I/O and disk space. From v0.5 (spec D422). | |
| bandwidth (line rate) | How much data a line can carry per second, in Mbit/s. From v0.5: used only by bulk transfers (backups, restores), not by requests (spec D429). | throughput (that is what is actually carried), speed |
| bulk transfer **(later)** | Moving a large amount of data over a line at once, such as a backup sent off site: it takes size ÷ bandwidth. | upload, copy |
| restart | The action that turns a box off and on again: it serves nothing while it boots, the requests in flight are lost, and it comes back with an empty backlog. It clears a crashed or stuck box, not the cause. | reboot (fine in conversation) |
| line **(game)** | A connection on the map, between a customer segment and a box or between two boxes; requests flow along it. In the scenario file, the `lines` block. | link, pipe |
| instance | One running copy of a server. "Two instances" means two copies doing the same job. | |
| size | A box's hardware: vCPUs, memory, disk, and its monthly price. | tier, flavour |
| vCPU | A virtual CPU: one share of a physical processor that a cloud provider rents out. A size's processing power is counted in vCPUs. | core (close, not the same) |
| resize / scale up (vertical scaling) | Moving a box to a bigger or smaller size. The box is down while it restarts. | upgrade (for size) |
| scale out (horizontal scaling) **(later)** | Adding instances behind a load balancer instead of making one bigger. | replicate (a replica is something else, see below) |
| load balancer **(later)** | A box that spreads requests over several instances. | proxy (a load balancer is one kind of proxy) |
| replica **(later)** | A copy of a database kept up to date continuously, which can take over if the main one fails. Not a backup. | |
| object storage | Storage for whole files or blobs ("objects") reached over the network rather than as a disk, billed per GB stored per month: Amazon S3 and its likes. The usual home for backups and static files. In the game from v0.5, the owner's "data storage": the box kind `object_storage`, which holds backups and serves static files; hosted in the cloud, or a NAS on a site (spec D433, D436). | data storage (fine in conversation), bucket (one container in it) |
| NAS | Network-attached storage: a box on a site holding disks and serving files over the local network; the on-site counterpart of object storage; in the game from v0.5, an `object_storage` box on a site (spec D436). Not the "NAS" drive class, a disk model built for such boxes. | file server (close), shared drive |
| enclosure (NAS enclosure) **(later)** | A NAS's housing, sold without disks: the part kind `enclosure`, its number of bays the most disks its array holds; the catalogue's `nas-2bay` and `nas-4bay`. From v0.5 (spec D489). | chassis (close), caddy (one bay's tray) |
| object lock (immutable backup) | A retention set on stored copies so that nothing can delete or change them until it expires, not an operator's mistake, not an attacker with the company's credentials. From v0.5, on object storage (spec D436, D437). | read-only backup (close), WORM (the trade's older name) |
| ransomware | An attack that encrypts or deletes a company's data and its reachable copies, then asks for money. From v0.5 an event: only copies under an object lock, or media carried off, survive it (spec D437). | hack (too vague) |
| backup | A copy of the data taken at a point in time, kept to restore after loss. Off-site when stored away from the main site. | |
| backup destination | Where a backup policy writes its copies: object storage, another database, the box itself, or a site box's removable disks; one to three per policy, in order. The spec's `where` (spec D439; ux D482). | target (on screen a target is a service tier's RPO or RTO target, so "target" never names where copies go) |
| backup run | One execution of a backup policy, on its schedule or by the backup button. Its report says start, end, size, and succeeded or failed with the reason (destination full, unreachable, source down). A broken backup's run reports success, with a plausible size: only a restore test or a restore shows it (spec D440, D447; ux D488). | job (fine in conversation) |
| region / availability zone **(later)** | A region is a geographic area of a provider (e.g. Frankfurt); an availability zone is an independent data centre within it. | "global customers" → customers in several regions |
| CDN **(later)** | Content delivery network: servers close to customers that serve cached content. | |
| site | Where hardware physically stands. From v0.4: the office, or shared premises; later a colocation facility or a provider's data centre. A box with no site is rented from a provider (the cloud). | location (the player's location is where the player is) |
| third party | A service run by someone else that the architecture depends on (a payment provider, an email sender, a DNS provider), or that sends events into it (inbound). From v0.5: a node on the map outside the service, sending *inbound events*; its outages, prices and limits, both ways, are v0.14's (spec D428). | partner (fine in conversation for one sending events; *provider* for one we call) |
| webhook / inbound integration **(later)** | A third party calling into our service to tell it something happened: a payment provider's "payment received", a partner's order. The calls are *inbound events* (partner traffic). From v0.5: a workload with a third party as its source; an event the service does not accept is lost (spec D428). | callback (fine in conversation), partner calls |

## Load and performance

| Term | Meaning | Instead of |
|---|---|---|
| request | One call from a customer to the service. The game models requests as rates, not one by one. | |
| traffic / load | The rate of requests a box receives. | |
| peak | The busiest period of traffic. | pike |
| utilisation | The share of a box's capacity in use, e.g. CPU at 88%. | |
| capacity | The most a box can handle before requests queue. | |
| latency / response time | How long a request takes to be answered. "Response time" is what the customer feels; "latency" is also used for a single part (e.g. network latency). | |
| throughput | Requests answered per second. | |
| saturation | A box at or near full utilisation: requests queue and latency climbs steeply. | |
| crash | A box stops working unexpectedly. Depending on the failure, it comes back by itself after a while or needs the player to restart it. | |
| out of memory (OOM) | A box that runs out of memory and restarts by itself. | |
| outage | A period when customers cannot use the service. | downtime (downtime may be planned; an outage is not) |
| downtime | A period when the service, or a box, is down, planned or not. | |
| availability | The share of time the service works as customers experience it. | uptime (server-side; availability is what customers see) |
| endpoint | One operation the service offers (list invoices, export a month), with its own cost per request. In the game, each endpoint a segment uses is one of its journeys. | route, page (fine in conversation) |
| traffic mix | How a box's traffic splits between endpoints of different costs: a rare, heavy export can be most of the load. | |
| read/write ratio | The share of requests that read data versus those that change it. Writes usually cost the database more. In the game, written as separate journeys. | |
| call class **(engine)** | One step of one journey of one segment (or of one workload), as a box sees it: its calls per second and the CPU each needs. A box serves all its classes in one queue; a box called twice in one call tree carries two classes. | |
| traffic source **(game)** **(later)** | Where a box's traffic comes from: a customer segment's journeys, internal traffic, or a third party's inbound events. From v0.5: each its own lane on the map (spec D427, D428). | |
| internal traffic | Load the service puts on itself rather than a customer's request: scheduled jobs, batch work, backups, syncs and keep-alives. It has no Apdex of its own; customers feel it only through the boxes it slows. From v0.5 (spec D427). | background traffic (fine), "internal calls" |
| per-customer workload **(later)** | Work that grows with the number of (active) customers rather than with their requests: syncing each customer's data, keeping sessions alive, a notification per customer. In the game from v0.5, the workload driver `per_active_customer` (spec D427). | |
| lane **(game)** | One traffic source's share of the traffic along the lines of its call tree, drawn on the map: a journey's, a segment's, a workload's or a third party's. Its dots carry rates only once something monitors the line. From v0.5 (spec D425); its look is ux-writer's: a strand along each line it crosses, in the lanes view (ux D223). | track, stream |
| lanes view **(game)** | From v0.5: the map's second view, beside the boxes view, drawing each line as the lanes that cross it (one strand per group: a segment or a journey, internal traffic, third parties), with the list of lanes and each one's route in call order (ux D223, D224). | traffic view, flow view |
| flash crowd | A sudden surge of visitors, e.g. after a launch or a viral post. | traffic spike (fine) |

## Seeing what happens (monitoring and alerting)

| Term | Meaning | Instead of |
|---|---|---|
| metric | A measured quantity over time: CPU, memory, latency, error rate. | |
| observable **(game)** | A quantity the game can show the player, if they have the means to see it. | |
| view | What one audience may see of the game's state: the `player` view (what the player could know), the `omniscient` view (everything, for authors only). | |
| sensor **(game)** | What gives the player a set of observables, e.g. basic host metrics. | |
| monitoring | Collecting metrics and raising alerts on known conditions. In the engine, from v0.5.1, also the game's subsystem holding the observables and their lookup, the alert rules and their outbox (spec D569). | the watch (for the subsystem) |
| observability **(later)** | Being able to understand what a system is doing from what it emits (metrics, logs, traces), including problems nobody anticipated. Wider than monitoring. | |
| no data | A metric that stopped arriving, e.g. because its box crashed. | |
| gap (in a metric) | A period with no data from a metric: drawn as a break in its chart, never as zero. | no-data spell, hole |
| gauge | A readout of one metric's current value. On the map, each box has one per metric its sensors grant: its last value, and a whisker over the range since the previous frame. (A metrics system also calls a value that can go up and down a gauge, unlike a counter, which only goes up.) | meter, dial (one kind of gauge) |
| last known | A figure kept from the last update received while the connection to the server is down: shown marked as such, because the game may have moved on. | stale (fine in conversation) |
| not monitored **(game)** | Something no sensor lets the player see: shown as such, never as zero. Until v0.6 no line is monitored, so the dots moving along it are decoration. | unknown, N/M |
| alert rule | A condition the player sets on a metric or a business figure, e.g. "database CPU above 80%", "no data from the app server", "fewer than 9 customers". | alarm, trigger, forewarning, watch (as the rule's name; what a rule *watches* is fine), run condition |
| alert | The state an alert rule produces. | alarm |
| firing | An alert whose condition holds. Firing notifies the player and drops the speed to x1 (from v0.6, a critical alert only). | set, raised |
| warning alert **(later)** | An alert to look at soon: it notifies the player and leaves the speed alone. From v0.6 (spec D663). | |
| critical alert **(later)** | An alert to act on now: it notifies the player, drops the speed to x1 and holds it there until acknowledged, as every alert does before v0.6 (spec D663). | error (an error is a log level, or a failed request) |
| automated remediation **(later)** | An alert that triggers an action by itself: restarting a server, flushing a cache. Not in v0.6 (spec D664). | alert effect, trigger |
| resolved | An alert whose condition no longer holds. It can fire again. | unset, cleared |
| acknowledge | The player's "seen it": the alert keeps firing but sends no more notifications, cannot fire again until it has resolved, and no longer holds the speed at x1. | |
| alert log | The record of every alert change: each firing, resolution, acknowledgement and deleted rule, and, from v0.6, each time a rule's figure stops or is read again, with its time and observed value. | alert history |
| delete (an alert rule) | Removing the rule; its alert resolves. Setting it again is up to the player. | discard |
| silence **(later)** | Muting a rule for a set time; a feature of bought monitoring tools. Not in v0.6 (spec D661). | pause a rule |
| alert policy **(later)** | What happens when an alert fires. In the game its first form is the alert's level, *warning* or *critical*, from v0.6. | |
| notice **(game)** | A message the game itself shows the player, with a severity: customers lost or won, a bill, an action finished. Not an alert: the player does not define notices, and nothing that happens to a box unprompted (a crash) produces one. | |
| severity | How serious a message is. A notice's, set by the game: *info*, *warning* or *critical*; it never changes the speed. From v0.6 an alert's too, set by the player: *warning* or *critical*, and a critical one drops the speed to x1. The words are the same, the sender is not: say "a warning alert" or "a warning notice" where it could be either. A *log level* is a third thing, set by the software. | priority; level (fine for an alert) |
| lagging indicator | A signal that shows a problem only after the harm is done, e.g. customers cancelling days after an outage. Its opposite, a *leading indicator*, warns before (CPU climbing, metrics going blank). | |
| forecast **(later)** | An estimate of where a metric is heading ("database CPU hits 80% in 12 days"); a feature of bought monitoring tools. Not in v0.6 (spec D661). | |
| host metrics | What a machine says of itself: CPU, memory, disk usage. Free on every box. | |
| golden signals **(later)** | The four figures to watch first on any service: latency (how long requests take), traffic (how many there are), errors (how many fail), saturation (how full it is). From v0.6. | |
| error rate | The share of requests that fail. | |
| percentile (p95, p99) | The value that share of the requests stay under: a p99 of 2 s means 99 requests in 100 take less. The game shows averages. | |
| disk busy share **(later)** | How much of a disk's capacity for reads and writes is in use, as opposed to how full it is (*disk usage*): a busy disk slows a service whose CPU is calm. From v0.6. | |
| outside check **(later)** | A test request sent to the service from outside, on a schedule: it sees what customers see, even when every box looks healthy. In the game it is worked out, not sent, so it adds no load. The trade also says *external probe* or *synthetic check*. From v0.6. | probe (alone, in this project, a design trial) |
| log **(later)** | The messages software writes as it runs, each with a *log level* such as warning or error. In v0.6 only their number shows; their content comes with v0.8 (spec D665). | |
| logged error, logged warning **(later)** | What a box's software writes in its log, counted per minute. *Logged error*: a call it failed; at the entry box, any failed request of its journeys. *Logged warning*: a request answered slower than its journey's threshold, logged by the entry box. Neither is an alert. From v0.6 (spec D679). | warning (alone: it is also an alert's level and a notice's severity) |
| entry box **(game)** **(later)** | The first box a journey calls; a journey is watched when this box is. From v0.6 (spec D676). | |
| watched (box, journey) **(later)** | Read by an installed monitoring. Said of what is watched; the box the monitoring runs on is its *host*. From v0.6 (spec D672). | covered |
| host (of monitoring) **(later)** | The box bought monitoring is installed on: it carries its load, and when it dies everything watched goes dark. From v0.6 (spec D672). | |
| stopped (figure) **(later)** | A figure that was read and no longer arrives, whatever the reason, which the game does not give. Not *no requests*: monitoring works and there was nothing to measure. From v0.6 (spec D669, D681). | |
| trace **(later)** | One request followed through every box it crosses, with the time spent in each. In detail from v0.8 (spec D665). | |
| handmade monitoring **(game)** **(later)** | Scripts the team wrote: free, few figures, running on the box they watch and dying with it. The free host metrics are this level (spec D667). | |
| bought monitoring **(later)** | Monitoring software installed on one of the player's own boxes: many figures, an upfront price and a setup time, cheaper over time; it uses that box's capacity and fails with it. The trade says *self-hosted* (spec D667). | |
| monitoring service **(later)** | Monitoring hosted by a provider: quick to start, outlives the player's failures, checks from outside; a monthly bill per box, and outages of its own. The trade says *hosted* or *SaaS* monitoring (spec D667). | |
| pinned graph **(game)** **(later)** | A graph the player keeps at hand in the side column, three at most per box, chosen in the observability window; the *default pinned* graphs apply to every box the player has not given its own. From v0.6 (spec D662, D690). | |
| status page | A page where a provider says whether its service is working; it can be wrong, or down along with it (AWS S3, 2017). | |

## Reliability (SRE)

| Term | Meaning | Instead of |
|---|---|---|
| SRE | Site reliability engineering: running services with engineering methods, measuring reliability as users experience it. | |
| high availability (HA) | Designing a service to keep working when parts fail, usually through redundancy and failover. | |
| single point of failure (SPOF) | One part whose failure stops the whole service, because everything goes through it: one API gateway at the entry, one database every journey needs. | weak link |
| hard dependency | Something a request (or a journey) cannot succeed without: if it fails, what depends on it fails. In series, availabilities multiply. In the game every call in a call tree is one, and from v0.5, a journey that `requires` another has one on it (spec D424). | strong link |
| soft dependency | Something the caller can do without: if it fails, the caller still answers, degraded (the page without its recommendations). Not in the game until v0.8's partial failure (spec D424). Said of a dependency, not of a journey: a journey nobody needs is a *non-critical journey*. | "grumble" dependency |
| back edge **(engine)** | In the engine's order of boxes, callers first, a call that goes back to a box placed earlier, as in A → B → A: its arrivals are read from the previous tick (spec D426). | |
| circular dependency | Two parts that each depend on the other, directly or round a loop: A calls B, which calls back into A. Under load A's capacity is held twice; with fixed pools it can jam (a deadlock), and neither may be able to start without the other. From v0.5: allowed on the map, warned of by the validator (spec D426). | loop (fine in conversation) |
| start-up order (boot order) **(later)** | The order parts must start in because each needs the ones it depends on already up; a circular dependency can make a cold start impossible. Its home on the roadmap is open (spec D426). | |
| redundancy | Having more than one of something, so one can fail. Helps only if they do not fail together. | |
| failover | Switching to a standby when the main one fails. | |
| incident | An unplanned event that harms or threatens the service, and the response to it. | |
| SLI **(later)** | Service level indicator: a measure of service as users see it, e.g. the share of requests answered within 300 ms. | |
| SLO **(later)** | Service level objective: the target the team sets for an SLI, e.g. 99.9% over 30 days. | |
| SLA **(later)** | Service level agreement: a contract with customers, with penalties (often credits) if missed. | |
| service credit **(later)** | The usual SLA penalty: a discount on the customer's next invoice for a window in which the SLA was missed. | refund (a refund pays money back) |
| termination for breach **(later)** | A contract clause letting the customer end the contract before its term when the provider repeatedly misses its obligations, e.g. the SLA. | cancellation (that is a self-serve customer's, any time) |
| error budget **(later)** | The unreliability an SLO allows (0.1% for 99.9%), spent by incidents and risky changes. | |
| RPO | Recovery point objective: how much recent data you can afford to lose, e.g. 1 hour. Set by backup frequency. The *achieved* RPO of a loss is the time since the last usable copy; from v0.5, measured on every restore (spec D446, D450). | |
| RTO | Recovery time objective: how long you can afford to be down. Set by how fast you can restore. The *achieved* RTO is the time from the loss to the end of the restore (spec D446, D450). | |
| service tier | A level of protection the business asks of a service or its data, as RPO and RTO targets (and later SLOs); matching each to its tier is the skill, over-protecting a waste. From v0.5, per data (spec D450). | criticality level |
| restore | Putting data back from a copy. Full (everything, losing what was written since), partial (only what was lost) or to a point in time. What backups are for. From v0.5 (spec D446). | recovery (fine in conversation) |
| restore test (restore drill) | Restoring a copy somewhere harmless to prove it works and to learn how long a real restore takes. A backup never restored is untested and may be useless. From v0.5 (spec D447). | backup check |
| proved copy | A copy a restore test has restored successfully. A copy is *proved*, *failed test* (the test found it unusable, which reveals a broken backup) or *untested*; an untested copy restores 50% slower than a proved one and may be unusable. From v0.5 (spec D444, D447, D454; ux D488). | verified, OK (an untested copy is never "OK") |
| point-in-time recovery (PITR) | Restoring data to any chosen moment, from a full copy plus the log of every change after it, shipped continuously; an RPO of minutes. From v0.5 (spec D445). | rollback (that is a software version's) |
| retention (of backups) | How long copies are kept before they are deleted; it sets how far back a restore can go and how much storage the copies use. | history depth |
| full backup / incremental backup | A full backup copies all the data; an incremental copies only what changed since the previous copy, smaller and faster, but restoring it needs the full copy and every incremental after it. | differential (close: changes since the last full) |
| 3-2-1 rule | Keep 3 copies of data, on 2 kinds of media, 1 of them off site. | |
| planned maintenance **(later)** | Work on the service scheduled in advance, possibly with downtime. | dev downtime |
| deployment **(later)** | Putting a new version of the software into production. | push (in conversation) |
| rollback **(later)** | Returning to the previous version after a bad deployment. | |
| policy | A standing rule the player sets for a box or the service, e.g. a backup policy (how often, where, kept how long). From v0.5 a backup policy says what to copy, when, how often, where, for how long, and shows its cost before it is saved: the centre of data durability (spec D439). | |
| server image (image backup) | A copy of a server's installed state, restored to rebuild a lost or encrypted server faster than installing it again. From v0.5, a policy's `what`, for a server or a database box (without its data) (spec D441, D455). | snapshot (close: a provider's copy of a disk) |
| logical backup (dump) / physical backup | A logical backup exports the data as statements (`pg_dump`): cheap to take, slow to restore, since every index is rebuilt; a physical backup copies the database's files or disk, restored at the disk's and network's speed. From v0.5, a policy's `method` (spec D442). | export (fine in conversation) |
| policy estimate **(game)** | What a backup policy will cost and give, shown before it is saved: space at its targets, money per month, egress, the load on disks and lines, the restore time and the worst-case RPO (spec D439). | quote |
| log segment (WAL segment) | One piece of a database's change log, closed and shipped every minute or so by continuous backup; point-in-time recovery replays them. Never just "segment", which is a customer segment's. From v0.5 (spec D445). | |
| restorable window | The span of times a continuous backup can restore to: from its oldest full copy to its last log segment shipped whole. From v0.5 (spec D445). | |
| removable disk (carried media) | A disk written by a backup and taken out of its box; carried to another site, it is offline, out of an attacker's reach and away from a fire. Left in its box, it is online like any other copy. From v0.5 (spec D451, D467). | tape (the trade's older medium; same role) |
| courier | Someone paid to carry removable disks between sites, at the site's travel time and cost. From v0.5 (spec D451). | |
| encrypted (box) **(game)** | A box ransomware has encrypted: down, and nothing but restoring its image or reinstalling it brings it back; a restart does not. From v0.5 (spec D455, D463). | |
| restoring (box state) **(game)** | A box a restore is writing into: it serves nothing, its journeys fail, and it shows the restore's phase, progress and expected end; restart and resize are not offered. A partial restore and a test into a box that keeps serving leave it in its own state. From v0.5 (spec D446, D463; ux D488). | recovering (fine in conversation) |

## Customers and money

| Term | Meaning | Instead of |
|---|---|---|
| customer | Someone who pays for the service: a self-serve subscriber, or a business account under contract (one customer, many users). | client (in this project "client" means software calling the engine: the UI, the CLI) |
| self-serve | A segment whose customers sign up and pay by card on their own, without a sales contract, and can cancel any time. | B2C, retail (not the same) |
| outlook **(game)** | The account manager's read of an account's coming renewal, given 30 days before it: *on track* or *at risk*. | forecast |
| estimate | A figure the game projects rather than knows, e.g. next month's subscription revenue in the next 30 days: it changes if customers come or go. | |
| segment | A group of customers sharing a price, a usage pattern and expectations. | customer kind, customer type, profile |
| local time (a segment's) | The time of day where a segment's customers are, from its UTC offset: what sets their busy hours. Game time stays in UTC. | |
| subscription | A self-serve customer's paid plan, monthly or, as an annual plan, yearly. Cancelling it is churn. | |
| call tree **(later)** | From v0.5: a journey's steps when a box calls several others, one after the other (the gateway calls the auth database, then service B, which calls its database). Until v0.4 a journey is a chain, one box after another. A call tree is always a tree, even when a box appears in it twice (A → B → A → C). | chain (only for the single-branch case) |
| journey | What a segment's customer does: one endpoint of the service, a path of steps through boxes (a call tree from v0.5) with its own request rate, Apdex threshold and timeout. A segment has 1 to 6 (`journey_mix`), each with a **weight**: how much it matters to the customer, whatever its share of requests. | call scenario, user scenario |
| critical user journey (CUJ) | A journey that is a core part of what customers come for, ranked by business impact (checking out before browsing). SLOs start from them. In the game a journey's criticality is not written down: it follows from its weight and, from v0.5, from the journeys that require it (spec D424). | key scenario |
| criticality | How much a journey's failure hurts customers: its own weight, plus everything that cannot be done without it. Login is a small share of the requests and the most critical journey once every other journey requires it. | priority (fine in conversation) |
| prerequisite journey **(game)** **(later)** | From v0.5: a journey others `require`, such as login; when it fails, the requests of the journeys behind it are *blocked* (spec D424). | gate (fine in conversation) |
| blocked request **(game)** **(later)** | From v0.5: a request a customer would have made but could not, because a journey it requires failed; it never reaches the service and counts as failed for the customer (spec D424). | |
| Apdex | A standard score of how well requests are served: satisfied requests count fully, tolerating ones count half. | |
| satisfaction **(game)** | A segment's remembered experience, 0 to 1: falls fast on bad service, recovers slowly. | happiness (fine on screen) |
| churn | Customers leaving. "Churn rate": the share leaving per period. | |
| customers not won **(game)** | The sign-ups lost to poor service: prospects turned away because customers were unhappy and did not recommend the service, and a marketing push's prospects who tried it while it was failing. What an outage costs in growth, often more than in churn. | |
| settle level **(game)** | Where satisfaction settles when the same pattern (a slow hour every day, say) repeats. | |
| base churn | Customers who leave for reasons unrelated to the service's quality (budget, moved on). In the game, a small steady rate. | |
| acquisition | New customers arriving on their own: by word of mouth and the market, as the company's reputation allows (the trade's *organic* acquisition). In the game, customers brought by a marketing push or through an offer are counted apart, never as acquisition: the API's `won_acquisition` and `source: acquisition` mean this organic arrival only. | inorganic acquisition (in the game, say *from a marketing push*) |
| customers won | Customers who joined during the game: by acquisition, from a marketing push, or through an offer. Not the same as *customers not won*. | new customers (fine in conversation) |
| marketing push | A campaign, a conference talk, a forum post: a burst of prospects who try the service; they sign up according to how it held up while they tried it. Marketing's, never started by the player: the player is informed of it, or asked as an offer whether the platform is ready. | ad event; "the player's campaign" |
| capacity headroom | How much more load the platform can carry before it saturates. Telling the business there is headroom invites growth, such as a push; the claim is the player's to make and to keep. | spare room |
| capacity estimate **(later)** | The figure the technical side gives the business: how many customers (or how much load) the platform can hold, so how much headroom is left; the core of *capacity planning*. In the game it is the player's own, read from their monitoring, never computed by the engine; it is used at the board meeting, v1.x (spec D666, D671). | capacity claim, "declare we're strong enough" |
| retention (of customers) | Keeping the customers you have; in the game, an objective that is a floor on customers or a bound on customers lost. | |
| prospect | Someone who might become a customer: reached by a push or by word of mouth, not yet signed up. | lead (a lead is a prospect a sales team tracks) |
| conversion rate | The share of prospects who become customers. | |
| market size | How many could ever become customers of a segment. | |
| word of mouth | Customers telling others about the service, for good or bad. Bad word of mouth turns prospects away. | |
| Bass diffusion | A standard model of how a product spreads: some adopt on their own (innovation), most because others did (imitation). | |
| reputation **(game)** | The company's public standing, 0 to 1, hidden: hurt by social media spikes, recovers slowly, and scales how many prospects sign up. | brand |
| worst episode **(game)** | The worst stretch of service a segment remembers; it fades over days (the *peak* of the peak-end rule). | |
| peak-end rule | People judge an experience mostly by its worst moment and its end, not by its average. | |
| grievance **(game)** | One incident a segment remembers; grievances fade over weeks. | complaint (a complaint is a ticket) |
| patience **(game)** | How many grievances a segment shrugs off before each further one costs satisfaction. | |
| remembered satisfaction **(game)** | A segment's satisfaction as its customers remember it: the stock, the worst episode and the grievances past patience combined. What churn, renewals and word of mouth read. | |
| contract segment | A segment of business customers under contract: each account pays a yearly value and decides only at renewal. | enterprise segment (fine in conversation) |
| account | A business customer under contract: one customer, with many users. | client |
| user | One person using the service. A self-serve customer is one user; an account has many. | |
| contract value | What an account pays per year (annual contract value, ACV). | |
| term | The length of a contract, e.g. 12 months, from its start to its renewal. | |
| renewal | The date a contract ends and the account decides whether to sign again. | |
| invoice | A bill the company sends an account; paid later, by its payment terms. | |
| payment terms (net 30, net 60) | How many days an account has to pay an invoice. | |
| receivable (accounts receivable) | Money invoiced and not paid yet: owed, not cash. | |
| billing date | The day a customer pays each period: in the game, the day after their sign-up (they pay at the next daily batch; customers present at the start get days spread from the 1st to the 28th), then the same day each month or year (anniversary billing); or the 1st. | |
| annual plan | A self-serve subscription paid for a year up front, usually at a discount. | |
| committed-use discount | A cloud provider's lower price for a size in exchange for committing to it, for a term, sometimes with a fee up front. In the game, a tech offer that unlocks a discounted size; the commitment exists only in the offer's words (the engine bills no committed size after a resize away from it). | reserved instance (AWS's name for one form) |
| payroll | Salaries; in the game a recurring expense paid on the last working day of the month. | |
| refund | Money paid back to a customer, here one month's price to a customer who left unhappy. | |
| support ticket | A customer's request for help, e.g. "I can't save my invoice". Tickets arrive some time after customers suffer: a signal without monitoring. Not the same as a *repair ticket*, which the company opens with a supplier. | complaint |
| social mentions, social spike | What people post publicly about the company; a spike is a burst well above the usual level, minutes after an outage people notice. | buzz |
| signal **(game)** | What a business hears of its service without monitoring: support tickets, social mentions, refund requests. Each arrives with a delay. | |
| MRR | Monthly recurring revenue: what all customers pay per month. | |
| subscription revenue | The ledger entry for what a segment's customers pay at a billing: for a segment billed on the 1st, the customers present times the monthly price; with anniversary billing, the customers whose billing date it is and those who signed up since the previous batch, each paying a period up front. | |
| billing | The daily settlement at 00:00 UTC of what falls due that day: on the 1st, the subscriptions billed on the 1st, the previous month's hosting and the recurring expenses for the month starting; on their billing dates, anniversary subscriptions; invoice payments when due; on the month's last working day, payroll. Each is a ledger entry; a notice sums each day that booked anything. A scenario with none of the others settles only on the 1st. | |
| monthly cost | What the service costs per month at its current setup: the hosting of every box plus the recurring expenses. | burn (burn rate is cash out per month, all costs included) |
| ledger | The record of every money movement. | |
| hosting | What the provider charges for the boxes: each box's size at its monthly price. | server costs |
| hosting charge | The ledger entry for one box's hosting, billed on the 1st for the month before. | server bill |
| unbilled hosting | Hosting used this month and not billed yet: it is billed on the 1st. | |
| recurring expense | A fixed monthly cost other than hosting (tools, rent, a salary): paid on the 1st for the month starting, or, for payroll, on the month's last working day for that month. | fixed cost (fine in conversation) |
| cash | Money in the bank now. | |
| overdraft | How far below zero cash may go before bankruptcy. | |
| cash flow | Money in minus money out over a period. The game is lost on cash flow, not on profit. | |
| runway | How long the cash lasts at the current rate of spending, e.g. "10 months of runway at zero customers". | |
| P&L | Profit and loss: revenue minus costs over a period, line by line. | |
| upfront cost | A one-off payment, e.g. buying hardware, as opposed to a monthly price. In the game, a hardware purchase is paid in full when ordered. | |
| hardware purchase | The ledger entry for parts ordered: the price times the count, booked when the order is placed. | |
| service fee | The ledger entry for a monthly service: an internet line, a support contract. Billed on the 1st for the month starting. | |
| travel cost | What a trip to a site costs, booked when the player sets off. | |
| bare metal **(later)** | Physical servers the company owns or rents whole. | |
| cloud **(later)** | Servers rented by the hour or month from a provider, usually virtual. | |
| egress | Data leaving a provider's network, often billed per GB. From v0.5: data leaving the cloud for a site, $0.09 per GB after 100 GB free each calendar month, charged as it moves, a ledger line of its own; into and within the cloud is free (spec D452; ux D488). | outbound traffic (fine) |

## Writing and checking scenarios

| Term | Meaning | Instead of |
|---|---|---|
| schema | The machine-readable description of what a file may contain: its fields, their types and ranges. The scenario's is defined in Go and published as a JSON Schema (`schema/scenario-v1.schema.json`), generated, never edited by hand. | template |
| cap (map cap) | A limit on a map's size that the validator enforces: 64 boxes, 16 segments, 6 journeys per segment, 12 steps per call tree, 32 workloads, 16 third parties, 16 backup policies (v0.5). Caps are performance limits, set by measuring the game's speed, not design rules: lowering one changes no format. | limit (fine), maximum |
| format version | The `version:` a scenario file starts with. It changes only on an incompatible change; an addition (a new kind, a new optional field) keeps it. | schema version |
| canonical form, canonical JSON | The one way a value is written, so that two inputs meaning the same thing come out byte for byte the same. A scenario's canonical JSON: keys in schema order, defaults filled in, integers as JSON integers, every other number as a decimal string; a field the format gained later is written only where the scenario departs from its default, so an older scenario keeps its hash. Saves embed it. Not RFC 8785's JCS, which writes numbers otherwise. | normalised JSON (fine in conversation) |
| hash (digest) | A fixed-length fingerprint of some bytes, here SHA-256: the same bytes always give the same hash, different bytes practically never do. | checksum (a checksum only catches accidental damage) |
| scenario hash | The SHA-256 of a scenario's canonical JSON. It names one scenario's content, whatever the comments, the key order or the defaults left out of its file. | |
| state hash | The SHA-256 of a game's whole state at one tick, in its fixed binary encoding. Two runs that agree on it are in the same state. | |
| checkpoint | A tick and its state hash, recorded at the end of every game day. A save carries them; a replay that disagrees names the first day it diverged. | |
| registry | A list of named, typed entries a scenario refers to by name: components, segment kinds, trait models, actions, event kinds, objectives, sensors… Each entry carries its parameters, its behaviour and its documentation. | catalogue (the catalogue is the documentation generated from the registries) |
| entry, kind | One item of a registry. A box, a segment, an event or an objective names its entry with `kind`; a segment trait names its model with `model`. A changed meaning is a new entry under a new name. | type (in a scenario file) |
| trait, model **(game)** | A trait is one aspect of a segment's behaviour (activity, journey, satisfaction, churn, acquisition, billing; v0.3 adds renewal and signals); a model is the registry entry that implements it. Later versions add models beside v0.1's. | behaviour, plugin |
| parameter | A named, typed setting of an entry, with its unit, range, default and whether it is required: together, the entry's parameter specification, from which the schema is generated. | option; field (a field is part of the file's own structure) |
| reference | An id used elsewhere in the file: a line's end, a journey step's box, an event's target. One that names nothing is a dangling reference. | link |
| validation stage | One of the validator's seven checks, in order: parse, schema, references and semantics, idle and healthy runs, events fire, felt or unnoticed, determinism. Each runs only if the previous one passed. | step (a step is part of a journey) |
| finding | One problem the validator reports: its code (`timeout_too_short`, stable for tools), its path in the file (`events[1].timing.window.to`) and, for the file stages, its line. A stage's findings are reported together; any finding makes the scenario invalid. | error (fine in conversation); issue (an issue is a tracked work item) |
| warning | Something the validation report points out without making the scenario invalid, for the GM to judge, e.g. "the idle run is already won". Not a finding. | |
| validation report | What the validator gives back, as text or JSON (`--json`), stored with `--write` as the scenario's `validation.json`: the runs' summaries, each event's drawn tick and felt measurement, the warnings. | |
| ablation run | The idle run without one given event, compared with the idle run to measure that event's effect. The word comes from ablation studies: remove one part, see what changes. | control run |
| accept run | The idle run with one offer accepted at the tick it opens (every occurrence, for a background offer), which the validator runs for each event declared `offered` to show what accepting it does, beside the idle run. | yes run, what-if run |
| fixture (test fixture) | A file a test reads as input, e.g. the valid and invalid scenarios under `testdata/scenarios/`, one invalid fixture per rule of the validator. | sample, example file |
| golden file | A committed expected output a test compares against byte for byte, regenerated on purpose and reviewed, never edited by hand: the generated schema, the golden replays. | snapshot test (a snapshot here is a copy of a game's state) |

## The engine's structure (v0.5.1, v0.5.2)

| Term | Meaning | Instead of |
|---|---|---|
| refactor | A change of the code's structure that changes no behaviour: every output stays byte for byte the same. | cleanup, rewrite |
| subsystem **(engine)** | A part of the engine that owns one area of the game's state (the boxes, the books, the site, the disks, a box's life, the traffic, the market, durability, monitoring) and alone changes it. From v0.5.2, one Go package each. | module (a module is a unit of the service's software in the game, v0.8) |
| coordinator **(engine)** | The game object that decides only the order: the phases of a tick, the queue, and the hand-offs between subsystems. | controller, manager |
| fact **(engine)** | What a subsystem's command reports happened, in order, for the coordinator to hand on to the subsystem whose job it is (v0.5.2: the site's facts, a box's equipment changed, an array's data lost). | callback, event (an event is a scenario's scheduled happening) |
| view (of a package) **(engine)** | The read-only type a subsystem's package gives of itself: it changes nothing and hands out no pointer, slice or map of the state. The coordinator embeds them all, so callers outside read the game in one place. Not the player's or the omniscient *view*, which is what one audience may see. | getters, snapshot (a snapshot is a copy of a game's state) |
| join (read) **(engine)** | A read that needs several subsystems, or the tick with one: it is no package's, and sits on a read-only type beside the coordinator. | |
| port **(engine)** | A named, small set of commands through which an action or an event changes the game (the boxes', the hardware's, the data's, the customers', the player's), so that an entry never holds the whole game. Not a network port, nor a switch's. | hook, API |
| save part **(engine)** | The piece of the encoded state one subsystem writes and reads itself, in the coordinator's fixed list. | |
| dependency cycle | Two or more parts of the code that each need the other, so neither can be understood, tested or changed alone. Go refuses one between packages. | circular dependency (fine) |
| probe | A trial of a design idea on today's code with temporary files laid over the build, nothing committed but its report. | spike (fine), experiment |

## Sites and hardware (v0.4)

| Term | Meaning | Instead of |
|---|---|---|
| office | A site in the company's own office: its own switch, its own internet line, its own power, and the player as the technician. | |
| shared premises | A site in somebody else's building, an incubator or a coworking space: the network belongs to the landlord, who repairs it on their own schedule. | coworking (one kind of it) |
| landlord | Whoever runs shared premises and their network. | owner (the owner is someone else here) |
| on site | Physically at a site. The player is on one site, travelling to one, or elsewhere. | onsite, in place |
| attended (site) **(game)** | A site where someone can see the hardware: the player is there, or it has remote hands. Part statuses are known there. | |
| remote hands | A technician at the site who acts for you when you are not there; in a colocation facility, a paid service. In the game, a site has them or not, at a cost per intervention, as the scenario says. | operative |
| contractor (break-fix) | A technician hired for one repair and paid per intervention. In the game, at once, at the site's contractor cost. | "employ somebody to do it" |
| hardware catalogue | The list of every part model the game knows, with its data: price, lead time, service life, failure rates by age. The game master owns it; a scenario picks from it and may change prices. | parts list (fine in conversation) |
| part model | One entry of the hardware catalogue, e.g. "4 TB NAS hard drive": a kind and its numbers. | reference, SKU (fine in conversation) |
| part | One piece of hardware actually installed: a disk, a power supply, a switch, an internet line, a UPS. | component (a *component* is a box's kind) |
| part kind **(engine)** | What a part does in the game (disk, power supply, switch, internet line, UPS): a registry entry, with its effect. | |
| array level **(engine)** | How an array arranges its disks: *single*, *RAID 1* or *RAID 5*; a registry entry, with its number of disks and its tolerance. | RAID type, RAID mode (fine in conversation) |
| site kind **(engine)** | What a site is: an *office* or *shared premises*; a registry entry, saying whose network it is. | site type |
| supplier kind **(engine)** | What a supplier is: the *landlord*, an *ISP* or a hardware *vendor*; a registry entry, saying what it covers and on which clock. | supplier type |
| asset inventory | The parts a company has, site by site, with their install dates: what the player owns. | parts list |
| shop **(game)** | The part models and sizes the player can buy now; more are listed under "more", with the reason they cannot be bought yet. | catalogue (the hardware catalogue is the game master's) |
| spare (spare part) | A part kept on the shelf at a site, to swap in at once. Costs money while it waits. | |
| lead time | How long an order takes to arrive. Longer in a parts shortage. | delivery time (fine in conversation) |
| parts shortage, scarce parts | A period when some parts are hard to get: dearer, slower to arrive, or out of stock. | low availability (in this game, *availability* is the service's) |
| install date | When a part was installed. | |
| service life, expected retirement date | How long a part is expected to serve, and the date it should be replaced by: its install date plus its service life. | end of life (fine in conversation) |
| failure rate (AFR) | The annualised failure rate: the share of parts of a model that fail per year, e.g. 1.3% for hard drives in 2025. | |
| failure curve | How a model's failure rate changes with age, in age bands: often flat for years, then rising as it wears out (the right side of the *bathtub curve*). | wear curve |
| failure-rate preset **(game)** | The set of failure curves a scenario uses: *modern* (2025 fleet data, the default) or *harsh* (the 2007 field studies). | |
| tuning assumption | A number the game uses without a source, chosen to play well; marked as such. | |
| power supply (PSU) | The part that powers a server. A server with two keeps running when one fails. | power block |
| switch | The network device that connects the machines at a site. When the only one fails, every box behind it is unreachable. | hub (an older, different device) |
| internet line (ISP line) | The connection from a site to the internet, rented from an internet service provider (ISP). When it fails, the site is offline: unreachable from outside, though it still works inside. | box, router (the router is one end of it) |
| UPS | Uninterruptible power supply: a battery that keeps a site running through a power cut, for its runtime. Its battery wears out in 3 to 5 years. | inverter, battery backup (fine) |
| runtime (UPS) | How long a UPS's battery holds the load. | autonomy |
| power cut | The utility's power stopping at a site, for minutes or hours. | blackout (a wide one), power outage (fine) |
| network outage | A site's internet connection not working though its own line is fine: the provider's or the landlord's network is down. | |
| offline (site) | A site nobody outside can reach: its internet line or its provider is down. | |
| unreachable | A box that is running but that nobody can reach through the network. From afar it looks the same as a crashed box: no data. | down (a down box is not running) |
| RAID, array | Several disks working as one (a redundant array of independent disks), so that one can fail without losing the data. *RAID 1* mirrors the disks; *RAID 5* spreads the data with parity and survives one failure. One disk alone is *single*. | |
| degraded (array) | An array with a failed disk still working, with no margin left: the next failure loses it. | |
| rebuild | Copying the data onto a replacement disk to make the array whole again. It takes hours and reads every other disk. | resync (fine) |
| unrecoverable read error (URE) | A sector a disk cannot read back; during a rebuild, it can lose the whole array. Disks are rated one per 10^14 or 10^15 bits read. | bad sector (close) |
| lost array | An array that has lost more disks than it tolerates: the server is down until the disks are replaced and the system reinstalled (from v0.5, restored from a backup). | |
| repair ticket | A request the company opens with a supplier to fix something: the ISP for a line, the landlord for their network, the vendor under a support contract. In the game, opened and followed in the supplier interface: open, resolved, no fault found, or known incident. | support ticket (that is a customer's) |
| supplier | Someone the company buys a service from and can open a repair ticket with: the landlord, an ISP, a hardware vendor; later a cloud provider or a third party. | provider (fine for an ISP or a cloud), vendor (one kind of supplier) |
| support case | A cloud provider's or a vendor's name for a repair ticket, often with a severity and a response time set by a support plan. **(later)** in the game beyond v0.4's repair tickets. | |
| no fault found | A repair ticket's outcome when the supplier finds its part working. | |
| known incident | A repair ticket's outcome when the supplier has an incident on its side (a network outage): nothing to fix at the company's end; the ticket closes when the incident ends. | |
| supplier interface **(game)** | Where the player opens repair tickets with the company's suppliers and follows them. | landlord portal (one supplier's) |
| support contract | A paid service from a hardware vendor: failed parts of a covered server replaced, part and labour, within its response time (e.g. next business day). | warranty (a warranty is included and narrower) |
| next business day (NBD) | A response by the end of the next working day; in the game, 9 business hours. | |
| business hours | A site's working hours, by default 09:00 to 18:00 local, Monday to Friday: the clock most repairs run on. | office hours |
| player time cost **(later)** | What the player's own time costs the company; nothing in v0.4. | |
| board meeting **(later)** | The company's recurring meeting of its founders and investors, where pricing, growth targets, hiring and campaigns are decided; the player character sits there from v1.x (spec D671). | |

## The world around the company (v0.7, later)

The roadmap's v0.7, "The world around the company" (spec D318, D328);
its terms (D322).

| Term | Meaning | Instead of |
|---|---|---|
| random event **(game)** **(later)** | A small event from the game master's shared library, valid in any scenario that opts in, rolled every 2 to 3 days, to the player's company on a 1 in 6 chance, otherwise to a competitor as news: a minor incident or a minor offer, kept minor by caps (spec D329, D330). | everyday event |
| minor incident **(later)** | An incident of low severity: a dead disk, a small breakage that costs little and passes. In the game, a random event; at a competitor, news. | mishap (fine in conversation) |
| minor offer **(game)** **(later)** | A small offer from the random events: a discount on a catalogue product, a small customer contract. Capped like every random event. | business opportunity (*opportunity* is the event kind; on screen it is an offer) |
| competitor | Another company selling to the same customers. In the game, a fictional one, never a real company: a small shared list the game master keeps, which a scenario may override. | concurrent (in English *concurrent* means "happening at the same time"; it is French for competitor) |
| news feed **(game)** **(later)** | The game's ambient channel of short news items about the company's market: competitors, suppliers, the press, the internet at large. Neither a notice nor an alert: the player sets nothing on it and it asks nothing; it may foreshadow what is coming. | micro news network |
| flavour news **(game)** **(later)** | Feed items that only show the world going on, one a day, with no effect on the game whatsoever: text only, never about the player's company. From *flavour text*, game design's word for text that sets the scene without changing the rules. | random news, filler |
| publicity, press coverage | What the press and the public say about the company without it paying: an article, a review, a news leak; good or bad. Moves reputation. | advertisement (advertising is paid for; publicity is not) |
| internet exchange point (IXP) **(later)** | A place where many networks connect and exchange traffic. When one loses capacity, traffic is rerouted and response times rise for everyone who passes through it. | national connection point |
| network delay **(later)** | The time a request spends crossing networks, apart from what the boxes take; part of the response time. Not in v0.7 (spec D327): it comes with v0.8, on the network hop between machines; latency from distance comes with going global and the eras (spec D412). | lag |

## The service's architecture (v0.8, later)

The roadmap's v0.8, "The service's architecture: modules and where
they run" (spec D405, D411); its terms (D410, D411).

| Term | Meaning | Instead of |
|---|---|---|
| module **(later)** | One unit of the service's software, with its own work to do: the front API, reservations, a weather watcher. Several can run in one program (a monolith) or each on its own (spec D411). | service (here *the service* is what the company sells; a module split out on its own is a *microservice* in the trade), component (a *component* is a box's kind) |
| monolith **(later)** | The service built and deployed as one program holding all its modules. Not a fault in itself: many services run as one without trouble. | |
| deployable unit **(later)** | What is deployed as one: one or more modules packaged together. A monolith is a single deployable unit; each added one is one more to deploy, patch and monitor. | |
| placement **(later)** | Which module runs on which machine: the link between the logical view and the physical view. | mapping, hosting (fine in conversation) |
| logical view (component view) **(later)** | The map of the service's software: its modules and how they call each other, whatever runs them. | software map |
| physical view (deployment view) **(later)** | The map of the hardware: machines, sites, lines, and which modules are placed on each. The map of v0.2 to v0.7 is this view. | infrastructure map |
| workload **(later)** | The work a module does and what drives it: requests (a journey), active customers, a schedule, or another module feeding it. From v0.5, internal and inbound traffic on boxes is written as workloads with a driver (`scheduled`, `per_active_customer`, `steady`); on modules and fed by another module from v0.8 (spec D427). | activity |
| load profile **(later)** | How a module's load moves over time: a daily curve, a spike three times a day, steady per customer on a trip. | load curve (fine) |
| scheduled job (background job) **(later)** | Work that runs at set times rather than on request, e.g. fetching event listings three times a day (*cron job*). From v0.5, the workload driver `scheduled` (spec D427); not the `background` timing of an event, which is a random recurrence. | timed task |
| batch job **(later)** | Work done on a large set at once rather than one request at a time, often a scheduled job: a nightly export, a month-end invoice run. From v0.5, as a scheduled workload (spec D427). | |
| message queue **(later)** | A buffer between two modules: one puts messages in, the other takes them out at its own pace, so a slow or stopped receiver does not stop the sender. The other way is a *direct call*, which waits for the answer. | mailbox |
| network hop **(later)** | One crossing of the network, between modules on two machines: a network delay added to the response time, and one more thing that can fail. Modules on one machine call each other without the network delay, and only that: the call still costs its work, and fails if the module called is down (spec D412). | jump |
| shared fate **(later)** | Things that fail together because they share something: two modules on one machine go down with it. | |
| noisy neighbour | Something that uses so much of a shared resource that the others on it slow down: a heavy hitter among the journeys of one box (from v0.3 on the CPU, from v0.5, on memory and disk I/O too), a module or tenant on a shared machine (v0.8). | |
| partial failure, degraded service **(later)** | Part of the service failing while the rest works: only the journeys through the failed module fail. Customers feel the service degraded, not down. | partial outage (fine) |

## Network and data traffic (v0.8, later)

Part of the roadmap's v0.8 (spec D409).

| Term | Meaning | Instead of |
|---|---|---|
| traffic attribution (per-service metrics) **(later)** | Knowing which module sends what on a line, so the one hogging it shows. | |
| notification channel **(later)** | A way to reach a customer with a message: push notification, SMS, e-mail. One recipient may be reachable by several. | |
| recipient | Who receives a message: here, the customer. | partner (say *recipient* for the customer who gets it, *provider* for the third party that delivers it) |
| provider (notification) **(later)** | The third party that delivers SMS, e-mail or push notifications for the company. | partner |
