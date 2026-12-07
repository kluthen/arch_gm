# Reference scene for the style explorations

All three mockups draw exactly this moment, so they can be compared on
style alone. The numbers are illustrative and consistent with each other.
They are not game balance.

## Moment

- **Scenario:** "Tillbook: growing pains" — Tillbook is a fictional
  invoicing service for small businesses.
- **Clock:** day 41, Tuesday, 14:20 UTC. It is 15:20 in the EU and 09:20
  on the US east coast, so both segments are active.
- **Speed:** x100. The alert below fired at 14:12 and dropped the game to
  x1. The player acknowledged it at 14:13 and resumed x100 at 14:14. The
  alert stays active (acknowledged) until the condition clears. That is a
  mockup assumption, logged as an open question.

## Customer segments

| Segment | Kind | Size | Traffic now | Price | MRR | Apdex (target) | Apdex split S/T/F | Satisfaction | Notes |
|---|---|---|---|---|---|---|---|---|---|
| Small shops — EU | self-serve | 342 customers (−3 in 7 days) | 41 req/s | $19/mo | $6,498 | 0.78 (0.85) | 68 / 20 / 12 % | 64 %, falling | 3 tickets in the last hour: "Invoices take ages to open" |
| Enterprise — US | contract | 6 accounts | 18 req/s | $650/mo | $3,900 | 0.91 (0.95) | 85 / 12 / 3 % | 82 %, steady | 1 ticket: "Dashboard slow this morning"; next renewal in 47 days (Acme Freight) |

Apdex = satisfied + tolerating / 2: 0.68 + 0.10 = 0.78, and 0.85 + 0.06 =
0.91.

## Architecture

Everything except the backup target sits in one region, "EU Central",
and the app servers and database share one private network.

| Box | Kind | Gauges | Flow | Monthly cost |
|---|---|---|---|---|
| lb-1 | load balancer, round robin | CPU 12 %, RAM 20 % | 59 req/s in | $25 |
| app-1 | app server, 2 vCPU — **selected** | **CPU 88 %** (79–94 % over the last snapshot), RAM 71 %, disk 34 % | 29.5 req/s, p95 410 ms, queue 9 | $80 |
| app-2 | app server, 4 vCPU | CPU 54 %, RAM 63 %, disk 33 % | 29.5 req/s, p95 118 ms, queue 0 | $160 |
| db-1 | database (primary) | CPU 61 %, RAM 78 %, **disk not monitored** | 48 queries/s | $420 |
| vault-offsite | external backup target, outside the region | none (external) | idle; last backup 02:00 OK, next 02:00 | $48 (storage $30 + egress $18) |
| monitoring | host metrics (CPU and RAM on every box; disk on the app servers only) | — | — | $45 |
| egress | network | — | — | $62 |

The imbalance is the teachable point: round robin sends equal traffic to
a 2 vCPU and a 4 vCPU server, so the small one is near its knee.

## Money

- **Infrastructure:** $840/mo. app-1 is $80 of it, 9.5 %.
- **Team and fixed costs:** $8,200/mo.
- **Revenue (MRR):** $10,398/mo.
- **Net:** +$1,358/mo. Cash $12,350. Unbilled cloud usage this month $312.

## Alert and signals

- **Alert:** "app-1 CPU above 85 % for 5 min", fired 14:12, acknowledged
  14:13.
- **Signals log:** 14:19 three tickets from Small shops — EU; 14:16 one
  ticket from Enterprise — US; 14:14 speed resumed x100 by the player;
  14:12 alert fired, speed dropped to x1; no social-media spike.

## What the dots mean, in every direction

- **Density is rate, speed is latency.** Slower dots mean slower
  responses. Requests only (one direction); responses are not drawn.
- **Dot tempo does not follow game speed.** At x1000 the dots move as they
  do at x1, since they picture rates, not individual requests. Game speed
  shows on the clock and the speed control.
- **The backup line is idle** at 14:20: drawn, with no dots.
