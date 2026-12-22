package content

import (
	"slices"

	"github.com/kluthen/arch_gm/internal/registry"
)

const (
	whenToUse = "The engine emits it; a scenario never names it."
	values    = "None: it takes no parameter."
)

// entry is a notice kind's registry entry: its fields as data, its
// documentation.
// @spec-link [[module_content]]
func entry(name string, kind registry.NoticeKind, summary, teaches, sees string) registry.Entry[registry.NoticeKind] {
	return registry.Entry[registry.NoticeKind]{
		Name: name, Params: registry.NoParams, Impl: kind,
		Doc: registry.Doc{Summary: summary, Teaches: teaches, WhenToUse: whenToUse, TypicalValues: values, PlayerSees: sees},
	}
}

// noticeKindEntries are the notice kinds: v0.1's, in the order of MS §11.7,
// then v0.3's, then v0.4's (MS v0.4 §12).
// @spec-link [[rule_notice_kinds]]
// @spec-link [[module_content]]
func noticeKindEntries() []registry.Entry[registry.NoticeKind] {
	return slices.Concat(gameNoticeKinds(), businessNoticeKinds(), hardwareNoticeKinds(), backupNoticeKinds())
}

// gameNoticeKinds are v0.1's notice kinds.
func gameNoticeKinds() []registry.Entry[registry.NoticeKind] {
	return []registry.Entry[registry.NoticeKind]{
		entry("game_started", registry.NoticeKind{Fields: []string{"briefing"}},
			"Info, at tick 0: the game has started, with the briefing.",
			"The briefing is the business the player runs: who the customers are and what they expect.",
			"The briefing, as the first notice of the game."),
		entry("customers_lost", registry.NoticeKind{Fields: []string{"segment", "unhappy", "other"}},
			"Warning, in a minute in which customers left: how many, by reason.",
			"Customers leave unhappy with the service, or for other reasons; only the first are the player's to prevent.",
			`A sentence such as "2 customers cancelled their subscription: 1 unhappy with the service, 1 for other reasons."`),
		entry("customers_won", registry.NoticeKind{Fields: []string{"segment", "count"}, Optional: []string{"source"}},
			"Info, in a minute in which customers joined: how many; in a scenario with a marketing push, "+
				"also their source, acquisition or push (one notice per push and minute that won any).",
			"Growth follows a service customers are happy with.",
			"How many customers joined the segment, and whether the marketing push brought them."),
		entry("billing", registry.NoticeKind{Fields: []string{"revenue", "charges", "expenses", "balance"}, Variant: []string{"revenue", "invoice_payments", "charges", "expenses", "balance"}},
			"Info, at each billing batch: revenue, charges, expenses and the balance.",
			"Cash flow: the month's revenue against what hosting and expenses cost.",
			"The batch's revenue, hosting charges, expenses and the balance after it."),
		entry("action_started", registry.NoticeKind{Fields: []string{"kind", "target"}, Optional: []string{"size", "up_at"}},
			"Info, when a player action is applied: its kind, its target, and when the box is due up.",
			"Every action takes time, and a restart or a resize costs downtime.",
			"The action, its box, the new size for a resize, and the instant the box is due up."),
		entry("action_completed", registry.NoticeKind{Fields: []string{"kind", "target"}},
			"Info, when the player's restart or resize has finished.",
			"An action's effect arrives once it completes, not when it is asked for.",
			"The action and its box, up again."),
		entry("objective_met", registry.NoticeKind{Fields: []string{"index", "kind"}},
			"Info, when an objective is met before the end.",
			"What the business set out to do, done.",
			"The objective's index and kind."),
		entry("objective_failed", registry.NoticeKind{Fields: []string{"index", "kind"}},
			"Critical, when an objective has failed.",
			"Failing what the business set out to do ends the game.",
			"The objective's index and kind."),
		entry("game_ended", registry.NoticeKind{Fields: []string{"outcome", "reason"}},
			"At the end of the game, with the result: critical if lost, info if won.",
			"How the game ended, and why, is the start of the post-mortem.",
			"The outcome, won or lost, and the reason."),
	}
}

// businessNoticeKinds are v0.3's notice kinds.
func businessNoticeKinds() []registry.Entry[registry.NoticeKind] {
	return []registry.Entry[registry.NoticeKind]{
		entry("support_tickets", registry.NoticeKind{Fields: []string{"segment", "count", "since"}},
			"Warning, when a segment's customers write in: at the first minute tickets arrive after an hour without any, then at most once an hour while they keep arriving.",
			"Customers say the service is failing before any monitoring does, and late: tickets arrive ticket_delay after the bad service.",
			"The segment, the tickets since the previous such notice, and the instant counting began."),
		entry("social_spike", registry.NoticeKind{Fields: []string{"mentions"}},
			"Warning, when the company's mentions of the last 15 minutes are at least 3 and three times its baseline; at most once every 6 hours.",
			"A public burst of complaints is news, and it dents the company's reputation, which slows word-of-mouth growth for weeks.",
			"The company's mentions of the last 15 minutes."),
		entry("refund_requested", registry.NoticeKind{Fields: []string{"segment", "count", "amount"}},
			"Warning, when customers who left unhappy ask for their money back, refund_delay after leaving: granted and booked at once.",
			"An outage keeps costing cash days after it is over.",
			"The segment, how many customers asked, and the amount refunded."),
		entry("renewal_upcoming", registry.NoticeKind{Fields: []string{"segment", "account", "renewal", "outlook"}},
			"Before a contract account's renewal, at notice_ahead or at the start: the account manager's "+
				"outlook, info when on track, warning at risk.",
			"A contract's bill comes at renewal; the account manager's read is the one hint of how it will go.",
			"The segment, the account, the renewal's date and the outlook, on_track or at_risk."),
		entry("account_renewed", registry.NoticeKind{Fields: []string{"segment", "account", "next_renewal"}},
			"Info, when a contract account renews: its new term starts.",
			"An account served well over its term, and at its end, is likely to sign again.",
			"The segment, the account and its next renewal's date."),
		entry("account_lost", registry.NoticeKind{Fields: []string{"segment", "account", "cause"}},
			"Critical, when a contract account does not renew: it leaves, with its revenue.",
			"An account decides on how the whole term went: an outage months ago can cost a contract today.",
			"The segment, the account and the cause: unhappy with the service, or other reasons."),
		entry("marketing_push_announced", registry.NoticeKind{Fields: []string{"segment", "starts"}},
			"Info, ahead before a marketing push announced ahead starts (at the game's start if that is earlier).",
			"A push announced is a flash crowd the player can prepare for.",
			"The segment the push targets and the instant it starts."),
		entry("marketing_push_started", registry.NoticeKind{Fields: []string{"segment", "ends"}},
			"Info, when a marketing push announced at_start starts.",
			"Prospects are arriving now: the boxes carry their load on top of the customers'.",
			"The segment the push targets and the instant its last prospects arrive."),
		entry("offer_received", registry.NoticeKind{Fields: []string{"offer", "title", "deadline"}},
			"Info, when an offer opens: its id, its title and its deadline. In a live game the offer's "+
				"opening drops the speed to x1 once.",
			"A deal arrives with a deadline in game time: the player decides while the clock runs.",
			"The offer's title and the instant it lapses unless answered."),
		entry("offer_accepted", registry.NoticeKind{Fields: []string{"offer", "title"}},
			"Info, when the player accepts an offer: its effects apply then, in order.",
			"A deal accepted brings what it offered, obligations included.",
			"The offer's title."),
		entry("offer_declined", registry.NoticeKind{Fields: []string{"offer", "title"}},
			"Info, when the player declines an offer: nothing it offered applies.",
			"A deal turned down is a decision too.",
			"The offer's title."),
		entry("offer_lapsed", registry.NoticeKind{Fields: []string{"offer", "title"}},
			"Warning, when an offer's deadline passes unanswered: the same as declining it.",
			"Not deciding is deciding: an offer left too long lapses.",
			"The offer's title."),
		entry("segment_activated", registry.NoticeKind{Fields: []string{"segment"}},
			"Info, when an accepted offer opens a segment: its customers join at once, a contract "+
				"segment's accounts at the next 00:00 UTC.",
			"A new market brings its load with its revenue: the boxes carry its customers from then on.",
			"The segment opened."),
	}
}

// hardwareNoticeKinds are v0.4's notice kinds, of the hardware.
// @spec-link [[rule_hardware_notice_kinds]]
func hardwareNoticeKinds() []registry.Entry[registry.NoticeKind] {
	return []registry.Entry[registry.NoticeKind]{
		entry("arrived_on_site", registry.NoticeKind{Fields: []string{"site"}},
			"Info, when the player's trip ends: they are on the site, and stay there until "+
				"they go to another; any swap or install they set out to do applies then.",
			"Going there takes time: hands on site are worth what the trip costs and how long it takes.",
			"The site the player is now on."),
		entry("parts_delivered", registry.NoticeKind{Fields: []string{"site", "model", "model_label", "count"}},
			"Info, when an order arrives: its parts join the site's spares.",
			"A part not on the shelf takes days to come: a spare bought ahead turns a failure into a short repair.",
			"The site, the model and how many."),
		entry("part_swapped", registry.NoticeKind{Fields: []string{"part", "part_label", "model", "model_label", "by"}, Optional: []string{"site", "box"}},
			"Info, when a spare replaces a part, by the player, the site's remote hands or its "+
				"contractor: a new part, which a disk's array must then rebuild onto.",
			"A spare on the shelf and hands on site make a failure a short repair.",
			"The part, its box or site, the model put in and who did it."),
		entry("part_installed", registry.NoticeKind{Fields: []string{"part", "part_label", "model", "model_label", "by"}, Optional: []string{"site", "box"}},
			"Info, when a spare is installed as a new part: a power supply into a box's free bay, "+
				"a switch or a UPS on a site.",
			"Protection can be bought during play: a second power supply, a UPS, a second switch.",
			"The new part, its box or site, its model and who installed it."),
		entry("line_installed", registry.NoticeKind{Fields: []string{"part", "part_label", "model", "model_label", "site"}},
			"Info, when the internet service provider installs a line subscribed during play, "+
				"its lead time after; its monthly fee is paid from the next 1st.",
			"A second internet line takes the provider's time to come, and costs every month.",
			"The new line and its site."),
		entry("rebuild_started", registry.NoticeKind{Fields: []string{"box", "ends"}},
			"Info, when the player's rebuild_array starts a rebuild: the box and the rebuild's scheduled end.",
			"Making an array whole again takes hours, and the array is at risk until it ends.",
			"The box and the instant its rebuild ends."),
		entry("rebuild_finished", registry.NoticeKind{Fields: []string{"box"}},
			"Info, at a rebuild's scheduled end when the array came through: whole again.",
			"A rebuild that ends well gives the array its margin back.",
			"The box whose array is whole again."),
		entry("rebuild_failed", registry.NoticeKind{Fields: []string{"box", "cause"}},
			"Critical, when a rebuild fails, with its cause: unreadable_sector (an unrecoverable read error, at the "+
				"rebuild's scheduled end) or member_failed (another disk failed during the rebuild, which halts it at "+
				"once), the array lost by either; or replacement_failed (the disk it copied onto failed, which halts it "+
				"at once), the array still degraded.",
			"A rebuild reads the other disks, and on big disks an unreadable sector or a second failure loses the array.",
			"The box and the cause. With the array lost, the box is down until its array is reinstalled; with the "+
				"replacement failed, the box serves on, and the disk is to be swapped and the array rebuilt again."),
		entry("reinstall_finished", registry.NoticeKind{Fields: []string{"box"}},
			"Info, when a lost array's reinstall ends: the box then boots.",
			"A lost array costs the time to swap every failed disk, reinstall the system and boot.",
			"The box, now booting."),
		entry("action_failed", registry.NoticeKind{Fields: []string{"kind", "target", "reason"}},
			"Warning, when an accepted action changed nothing, with its reason: unreachable (the box "+
				"could not be reached, whatever the cause), no_replacement or array_ok (a rebuild, or a restore of an image, with nothing "+
				"to rebuild from or for), encrypted or restoring (a restart or resize queued before), and for a restore copy_gone "+
				"and the refusals' codes met when it applied: box_down, no_room, restore_running, hardware_work. Its text names "+
				"the action and the reason in words; \"could not reach\" is said for unreachable alone.",
			"From afar, a dead server and a dead switch look the same: the player cannot tell which.",
			"The action, its target and the reason."),
		entry("ticket_opened", registry.NoticeKind{Fields: []string{"ticket", "supplier", "supplier_kind", "supplier_label", "part", "part_label", "status", "expected_by"}},
			"Info, when the player's open_ticket opens a repair ticket: the ticket, its supplier, "+
				"the part and the instant it is expected by.",
			"A supplier's repair runs on their clock, in business hours, not on the player's.",
			"The supplier, the part and the expected-by instant."),
		entry("ticket_updated", registry.NoticeKind{Fields: []string{"ticket", "supplier", "supplier_kind", "supplier_label", "part", "part_label", "status"}},
			"Info, when a repair ticket's clock ends on a working part while a network outage runs "+
				"at its site: status known_incident, the ticket closing when the outage ends.",
			"An outage is the provider's own incident: it ends on its own, whoever calls.",
			"The supplier, the part and the status, known_incident."),
		entry("ticket_resolved", registry.NoticeKind{Fields: []string{"ticket", "supplier", "supplier_kind", "supplier_label", "part", "part_label", "status"}},
			"Info, when a repair ticket closes, with its final status: resolved (the part fixed), "+
				"no_fault_found (the part was working) or known_incident (the outage it met has ended).",
			"A ticket says how it ended: fixed, nothing to fix, or the supplier's own incident.",
			"The supplier, the part and how the ticket ended."),
	}
}

// backupNoticeKinds are the notice kinds of backups, restores and losses.
// @spec-link [[rule_backup_notices]]
func backupNoticeKinds() []registry.Entry[registry.NoticeKind] {
	return []registry.Entry[registry.NoticeKind]{
		entry("backup_failed", registry.NoticeKind{Fields: []string{"policy", "target", "reason"}},
			"Warning, when a backup run fails and says so: no copy is made at the target, its "+
				"reservation freed, with its reason: target_full, unreachable, source_down or line_down.",
			"A backup is real traffic on real boxes and lines: it fails when they do, and a full target keeps no copy.",
			"The policy, the target and the reason."),
		entry("shipping_stopped", registry.NoticeKind{Fields: []string{"policy", "target"}},
			"Warning, when a continuous policy's target becomes unreachable: its log segments pile up "+
				"on the source's disk until they can be shipped.",
			"Point-in-time recovery depends on the way to its target: while it is cut, the window stops and the source's disk fills.",
			"The policy and the target."),
		entry("shipping_caught_up", registry.NoticeKind{Fields: []string{"policy"}},
			"Info, when a continuous policy whose shipping stopped has shipped its waiting log segments.",
			"Once the way is back, the piled-up log drains and the window moves again.",
			"The policy."),
		entry("test_finished", registry.NoticeKind{Fields: []string{"policy", "from", "at", "box", "usable", "duration"}},
			"Critical when a restore test ends on an unusable copy (a broken backup, revealed), info when the copy is usable: "+
				"with how long the restore took.",
			"A backup is only a backup once it has been restored: a test proves a copy, or fails it, and measures the time to expect.",
			"The policy or the copy, the box tested into, whether it was usable and its duration."),
		entry("restore_started", registry.NoticeKind{Fields: []string{"box", "what", "mode", "policy", "from", "at", "test", "expected_end"}},
			"Info, when a restore starts: the box, what, its mode, the copy or the point, whether it is a test, and its expected end.",
			"A restore has a start, a copy and sometimes a replay: its time is told before it is spent.",
			"The box, what, the mode, the copy or the point in time, whether a test (true or false) and the expected end."),
		entry("restore_paused", registry.NoticeKind{Fields: []string{"box", "reason"}},
			"Warning, when a restore's copy stops moving: a line on its way, or the copy's target, is down or unreachable.",
			"A restore moves data over the same lines as a backup: it waits when they do.",
			"The box and the reason, line_down or unreachable."),
		entry("restore_resumed", registry.NoticeKind{Fields: []string{"box"}},
			"Info, when the way is back and a paused restore carries on.",
			"Nothing was lost but the time.",
			"The box."),
		entry("restore_finished", registry.NoticeKind{Fields: []string{"box", "what", "mode", "rpo_hours", "rpo_gb", "rto"}},
			"Info, when a restore ends well: its achieved RPO, in hours and GB, and its achieved RTO.",
			"The achieved RPO and RTO are outcomes before they are targets: what the copies and the restore really gave.",
			"The box, what, the achieved RPO in hours and GB, and the achieved RTO."),
		entry("restore_failed", registry.NoticeKind{Fields: []string{"box", "what", "reason"}, Optional: []string{"policy", "from", "at"}},
			"Critical, when a restore fails: an unusable copy at its end, its whole time spent, or the box losing power "+
				"or its array, a region's outage, or an attack.",
			"A copy never restored is a hope: the cruellest lesson of a broken backup is the time already spent.",
			"The box, what and the reason: an unusable copy, power lost, a region's outage, a lost array or an attack."),
		entry("box_encrypted", registry.NoticeKind{Fields: []string{"box"}},
			"Critical, when an attack encrypts a server or database box: the ransom note.",
			"The attacker is in: the box is down until its image is restored or it is reinstalled, and only locked copies and carried disks are left.",
			"The box."),
		entry("data_lost", registry.NoticeKind{Fields: []string{"data", "cause", "share"}},
			"Critical, when a data is lost and the team is told: an operator's deletion (not a slow corruption), "+
				"an attack, a region's outage that loses data, or a lost array.",
			"A lost data leaves its box serving with nothing in that share; only a restore gives it back.",
			"The data, the cause (a deletion, an attack, a region's outage or a lost array) and the share lost."),
		entry("region_outage", registry.NoticeKind{Fields: []string{"until"}},
			"Warning, when a cloud region's outage starts: the provider says so.",
			"A provider's outage takes every cloud box with it, backups included if they sit there.",
			"When the outage ends, as the provider expects it."),
	}
}
