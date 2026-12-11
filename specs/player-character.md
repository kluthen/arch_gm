# The player character

Status: **v0.4** (2026-12-10). Part of v0.4's scope by the owner's
ruling (D293); its content, calls in the owner's stead (D291, D292),
ratified by the owner as it stands (D309); the owner ruled O31, O32 and O34 on 2026-12-10
(D303–D305) and O33 (D307); a forward note for v0.8 (D408, 2026-12-11).
Change record: §8.

Who the player *plays*: the character inside the fiction, as opposed to
who plays (the personas, [personas.md](personas.md)). A student (U1), a
teacher (U2) or a curious player (U3) all play the same character. This
page says what that character owns and decides, what is someone else's,
and what they are judged on, so that briefings, offers and objectives
put to the player only what is theirs.

**A versioned document.** It lives outside the version folders and is
never archived, but each version that changes it says so in the change
record below, and the version's master spec includes it in its scope.
The spec tree and the UI/UX design set both cite it as the source for
who the player is, as they cite the personas. Every change is a
decision in the log.

| Version | What changed |
|---|---|
| v0.4 | First written: who the player character is (§1), what they own and decide (§2), what is not theirs (§3), decision rights by what reaches them (§4), what they are judged on (§5), the objective wording rule OW (§6) and the audit of the game against it (§7) |

The term is *player character*, not *persona* (a real user of the game)
nor *player role* (the access model's roles are its actors, `player`
and `author`); see [docs/lexicon.md](../docs/lexicon.md).

## 1. Who they are

The **technical co-founder of a small software company** that sells a
service by subscription (and, from v0.3, under contract): a handful of
people, the player among them, often "the three of you" on the payroll.
Unnamed and described by job only; the briefing's "you". They built the
platform and run it, and, the company being small, they also hold the
purse for what it costs. As a founder and shareholder, a deal that
binds the company needs their agreement.

From v0.4 they have a place: at the office, on shared premises, or
travelling between them (the player's location, spec D263). Their own
time costs nothing (D263; *player time cost* is later).

## 2. What they own and decide

They are *responsible* and *accountable* (see RACI in the lexicon) for:

- **The platform:** the boxes, their sizes, restarts, alert rules; from
  v0.4 the hardware, its spares, repairs and who carries them out.
- **What the platform costs:** hosting, hardware, support contracts and
  interventions are their spending, judged against the company's cash.
- **Whether the company takes on what the platform must carry:** a
  deal, a tool, a discount, a campaign's load. They say yes or no.
- **The capacity claim:** what the platform can carry is theirs to
  know and to tell the business. They may *inform* the company that
  the platform has headroom for more customers; marketing then decides
  whether, when and how to run a push. The claim and its consequences
  are theirs: a push run on an over-claim brings prospects to a service
  that fails them. A claim rests on measurement (the utilization at
  peak that monitoring shows), never on a feeling. No action carries
  the claim in v0.4: it arrives with monitoring, v0.6 (owner's ruling
  D305), probably as a **capacity estimate** the player sets (a slider:
  how many customers the platform can hold, whether it has headroom),
  on which the company would propose marketing pushes.

## 3. What is not theirs (yet)

A later *board meeting* milestone, a candidate on the
[roadmap](../docs/roadmap.md) and not scheduled, would seat the player
at the table where pricing, growth targets, hiring and campaigns are
decided. Until then:

- **Sales.** Someone else (a co-founder, a salesperson, or the customer
  itself) finds and negotiates deals; the player meets them as offers.
- **Marketing.** Campaigns, launches and talks are marketing's
  (*accountable*); the player never designs or starts one. What reaches
  the player is the consequence: a campaign announced (they are
  informed), or a request put to them as an offer ("Marketing wants a
  campaign on Tuesday: can the platform take it?"), where they decide
  readiness only. The other way, they may tell marketing the platform
  has room (§2); what marketing does with it is marketing's.
- **Pricing and the product** (owner's ruling D303): the price per
  month and what the service does are the company's, not the player's,
  in v0.4; the player is not consulted on them. A board meeting
  milestone is where the player may later take part in such questions.
  From v0.8 (the roadmap's service's architecture, owner's ruling
  D408), *how* the service is built becomes theirs too: they have a
  say in its architecture (its modules, where each runs). What it does
  and its price stay the company's.
- **Customers' choices:** who signs up, renews or leaves. The player
  changes the odds, by how the service holds; never the choice.

## 4. Decision rights, by what reaches them

In RACI terms. In the current engine every offer is decisive:
`accept_offer` and `decline_offer` bind, so on every offer the player
is the approver (*accountable*). There are no consulted-only offers
(owner's ruling D304): every offer expects the player's approval or
refusal, and it binds. Consultation, and with it the chance of being
overruled, arrives with the board meeting milestone.

| What reaches the player | Who brings it (*responsible*) | The player |
|---|---|---|
| A business offer (a deal: an account, a segment) | Sales, or the customer | Approver: their agreement as a founder and shareholder is required; accept or decline binds |
| A tech offer (a tool, a discount, a commitment) | A vendor, the cloud provider, the landlord | Approver, and the one who acts on it |
| A campaign request (an offer whose effect is a marketing push) | Marketing | Approver of the platform's readiness, never of the campaign's design |
| A marketing push announced ahead or at its start | Marketing | Informed |
| A marketing push not announced | Marketing | Not informed: they meet it as load and sign-ups |
| An event (a crash, a power cut, an outage) | Nobody: it happens | Responsible for the response |
| The platform's actions (restart, resize, alerts, repairs) | The player | Responsible and accountable |
| The capacity estimate to the business (from v0.6, D305) | The player | Responsible; marketing is informed and stays accountable for any push it brings |

## 5. What they are judged on

What a technical co-founder answers for: the company **staying in
business** (survive, a cash floor), the **customers kept** (a floor on
customers, a bound on customers lost, an account renewed), and the
**revenue kept**. Growth counts only when it comes from a decision they
own: a deal they chose to approve, or a launch their platform carried
(measured, for a launch, by the prospects its service lost: objective
kind `push_prospects_lost_at_most`, D307).

## 6. Wording objectives (rule OW)

Every objective, in the scenario's briefing, in the catalogue's guidance
to the game master and in the UI's words, follows these rules.

- **OW1. Only what is theirs.** An objective judges something the
  player character owns (§2, §5): staying in business, cash, customers
  kept, accounts renewed, revenue kept or a deal they approved carried.
- **OW2. A customer count is a floor.** `customer_count`'s `at_least`
  is at most the segment's customers at the start, and is worded
  "keep N of your M", except under OW3. Losses are better bounded
  with `customers_lost_at_most`, which acquisition cannot offset.
- **OW3. Growth only through a lever they hold.** An objective above
  the start (an MRR above the starting MRR, a count above the starting
  customers) is set only when an offer in the scenario can bring it,
  and the briefing says who brings such deals. Growth from acquisition
  or a push's reach alone is never an objective; for a launch, the
  objective bounds the prospects the service lost (D307).
- **OW4. Others' targets are attributed.** A target that is
  marketing's, the investors' or sales' is named as theirs ("your
  investors want…"), and the player's part in it is stated.
- **OW5. The player's verbs.** Keep, stay, hold, renew; "reach",
  "grow", "win N customers" only under OW3.
- **OW6. The briefing never makes the player someone else.** No "your
  engineer estimates" (they are the engineer); offers name who brings
  them (§4).

## 7. Where the game departs from it (audit, 2026-12-10)

Audited: the objective kinds' guidance in `internal/content` (from which
the game master's generated catalogue comes), the UI's objective words
in `web/src/messages.ts`, the four scenarios' briefings, offers and
objectives, and the game master's template. Nothing is edited here: the
engine and UI items go to a build plan, the scenario and game-master
items to a game-master brief. Each row leaves this section when it is
fixed.

| # | Where | Now | Proposed | Rule |
|---|---|---|---|---|
| A1 | UI, `objectives.customerCount` | "At least {customers}{segment}{when}" (reads as a reach line) | "Keep at least {customers}{segment}{when}", with "of your {start}" from the objective's `of`; a count above the start (OW3, the objective's `floor` false) "Reach at least {customers}{segment}{when}" | OW2, OW3, OW5 |
| A2 | UI, `objectives.accountRenews` | "{account} in {segment} renews" | "Keep {account} ({segment}) at its renewal", as the briefings say | OW5 |
| A3 | Catalogue, `customer_count` WhenToUse | "set at_least a little below the starting customers" (advice, not a limit) | add: "never above the starting customers, unless an offer in the scenario can bring them (an objective the offer adds, or a deal the briefing names, OW3): a count above the start is otherwise growth the player has no lever for" | OW2, OW3 |
| A4 | Catalogue, `mrr_at_least` WhenToUse | "When the lesson is growth: set amount above the starting MRR, so the player has to win customers (or keep a contract)" | "At or below the starting MRR, a floor on revenue kept. Above it only when an offer in the scenario can bring it, the briefing saying who brings such deals: the lesson is whether to take the deal and carry it" | OW3 |
| A5 | Catalogue, `opportunity` WhenToUse | silent on who brings the offer | add: "Say in the offer's text who brings it (sales, the customer, a vendor, marketing): the player approves, they never negotiate" | OW6, §4 |
| A6 | Catalogue, `marketing_push` WhenToUse | silent on whose campaign it is | add: "The push is marketing's: announce it as theirs, or put it as an offer asking whether the platform is ready; never as the player's campaign, and never with a customer target reached through it alone" | OW3, OW4 |
| A7 | Validator (engine) | no check | a teaching warning when a `customer_count` asks more than the segment's starting customers and no offer can add customers to it | OW2 |
| A8 | `first-server` briefing | "have at least eight customers then" | "keep at least eight of your ten practices" | OW2, OW5 |
| A9 | `launch-week` briefing and objective | "This is the quarter Stockroom grows. … have at least 75 customers then" (`customer_count` 75 from 50, reachable only through marketing's push) | owner's ruling D307: a `push_prospects_lost_at_most` objective ("lose at most N of the launch's prospects to poor service") once built (v0.4 master spec §15.1), the target named as marketing's; until then, attributed: "Marketing launches Stockroom nationally this quarter and aims at 75 shops by 15 March; shops sign up only if Stockroom holds while they try it" | OW3, OW4 |
| A10 | `big-deal` briefing | "Your investors want to see the business grow beyond the shops: at least $7,500 of MRR by 8 May. Keep at least 66 shops…" | "Your co-founder is chasing bigger accounts: your investors want $7,500 of MRR by 8 May. Any deal is yours to approve, and the platform yours to make carry it. Keep at least 66 of your 70 shops…" | OW3, OW4, OW2 |
| A11 | `big-deal`, `kestrel-deal` requirements | "your engineer estimates that their staff will keep about 9 vCPUs busy" | "From their two-store pilot, Kestrel's IT team estimates that their staff will keep about 9 vCPUs busy" | OW6 |
| A12 | Game master's `template.yaml` briefing | "Keep the business going until 12 April with at least eight customers" | "Keep the business going until 12 April, and keep at least eight of your ten shops" | OW2 |
| A14 | Engine, the offer effect `add_objective`'s text (`internal/content/effects.go`) | "A new objective: at least 8 customers in Bakeries by 30 days after accepting." (no verb) | "A new objective: keep at least …" when `at_least` is at most the segment's customers at the start, "reach at least …" above it (a deal's growth, OW3) | OW3, OW5 |
| A13 | Game master's `scenario-writing` skill, step 4 | the briefing names the business, its customers and the objectives | add: the briefing speaks to the player character (§1), says who brings offers, and words objectives by rule OW | OW, §4 |

Consistent already: `survive`, `keep_cash_above`, `customers_lost_at_most`
and their UI words; `two-time-zones` ("keep Harbourside Facilities");
the game master's v0.3 example ("keep Ledger Lane"). Big-deal's
`customer_count` (66 of 70) is a floor; only its wording is off (A10).

## 8. Change record

| Version | Date | Change | Decisions |
|---|---|---|---|
| v0.4 | 2026-12-10 | Written down: who they are, what they own, decision rights, what they are judged on, rule OW, the audit | D291, D292, D293 |
| v0.4 | 2026-12-10 | Owner's rulings: pricing not theirs and not consulted on; every offer binds, no consulted-only offers; the capacity estimate arrives with v0.6's monitoring; consultation and pricing wait for the board meeting milestone. O33 still open | D303, D304, D305 |
| v0.4 | 2026-12-10 | Owner's rulings: a launch is judged by the prospects its service lost (a new objective kind), marketing's target named as theirs (O33); this document becomes declared intent with the v0.4 build plan | D307, D308 |
| v0.4 | 2026-12-10 | Ratified by the owner as it stands (the character, rule OW) | D309 |
| v0.4 | 2026-12-10 | OW2 and OW3 reconciled (OW3 the exception to OW2; A3 and A1 follow); audit row A14 added (an offer's added objective's words); calls for the owner's review (W30) | D315, D316 |
| v0.4 | 2026-12-11 | Owner's ruling, a forward note only (§3): from v0.8 the player has a say in the service's architecture; what it does and its price stay the company's. Changes nothing in v0.4; v0.8 writes it in | D408 |
