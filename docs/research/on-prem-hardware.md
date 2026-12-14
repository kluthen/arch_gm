# On-premises hardware: failure rates, site risks, repair and a proposed model (Q8)

Research note for arch_gm on Q8 (concept-notes): should the game simulate hardware for servers
hosted on premises, and with what failure model? Context: P13 (four event kinds, one seeded
stream per source), P19 (the hosting site is a property of a box or group), C22 (one tick = one
game second, hardware paid at order, depreciated over 60 months). Hosting models, colocation
prices and the 2026 hardware crunch are in costs-and-hosting.md [COST-21][COST-43][COST-44] and
are not repeated here. Datacenter Survival [ART-02] covers power and cooling for datacenters, not
small offices. The OVHcloud fire is INC-22. Numbers are snapshots accessed 2026-12-07.
Statements without a source are marked *(assumption)*.

## Summary

- **Yes, simulate it, but per component and cheaply.** Disks dominate: in a Microsoft fleet
  study, 78% of hardware replacements were disks, and about 8% of servers needed a repair per
  year [HW-07]. Hard drives fail at 1.36% a year in Backblaze's 2025 fleet [HW-01], and at 2-4%
  in older field studies [HW-03]. Failure rates rise with age [HW-02][HW-04].
- **The office adds risks that a datacenter takes away:** power cuts (about 1-1.5 a year, 0.5-6
  hours a year by country and year, 11 h in the US in 2024 [HW-10][HW-11][HW-12]), heat, one internet
  line with no repair guarantee on consumer and "pro" offers [HW-17], theft, fire and water
  [HW-18], and the player as the only technician.
- **The network is a site of its own.** One switch or one router is a single point of failure.
  Switches are reliable (about 5% a year at datacenter scale) but they take everything down with
  them [HW-19]. Shared premises (incubators, coworking spaces) add contended bandwidth, CGNAT,
  shared IP reputation and a landlord who reboots the router [HW-21][HW-22][HW-23].
- **Repair time is the real difference between sites:** hours to days in the office (travel,
  diagnosis, parts), a support ticket at a dedicated host [HW-26], minutes in the cloud [HW-25].
- **Proposed model (§8):** components carry age-banded failure rates and draw their next failure
  time once from their own seeded stream; the flow model only sees degraded, down or site down.
  The GM sets the site, power profile, ISP class, hardware age, spares and contracts.

---

## 1. Component failure rates

**Hard drives.**
- Backblaze 2025: annualized failure rate (AFR) **1.36%** over 344,196 drives (30 models), down
  from 1.55% in 2024. The lifetime AFR is 1.30%. Single models range widely: an 8 TB HGST model
  aged about 7.5 years hit 10.29% in Q4 2025 [HW-01].
- **Age:** Backblaze's 2025 revisit of the bathtub curve finds drives under one year "barely crack
  1.30%". The rate is fairly flat for most of the drive's life, then rises steeply, peaking at
  **4.25% at 10 years 3 months**. Earlier peaks were 13.73% at about 3 years (2013 data) and
  14.24% at 7 years 9 months (2021 data). Drives are getting better [HW-02].
- **Older field studies are harsher.** Schroeder & Gibson (FAST '07, >100,000 drives): annual
  replacement rates of 0.5-13.5%, most often about 3%, up to 15× what datasheet MTTFs of 1-1.5 M
  hours imply (0.58-0.88%); no strong infant mortality but **early wear-out**, rates nearly
  doubling from year 1 to 2 [HW-03]. Google (Pinheiro et al., FAST '07): 1.7% AFR in year 1, over
  8.6% at 3 years; temperature mattered only when hot and old; after a first SMART scan error a
  drive was 39× more likely to fail within 60 days, but 36% of failed drives showed no signal [HW-04].

**SSDs.** Google's six-year field study (FAST '16): 4-10% of flash drives were replaced over **four
years**, against 2-9% *per year* for disks in earlier work. But more than 20% developed
uncorrectable errors in four years, and 30-80% developed bad blocks [HW-05].

**RAID rebuild risk.**
- **Second failure:** failures are not independent. The time between disk replacements fits a
  Weibull distribution with shape 0.7-0.8, not an exponential. In real data, two failures within
  one hour were four times more likely, and within 10 hours two times more likely, than the
  exponential model predicts. Weekly replacement counts had a correlation of 0.72 with the
  previous week [HW-03].
- **Unrecoverable read error (URE) during rebuild:** datasheets specify at most one
  nonrecoverable read error per 10^14 bits read for NAS-class drives and per 10^15 for "Pro" and
  enterprise drives [HW-08]. Rebuilding a 4-disk RAID 5 of 4 TB drives reads 12 TB (9.6×10^13
  bits). At the 10^14 bound that is about 0.96 expected errors, so P(at least one) ≈ 62%. At
  10^15 it is ≈ 9%. *(Derived. The spec is a worst-case bound, and practitioners dispute that real
  drives reach it.)* IBM found the RAID 5 rebuild-failure risk 8-15 times the risk of a second
  disk failure, and recommends RAID 6 [HW-09].

**RAM.** Google's fleet (SIGMETRICS '09): about **a third of machines and over 8% of DIMMs** saw at
least one correctable error per year. Uncorrectable errors hit **1.3% of machines** (0.22% of
DIMMs) per year. Correctable errors rise with age after only **10-18 months**. Errors are mostly
hard errors and are strongly correlated: a DIMM with errors tends to see more. Chipkill ECC cut
uncorrectable errors by a factor of 4-10 against SECDED [HW-06].

**Whole servers and other parts.** Microsoft (SoCC '10, normalized to 100 servers over 14 months):
an **AFR of about 8%** per server. Repaired servers averaged 2 repairs. Of all replacements, 78% were
disks, 5% RAID controllers, 3% memory and 13% other parts. For the *first* fault on a server, the
causes were 70% disk, 6% RAID controller, 5% memory and 18% other. Per component per year: 2.7%
of disks, 0.7% of RAID controllers, 0.1% of memory modules and 2.4% for "other" [HW-07]. No
primary source for power-supply failure rates alone was found. They sit inside "other" *(gap)*.

**Game relevance:** background events (P13 kind 3) per component: disk ≈1.4%/year when new,
rising to about 4%/year past 8-10 years (Backblaze), or a "harsh" table at 3% rising to about 9%
(2007 studies). RAM: an uncorrectable error ≈1.3%/machine/year, causing a crash and reboot. Other
parts ≈2.4%/year in total. Counter-measures: RAID 1/6 over RAID 5, ECC, SMART monitoring (it warns
on only about 60% of failures), hardware refresh (P15).

## 2. Office and site risks

**Utility power.** **US** 2023: **118 minutes** of interruptions per customer (SAIFI 1.0)
excluding major events, **342 minutes** (SAIFI 1.33) including them [HW-11]. 2024 reached 11
hours, nearly 9 from major events, against about 4 hours a year in 2014-2023 [HW-10]. **EU**
(CEER, 2016): unplanned SAIDI without exceptional events of 9-290 minutes across countries:
France 70.5, Germany 23.6, Great Britain 50.4, Italy 143.7 [HW-12]. **France** 2024: Enedis
"critère B" (all causes) 82.8 minutes [HW-13] *(secondary source)*. The average cut lasts about
2 hours (US CAIDI ≈ 118/1.0 min, derived).

**UPS.** A 1500 VA line-interactive UPS lists about **84 minutes at 200 W** and 51 at 300 W (APC
SMT1500C) [HW-15]: enough for short cuts, not a 2-hour average one, so its real job is a clean
shutdown *(derived)*. VRLA batteries last **3-5 years** (replace before about 5), and every
**+8 °C above 25 °C halves battery life** [HW-14].

**Cooling.** ASHRAE's recommended inlet range is **18-27 °C** for all classes. The allowable range
is 15-32 °C for class A1 and 10-35 °C for A2 [HW-16]. An office closet without dedicated cooling
depends on the building's air conditioning, which is often off at night and at weekends
*(assumption)*. Heat speeds up battery ageing [HW-14], and Google saw higher drive failure rates
when drives were both hot and old [HW-04].

**Business internet line (France, Arcep 2026 guide) [HW-17].** Consumer offers are repaired
"best effort". "Pro" offers usually promise an intervention (GTI) within **10 business hours or
next business day**, not a repair; a 10-hour restoration guarantee (GTR) is sometimes an option.
"Entreprise" offers give a **GTR of 4 business hours** (24/7 as an option) at much higher prices.
Guarantees cover complete outages only, not degraded service, and the clock can pause while the
technician waits for someone to open the door. Availability commitments (99.9% = 8 h 46 min/year)
exist mostly on enterprise offers. Arcep recommends a backup link (a second line on separate
cable routes, 4G/5G or a consumer FTTH line) and regular failover tests. Asymmetric upload and a
dynamic IP unless a static one is bought are common on consumer offers *(assumption: not
verified per operator)*.

**Theft, fire, water.**
- The Hartford's analysis of over one million small-business policies (2020-2024): burglary and
  theft were **20%** of claims, water and freezing **20%** and fire **10%**. Fire is the costliest
  at **$80,000** per claim on average, water $35,000 [HW-18].
- No per-business annual frequency was found *(gap)*. A 2015 survey projected that 40% of small
  businesses would file *some* claim within 10 years (secondary, cited in [HW-18]).
- Backups kept in the same building are lost with it (INC-22).

**Game relevance:** power cuts as background events per site: rate = SAIFI (≈1/year), duration
drawn around CAIDI (≈2 h). Major events come as windowed events (a storm season). If a cut lasts
longer than the UPS runtime, the site goes down; without a shutdown signal, servers crash
uncleanly. UPS battery replacement is P15 maintenance every 3-5 years, sooner in a hot room. AC
failure is a conditional event in summer: above 32 °C inlet, the hazards rise; above about 35 °C,
a thermal shutdown *(assumption)*. ISP outages repair on the class's clock (best effort / next
business day / 4 h). Theft, fire and flood are rare fixed or windowed events, set by the GM
(INC-22 pattern). Counter-measures: UPS + shutdown agent, a closet AC unit, a backup 4G link,
off-site backups, insurance.

## 3. Local networking hardware

**Failure rates.** In a Microsoft datacenter network over one year (SIGCOMM '11), top-of-rack
switches had an annual failure probability of about **5%**, aggregation switches about **10%**,
and load balancers **1 in 5**, mostly short software faults (median repair 3.7-4.5 min). Hardware
faults were fewer but caused **the most downtime**, since the part must be replaced. Redundancy
was only "**40% effective**" at reducing the median impact of a failure [HW-19]. No comparable
data exists for office switches or consumer routers *(gap)*. With one switch, one router and one
ISP line, each takes down every box behind it *(industry usage)*.

**Classic LAN failure modes.** A **switching loop** (two cables between switches, no spanning
tree): looped ARP/DHCP traffic "loops infinitely until the loop is broken", a broadcast storm
saturates every link within seconds; even with STP, a unidirectional link or a hub can loop
[HW-20]. **Port flapping, duplex or MTU mismatch** give intermittent loss or slow transfers, not
outright failure *(industry usage)*; link failures are dominated by connection and hardware
problems [HW-19]. A **cable unplugged by mistake** or a **firmware bug** after an update
*(assumption: no frequency found)*. A **consumer router's** small NAT connection table and CPU
can saturate under many concurrent connections *(assumption: limits not verified)*.

**Redundancy and its cost shape** *(assumptions)*: a second switch with bonded server NICs (2×
switch cost, needs STP or stacking); link aggregation (protects against a cable, not a switch);
a dual-WAN router with 4G/5G backup (one data plan a month, as Arcep advises [HW-17]); two ISPs
on separate cable routes (a second line); an HA firewall pair (2× hardware plus failover tests).

**Game relevance:** switch, router and ISP line are boxes with background failure rates (switch
≈5%/year as a datacenter-sourced floor). A failure makes everything behind them unreachable,
which is visible to customers only for internet-facing paths (C11). A "broadcast storm" is a
conditional event that fires when the player adds a redundant link without STP. It teaches that
redundancy needs its own protocol. Duplex/MTU mismatch adds packet loss and latency (a degraded
link, not a down one). Counter-measures: a second switch, dual WAN, STP enabled, change windows
for firmware (P15).

## 4. Shared premises: incubators, coworking spaces, business centres

The network belongs to someone else. What changes for the player:
- **Contended bandwidth.** Shared Wi-Fi for all members and guests is standard. Dedicated
  bandwidth, wired Ethernet, a public static IP and rack space are paid add-ons (Workbar: an
  "Advanced" bundle at $499/month with 100 Mbit/s dedicated and a static IP, "Premium" at
  $999/month with 250 Mbit/s and 4U of rack). The help desk works business hours only [HW-23].
- **No inbound access by default.** An ISP using carrier-grade NAT says it "is unable to provide
  ... a traditional static public IP" and that "port forwarding is also not possible" [HW-24].
  RFC 6888 notes that because subscribers "do not receive unique IPv4 addresses, Carrier-Grade NATs
  introduce substantial limitations". It requires a mapping-control protocol such as PCP, which
  the tenant's router may not expose [HW-21]. Behind a landlord's NAT, the player cannot open a
  port without the landlord *(assumption, by analogy)*.
- **Shared IP reputation.** Spamhaus describes a spammer's traffic "funnelled through a single IP
  that is shared with a lot of innocent victims". It treats CGNAT pools as prime candidates for its
  policy blocklist [HW-22]. One tenant's infected laptop can get the building's IP blocklisted,
  which blocks outbound mail and some APIs for every tenant *(mechanism sourced, coworking case
  assumed)*.
- **Landlord IT:** unannounced router reboots, firmware and Wi-Fi changes, power cuts for works,
  other people in the room *(assumptions: no source found)*.

**Game relevance:** a "shared premises" site trait. The GM can schedule landlord events (fixed or
windowed, P13): an unannounced router reboot (minutes), a blocklisted shared IP (outbound mail and
webhooks fail for days until delisting), bandwidth contention at office hours (a capacity cut on
the uplink, shaped by the time of day, C11), and no inbound port unless the player buys the
static-IP add-on. The lesson is that hosting a public service from someone else's network is
fragile. Counter-measures: buy the dedicated or static-IP add-on, use an outbound tunnel to a
VPS or cloud edge *(industry usage)*, or move the service off-site (§7).

## 5. Repair logistics

**Who repairs.** In the **office**, the player is the "remote hands": travel (longer at night,
weekends and holidays), diagnosis, a part, installation, then a rebuild or restore *(assumption:
durations are scenario parameters)*. In **colocation**, remote hands bill in 15-30 minute
increments (no rate card verified [COST-46]). A **rented dedicated** host replaces failed parts
for free on a support ticket; the customer still opens it and rebuilds the array (no turnaround
SLA verified) [HW-26]. In the **cloud**, EC2 automatic recovery moves an instance to new hardware
when the host's system status check fails, with no operator action [HW-25].

**Parts.** A spare on the shelf is immediate but ties up capital. A retail order takes a day to a
week *(assumption)*. Dell sells servers with 12 months of "Basic Next Business Day" support and
paid ProSupport upgrades: a yearly fee growing with level and length *(prices not verified)*
[HW-27]. In a 2026-style DRAM shortage, lead times reach 25-45+ weeks for volume orders
[COST-44]. Microsoft used Google's figure of **$100 of technician time plus 10% of the server's
cost** per repair, so 6 repairs cost about a new server [HW-07].

**Mean time to repair** *(order of magnitude, derived)*:

| Site | Typical MTTR | Why |
|---|---|---|
| Office, spare on hand | 1-4 h in office hours, up to about 2.5 days over a weekend | travel and the player's availability, plus rebuild |
| Office, NBD contract | 1-2 business days | next-business-day dispatch |
| Office, no contract, shortage | weeks | parts lead time [COST-44] |
| Colocation | hours | remote hands on site, billed |
| Rented dedicated | hours *(no SLA verified)* | provider stocks parts [HW-26] |
| Cloud VM | minutes | automatic recovery [HW-25] |

**Game relevance:** repair is an action with a duration, not an instant fix. The engine
computes: travel (depends on calendar time, C22) + diagnosis + part lead time (spare: 0, NBD
contract: next business day, retail: a seeded draw, shortage: a multiplier) + rebuild (disk size
÷ rebuild speed). Counter-measures with costs: keep spares (capital), a support contract (a yearly
fee), or move down the hosting stack (§7).

## 6. Costs of on-prem for a small business (orders of magnitude)

| Item | Order of magnitude | Source |
|---|---|---|
| Entry tower server (Dell T160) | ≈$2,300 configured with 1-year NBD support | [HW-27] |
| Its power draw | 23 W idle, 52 W at 40% load (SPECpower) | [HW-28] |
| Electricity | EU non-household ≈€0.19/kWh (H1 2025). US commercial ≈13.4 ¢/kWh (2025) | [HW-29][HW-30] |
| Running one server at about 50 W | 438 kWh/year ≈ €83/year (EU) or ≈$59/year (US) | derived |
| 2-bay NAS for backups | ≈$300 list without disks | [HW-31] |
| 1500 VA UPS | a few hundred €. Batteries replaced every 3-5 years | [HW-14] *(price assumed)* |
| Business line | pro offers ≪ enterprise offers with a 4 h GTR | [HW-17] *(prices not verified)* |
| Depreciation | 60 months straight-line, so ≈$38/month for the server | TIME-18, C22 |
| Comparison: rented dedicated / VPS | €99/month (AX42) / about €20/month | [COST-22][COST-19] |

The hardware itself is cheap per month. The hidden costs are the player's time per repair, the
downtime while waiting for parts, and the extra hardware that redundancy needs (a second disk, a
second PSU, a second line). Hardware prices in 2026 are inflated by the memory crunch
[COST-43][COST-44].

**Game relevance:** an office server is the cheapest option per month and the costliest per
incident. A typical starting bill *(derived)*: ≈$2,300 of capex at order (C22: cash out in full),
≈$40/month of depreciation in the P&L, ≈$5-10/month of electricity, plus a line. That is less than
a €99 dedicated server until the first repair.

## 7. Progression the game could teach

Each move down the stack hands a layer of responsibility to someone else and adds a price and a
dependency (COST §1, shared responsibility [COST-16]):

| Step | Removed from the player | Added |
|---|---|---|
| Office server | (none) | power, cooling, internet line, theft and fire, parts, the player's own travel |
| → Shared premises | nothing removed (and the network control is lost) | landlord events, CGNAT, contended bandwidth |
| → Colocation | power, cooling, physical security, carrier choice | rack fees per kW, remote-hands fees, travel to the facility |
| → Rented dedicated | parts and their replacement, hardware capex | monthly rent, a support-ticket wait, the provider's outages |
| → VPS / cloud | the hardware entirely, repair in minutes | higher unit price, egress, provider-wide incidents |
| → Managed services | OS, patching, failover | the highest unit price, less control |

**Game relevance:** P17 availability. A small scenario starts in the office with the hardware
mechanics on. Moving a box to another site switches off the hazards that site doesn't have, so
the player sees which risks they just paid to remove. Migration takes lead time and a
maintenance window (P15).

## 8. Proposed hardware model (PROPOSAL, not a decision)

**Components and sites.** Component classes: `disk` (hdd/ssd, URE class 10^14/10^15), `psu`,
`dimm` (ECC or not), `raid_controller`, `server_other`, `switch`, `router`, `isp_line`, `ups`
(battery age, runtime curve), `ac_unit`. A server is a group of components; RAID level and
redundant PSUs are group properties. Sites (P19) carry traits: `power_profile` (SAIFI, CAIDI,
major-event season), `cooling` (building AC schedule, dedicated unit, none), `network_control`
(own / shared), `physical_risk` (theft, fire, flood weights), `repair` (who, travel time by
calendar slot, parts source).

**Failure draws (deterministic, cheap).**
- Each component has its own PRNG stream, keyed by (scenario seed, component id, generation)
  (P13). A replaced part gets a new generation, so buying a spare never reshuffles other streams.
- At install and after each repair, the engine draws **one** unit exponential E and walks the
  component's **piecewise-constant hazard table by age band** until the cumulative hazard reaches
  E. The result is the failure tick, stored in a priority queue. The per-tick cost is a single
  comparison against the queue head.
- Integer hazards (ppm per day) and a fixed-point table for −ln(u) avoid floating-point drift
  across platforms (TIME-11).
- Environment multipliers (room temperature above the A1 limit, UPS heat) change the hazard. The
  engine then redraws only the affected components, from their own streams.
- Correlated failures: after a disk failure, the other disks of the same array get a temporary
  hazard multiplier, so the next failure comes sooner (fit to [HW-03]: about 2-4× in the first
  hours to days *(tuning assumption)*).

**Effects in the flow model.**

| Failure | Without protection | With protection |
|---|---|---|
| Disk | server down and its data lost, so restore from backup (RPO/RTO, P2) | RAID **degraded**: slower I/O during rebuild *(assumption)*, rebuild time = size ÷ rate. During rebuild, a second failure and the URE (per-TB probability from the URE class) are drawn. If either hits, the array is lost |
| PSU | server down | redundant PSU: none (an alert if monitored) |
| DIMM uncorrectable error | crash and reboot (minutes), may repeat | ECC/chipkill: lower rate. Correctable errors are visible only with monitoring (P3) |
| Switch / router | everything behind it unreachable | second switch or HA pair: a failover blip |
| ISP line | site unreachable from the internet. Internal work continues | backup 4G/5G or a second ISP: reduced bandwidth |
| Utility power | site down after the UPS runtime. Unclean shutdown without a UPS agent | generator (out of scope) |
| AC | temperature rises, so hazards rise, then thermal shutdown | dedicated AC unit, temperature monitoring |
| Theft / fire / flood | site lost. Hardware rebought and restored from off-site backups only | off-site backups, insurance payout |

**Repair actions** (integer-tick durations, stamped at the tick they apply, C22): `go_on_site`
(travel by calendar slot), `diagnose` (shorter with monitoring), `swap_part` (spare: 0; contract:
next business day; order: seeded lead time × shortage factor), `rebuild` (size ÷ rate),
`restore_from_backup` (data ÷ restore throughput), `open_ticket` (dedicated host),
`remote_hands` (colocation, billed per 15-30 min).

**Who sets what.**
- **Engine constants:** AFR-by-age tables per class in two presets, "modern" (Backblaze 2025:
  about 1.3% flat, rising to about 4% after 8-10 years) and "harsh" (2007 studies: about 3%,
  roughly doubling after year 1); URE specs; RAM and server-other rates [HW-06][HW-07]; ASHRAE
  limits; the battery halving rule; the switch floor [HW-19].
- **Scenario / GM:** the site and its traits, the region's power profile [HW-10..13], the ISP
  class (best effort / next business day / 4 h), component ages at start, spares, contracts, a
  shortage flag, landlord events, and fixed or windowed disasters (theft, fire, flood, a storm
  season). A scripted "one disk failure between days 20 and 40" (P13 kind 2) overrides that
  component's background draw.
- **Player:** RAID level, spares, contracts, UPS and shutdown agent, AC, backup link, a second
  switch, off-site backups, hardware refresh (P15), moving to another site (§7).

**Game relevance:** this answers Q8 with "yes, for the office, colocation and shared-premises
sites". Hardware is where a small business first meets redundancy, MTTR and failure domains, and
moving away from it is the progression lesson. Cost per tick is O(1) per site. The draws happen
only at install, repair and environment change.

## Open points / not verified

- No primary source for PSU, office-switch or consumer-router failure rates, nor an annual
  theft/fire/flood frequency per small business. France's SAIDI rests on CEER 2016 data and one
  secondary 2024 figure (the CEER 7th report was too large to fetch). Prices for support
  contracts, UPS units, business lines and coworking add-ons (beyond Workbar) were not verified.
  The URE arithmetic is a spec bound, not an observed rate.

## Sources

| id | title | author/org | URL | accessed | what it supports |
|---|---|---|---|---|---|
| HW-01 | Backblaze Drive Stats for 2025 | Backblaze | https://www.backblaze.com/blog/backblaze-drive-stats-for-2025/ | 2026-12-07 | 2025 AFR 1.36%, 344,196 drives, lifetime 1.30%, 8 TB model at 10.29% |
| HW-02 | Are Hard Drives Getting Better? Let's Revisit the Bathtub Curve (2025) | Backblaze | https://www.backblaze.com/blog/are-hard-drives-getting-better-lets-revisit-the-bathtub-curve/ | 2026-12-07 | AFR by age: about 1.3% in year 1, peak 4.25% at 10 y 3 m; 2013 and 2021 peaks |
| HW-03 | Disk failures in the real world: What does an MTTF of 1,000,000 hours mean to you? (FAST '07) | B. Schroeder, G. Gibson | https://www.usenix.org/legacy/events/fast07/tech/schroeder/schroeder_html/index.html | 2026-12-07 | ARR 0.5-13.5% (typically about 3%), early wear-out, Weibull 0.7-0.8, second-failure underestimate, 0.72 autocorrelation |
| HW-04 | Failure Trends in a Large Disk Drive Population (FAST '07) | E. Pinheiro, W.-D. Weber, L. A. Barroso / Google | https://www.usenix.org/legacy/events/fast07/tech/full_papers/pinheiro/pinheiro_html/ | 2026-12-07 | 1.7% AFR in year 1, >8.6% at 3 years; temperature; SMART 39×, 36% without a signal |
| HW-05 | Flash Reliability in Production: The Expected and the Unexpected (FAST '16) | B. Schroeder, R. Lagisetty, A. Merchant | https://www.usenix.org/conference/fast16/technical-sessions/presentation/schroeder | 2026-12-07 | SSDs: 4-10% replaced in 4 years; >20% uncorrectable errors; 30-80% bad blocks |
| HW-06 | DRAM Errors in the Wild: A Large-Scale Field Study (SIGMETRICS '09) | B. Schroeder, E. Pinheiro, W.-D. Weber | https://www.cs.toronto.edu/~bianca/papers/sigmetrics09.pdf | 2026-12-07 | 1/3 of machines and 8% of DIMMs with correctable errors/year; uncorrectable 1.3%/machine; ageing after 10-18 months; chipkill 4-10× |
| HW-07 | Characterizing Cloud Computing Hardware Reliability (SoCC '10) | K. V. Vishwanath, N. Nagappan / Microsoft Research | https://www.microsoft.com/en-us/research/wp-content/uploads/2010/06/socc088-vishwanath.pdf | 2026-12-07 | server AFR about 8%; 78% disks; per-component rates; $100 + 10% repair cost |
| HW-08 | IronWolf 16TB data sheet (DS1904-22) | Seagate | https://www.seagate.com/content/dam/seagate/en/content-fragments/products/datasheets/ironwolf-12tb/ironwolf-16tb-DS1904-22-2404US-en_US.pdf | 2026-12-14 (sheet confirmed; first read 2026-12-07 via search summary) | nonrecoverable read errors 1 per 10^14 / 10^15 bits by model; ST4000VN008 at 180 MB/s sustained |
| HW-09 | Re-evaluating RAID-5 and RAID-6 for slower larger drives (2016) | Tony Pearson / IBM | https://community.ibm.com/community/user/storage/blogs/tony-pearson1/2016/09/09/re-evaluating-raid-5-and-raid-6-for-slower-larger-drives | 2026-12-07 (via search summary) | RAID 5 rebuild-failure risk 8-15× a second-disk failure; RAID 6 advised |
| HW-10 | U.S. electricity customers averaged 11 hours of outages in 2024 (Today in Energy) | US EIA | https://www.eia.gov/todayinenergy/detail.php?id=66744 | 2026-12-07 | 2024: 11 h, about 9 h from major events, about 2 h otherwise; SAIFI 1.5; 80% from major events |
| HW-11 | Table 11.3 Reliability metrics of the U.S. distribution system (2024 and 2023) | US EIA | https://www.eia.gov/electricity/annual/html/epa_11_03.html | 2026-12-07 (via search summary) | 2023 SAIDI 342 / 118.4 min, SAIFI 1.333 / 0.999 with and without major events |
| HW-12 | CEER Benchmarking Report 6.1 on the Continuity of Electricity and Gas Supply (C18-EQS-86-03, 2018) | CEER | https://ceer.eu/wp-content/uploads/2024/04/C18-EQS-86-03_Benchmarking_Report_6.1.pdf | 2026-12-07 | 2016 unplanned SAIDI without exceptional events: 9-290 min; FR 70.5, DE 23.6, GB 50.4, IT 143.7 |
| HW-13 | Synthèse CRAC Enedis 2024 (concession report annex) | Aix-Marseille-Provence Métropole | https://deliberations.ampmetropole.fr/documents/metropole/deliberations/2025/12/15/ANNEXE/139588_141147_Synthese%20CRAC%20ENEDIS%202024.pdf | 2026-12-07 (via search summary) | France national critère B 2024 = 82.8 min, all causes (secondary) |
| HW-14 | What is the expected life of my APC UPS battery? (FA158934) | Schneider Electric / APC | https://www.se.com/us/en/faqs/FA158934/ | 2026-12-07 | VRLA 3-5 years; +8 °C halves life; replace before about 5 years |
| HW-15 | APC Smart-UPS SMT1500C product listing (runtime) | B&H Photo (APC specs) | https://www.bhphotovideo.com/c/product/1371695-REG/apc_smt1500c_smart_ups_1500va_lcd_120v.html | 2026-12-07 (via search summary) | about 84 min at 200 W, 51 min at 300 W |
| HW-16 | ASHRAE TC 9.9 Thermal Guidelines (SVLG 2015 presentation) | ASHRAE (hosted by LBNL) | https://datacenters.lbl.gov/sites/default/files/ASHRAE%20Thermal%20Guidelines_%20SVLG%202015.pdf | 2026-12-07 (via search summary) | recommended 18-27 °C; A1 15-32 °C; A2 10-35 °C |
| HW-17 | Guide numérique des entreprises, édition 2026, fiche 23 | Arcep | https://www.arcep.fr/fileadmin/cru-1774267598/user_upload/demarches-et-services/entreprises/guide-numerique-entreprises-edition-2026/guide-numerique-des-entreprises_edition-2026_Fiche23.pdf | 2026-12-07 | best effort / GTI 10 business hours / GTR 4 h; 99.9% = 8 h 46; backup links, failover tests |
| HW-18 | Hartford: 10-Year Analysis Shows Shifts in Common, Expensive Small-Business Claims (2025-12-10) | Insurance Journal (The Hartford data) | https://www.insurancejournal.com/news/national/2025/12/10/850545.htm | 2026-12-07 | theft 20%, water 20%, fire 10% of claims; fire $80k average |
| HW-19 | Understanding Network Failures in Data Centers (SIGCOMM '11) | P. Gill, N. Jain, N. Nagappan | https://people.cs.umass.edu/~phillipa/papers/comm235-gill.pdf | 2026-12-07 | ToR about 5%, AggS about 10%, LB 1 in 5 per year; LB MTTR 3.7-4.5 min; hardware = most downtime; redundancy 40% effective |
| HW-20 | Troubleshoot Layer 2 Loops (Catalyst 9200) | Cisco | https://www.cisco.com/c/en/us/support/docs/switches/catalyst-9200-series-switches/221191-troubleshoot-layer-2-loops.html | 2026-12-07 (via search summary) | looped ARP/DHCP traffic loops infinitely; STP limits (unidirectional links) |
| HW-21 | RFC 6888 (BCP 127): Common Requirements for Carrier-Grade NATs | IETF | https://www.rfc-editor.org/rfc/rfc6888.html | 2026-12-07 | substantial limitations; REQ-9 mapping control (PCP); REQ-4 per-subscriber limits |
| HW-22 | The conundrum that is the modern use of NAT at a carrier-grade level (2024-01-08) | The Spamhaus Project | https://www.spamhaus.org/resource-hub/network-security/the-conundrum-that-is-the-modern-use-of-nat-at-a-carrier-grade-level/ | 2026-12-07 | shared IP listed for one abuser; innocent users affected; CGNAT pools as PBL candidates |
| HW-23 | Network Solutions (coworking IT bundles) | Workbar | https://www.workbar.com/office-space/network-solutions | 2026-12-07 | shared Wi-Fi by default; static IP, dedicated 100/250 Mbit/s and rack space at $499/$999 per month |
| HW-24 | Static IPs (support article) | Glide | https://my.glide.co.uk/support/article/static-ips | 2026-12-07 (via search summary) | CGNAT: no static public IP, no port forwarding |
| HW-25 | Automatic instance recovery (EC2 User Guide) | AWS | https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/ec2-instance-recover.html | 2026-12-07 (via search summary) | migration to new hardware on a failed system status check |
| HW-26 | Root Server Guide | Hetzner | https://docs.hetzner.com/robot/dedicated-server/getting-started/root-server-guide/ | 2026-12-07 (via search summary) | free replacement of faulty parts on a support request |
| HW-27 | PowerEdge T160 tower server (configurator) | Dell | https://www.dell.com/en-us/shop/dell-poweredge-servers/new-poweredge-t160-tower-server/spd/poweredge-t160/pe_t160_tm_vi_vp_sb | 2026-12-07 (via search summary) | ≈$2,310 configured with Basic NBD 12 months; ProSupport upgrades |
| HW-28 | SPECpower_ssj2008 result, Dell PowerEdge T160 (Xeon E-2488), 2024-04 | SPEC | https://www.spec.org/power_ssj2008/results/res2024q2/power_ssj2008-20240406-01395.html | 2026-12-07 (via search summary) | 23.3 W active idle, 51.5 W at 40% load |
| HW-29 | Electricity price statistics (data extracted Oct 2025) | Eurostat | https://ec.europa.eu/eurostat/statistics-explained/index.php/Electricity_price_statistics | 2026-12-07 (via search summary) | EU non-household €0.19/kWh, H1 2025 |
| HW-30 | Electricity explained: prices and factors affecting prices | US EIA | https://www.eia.gov/energyexplained/electricity/prices-and-factors-affecting-prices.php | 2026-12-07 (via search summary) | US commercial 13.41 ¢/kWh, 2025 |
| HW-31 | DiskStation DS224+ | Synology | https://www.synology.com/en-us/products/DS224%2B | 2026-12-07 (price via search summary) | 2-bay NAS ≈$300 list |
| HW-32 | IronWolf Pro 16TB data sheet (DS1914.12) | Seagate | https://www.seagate.com/www-content/datasheets/pdfs/ironwolf-pro-16tb-DS1914-12-2004US-en_CA.pdf | 2026-12-14 (spec D495) | 4 TB IronWolf Pro, 220 MB/s sustained |
| HW-33 | Samsung SSD 870 EVO data sheet, Rev 1.1 | Samsung Semiconductor | https://download.semiconductor.samsung.com/resources/data-sheet/Samsung_SSD_870_EVO_Data_Sheet_Rev1.1_230509_10129500053000.pdf | 2026-12-14 | 1 TB: 88,000 IOPS random write, 530 MB/s sequential write |
| HW-34 | Livebox fibre offers (entry tier) | Orange | https://boutique.orange.fr/internet-mobile/internet/offre/livebox-up-fibre | 2026-12-14 | 500 Mbit/s upload on the entry fibre tier |
| HW-35 | FTTH offer for professionals | OVHcloud | https://www.ovhcloud.com/fr/internet/fibre/ftth/ | 2026-12-14 | 800 Mbit/s upload |
| HW-36 | FTTO (dedicated fibre) offer | OVHcloud | https://www.ovhcloud.com/fr/internet/fibre/ftto/ | 2026-12-14 | 1,000 Mbit/s symmetrical |
| HW-37 | TL-SG108 data sheet | TP-Link | https://static.tp-link.com/2018/201805/20180529/TL-SG116%20V1TL-SG105(UN)V4%20TL-SG108(UN)V4Datasheet.pdf | 2026-12-14 | eight 10/100/1000 Mbit/s ports |
