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
  - [[rule_hardware_notice_kinds]]
  - [[rule_notice_kinds]]
  - [[rule_ui_holds_no_rule]]
human_name: The UI's notice wording
layer: ARCHITECTURE
---

# The UI's notice wording

## INTENT
Every notice reads in the UI's own words, built from the fields the server sends beside it, and falls back to the server's sentence whenever those words could be wrong.

## THE RULE / LOGIC
- web/src/notices.ts holds one table: for each notice kind the UI words, the fields it expects (by their API names) and how its words are built from them; every sentence and fragment lives in web/src/messages.ts. The table covers every v0.2 kind and every v0.3 kind of rule_notice_kinds, and every kind of rule_hardware_notice_kinds.
- Names come from the state, never from the notice's text: boxes and segments by their labels, accounts by their labels in their contract segment's accounts (lost ones included), objectives as the briefing words them (numbered from the field's index plus 1), sites by their labels; an offer by the notice's own title field. A part is named as its row names it: its label in the state's inventory, else the notice's own part_label; a model and a supplier by the notice's own model_label and supplier_label. A doer (by) reads by you, by remote hands or by the contractor. action_started for a reinstall's start, of kind reinstall, reads "Reinstall", with its up_at.
- Values are written by web/src/format.ts in the game screen's formats; a billing notice shows its non-zero parts in the fixed order revenue, invoice payments, hosting, expenses, then the balance, an absent part reading as zero, and 'nothing due' when every part is zero; customers_won words its source only when the field is present.
- The notice's text, the server's sentence, is shown instead, by interpolation, whenever the words cannot be built safely: a kind not in the table; a field the table needs missing or one it does not know present; an id (box, segment, account, offer) the state does not hold; a value outside the words it knows (an action kind, an outlook, a source, a cause, an outcome or end reason, a doer, an action_failed reason); a part_swapped or part_installed carrying both or neither of box and site; a ticket_updated for a known incident whose part the inventory does not hold (its site cannot be named). Two v0.4 values never fall back: a rebuild_failed cause the UI does not know adds nothing to the row's words, which then name the box and the array lost (the cause replacement_failed has words of its own, naming the box, the replacement disk failed and the array still degraded); and a repair ticket status the UI does not word is shown as sent (underscores read as spaces). A part, a model, a supplier or a ticket is never an id the state must hold: the notice's own labels name them. segment_activated shows its text until the state read it triggers lands, then its words.
- The severity chip is the notice's own; the UI never decides a severity. An offer_received row adds the Read the offer link, which asks the screen for the Offers tab on that offer's id. A worded hardware notice adds its link: Open site on a site the state holds (arrived_on_site, parts_delivered, line_installed, and part_swapped or part_installed on a site), Open box on a box the state holds (part_swapped or part_installed in a box, rebuild_started, rebuild_finished, rebuild_failed, reinstall_finished, action_failed's target), no link when the state does not hold it; ticket_opened, ticket_updated and ticket_resolved add Open in Suppliers, which asks the screen for the suppliers drawer at the notice's ticket. action_failed's unreachable words start with the glossary's term unreachable ("Could not reach").
- The support_tickets notice counts "support tickets", never bare "tickets".
- Words only: notices.ts decides no re-read and no tab; the store decides the reads a notice triggers (specification_ui_connection_reads) and the screen the tabs.
- The durability notice kinds of rule_backup_notices are worded from their fields in the same table: a run failed, shipping stopped and caught up, a test's finding (the copy named by its point in time, usable or not, with its duration when sent), a restore's start (a test, a restore of each mode, an image restore or a reinstall, with its expected end when the server sent one), pause, resume (its expected end read from the restore the state holds), finish and failure, a box encrypted, a data lost and a region outage. A restore's, a test's and a box's rows open the box; a run's or a test's the box holding what the policy copies; a loss's the box holding the data. The severity chip is the server's, so an unusable test's and a failed restore's critical severity is shown as sent.

## TECHNICAL INTERFACE
web/src/notices.ts: the kinds table (expected fields, words) and the wording of a notice against the state; web/src/messages.ts: every notice sentence; web/src/format.ts for values; web/src/components/NoticesStrip.vue: the row's links (Read the offer, Open site, Open box, Open in Suppliers), each asking the store for the selection and the screen for the tab or the drawer; web/tests/notices.test.ts: each kind worded from its fields, and each fallback case shown as text.

## EXPECTATION
- Every v0.3 and v0.4 notice kind is worded from its fields in a unit test, with the expected severity chip kept as sent.
- A rebuild_failed with a cause the UI does not know keeps its words, adding nothing; a ticket notice with a status the UI does not word shows it as sent; an action_failed with an unknown reason shows the server's text.
- A ticket notice's Open in Suppliers opens the suppliers drawer at its ticket.
- A notice naming an id the state lacks, missing a needed field, carrying an unknown field or an unknown value shows the server's text.
- A lost account named by account_lost or a receivable still shows its label.
- Every durability notice kind is worded from its fields in a unit test; a restore's start with no expected end reads without one.
