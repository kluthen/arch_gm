---
id: domain_hardware_lessons
status: DRAFT
version: 0.4
human_name: What sites and hardware teach
dependents: []
type: DOMAIN
layer: BUSINESS
priority: 2
tags: [v0.4, sites, hardware, lessons]
parents:
  - [[req_sites_and_hardware]]
---

# What sites and hardware teach

## INTENT
Why sites and hardware exist: the lessons they are built to teach, by consequence.

## THE RULE / LOGIC
The player learns that hardware fails and failure rates rise with age (old disks die more often, and every part shows when it was installed and when it should be retired); that the one who repairs a server in the office is whoever goes there (travel time, a part, the work); that repair time is the real cost of owning hardware (a spare on the shelf is immediate, a support contract answers the next business day, an order takes days, weeks in a shortage); that redundancy buys time, not immunity (a mirrored disk keeps the server up, but if nobody watches the array the second failure is the first anyone hears of it, a rebuild is a window of risk, and on big disks an unreadable sector can lose the array); that every box behind one switch or one internet line shares its fate, a failure domain, and from afar an unreachable server looks exactly like a dead one; that the power goes out, a UPS covers short cuts, and its battery wears out silently; and that on shared premises the landlord's network is not yours: when it fails, you open a ticket and wait.

## TECHNICAL INTERFACE
Context for the game master's tuning, the hardware scenarios' lessons and the player reference's advice. No direct interface.

## EXPECTATION
Every mechanic of sites and hardware traces to one of these lessons, and none contradicts the earlier ones.
