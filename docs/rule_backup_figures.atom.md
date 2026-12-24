---
id: rule_backup_figures
status: DRAFT
dependents: []
type: RULE
version: 0.6
tags: [v0.6, monitoring]
layer: BUSINESS
priority: 2
human_name: Figures on backups
parents:
  - [[req_data_durability]]
---

# Figures on backups

## INTENT
What the player fears for is the data, so the backup tool's reports are figures named by the data.

## THE RULE / LOGIC
- data.<id>.backup_age: minutes since the point in time of the newest copy; for a continuous backup, since the last instant it can restore to. With a policy and no copy yet, it counts from the policy's creation.
- data.<id>.backup_run: 0 the last run succeeded, 1 it failed, over the data's policies: 1 when any policy's last run failed.
- data.<id>.backup_shipping: 0 shipping, 1 stopped; only with a continuous policy.
- With no policy there is nothing to measure: no policy.
- They repeat what the backup tool reports. A copy known to be bad does not count; one that is secretly unusable does, since the tool does not know: a good age is not a tested backup.
- They never stop, being reports and not readings of a box. They are free, and alert rules may watch them at either level.

## TECHNICAL INTERFACE
Not yet built.

## EXPECTATION
- A backup missed fires an alert set on the age of its data's newest copy.
