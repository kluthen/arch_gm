---
id: rule_payroll_last_working_day
status: REVIEW
dependents: []
layer: BUSINESS
priority: 2
tags: [v0.3, economy, cash-timing]
parents:
  - [[req_cash_at_realistic_times]]
type: RULE
version: 0.3
human_name: Payroll on the last working day
---

# Payroll on the last working day

## INTENT
Salaries leave at the end of the month, after most revenue has come in or before it has.

## THE RULE / LOGIC
A recurring expense line gains due: first_of_month (the default, paid in advance on the 1st, as before) or last_working_day (the month's last Monday to Friday, on the UTC calendar, with no public holidays, paid at that day's batch for the month). Payroll is a line with due last_working_day; its ledger kind stays recurring_expense. Hosting stays charged on the 1st.

## TECHNICAL INTERFACE
economy.recurring_expenses[].due: first_of_month | last_working_day. The scenario's canonical JSON writes due only when it is last_working_day, so a scenario without payroll keeps its canonical form and its hash; loading fills the default back.

## EXPECTATION
A payroll line in a month ending on a Sunday is paid on the Friday before.
