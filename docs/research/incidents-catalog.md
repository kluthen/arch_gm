# Catalog of notable public outages and incidents

Research input for arch_gm: real incidents the game master can turn into fictional,
simplified events. Every entry below comes from the organisation's own postmortem
where one exists, otherwise from a regulator or reputable press. Details not in a
source are left out.

**Citation convention.** Each incident has an id `INC-nn`. The citation `[INC-nn]`
points to that incident's primary source. Extra sources for the same incident are
`[INC-nnb]`, `[INC-nnc]`. All of them are listed in the Sources table at the end.
Times are as the source gives them (UTC, PST/PDT or ET).

## Summary table

| id | date | organisation | category | duration (approx.) | protective pattern |
|---|---|---|---|---|---|
| INC-01 | 2011-04-21 | AWS (EBS, us-east-1) | cloud zone / retry storm | ~3 days | spare capacity, aggressive back-off, AZ-isolated control plane |
| INC-02 | 2017-02-28 | AWS (S3, us-east-1) | cloud region / operator error | 4 h 17 min | rate-limited ops tooling, minimum-capacity guard, cells |
| INC-03 | 2020-11-25 | AWS (Kinesis, us-east-1) | cloud region / capacity limit | ~17 h | cell architecture, tested operating envelope |
| INC-04 | 2021-12-07 | AWS (us-east-1 internal network) | cloud region / retry storm | ~7 h core, ~11 h tail | client back-off, multi-region status/control |
| INC-05 | 2025-10-19/20 | AWS (DynamoDB DNS, us-east-1) | cloud region / DNS automation | ~14.5 h | multi-region, guarded automation, velocity limits |
| INC-06 | 2019-06-02 | Google Cloud networking | network / automation | 3 h 19 min - 4 h 25 min | blast-radius limits on automation, fail-static |
| INC-07 | 2025-06-12 | Google Cloud (Service Control) | cloud global / bad deploy | ~3 h to ~7.5 h | feature flags, fail-open, randomized back-off |
| INC-08 | 2012-02-29 | Microsoft Azure | cloud global / time bug | ~34 h | date/time test coverage, gradual rollout even in emergencies |
| INC-09 | 2025-10-29 | Microsoft Azure Front Door | CDN/edge / config | ~8 h 24 min | staged config rollout with bake time, multi-CDN |
| INC-10 | 2019-07-02 | Cloudflare (WAF) | CDN/edge / config push | 27 min | staged rollout, safe regex engine, kill switch |
| INC-11 | 2021-06-08 | Fastly | CDN/edge / latent bug | ~49 min for 95% | multi-CDN, fast detection, canary |
| INC-12 | 2021-07-22 | Akamai (Edge DNS) | CDN/DNS / config | up to 1 h | config validation, rollback, multi-provider DNS |
| INC-13 | 2025-11-18 | Cloudflare (Bot Management) | CDN/edge / generated config | ~5 h 45 min | validate internal config like user input, kill switches |
| INC-14 | 2016-10-21 | Dyn (managed DNS) | DNS / DDoS | 2 waves, ~2 h + ~1 h | secondary DNS provider, DDoS scrubbing |
| INC-15 | 2021-10-04 | Facebook / Meta | DNS + BGP / bad command | ~5.5 h | out-of-band access, audit tool tests, staged restore |
| INC-16 | 2022-07-08 | Rogers (Canada) | network / config change | >26 h | route-limit overload protection, separate mgmt network |
| INC-17 | 2012-08-01 | Knight Capital | bad deploy | 45 min, $460M loss | deploy verification, kill switch, remove dead code |
| INC-18 | 2024-07-19 | CrowdStrike | bad content push | 78 min push; days to repair | staged/canary rollout, bounds checks, customer control |
| INC-19 | 2023-03-08 | Datadog | auto-update / multi-region | ~3 h web, ~2 days full | stagger updates across regions, pin base images |
| INC-20 | 2023-03-14 | Reddit | platform upgrade | 314 min | prod-like staging, tested restore, documented infra |
| INC-21 | 2017-01-31 | GitLab.com | data loss / backups | ~18 h, ~6 h data lost | tested restores, backup monitoring, PITR |
| INC-22 | 2021-03-10 | OVHcloud (Strasbourg) | site loss / fire | days-weeks | off-site backups, multi-site DR plan |
| INC-23 | 2022-04-05 | Atlassian | ops script / deletion | up to 14 days | soft delete, bulk restore drills |
| INC-24 | 2016-07 | Niantic (Pokemon GO) | capacity / launch | sustained launch overload | load testing, headroom, global LB, staged launch |
| INC-25 | 2021-01-04 | Slack | capacity / network | ~3.5-4 h | pre-scaling, monitoring independent of prod path |
| INC-26 | 2020-03-02 | Robinhood | capacity / thundering herd | 2 days of outages | load shedding, reduce interdependency, redundancy |
| INC-27 | 2016-03-22 | npm (left-pad) | dependency / supply chain | ~2.5 h | vendoring, lockfiles, private registry mirror |
| INC-28 | 2020-12-14 | Google (User ID Service) | dependency / identity | ~47-50 min | quota-change safety, graceful auth degradation |
| INC-29 | 2021-09-30 | Let's Encrypt (DST Root CA X3) | certificate / trust store | ongoing for old clients | client trust-store inventory, chain testing |
| INC-30 | 2020-02-03 | Microsoft Teams | certificate expiry | ~3 h | automated renewal, expiry alerting |
| INC-31 | 2017-01-01 | Cloudflare (RRDNS) | time / leap second | 6 h 45 min (0.2% DNS) | monotonic clocks, defensive arithmetic |
| INC-32 | 2021-10-28 | Roblox | metastable / control plane | 73 h | split critical clusters, monitoring off the failing path |
| INC-33 | 2018-10-21 | GitHub | DB failover / split-brain | 24 h 11 min | region-aware failover, consistency over availability |

---

## 1. Cloud region and zone outages

### INC-01 - AWS EBS re-mirroring storm (us-east-1)
- **When / who / blast radius:** 21 Apr 2011, from 00:47 PDT. Amazon Web Services. Control-plane access to the affected Availability Zone restored 23 Apr 18:15 PDT; last volumes recovered through 24 Apr. About 13% of EBS volumes in one AZ stuck; API failures spread to other AZs; peak 45% of single-AZ RDS instances with stuck I/O; 0.07% of volumes in the AZ unrecoverable [INC-01].
- **What happened:** A network upgrade was meant to move traffic off one router; the shift "was executed incorrectly" and pushed EBS traffic onto the low-capacity secondary network. Many storage nodes lost both networks and became isolated. When connectivity returned, every isolated node searched for free space to re-mirror its data at once, exhausting spare capacity: a "re-mirroring storm" [INC-01].
- **Root cause / trigger:** Trigger was the botched traffic shift. Root cause was a recovery mechanism (re-mirroring) with no capacity buffer and retry logic that "backed off too slowly", plus a node race condition under load [INC-01].
- **Contributing factors:** Long control-plane timeouts caused "thread starvation in the EBS control plane", so one AZ's trouble became a regional brownout; 2.5% of multi-AZ RDS instances failed to fail over due to a bug [INC-01].
- **Lesson:** Recovery traffic is load too: reserve headroom for re-replication, use aggressive exponential back-off, isolate the control plane per AZ, and shed load per AZ.
- **Game event sketch:** "Storage zone B is re-syncing." Disks in one zone hang; volume API calls slow down in *all* zones of the region. Protected by: multi-AZ database with automatic failover, and not depending on the regional control plane to recover (pre-provisioned capacity). Cost: double storage and a standby instance.

### INC-02 - AWS S3 removal command typo (us-east-1)
- **When / who / blast radius:** 28 Feb 2017, 09:37-13:54 PST (4 h 17 min). AWS. S3 in us-east-1 and every regional service built on it: S3 console, new EC2 launches, EBS snapshot restores, Lambda [INC-02].
- **What happened:** While debugging slow billing, an engineer ran a playbook command to remove a few servers; "one of the inputs to the command was entered incorrectly" and a much larger set was removed, including servers of the S3 index and placement subsystems. Both had to be fully restarted, which had not been done "in our larger regions for many years" and took far longer than expected [INC-02].
- **Root cause / trigger:** Operator input error; the tool "allowed too much capacity to be removed too quickly" with no minimum-capacity guard [INC-02].
- **Contributing factors:** Never-exercised cold restart; index not yet partitioned into cells; the Service Health Dashboard itself depended on S3, so status could not be updated until 11:37 [INC-02].
- **Lesson:** Guard rails on operational tools (rate limits, floor checks), regularly exercise cold starts, cellular architecture to bound blast radius, and host status pages outside the failing system.
- **Game event sketch:** "Object storage in region East unavailable for 4 hours." Uploads and image serving fail; anything that boots from object storage cannot scale. Protected by: cross-region replication of buckets plus a CDN cache with stale-serving; a status page on independent hosting. Cost: replication storage and egress.

### INC-03 - AWS Kinesis front-end thread limit (us-east-1)
- **When / who / blast radius:** 25 Nov 2020. Capacity added 02:44-03:47 PST, alarms 05:15, full recovery 22:23 PST. AWS Kinesis and dependents: Cognito, CloudWatch, Lambda, AutoScaling, EventBridge, ECS, EKS, and the Service Health Dashboard tooling [INC-03].
- **What happened:** A "relatively small addition of capacity" to the Kinesis front-end fleet pushed every server past the OS thread limit, because each front-end server keeps a thread per peer server. Servers built incomplete shard maps and could not route requests [INC-03].
- **Root cause / trigger:** O(N) threads per server in a growing fleet hit a hard OS limit; trigger was a routine scale-up [INC-03].
- **Contributing factors:** Cognito had a latent bug that blocked on Kinesis buffers, so authentication failed; CloudWatch metrics were lost, which hurt Lambda and autoscaling; the dashboard posting tool used Cognito [INC-03].
- **Lesson:** Stay inside a tested operating envelope ("cellularization"); beware all-to-all designs; dependents must tolerate an upstream failure (async buffers must not block the request path).
- **Game event sketch:** "Scaling up the event bus made it fall over." Player sees event ingestion fail right after a scale-out, then login (which logs to the bus) fails too. Protected by: async, non-blocking logging/telemetry paths and cell-partitioned queues. Cost: more, smaller clusters to operate.

### INC-04 - AWS us-east-1 internal network congestion
- **When / who / blast radius:** 7 Dec 2021, 07:30-14:22 PST for the network; EventBridge latency until 18:40 PST. AWS. Control planes (EC2, ELB, Route 53 APIs, Console), STS, CloudWatch, API Gateway, Fargate/ECS/EKS, Connect; S3/DynamoDB via VPC endpoints [INC-04].
- **What happened:** An automated scaling activity in the main network made many clients in AWS's internal network behave unexpectedly; the connection surge overwhelmed devices between the internal and main networks. Running EC2 instances were largely fine; APIs and management were not [INC-04].
- **Root cause / trigger:** "a latent issue prevented these clients from adequately backing off"; retries sustained the congestion [INC-04].
- **Contributing factors:** Monitoring was degraded by the same congestion, deployment systems were impaired, the status dashboard failover was impaired and support case creation failed [INC-04].
- **Lesson:** Retry amplification; data plane vs control plane separation (static stability: don't need the control plane to keep running); keep observability and comms out of the failing blast radius.
- **Game event sketch:** "Region East: existing servers fine, but you cannot deploy, scale or change DNS for 7 hours." Player's autoscaling and deploys fail. Protected by: static stability (pre-provisioned headroom), warm standby in a second region with DNS failover pre-configured. Cost: idle capacity.

### INC-05 - AWS DynamoDB DNS race condition (us-east-1)
- **When / who / blast radius:** 19 Oct 2025 23:48 PDT to 20 Oct 14:20 PDT (~14.5 h). AWS. DynamoDB, then EC2 launches, NLB, Lambda, SQS/Kinesis processing, ECS/EKS/Fargate, Connect, STS, IAM sign-in, Redshift, Support Center [INC-05].
- **What happened:** DynamoDB's DNS automation (a Planner and several independent Enactors) raced: a delayed Enactor applied a stale plan over a newer one, and clean-up then deleted that plan, removing "all IP addresses for the regional endpoint". The empty record blocked further automated updates; operators had to fix it by hand [INC-05].
- **Root cause / trigger:** "a latent defect within the service's automated DNS management system" (race condition) [INC-05].
- **Contributing factors:** EC2's droplet manager depended on DynamoDB, lost its leases and fell into "congestive collapse" on recovery; NLB health checks flapped on instances whose network state had not propagated, removing healthy capacity [INC-05].
- **Lesson:** Hidden dependency chains on one regional service; metastable recovery (the backlog keeps the system down after the trigger is gone); velocity limits on automated capacity removal; throttle recovery work.
- **Game event sketch:** "The managed key-value store's hostname stops resolving." Every service that reads sessions or config from it fails; after the fix, the compute layer stays degraded for hours while it catches up. Protected by: multi-region active-passive with data replicated, local caches with stale reads, health checks that cannot remove more than N% of capacity. Cost: replication and design effort.

### INC-06 - Google Cloud network control plane descheduled
- **When / who / blast radius:** 2 Jun 2019, from 11:45 US/Pacific; 3 h 19 min to 4 h 25 min depending on region. Google. Several US regions plus northamerica-northeast1 and southamerica-east1; up to 33% packet loss in us-east1; Cloud Storage errors up to 96.2% in us-west2; YouTube also hit [INC-06].
- **What happened:** "Two normally-benign misconfigurations, and a specific software bug" let datacenter maintenance automation deschedule network control-plane jobs in several locations at once. The network kept forwarding on its last state for a while, then capacity collapsed into congestion [INC-06].
- **Root cause / trigger:** Automation bug "allowing it to deschedule multiple independent software clusters at once" [INC-06].
- **Contributing factors:** Debugging tools competed for the congested network; control-plane configuration was lost and had to be rebuilt [INC-06].
- **Lesson:** Automation needs blast-radius limits (never act on multiple failure domains at once); fail-static behaviour buys time; persist control-plane config; out-of-band tooling.
- **Game event sketch:** "Network issues in the Americas: heavy packet loss for 4 hours." Latency and timeouts in some regions only. Protected by: deployment in a region on another continent with geo-DNS failover, timeouts and retries with jitter. Cost: cross-region data sync and latency for moved users.

### INC-07 - Google Cloud Service Control null pointer (global)
- **When / who / blast radius:** 12 Jun 2025, from ~10:49 US/Pacific; mostly mitigated in ~3 h, us-central1 last, status page closed 18:18. Google Cloud and Workspace. Dozens of products in nearly every region returned 503s on API calls [INC-07].
- **What happened:** A policy change with blank fields was written to Spanner tables used by Service Control (the API admission/policy checker) and replicated globally within seconds. Code added on 29 May dereferenced the blank field and crashed; every region crash-looped [INC-07].
- **Root cause / trigger:** The change "did not have appropriate error handling nor was it feature flag protected"; the path was not exercised during the binary's regional rollout because only a policy change triggered it [INC-07].
- **Contributing factors:** Globally replicated metadata bypassed regional staging; restarting tasks without exponential back-off created a "herd effect" on Spanner in us-central1, extending recovery there by up to ~2 h 40 min [INC-07].
- **Lesson:** Code rollout is staged but data/config rollout must be too; feature flags default-off; fail open for non-critical checks; randomized exponential back-off on restart.
- **Game event sketch:** "Your cloud provider's API gateway rejects every request worldwide for 3 hours." Running VMs keep serving; anything calling provider APIs (storage via API, managed queues, IAM) fails. Protected by: data plane that doesn't call provider APIs on the hot path, cached credentials, a second provider for critical paths. Cost: complexity and lock-in avoidance work.

### INC-08 - Microsoft Azure leap-day certificate bug
- **When / who / blast radius:** 29 Feb 2012, from 16:00 PST on 28 Feb (00:00 UTC) to 02:15 PST 1 Mar (~34 h). Microsoft Windows Azure. Compute VM starts across clusters; later a network outage in seven clusters, including Access Control Service and Service Bus [INC-08].
- **What happened:** The guest agent created a certificate valid until "current date + 1 year" = 29 Feb 2013, an invalid date, so creation failed and the agent exited. Hosts treated three failed VM starts as a hardware fault and marked servers for human investigation; "service healing" moved VMs to healthy servers, where they failed again, cascading [INC-08].
- **Root cause / trigger:** Date arithmetic bug triggered by the calendar [INC-08].
- **Contributing factors:** Long 25-minute timeouts hid the fault; during the fix, engineers "blast" pushed an older host agent to all servers at once, with a networking plugin "incompatible" with it, causing a second outage [INC-08].
- **Lesson:** Time and calendar edge cases need tests; automated remediation can spread a software fault (healing = propagation); emergency fixes still need a canary.
- **Game event sketch:** "Calendar rollover: no new servers can boot." Existing servers keep working; autoscaling and crash recovery fail, and the auto-healer keeps marking hosts bad. Protected by: over-provisioned steady-state capacity, a circuit breaker on auto-remediation. Cost: idle headroom.

### INC-09 - Azure Front Door global configuration crash
- **When / who / blast radius:** 29 Oct 2025, ~15:41 UTC to 00:05 UTC 30 Oct (~8 h 24 min). Microsoft. Azure Front Door and Azure CDN globally: timeouts and DNS failures for many Azure and Microsoft 365 services and the Azure Portal [INC-09].
- **What happened:** Valid customer config changes made across two control-plane builds produced incompatible metadata, which "exposed a latent bug in the data plane". Edge sites crashed asynchronously, so the change passed health checks and was saved into the last-known-good (LKG) snapshot [INC-09].
- **Root cause / trigger:** Data-plane defect plus "a gap in our pre-production validation" for mixed control-plane versions [INC-09].
- **Contributing factors:** Because LKG was poisoned, "we chose not to revert to it"; operators cleaned the LKG by hand, blocked all customer config propagation, and reloaded every customer configuration at every edge site in phases [INC-09].
- **Lesson:** Bake time between stages; health checks must wait for asynchronous failures; keep several LKG generations; version-compatibility testing; critical first-party services moved to active-active with fail-away.
- **Game event sketch:** "Your CDN/front door times out globally for 8 hours." Protected by: a second CDN or a DNS-level bypass to origin (origin must be able to take the load). Cost: second CDN contract and origin capacity.

## 2. CDN and edge

### INC-10 - Cloudflare WAF regex (global)
- **When / who / blast radius:** 2 Jul 2019, rule pushed 13:42 UTC; WAF globally terminated 14:07; "went down for 27 minutes". Cloudflare. 502 errors on proxied sites worldwide, ~80% traffic loss; dashboard and API down too [INC-10].
- **What happened:** A new WAF managed rule meant for simulate mode contained a regular expression that "backtracked enormously", driving every HTTP-serving CPU core to ~100% [INC-10].
- **Root cause / trigger:** Catastrophic regex backtracking in PCRE, shipped by a config push [INC-10].
- **Contributing factors:** A CPU-protection check had been removed in a refactor; no CPU test in the suite; "The SOP for a rule change specifically allows it to be pushed globally" via a seconds-fast KV store; rollback needed two full builds; internal tools sat behind the same edge; expired SRE credentials [INC-10].
- **Lesson:** Config is code: staged rollout, performance tests, engines with run-time guarantees, global kill switch, management plane off the data plane.
- **Game event sketch:** "Security rules update makes the edge return 502 for 30 minutes." Protected by: a kill switch for the WAF layer (fail-open toggle) and staged rule rollout. Cost: brief exposure without WAF.

### INC-11 - Fastly global outage
- **When / who / blast radius:** 8 Jun 2021, onset 09:47 UTC, detected 09:48; 95% of network normal within 49 min; mitigated 12:35. Fastly. "85% of our network" returned errors [INC-11].
- **What happened:** A software deployment begun 12 May contained an "undiscovered software bug". On 8 Jun a customer pushed a valid configuration that met the specific trigger conditions [INC-11].
- **Root cause / trigger:** Latent bug from a 4-week-old deploy, triggered by a valid customer config [INC-11].
- **Contributing factors:** Config propagates globally; QA did not cover the trigger condition [INC-11].
- **Lesson:** A shared multi-tenant edge means another tenant's valid change can take you down; fast detection helped (1 min). Customer-side: multi-CDN with health-based steering.
- **Game event sketch:** "Your CDN returns errors everywhere for about an hour." Protected by: multi-CDN with DNS steering, or a tested origin-direct fallback. Cost: duplicate CDN config and cache-miss load on origin during failover.

### INC-12 - Akamai Edge DNS configuration bug
- **When / who / blast radius:** 22 Jul 2021, 15:45 UTC; "The disruption lasted up to an hour". Akamai. The DNS component of the Secure Edge CDN; reduced availability for many customer sites [INC-12].
- **What happened:** "a software configuration update triggered a bug" in the DNS system; Akamai rolled the update back and services resumed [INC-12].
- **Root cause / trigger:** Config update hitting a latent bug; explicitly "not a cyberattack" [INC-12].
- **Contributing factors:** Not detailed in the official summary beyond a review of the update process [INC-12].
- **Lesson:** Config validation and fast rollback; customers concentrated on one DNS/CDN provider share its fate.
- **Game event sketch:** "Hostnames of the edge provider stop resolving for 1 hour." Protected by: secondary authoritative DNS from another provider, moderate TTLs. Cost: two DNS providers kept in sync.

### INC-13 - Cloudflare Bot Management feature file
- **When / who / blast radius:** 18 Nov 2025, impact from ~11:20 UTC, main impact resolved 14:30, all normal 17:06 (~5 h 45 min). Cloudflare. Core CDN and security returned 5xx; Turnstile, dashboard login, Workers KV, Access affected; "Cloudflare's worst outage since 2019" [INC-13].
- **What happened:** A ClickHouse permissions change made a query return duplicate rows, doubling a machine-generated "feature file" pushed every five minutes to the whole network. The file exceeded the proxy's 200-feature limit, and the code panicked (`unwrap()` on an error). Because only updated DB nodes produced bad files, the network flapped between good and bad, which first looked like an attack [INC-13].
- **Root cause / trigger:** Unvalidated internally generated config plus a hard limit handled by crashing [INC-13].
- **Contributing factors:** Global propagation without the safeguards used for customer input; the independently hosted status page went down by coincidence; retry backlog overwhelmed the dashboard after recovery [INC-13].
- **Lesson:** Validate your own generated config like user input; degrade (keep last good file) instead of crash; feature kill switches; flapping symptoms mislead diagnosis.
- **Game event sketch:** "Edge returns 5xx in waves every few minutes, then solid." Protected by: a bot-filter layer that fails open, multi-CDN. Cost: temporary bot exposure.

## 3. DNS, BGP and network

### INC-14 - Dyn DDoS (Mirai botnet)
- **When / who / blast radius:** 21 Oct 2016. Dyn managed DNS. Wave 1 ~07:00-09:00 ET (East Coast users), wave 2 just before noon ET, more global, mitigated in just over an hour; a third wave was mitigated without impact. Many major sites using Dyn were unreachable for some users [INC-14].
- **What happened:** A "sophisticated, highly distributed attack involving 10s of millions of IP addresses" hit Dyn's DNS infrastructure; with Flashpoint and Akamai, Dyn confirmed part of the traffic came from "devices infected by the Mirai botnet" [INC-14].
- **Root cause / trigger:** Volumetric DDoS from compromised IoT devices [INC-14].
- **Contributing factors:** Customers relying on a single authoritative DNS provider had no fallback (lesson inferred, not stated by Dyn).
- **Lesson:** DNS is a single point of failure unless you run two authoritative providers; DDoS protection; TTL choice trades agility against resolver caching during an outage.
- **Game event sketch:** "Your DNS provider is under attack: your domain resolves for some users only, twice today." Protected by: secondary DNS provider. Cost: sync tooling, second bill.

### INC-15 - Facebook backbone and BGP withdrawal
- **When / who / blast radius:** 4 Oct 2021, ~15:40-21:28 UTC (DNS unavailable ~5.5 h) [INC-15b]. Facebook/Meta. Meta's public services and internal tools worldwide [INC-15].
- **What happened:** A maintenance command meant "to assess the availability of global backbone capacity" disconnected all backbone links. "a bug in that audit tool prevented it from properly stopping the command". DNS servers, unable to reach data centers, declared themselves unhealthy and withdrew their BGP routes, so the domains vanished from the Internet [INC-15].
- **Root cause / trigger:** Bad command + broken audit safeguard [INC-15].
- **Contributing factors:** Remote access and internal tools depended on the same network and DNS; engineers had to go on site, slowed by physical security; recovery had to be staged to avoid power and load spikes [INC-15]. Public resolvers saw ~30x more queries from retries [INC-15b].
- **Lesson:** Out-of-band management network; test the safety tooling itself; health-check logic that withdraws routes can turn a partial failure into a total one; practise "storm" drills for staged restoration.
- **Game event sketch:** "A network change makes your whole company disappear from DNS, including your admin tools." Protected by: out-of-band access (separate network/VPN), runbooks stored outside prod. Cost: second network, drill time.

### INC-16 - Rogers nationwide outage (Canada)
- **When / who / blast radius:** 8 Jul 2022; services began to return after more than 26 h. Rogers Communications. Over 12 million wireless and wireline customers, including 9-1-1 calling and some card-payment networks [INC-16b].
- **What happened:** During phase 6 of 7 of a core network upgrade, staff removed an access-control-list policy filter on distribution routers; a flood of routing information hit the core routers, which crashed within minutes [INC-16b].
- **Root cause / trigger:** Configuration error on distribution routers; "the absence of overload protection on the core network routers" [INC-16b].
- **Contributing factors:** Change risk downgraded from high to low after earlier phases succeeded; management network ran on the same IP core; ~14 h to find root cause; staff relied on Rogers' own phones [INC-16b].
- **Lesson:** Overload protection (max-prefix limits); never relax change control because earlier steps went well; separate management network; diverse comms for responders.
- **Game event sketch:** "Your connectivity provider is down nationwide for a day; your on-call can't be paged." Protected by: dual ISP / multi-homing, paging through a second channel. Cost: second circuit.

## 4. Bad deploys and config pushes

### INC-17 - Knight Capital SMARS deploy
- **When / who / blast radius:** 1 Aug 2012, ~45 minutes after market open. Knight Capital. Over 4 million executions in 154 stocks, more than 397 million shares; loss of over $460 million [INC-17].
- **What happened:** New code reused a flag that formerly activated "Power Peg", dead code unused since 2003. A technician "did not copy the new code to one of the eight SMARS computer servers". On that server the flag woke Power Peg, which sent child orders endlessly [INC-17].
- **Root cause / trigger:** Partial deployment + repurposed flag + dead code; "Knight had no written procedures that required such a review" [INC-17].
- **Contributing factors:** 97 automated error emails before open were not treated as alerts; no procedure to halt the system; while firefighting, Knight "uninstalled the new RLP code from the seven servers", which made all eight run Power Peg [INC-17].
- **Lesson:** Automated, verified deployments (fleet consistency check); never reuse flags; delete dead code; kill switch and output-rate limits; rollback must be rehearsed.
- **Game event sketch:** "One of eight servers runs an old build after deploy." 1/8 of requests misbehave (e.g. double-charges). Protected by: immutable artifacts with version health-check, canary with automatic rollback, business-level circuit breaker. Cost: CD pipeline work.

### INC-18 - CrowdStrike Channel File 291
- **When / who / blast radius:** 19 Jul 2024, update released 04:09 UTC, reverted 05:27 UTC [INC-18b]. CrowdStrike. Windows hosts on sensor 7.11+ online in that window crashed; Microsoft estimated "8.5 million Windows devices, or less than one percent of all Windows machines" [INC-18c]. Many needed manual repair.
- **What happened:** A new template type defined 21 input fields but the sensor supplied 20. Tests and earlier instances used wildcards for the 21st field. On 19 Jul a content update used a non-wildcard criterion on field 21, causing an out-of-bounds read and a kernel crash at boot [INC-18].
- **Root cause / trigger:** Parameter count mismatch, missing runtime bounds check, a Content Validator logic error; trigger was a rapid-response content push [INC-18].
- **Contributing factors:** Content updates went to all sensors at once, without staged deployment [INC-18].
- **Lesson:** Content/config pushes need canaries and staged rollout like code; give customers control of update rings; kernel-level code must validate input; boot-loop recovery is manual and slow.
- **Game event sketch:** "A vendor agent update bricks every server on reboot." Protected by: staggered update rings, keeping part of the fleet on N-1, immutable rebuild from images. Cost: slower security updates.

### INC-19 - Datadog systemd auto-update
- **When / who / blast radius:** 8 Mar 2023 from 06:03 UTC. Datadog. US1, EU1, US3, US4, US5; web access restored 09:13 UTC; all services operational 9 Mar 08:58 UTC; backfill complete 10 Mar [INC-19].
- **What happened:** A systemd security update was applied automatically to many VMs via a legacy update channel; restarting systemd-networkd removed routes managed by Cilium, taking nodes offline. The OS default update window (06:00-07:00 UTC) hit all regions at once [INC-19].
- **Root cause / trigger:** Unmanaged automatic OS update + networking interaction [INC-19].
- **Contributing factors:** Regions were independent but "we failed to imagine how they could remain indirectly related"; replacing tens of thousands of nodes hit cloud rate limits; quorum stores were slow to restore [INC-19].
- **Lesson:** Hidden common-mode failures across "independent" regions; stagger updates by region; pin images; prioritise live data over history in degraded mode.
- **Game event sketch:** "Overnight OS patch breaks networking in all your regions at the same hour." Protected by: patch windows staggered per region, immutable images rolled out by your pipeline. Cost: patch lag.

### INC-20 - Reddit Pi-Day Kubernetes upgrade
- **When / who / blast radius:** 14 Mar 2023, "down for 314 minutes" [INC-20b]. Reddit. Whole site.
- **What happened:** Upgrading a large legacy cluster from Kubernetes 1.23 to 1.24 broke cluster networking: route-reflector configuration selected nodes by the old `master` label, which 1.24 removed. The team chose to restore the cluster from backup, a procedure never run on production [INC-20b][INC-20c].
- **Root cause / trigger:** Renamed label plus undocumented, hand-crafted config; Reddit named the deeper cause "Inconsistency" between clusters [INC-20b].
- **Contributing factors:** No supported Kubernetes downgrade; outdated restore runbook [INC-20c].
- **Lesson:** Staging that matches production; upgrade by blue/green clusters instead of in place; test restores; document infrastructure.
- **Game event sketch:** "Platform upgrade breaks networking; no rollback path." Protected by: blue/green cluster migration with traffic shifting. Cost: running two clusters during migration.

## 5. Data loss and backups

### INC-21 - GitLab.com database deletion
- **When / who / blast radius:** 31 Jan 2017; GitLab.com down ~18 h. GitLab. Roughly 5,000 projects, 5,000 comments and 700 user accounts lost (about 6 hours of database data); Git repos unaffected [INC-21].
- **What happened:** Spam load caused replication lag; while rebuilding the secondary, an engineer wiped the data directory on the primary (~300 GB). Every backup method then turned out to be broken [INC-21].
- **Root cause / trigger:** Human error on the wrong host during a stressful manual procedure [INC-21].
- **Contributing factors:** `pg_dump` 9.2 ran against PostgreSQL 9.6 and "failed silently"; failure emails were rejected (DMARC); disk snapshots not enabled; S3 bucket empty; only a 6-hour-old staging LVM snapshot existed, on slow disks (18 h copy) [INC-21].
- **Lesson:** A backup is only real if restores are tested; monitor backup success; point-in-time recovery; make the host obvious in prompts; assign an owner for data durability.
- **Game event sketch:** "Primary database wiped. Restore." Player discovers which backups exist and how old they are. Protected by: PITR with tested restore drills, delayed replica. Cost: storage and drill time; the RPO/RTO are what the player bought.

### INC-22 - OVHcloud Strasbourg fire
- **When / who / blast radius:** 10 Mar 2021. OVHcloud. SBG2 destroyed; SBG1 partly damaged; SBG1-4 campus offline, restarts planned over the following days [INC-22]. Affected customers included French government sites [INC-22b].
- **What happened:** Fire in the SBG2 building; firefighter thermal images showed "two UPS units ablaze" [INC-22]. A fire-service report describes an "electrical inverter fire"; the building "had no automatic fire extinguisher system nor an electrical cutoff mechanism" [INC-22b].
- **Root cause / trigger:** Electrical fire; no official final cause published [INC-22b].
- **Contributing factors:** Many customers had no backups; some paid-for backups were in the same building as production, and a court ordered OVH to pay damages to two customers [INC-22c].
- **Lesson:** Backups must be in a separate failure domain (other site/region); a DR plan is useless if never activated; know what your provider's "backup" product actually does.
- **Game event sketch:** "Datacenter fire: zone A is gone, permanently." Protected by: off-site backups or cross-region replica plus a rehearsed DR runbook. Cost: replication, second region.

### INC-23 - Atlassian site deletion
- **When / who / blast radius:** 5 Apr 2022 from 07:38 UTC; first restores 8 Apr, last 18 Apr (up to 14 days). Atlassian. 775 customers, 883 sites; "no customer lost more than five minutes of data" [INC-23].
- **What happened:** A script to delete a deprecated app was run with site IDs instead of app IDs; the API accepted both, so whole customer sites were deleted [INC-23].
- **Root cause / trigger:** Ambiguous identifiers in a destructive bulk API without safeguards [INC-23].
- **Contributing factors:** Restore was built for single sites, not bulk; about 70 manual sequential steps at first; Atlassian lacked key customer contacts outside the deleted sites (a stated remediation) [INC-23].
- **Lesson:** Soft delete everywhere; typed IDs and dry-run for destructive operations; drill bulk restores; RPO was good but RTO was terrible.
- **Game event sketch:** "A cleanup job deleted 10% of tenants." Protected by: soft delete with grace period, automated bulk restore. Cost: storage for tombstoned data.

## 6. Capacity and traffic

### INC-24 - Pokemon GO launch
- **When / who / blast radius:** July 2016 launch (Australia/New Zealand, then the US the next day; the source gives no exact date). Niantic on Google Cloud. Traffic reached "50X the initial target, ten times the worst-case estimate" [INC-24].
- **What happened:** Load went "well past Niantic's expectations" within 15 minutes of the first launch. Google engineers provisioned tens of thousands of cores, upgraded the Kubernetes cluster with over a thousand nodes, and moved to the global HTTP(S) load balancer; the later Japan launch went "without incident" [INC-24].
- **Root cause / trigger:** Demand far beyond worst-case planning [INC-24].
- **Contributing factors:** Not a postmortem; the source is a vendor success story, so failure details are thin.
- **Lesson:** Capacity planning with large safety factors; staged geographic launch; horizontal scaling; global load balancing; load shedding/queueing for logins.
- **Game event sketch:** "Your launch went viral: 50x expected traffic." Protected by: autoscaling with high max limits, a waiting room/queue, staged rollout by region. Cost: cloud bill and pre-launch load testing.

### INC-25 - Slack, first workday of 2021
- **When / who / blast radius:** 4 Jan 2021, from ~07:00 PST; degraded by ~09:15; normal by 10:40 PST. Slack. Most users unable to use Slack [INC-25].
- **What happened:** Traffic jumped from the quietest time of the year to a peak with cold client caches; AWS Transit Gateways linking Slack's VPCs "did not scale fast enough" and dropped packets. Autoscaling tried to add ~1,200 servers, but the provisioning service was itself degraded and hit file-descriptor and quota limits [INC-25].
- **Root cause / trigger:** Managed network component under-scaled for a sudden burst [INC-25].
- **Contributing factors:** Dashboards and alerting depended on the same TGWs; downscaling removed instances engineers were debugging on [INC-25].
- **Lesson:** Pre-warm/pre-scale before known peaks; load-test the scaling machinery itself; monitoring must not share the failing path.
- **Game event sketch:** "Monday after holidays: traffic triples in 10 minutes." Protected by: scheduled pre-scaling, warm pool. Cost: paying for idle servers on the morning.

### INC-26 - Robinhood market-volatility outage
- **When / who / blast radius:** 2-3 Mar 2020. Robinhood. Platform outages during record trading volume and sign-ups; the founders refer to outages over "the last two days" [INC-26].
- **What happened:** Infrastructure "struggled with unprecedented load", leading to a "thundering herd" effect that triggered a failure of the DNS system [INC-26].
- **Root cause / trigger:** Record trading volume and sign-ups during extreme volatility [INC-26].
- **Contributing factors:** Interdependencies in the infrastructure (the founders committed to reducing them) [INC-26].
- **Lesson:** Load shedding and admission control; jittered retries; caching DNS locally; decouple critical paths.
- **Game event sketch:** "Market event: every user logs in at once at 9:30." Protected by: rate limits per client, request queueing, local DNS cache. Cost: some users get "try again later".

## 7. Dependencies and third parties

### INC-27 - npm left-pad unpublish
- **When / who / blast radius:** 22 Mar 2016, failures from shortly after 14:30 Pacific; npm restored the package by 16:55; about 2.5 h. npm. "many thousands of projects", "hundreds of failures per minute" [INC-27].
- **What happened:** After a name dispute, an author unpublished 273 packages including `left-pad`, a tiny module deep in many dependency trees (e.g. via babel); builds everywhere failed to install it [INC-27].
- **Root cause / trigger:** Registry allowed abrupt unpublishing of depended-on packages [INC-27].
- **Contributing factors:** Dependency chains requested the exact version 0.0.3, so a quickly published replacement did not help until npm restored the original [INC-27].
- **Lesson:** Supply-chain resilience: lockfiles, a private mirror or vendored dependencies, build caches.
- **Game event sketch:** "A tiny library vanished from the package registry: no deploy is possible." Production keeps running but you cannot ship a fix. Protected by: artifact mirror / vendored deps. Cost: running a registry proxy.

### INC-28 - Google User ID Service quota
- **When / who / blast radius:** 14 Dec 2020, ~03:46-04:33 PT (47-50 min). Google. 5xx "on virtually all authenticated traffic": Gmail, Workspace, Cloud Console logins, BigQuery streaming, part of Cloud Storage [INC-28].
- **What happened:** A quota-system migration in October wrongly reported the identity service's usage as 0. After a grace period ended, automation cut its quota; the Paxos leader could not write, reads went stale, and authentication failed [INC-28].
- **Root cause / trigger:** Wrong usage data fed to automated quota enforcement [INC-28].
- **Contributing factors:** Grace period delayed the effect weeks past the change; support tools were also down [INC-28].
- **Lesson:** A central identity provider is a shared single point of failure; automation should refuse drastic reductions; delayed effects hide causal links.
- **Game event sketch:** "Your SSO/identity provider fails for 45 minutes." Logged-in users keep working if sessions are validated locally; new logins fail. Protected by: long-lived signed sessions, cached tokens. Cost: slower revocation.

### INC-29 - Let's Encrypt DST Root CA X3 expiry
- **When / who / blast radius:** 30 Sep 2021. Let's Encrypt / ISRG. Old clients that never received ISRG Root X1 (e.g. old devices "that don't get software updates") and OpenSSL 1.0.x clients [INC-29].
- **What happened:** The cross-signing root expired; clients that only trusted the old root started rejecting valid certificates; OpenSSL 1.0.x could fail even when it trusted the new root because of a chain-building quirk [INC-29].
- **Root cause / trigger:** Planned, announced root expiry; client trust stores out of date [INC-29].
- **Contributing factors:** Long tails of unpatched clients, IoT and API consumers [INC-29].
- **Lesson:** Inventory client trust stores; test against old clients; API/IoT operators must check their consumers, not only their servers.
- **Game event sketch:** "A root certificate expired: 5% of clients (old mobile app, partner integration) fail TLS." Protected by: client compatibility matrix and updatable trust stores. Cost: maintenance of old client versions.

## 8. Certificates and time

### INC-30 - Microsoft Teams expired certificate
- **When / who / blast radius:** 3 Feb 2020, about three hours. Microsoft. Teams users unable to use the service [INC-30][INC-30b].
- **What happened:** "an authentication certificate has expired causing, users to have issues using the service"; Microsoft deployed a new certificate [INC-30].
- **Root cause / trigger:** Certificate not renewed in time [INC-30].
- **Contributing factors:** Not detailed publicly.
- **Lesson:** Automated renewal, expiry monitoring with long lead time, certificate inventory.
- **Game event sketch:** "The internal auth certificate expired at 08:00." Protected by: automated renewal (ACME) and expiry alerts. Cost: small; the event punishes skipping it.

### INC-31 - Cloudflare DNS and the 2016 leap second
- **When / who / blast radius:** 1 Jan 2017, 00:00-06:45 UTC. Cloudflare. At peak ~0.2% of DNS queries failed, only for customers with CNAME records [INC-31].
- **What happened:** The leap second made wall-clock time go backwards; RRDNS computed a negative round-trip time, the smoothed average went negative, and `rand.Int63n()` panicked on it [INC-31].
- **Root cause / trigger:** Assumption that "time cannot go backwards" using a non-monotonic clock [INC-31].
- **Contributing factors:** Go had no monotonic clock API at the time [INC-31].
- **Lesson:** Use monotonic clocks for durations; guard against negative intervals; test clock jumps (leap seconds, NTP steps).
- **Game event sketch:** "Leap second at midnight: a small fraction of DNS/lookup requests fail." Protected by: code reviewed for time handling, leap-second smearing NTP. Cost: engineering time.

## 9. Metastable failures and retry storms

### INC-32 - Roblox 73-hour Consul outage
- **When / who / blast radius:** 28 Oct 2021 13:37 PST to 31 Oct 16:45 PST (73 h). Roblox. Entire platform [INC-32].
- **What happened:** Consul (service discovery, also used by Nomad and Vault) degraded under very high load after the streaming feature was enabled, and its BoltDB storage hit a "pathological performance issue" in freelist maintenance [INC-32].
- **Root cause / trigger:** Two independent defects in a central control plane under extreme load [INC-32].
- **Contributing factors:** "Running all Roblox backend services on one Consul cluster"; monitoring "relied on affected systems, such as Consul"; caches had to be redeployed cold [INC-32].
- **Lesson:** A single control-plane cluster is a SPOF; monitoring must not depend on what it monitors; cold-start and staged traffic return (players admitted in ~10% steps); cell/multi-site architecture.
- **Game event sketch:** "Service discovery cluster stalls; services cannot find each other; dashboards go dark." Protected by: per-domain discovery clusters, static fallback endpoints, independent monitoring. Cost: more clusters.

## 10. Database failover and partitions

### INC-33 - GitHub cross-coast failover and split-brain
- **When / who / blast radius:** 21 Oct 2018 22:52 UTC, 24 h 11 min of degraded service. GitHub. Stale data shown to users, webhooks and Pages builds paused; over five million queued hook events [INC-33].
- **What happened:** Maintenance on optical equipment cut the US East hub from the primary East datacenter for 43 seconds. Orchestrator promoted West Coast database primaries; the app then wrote to them, so both sides held writes the other lacked [INC-33].
- **Root cause / trigger:** Automated failover across regions during a short partition [INC-33].
- **Contributing factors:** Failing back would have put cross-country latency on most queries; restores from backup took hours; ~200,000 webhook payloads exceeded a TTL and were dropped [INC-33].
- **Lesson:** Failover policy must respect topology (no cross-region promotion on short blips); choose consistency over availability explicitly; practise fault injection; per-component status page.
- **Game event sketch:** "43-second network blip between your two datacenters." Auto-failover promotes the far replica; writes diverge. Protected by: failover only within a region, fencing, or a manual-approval gate for cross-region promotion. Cost: slower failover (higher RTO) in exchange for no split-brain.

---

## Patterns across incidents

1. **Configuration and data pushes are the top trigger, not code.** WAF rule [INC-10],
   feature file [INC-13], policy row [INC-07], customer config [INC-09][INC-11],
   Akamai config [INC-12], CrowdStrike content [INC-18], router filter [INC-16]. In
   most, code went through staged rollout but config/data went global in seconds.
   *Game rule:* config changes need the same canary and bake time as binaries.
2. **Global rollout without staging turns a bug into a worldwide outage.**
   [INC-07][INC-08 (emergency "blast" fix)][INC-10][INC-13][INC-18][INC-19 (same
   update window everywhere)]. Staged rollout, bake time and kill switches are the
   counters.
3. **Latent bugs wait for a trigger.** Fastly's bug sat four weeks [INC-11], AWS
   back-off code for years [INC-04], Knight's dead code nine years [INC-17], Google's
   null path two weeks [INC-07]. The trigger is often valid and routine.
4. **Dependency on a single control plane or shared service.** One Consul cluster
   [INC-32], one regional DynamoDB endpoint [INC-05], one identity service [INC-28],
   S3 under the region [INC-02], Kinesis under Cognito [INC-03], one DNS provider
   [INC-14]. Static stability and cells limit the blast radius.
5. **Observability and comms share fate with production.** Status pages and dashboards
   failed with what they reported on [INC-02][INC-03][INC-04][INC-25][INC-32]; tools
   and access went down with the network [INC-06][INC-15][INC-16]. Out-of-band
   access and independent monitoring are cheap insurance.
6. **Retries and recovery work amplify the failure (metastability).** Slow back-off
   [INC-01][INC-04], restart herd [INC-07], congestive collapse after the fix
   [INC-05], resolver retries [INC-15b], dashboard retry backlog [INC-13], thundering
   herd [INC-26]. Exponential back-off with jitter, admission control, and staged
   traffic return [INC-15][INC-32] are the counters.
7. **Backups and recovery paths are rarely tested until needed.** Silent backup
   failure [INC-21], backups in the same building [INC-22], restore built for one
   tenant not many [INC-23], never-run cold restart [INC-02], untested cluster restore
   [INC-20]. Recovery time is a product of drills.
8. **Automation multiplies human and software errors.** Typo without a floor check
   [INC-02], maintenance automation across domains [INC-06], quota automation
   [INC-28], DNS automation race [INC-05], auto-healing spreading a bug [INC-08],
   auto-failover across regions [INC-33], auto-updates [INC-19]. Automation needs
   velocity limits and blast-radius checks.
9. **"Independent" regions share hidden common modes:** the same update window
   [INC-19], globally replicated metadata [INC-07], a shared front door [INC-09].
10. **Time is a dependency.** Leap day [INC-08], leap second [INC-31], certificate
    expiry [INC-29][INC-30], grace periods that hide causes [INC-28].

**Implications for arch_gm.** Most protective patterns have a visible cost the
game can charge: idle headroom (static stability), a second region/provider
(multi-region, multi-CDN, secondary DNS), slower change (canary, bake time), storage
(tested backups, soft delete), and design effort (cells, fail-open). Events with a
delayed or ambiguous symptom (flapping [INC-13], delayed quota [INC-28], latent bug
[INC-11]) teach diagnosis rather than only architecture.

## Sources

All accessed 2026-12-07. "Not fetched" marks a primary source whose page refused
automated access; its content is cited through the secondary sources on the next line.

| id | title | author/org | URL | accessed | what it supports |
|---|---|---|---|---|---|
| INC-01 | Summary of the Amazon EC2 and Amazon RDS Service Disruption in the US East Region | AWS | https://aws.amazon.com/message/65648/ | 2026-12-07 | EBS 2011: trigger, re-mirroring storm, timeline, data loss, remediations |
| INC-02 | Summary of the Amazon S3 Service Disruption in the Northern Virginia (US-EAST-1) Region | AWS | https://aws.amazon.com/message/41926/ | 2026-12-07 | S3 2017: typo, restart, dashboard dependency, fixes |
| INC-03 | Summary of the Amazon Kinesis Event in the Northern Virginia (US-EAST-1) Region | AWS | https://aws.amazon.com/message/11201/ | 2026-12-07 | Kinesis 2020: thread limit, dependents, cellularization |
| INC-04 | Summary of the AWS Service Event in the Northern Virginia (US-EAST-1) Region | AWS | https://aws.amazon.com/message/12721/ | 2026-12-07 | Dec 2021: scaling trigger, back-off issue, monitoring impact |
| INC-05 | Summary of the Amazon DynamoDB Service Disruption in the Northern Virginia (US-EAST-1) Region | AWS | https://aws.amazon.com/message/101925/ | 2026-12-07 | Oct 2025: DNS race, DWFM collapse, NLB health checks |
| INC-06 | Google Cloud Networking Incident #19009 | Google Cloud | https://status.cloud.google.com/incident/cloud-networking/19009 | 2026-12-07 | June 2019: automation descheduling, impact, remediations |
| INC-07 | Multiple Google Cloud products incident report (12 June 2025) | Google Cloud | https://status.cloud.google.com/incidents/ow5i3PPK96RduMcb1SsW | 2026-12-07 | Service Control null pointer, global replication, herd effect |
| INC-08 | Summary of Windows Azure Service Disruption on Feb 29th, 2012 | Microsoft Azure | https://azure.microsoft.com/en-us/blog/summary-of-windows-azure-service-disruption-on-feb-29th-2012/ | 2026-12-07 | Leap-day cert bug, service healing cascade, blast update |
| INC-09 | Post Incident Review, Azure Front Door, tracking ID YKYN-BWZ | Microsoft Azure | https://azure.status.microsoft/en-us/status/history/?trackingId=YKYN-BWZ | 2026-12-07 | AFD Oct 2025: data-plane bug, poisoned LKG, recovery, repairs |
| INC-10 | Details of the Cloudflare outage on July 2, 2019 | Cloudflare | https://blog.cloudflare.com/details-of-the-cloudflare-outage-on-july-2-2019/ | 2026-12-07 | WAF regex, SOP global push, contributing factors |
| INC-11 | Summary of June 8 outage | Fastly | https://www.fastly.com/blog/summary-of-june-8-outage | 2026-12-07 | Latent bug from 12 May deploy, 85% errors, 49-min recovery |
| INC-12 | Akamai Summarizes Service Disruption (Resolved) | Akamai | https://www.akamai.com/blog/news/akamai-summarizes-service-disruption-resolved | 2026-12-07 | Edge DNS config update, up to 1 h, rollback |
| INC-13 | Cloudflare outage on November 18, 2025 | Cloudflare | https://blog.cloudflare.com/18-november-2025-outage/ | 2026-12-07 | Feature file doubling, panic, flapping, remediations |
| INC-14 | Dyn statement on 10/21/2016 DDoS attack (K. York), reposted to the Interesting People list | Dyn, via seclists.org | https://seclists.org/interesting-people/2016/Oct/59 | 2026-12-07 | Attack waves, Mirai confirmation, tens of millions of IPs |
| INC-15 | More details about the October 4 outage | Meta Engineering | https://engineering.fb.com/2021/10/05/networking-traffic/outage-details/ | 2026-12-07 | Backbone command, audit tool bug, BGP withdrawal, staged restore |
| INC-15b | Understanding how Facebook disappeared from the Internet | Cloudflare | https://blog.cloudflare.com/october-2021-facebook-outage/ | 2026-12-07 | UTC timeline, ~5.5 h, 30x resolver query load |
| INC-16 | Assessment of Rogers Networks ... Following the 8 July 2022 Outage - Executive Summary (not fetched, HTTP 403) | CRTC / Xona Partners | https://crtc.gc.ca/eng/publications/reports/xona2024.htm | 2026-12-07 | Official report (cited via INC-16b) |
| INC-16b | CRTC Report Explains the 'Catastrophic' Rogers Outage from 2022 | iPhone in Canada | https://www.iphoneincanada.ca/2024/07/05/2022-rogers-outage-14-hours-find-root-cause-crtc/ | 2026-12-07 | ACL filter removal, no overload protection, mgmt network, 12M customers |
| INC-17 | In the Matter of Knight Capital Americas LLC, Release 34-70694 | US SEC | https://www.sec.gov/litigation/admin/2013/34-70694.pdf | 2026-12-07 | Deploy to 7 of 8 servers, Power Peg, 97 emails, $460M loss, rollback worsened it |
| INC-18 | Channel File 291 Incident Root Cause Analysis (6 Aug 2024) | CrowdStrike | https://www.crowdstrike.com/wp-content/uploads/2024/08/Channel-File-291-Incident-Root-Cause-Analysis-08.06.2024.pdf | 2026-12-07 | 21 vs 20 inputs, wildcard testing gap, validator error, staged deployment finding |
| INC-18b | Falcon Content Update Preliminary Post Incident Report | CrowdStrike | https://www.crowdstrike.com/en-us/blog/falcon-content-update-preliminary-post-incident-report/ | 2026-12-07 | 04:09-05:27 UTC window, affected hosts, staged/canary commitments |
| INC-18c | Helping our customers through the CrowdStrike outage | Microsoft | https://blogs.microsoft.com/blog/2024/07/20/helping-our-customers-through-the-crowdstrike-outage/ | 2026-12-07 | 8.5 million Windows devices |
| INC-19 | 2023-03-08 incident: A deep dive into our incident response | Datadog | https://www.datadoghq.com/blog/2023-03-08-multiregion-infrastructure-connectivity-issue/ | 2026-12-07 | systemd auto-update, multi-region common mode, recovery |
| INC-20 | You Broke Reddit: The Pi-Day Outage (not fetched, site blocks automated access) | Reddit Engineering | https://www.reddit.com/r/RedditEng/comments/11xx5o0/you_broke_reddit_the_piday_outage/ | 2026-12-07 | Original postmortem (cited via INC-20b, INC-20c) |
| INC-20b | Interesting Learnings from Outages (Real-World Engineering Challenges #10) | The Pragmatic Engineer (G. Orosz) | https://newsletter.pragmaticengineer.com/p/real-world-engineering-10 | 2026-12-07 | 314 minutes, 1.23 to 1.24 upgrade, label change, restore from backup, "Inconsistency" |
| INC-20c | How a Kubernetes 1.24 upgrade broke Reddit for > 5h | Funky Penguin's Geek Cookbook | https://geek-cookbook.funkypenguin.co.nz/blog/2023/03/24/post-mortem-reddit-pi-day-kube-1.25/ | 2026-12-07 | Route reflectors on `master` label, no downgrade, outdated restore runbook |
| INC-21 | Postmortem of database outage of January 31 | GitLab | https://about.gitlab.com/blog/2017/02/10/postmortem-of-database-outage-of-january-31/ | 2026-12-07 | Data lost, broken backups, LVM restore, remediations |
| INC-22 | OVH Founder: Data Center Fire Incident Shows All Backup Should Be Free | Data Center Knowledge | https://www.datacenterknowledge.com/outages/ovh-founder-data-center-fire-incident-shows-all-backup-should-be-free | 2026-12-07 | Date, SBG1-4 impact, UPS hypothesis, customers without backups |
| INC-22b | OVHcloud fire datacenter (class action, fire service report) | The Register | https://www.theregister.com/2022/03/22/ovhcloud_fire_datacenter/ | 2026-12-07 | Inverter fire, no automatic extinguishing, government sites affected |
| INC-22c | OVHcloud must pay damages for lost backup data | Blocks and Files | https://blocksandfiles.com/2023/03/23/ovh-cloud-must-pay-damages-for-lost-backup-data/ | 2026-12-07 | Backups in same building, Lille court rulings |
| INC-23 | Post-Incident Review on the Atlassian April 2022 outage | Atlassian | https://www.atlassian.com/engineering/post-incident-review-april-2022-outage | 2026-12-07 | Wrong-ID deletion script, 775 customers, slow bulk restore |
| INC-24 | Bringing Pokemon GO to life on Google Cloud | Google Cloud | https://cloud.google.com/blog/products/gcp/bringing-pokemon-go-to-life-on-google-cloud | 2026-12-07 | 50x target traffic, GKE scale-up, global LB |
| INC-25 | Slack's Outage on January 4th 2021 | Slack Engineering | https://slack.engineering/slacks-outage-on-january-4th-2021/ | 2026-12-07 | TGW scaling, provisioning failure, monitoring dependency |
| INC-26 | An Update from Robinhood's Founders | Robinhood | https://robinhood.com/us/en/newsroom/an-update-from-robinhoods-founders/ | 2026-12-07 | Unprecedented load, thundering herd, DNS failure |
| INC-27 | kik, left-pad, and npm | npm, Inc. | https://blog.npmjs.org/post/141577284765/kik-left-pad-and-npm | 2026-12-07 | 273 packages unpublished, 2.5 h, policy changes |
| INC-28 | Google Cloud Infrastructure Components Incident #20013 | Google Cloud | https://status.cloud.google.com/incident/zall/20013 | 2026-12-07 | User ID Service quota, authentication failures, timeline |
| INC-29 | DST Root CA X3 Expiration (September 2021) | Let's Encrypt | https://letsencrypt.org/docs/dst-root-ca-x3-expiration-september-2021/ | 2026-12-07 | Expiry date, affected clients, OpenSSL 1.0.x quirk |
| INC-30 | Microsoft Teams down (3 Feb 2020) | The Register | https://www.theregister.com/2020/02/03/teams_down/ | 2026-12-07 | Microsoft statement: expired authentication certificate |
| INC-30b | Microsoft Teams went offline for 3 hours this morning | SiliconANGLE | https://siliconangle.com/2020/02/03/microsoft-teams-went-offline-3-hours-morning/ | 2026-12-07 | ~3 h duration |
| INC-31 | How and why the leap second affected Cloudflare DNS | Cloudflare | https://blog.cloudflare.com/how-and-why-the-leap-second-affected-cloudflare-dns/ | 2026-12-07 | Negative duration, panic, 0.2% DNS failures, monotonic clocks |
| INC-32 | Roblox Return to Service 10/28-10/31 2021 | Roblox | https://about.roblox.com/newsroom/2022/01/roblox-return-to-service-10-28-10-31-2021/ | 2026-12-07 | Consul streaming and BoltDB, single cluster, staged return |
| INC-33 | October 21 post-incident analysis | GitHub | https://github.blog/news-insights/company-news/oct21-post-incident-analysis/ | 2026-12-07 | 43 s partition, cross-region promotion, 24 h 11 min, remediations |
