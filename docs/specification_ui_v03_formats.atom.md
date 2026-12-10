---
id: specification_ui_v03_formats
status: REVIEW
dependents: []
type: SPECIFICATION
priority: 2
tags: [v0.3, architecture, ui, words]
parents:
  - [[entity_ui_game_store]]
  - [[rule_cash_timing_in_view]]
  - [[rule_offer_drops_speed_to_x1]]
  - [[rule_ui_holds_no_rule]]
human_name: The UI's v0.3 formats
layer: ARCHITECTURE
version: 0.3
---

# The UI's v0.3 formats

## INTENT
The new values v0.3 shows are written one way on every screen, by the one module that turns server values into text.

## THE RULE / LOGIC
- web/src/format.ts stays the only place a server value becomes text. v0.3 adds: a signed amount, '+' for money in and '−' for money out, from the decimal string's own sign ('+$490.00', '−$600.00'); the estimate mark after an amount whose row is flagged estimate; the counts of accounts, users, tickets, mentions and refunds, singular and plural; an account's invoicing and payment terms ('Quarterly, net 60'; an unknown period as sent); an upcoming row's date as the UTC date of its 00:00 UTC instant, never converted to the browser's zone.
- Time left until an offer's deadline ('2 d 23 h 14 min left') is computed from the deadline and the game clock, as a local time is from a UTC offset: it is display of two server instants, never a game figure, and decides nothing (the offer's status alone says whether it is open).
- An effect's text and an upcoming row's label are shown as the server writes them, their amounts included: the UI never reformats an amount inside a server sentence.
- No arithmetic on amounts: a sign, a currency symbol and separators are added to the server's decimal string, never computed.

## TECHNICAL INTERFACE
web/src/format.ts: signed amount, estimate mark, counts, invoicing, UTC date of an instant, time left; web/tests (format cases beside the store's and the panels' tests).

## EXPECTATION
- An upcoming amount of 490.00 reads '+$490.00' and one of -600.00 reads '−$600.00'; an upcoming date of 2027-01-29T00:00:00Z reads 'Fri 2027-01-29' in every browser zone.
- Time left follows the game clock and reaches zero at the deadline; it never changes an offer's status on screen.
