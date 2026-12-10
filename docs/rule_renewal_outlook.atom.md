---
id: rule_renewal_outlook
status: DRAFT
human_name: The account manager warns before a renewal
dependents:
  - [[specification_contract_renewal_step]]
layer: BUSINESS
version: 0.3
priority: 2
tags: [v0.3, customer-model, contracts, notices, visibility]
parents:
  - [[req_contract_segments]]
type: RULE
---

# The account manager warns before a renewal

## INTENT
The account manager's read is the one realistic hint of a hidden figure: the player hears ahead whether an account looks likely to renew.

## THE RULE / LOGIC
At notice_ahead before each renewal (or at the scenario's start if that is later), the notice renewal_upcoming gives the account, the renewal date and an outlook: at_risk when the renewal probability computed at that moment is below 0.5, on_track otherwise; its severity is warning when at risk and info when on track. notice_ahead defaults to 30 days, range 0 to 90 days. The player view shows each account's outlook from its latest renewal_upcoming notice of the current term, and no outlook before one.

## TECHNICAL INTERFACE
Notice renewal_upcoming {segment, account, renewal, outlook: on_track | at_risk}; each account's outlook in the player view (absent before the term's first renewal_upcoming).

## EXPECTATION
- 30 days before a renewal, with the default notice_ahead, the player gets renewal_upcoming with an outlook; the account's outlook in the view matches it until the next term.
- A renewal 10 days after the start, with notice_ahead 30 days, is announced at the start.
