---
id: rule_three_two_one_counts
status: DRAFT
type: RULE
layer: BUSINESS
version: 0.6
tags: [v0.6, monitoring]
parents:
  - [[req_data_durability]]
dependents: []
priority: 2
human_name: The 3-2-1 counts
---

# The 3-2-1 counts

## INTENT
The trade's 3-2-1 rule is shown as counts the player judges.

## THE RULE / LOGIC
For each data the server gives three counts, shown beside 3, 2 and 1 with no verdict or colour. Copies: the live data, plus each place holding at least one copy of it (fourteen nightly copies in one bucket are one). Kinds of media, the live data's included: a server's or database's disks, a network storage box, object storage, a removable disk. Off site: the places, other than where the live data is, that hold a copy; a place is a site or the cloud, and the cloud is one place, since the game has one region whose outage can take the data and its copies together, so a company wholly in the cloud reads 0 off site until a copy stands on a site. A removable disk counts where it is. Copies known to be bad are left out, and server images are not counted.

## TECHNICAL INTERFACE
Not yet built.

## EXPECTATION
- A company wholly in the cloud reads 0 off site.
