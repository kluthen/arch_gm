---
id: specification_ui_notice_wording
status: REVIEW
tags: [v0.3, architecture, ui, words, notices]
dependents: []
type: SPECIFICATION
version: 0.3
priority: 2
parents:
  - [[module_ui_words]]
  - [[rule_notice_kinds]]
  - [[rule_ui_holds_no_rule]]
human_name: The UI's notice wording
layer: ARCHITECTURE
---

# The UI's notice wording

## INTENT
Every notice reads in the UI's own words, built from the fields the server sends beside it, and falls back to the server's sentence whenever those words could be wrong.

## THE RULE / LOGIC
- web/src/notices.ts holds one table: for each notice kind the UI words, the fields it expects (by their API names) and how its words are built from them; every sentence and fragment lives in web/src/messages.ts. The table covers every v0.2 kind and every v0.3 kind of rule_notice_kinds.
- Names come from the state, never from the notice's text: boxes and segments by their labels, accounts by their labels in their contract segment's accounts (lost ones included), objectives as the briefing words them (numbered from the field's index plus 1); an offer by the notice's own title field.
- Values are written by web/src/format.ts in the game screen's formats; a billing notice shows its non-zero parts in the fixed order revenue, invoice payments, hosting, expenses, then the balance, an absent part reading as zero, and 'nothing due' when every part is zero; customers_won words its source only when the field is present.
- The notice's text, the server's sentence, is shown instead, by interpolation, whenever the words cannot be built safely: a kind not in the table; a field the table needs missing or one it does not know present; an id (box, segment, account, offer) the state does not hold; a value outside the words it knows (an action kind, an outlook, a source, a cause, an outcome or end reason). segment_activated shows its text until the state read it triggers lands, then its words.
- The severity chip is the notice's own; the UI never decides a severity. An offer_received row adds the Read the offer link, which asks the screen for the Offers tab on that offer's id.
- Words only: notices.ts decides no re-read and no tab; the store decides the reads a notice triggers (specification_ui_connection_reads) and the screen the tabs.

## TECHNICAL INTERFACE
web/src/notices.ts: the kinds table (expected fields, words) and the wording of a notice against the state; web/src/messages.ts: every notice sentence; web/src/format.ts for values; web/tests/notices.test.ts: each kind worded from its fields, and each fallback case shown as text.

## EXPECTATION
- Every v0.3 notice kind is worded from its fields in a unit test, with the expected severity chip kept as sent.
- A notice naming an id the state lacks, missing a needed field, carrying an unknown field or an unknown value shows the server's text.
- A lost account named by account_lost or a receivable still shows its label.
