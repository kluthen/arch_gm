package httpapi

// @spec-link [[api_http_server]]
// @spec-link [[entity_state_document]]
// @spec-link [[entity_actions_listing]]
// @spec-link [[rule_api_errors_have_stable_codes]]
// @spec-link [[specification_v03_view_documents]]
// @spec-link [[rule_open_box_state_and_upcoming_kind]]

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"strings"

	"github.com/kluthen/arch_gm/internal/avail"
	"github.com/kluthen/arch_gm/internal/session"
	"github.com/kluthen/arch_gm/internal/view"
)

// The value syntaxes the schema states.
const (
	moneySyntax     = `^-?[0-9]+\.[0-9]{2}$`
	exactSyntax     = `^-?[0-9]+\.[0-9]{2,6}$`
	instantSyntax   = `^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}Z$`
	utcOffsetSyntax = `^[+-][0-9]{2}:[0-9]{2}$`
	leaseSyntax     = `^[0-9a-f]{32}$`
	createdSyntax   = `^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}\.[0-9]{9}Z$`
	localTimeSyntax = `^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}[+-][0-9]{2}:[0-9]{2}$`
	hhmmSyntax      = `^([01][0-9]|2[0-3]):[0-5][0-9]$|^24:00$`
)

// The enums the schema states.
var (
	statuses     = []string{"stopped", "running", "ended"}
	units        = []string{"percent", "count", "money", "number"}
	speedTargets = []string{"1", "10", "100", "1000", "10000", "max"}
	alertStates  = []string{"firing", "resolved", "acknowledged", "deleted"}
	errorCodes   = []string{
		"action_unavailable", "invalid_params", "already_pending", "not_joined", "already_joined",
		"invalid_speed", "speed_held", "game_ended", "invalid_condition", "unknown_observable",
		"rule_exists", "too_many_rules", "no_such_rule", "not_firing", "view_forbidden",
		"author_only", "forbidden_origin", "too_large", "invalid_request", "playtest_limit",
		"no_such_game", "shutting_down", "internal_error", "no_such_lease",
		"disk_too_small", "policy_exists", "too_many_policies",
		"box_down", "no_room", "restore_running", "hardware_work",
	}
)

// errorDocument is the document session.Error marshals to (its
// MarshalJSON), described here because the error type has no JSON fields
// of its own.
type errorDocument struct {
	API     int             `json:"api"`
	Code    string          `json:"code"`
	Message string          `json:"message"`
	Path    string          `json:"path,omitempty"`
	Result  *session.Result `json:"result,omitempty"`
}

// docs describes every field of every type a document or a request body
// holds, by the Go type's name and the field's JSON name. A field without a
// description is an error, so the schema follows the types.
var docs = map[string]string{
	"httpapi.GameRef.api": "The API's version.",
	"httpapi.GameRef.id":  "The game's id in the server.",

	"httpapi.Listing.api":                "The API's version.",
	"httpapi.Listing.games":              "The server's games, in creation order.",
	"httpapi.GameEntry.id":               "The game's id in the server.",
	"httpapi.GameEntry.scenario":         "The scenario played.",
	"httpapi.GameEntry.status":           "The game's status.",
	"httpapi.GameEntry.tick":             "The tick the game is at.",
	"httpapi.GameEntry.time":             "The tick's instant.",
	"httpapi.GameEntry.outcome":          "won or lost; null until the game ends.",
	"httpapi.GameEntry.reason":           "Why the game ended; null until it ends.",
	"httpapi.GameEntry.leased":           "Whether a lease holds the game: it was joined with a lease that has neither expired nor been ended by a leave.",
	"httpapi.GameEntry.created":          "The real time the game was created, RFC 3339 in UTC to the nanosecond, for ordering; for a game the server reloaded from its save at its start, the reload.",
	"httpapi.ScenarioRef.id":             "The scenario's id.",
	"httpapi.ScenarioRef.title":          "The scenario's title.",
	"httpapi.GameStatus.api":             "The API's version.",
	"httpapi.GameStatus.id":              "The game's id in the server.",
	"httpapi.GameStatus.status":          "The game's status.",
	"httpapi.GameStatus.tick":            "The tick the game is at.",
	"httpapi.GameStatus.time":            "The tick's instant.",
	"httpapi.GameStatus.speed":           "The game's speed.",
	"httpapi.GameStatus.lease":           "The lease a join with a lease started, to open the game's stream with (?lease=); absent otherwise.",
	"httpapi.Speed.target":               "The speed asked: 1, 10, 100, 1000, 10000 or max.",
	"httpapi.Speed.achieved":             "The speed achieved, in game seconds per real second.",
	"httpapi.WaitDocument.api":           "The API's version.",
	"httpapi.WaitDocument.reason":        "Why the wait returned.",
	"httpapi.WaitDocument.since":         "The tick the wait looked from: the alert changes and notices are those at or after it.",
	"httpapi.WaitDocument.tick":          "The tick the game is at.",
	"httpapi.WaitDocument.time":          "The tick's instant.",
	"httpapi.WaitDocument.status":        "The game's status.",
	"httpapi.WaitDocument.speed":         "The game's speed.",
	"httpapi.WaitDocument.alerts":        "The alerts firing, acknowledged or not.",
	"httpapi.WaitDocument.alert_changes": "The alert log's entries at or after since.",
	"httpapi.WaitDocument.notices":       "The notices at or after since.",
	"httpapi.Accepted.api":               "The API's version.",
	"httpapi.Accepted.tick":              "The tick the submission is stamped with.",

	"httpapi.NoticesDocument.api":        "The API's version.",
	"httpapi.NoticesDocument.tick":       "The tick the game is at when read: the next read's since.",
	"httpapi.NoticesDocument.notices":    "The notices at or after since, in order.",
	"httpapi.LedgerDocument.api":         "The API's version.",
	"httpapi.LedgerDocument.tick":        "The tick the game is at when read: the next read's since.",
	"httpapi.LedgerDocument.ledger":      "The cash entries at or after since, in order.",
	"httpapi.AlertLogDocument.api":       "The API's version.",
	"httpapi.AlertLogDocument.tick":      "The tick the game is at when read: the next read's since.",
	"httpapi.AlertLogDocument.alert_log": "The alert changes at or after since, in order.",
	"httpapi.AlertsDocument.api":         "The API's version.",
	"httpapi.AlertsDocument.tick":        "The tick the game is at when read.",
	"httpapi.AlertsDocument.alerts":      "The alert rules, in order, each with its alert's state.",
	"httpapi.AlertsDocument.limit":       "The alert rules the game holds at most.",
	"httpapi.AlertRule.observable":       "The condition's observable.",
	"httpapi.AlertRule.op":               "The condition's comparison, or =nodata for no data.",
	"httpapi.AlertRule.value":            "The condition's limit as written; null for no data.",
	"httpapi.AlertRule.acknowledged":     "Whether the alert is firing and acknowledged.",
	"httpapi.AlertRule.observed":         "The observable's value now: a number in its unit, money as a decimal string, null for no data.",
	"httpapi.AlertRule.since":            "The instant since which the alert is in its state: its rule's last change in the alert log, or its setting.",

	"httpapi.ScenariosDocument.api":       "The API's version.",
	"httpapi.ScenariosDocument.scenarios": "The scenarios a player can start, in id order: those that load; on a playtest server, its own.",
	"httpapi.ScenarioEntry.id":            "The scenario's id, to create a game of it with.",
	"httpapi.ScenarioEntry.title":         "Its title.",
	"httpapi.ScenarioEntry.start":         "The instant its games start at.",
	"httpapi.ScenarioEntry.end":           "The instant they end at.",
	"httpapi.ScenarioEntry.currency":      "The currency its amounts are in.",
	"httpapi.ScenarioEntry.briefing":      "Its briefing, which describes the company.",
	"httpapi.ScenarioEntry.objectives":    "Its objectives, in file order.",
	"view.ObjectiveSpec.index":            "The objective's place in the scenario, from 0.",
	"view.ObjectiveSpec.kind":             "Its kind.",
	"view.ObjectiveSpec.params":           "Its parameter block as the scenario's canonical JSON writes it, its keys in byte order.",
	"httpapi.ScenarioEntry.segments":      "Its segments active at the start, in file order.",
	"httpapi.ScenarioEntry.accounts":      "The accounts present at the start, its segments' in file order.",
	"httpapi.ScenarioEntry.sites":         "With a hardware block only: its sites, in file order.",
	"httpapi.ScenarioEntry.player_at":     "With a hardware block only: the site the player starts on; null when elsewhere.",
	"view.ListedSite.id":                  "The site's id.",
	"view.ListedSite.label":               "Its label.",
	"view.ListedSite.kind":                "Its kind, an open string. Known values: office, shared.",
	"view.ListedSite.travel":              "What going there takes, from anywhere.",
	"view.ListedSite.remote_hands":        "Its remote hands, with their cost; null when it has none.",
	"view.ListedSite.contractor":          "Its contractor, with the cost of an intervention; null when it has none.",
	"view.ListedSegment.id":               "The segment's id.",
	"view.ListedSegment.label":            "Its label.",
	"view.ListedSegment.kind":             "Its kind.",
	"view.ListedSegment.utc_offset":       "Its customers' fixed UTC offset, as the scenario writes it.",
	"view.ListedSegment.customers_start":  "Its customers at the start: its accounts, for a contract segment.",
	"view.ListedAccount.segment":          "The id of the contract segment it belongs to.",
	"view.ListedAccount.id":               "The account's id in its segment.",
	"view.ListedAccount.label":            "Its label.",
	"view.Mode.on":                        "The instant it is judged at: as written, or the kind's default, the end; left out when it has another mode.",
	"view.Mode.during":                    "The period it is held over: as written, or the kind's default, the whole game; left out when it has another mode.",
	"view.Mode.judged":                    "How a kind taking neither on nor during is judged: whole_game (survive), renewal (account_renews) or push (push_prospects_lost_at_most, over its push); left out otherwise.",
	"view.Mode.over":                      "Judged over a push: the push's period, from its start to the instant its last prospects arrive, once the push is announced; left out before, and for any other mode.",
	"view.Count.of":                       "A customer_count's customers at the start it counts against: its segment's (accounts, for a contract segment), every segment's without one; left out for any other kind.",
	"view.Count.floor":                    "A customer_count's: true when its at_least is at most of, a floor to keep; false when it asks more than the start, growth to reach. Left out for any other kind.",
	"view.Names.segment":                  "A push_prospects_lost_at_most's: its push's target segment, by its id, which names the push (a push has no label); left out for any other kind.",
	"view.Names.account_label":            "An account_renews': its account's label from the scenario, whether the account is held or not yet; left out for any other kind.",
	"view.Period.from":                    "The period's first instant.",
	"view.Period.to":                      "The instant it ends at, excluded.",

	"httpapi.NoticeEntry.n":             "The notice's index in the notices journal, from 1: a client re-reading from a tick it partly holds drops the entries it has by it.",
	"httpapi.LedgerEntry.n":             "The entry's index in the ledger journal, from 1: a client re-reading from a tick it partly holds drops the entries it has by it.",
	"httpapi.AlertEntry.n":              "The change's index in the alert log, from 1: a client re-reading from a tick it partly holds drops the entries it has by it.",
	"httpapi.NoticeEntry.tick":          "The tick the notice was emitted at.",
	"httpapi.NoticeEntry.time":          "The tick's instant.",
	"httpapi.NoticeEntry.kind":          "The notice's kind.",
	"httpapi.NoticeEntry.severity":      "Its severity.",
	"httpapi.NoticeEntry.text":          "The sentence the player reads.",
	"httpapi.NoticeEntry.fields":        "Its fields, in order.",
	"stream.NoticeField.name":           "The field's name.",
	"stream.NoticeField.value":          "Its value as text, in its canonical form.",
	"httpapi.LedgerEntry.tick":          "The tick the entry was booked at.",
	"httpapi.LedgerEntry.time":          "The tick's instant.",
	"httpapi.LedgerEntry.kind":          "The entry's kind.",
	"httpapi.LedgerEntry.subject":       "The id of the segment, box or expense line it is for.",
	"httpapi.LedgerEntry.description":   "The entry, for people.",
	"httpapi.LedgerEntry.amount":        "Its signed amount.",
	"httpapi.LedgerEntry.balance_after": "The cash once it is booked.",
	"httpapi.AlertEntry.tick":           "The tick the alert changed at.",
	"httpapi.AlertEntry.time":           "The tick's instant.",
	"httpapi.AlertEntry.rule":           "The rule's id.",
	"httpapi.AlertEntry.condition":      "The rule's condition, as set.",
	"httpapi.AlertEntry.state":          "The alert's new state; deleted when its rule was deleted.",
	"httpapi.AlertEntry.unit":           "The unit of the condition's observable.",
	"httpapi.AlertEntry.value":          "The condition's observable's value then: a number in its unit, money as a decimal string, null for no data.",

	"httpapi.History.api":        "The API's version.",
	"httpapi.History.observable": "The observable's name.",
	"httpapi.History.unit":       "Its unit.",
	"httpapi.History.samples":    "Its minute samples whose minute starts in [from, to), in order.",
	"httpapi.Sample.time":        "The minute's start.",
	"httpapi.Sample.value":       "The value at the minute's end: a number in the observable's unit, money as a decimal string, null for no data.",

	"view.Document.api":               "The state document's version.",
	"view.Document.view":              "The view the document is in.",
	"view.Document.tick":              "The tick the game is at.",
	"view.Document.time":              "The game's current instant.",
	"view.Document.start":             "The scenario's start, tick 0's instant.",
	"view.Document.end":               "The scenario's end.",
	"view.Document.status":            "The game's status.",
	"view.Document.until":             "The run-until bound in force; null when none.",
	"view.Document.held_by":           "The ids of the alert rules holding the speed at x1, in the order they were set; [] when none.",
	"view.Document.scenario":          "The scenario played.",
	"view.Document.objectives":        "The objectives, in file order, each with its status.",
	"view.Document.boxes":             "The boxes, in scenario order.",
	"view.Document.lines":             "The map's lines, in scenario order.",
	"view.Document.segments":          "The customer segments, in scenario order.",
	"view.Document.catalogue":         "What can be bought.",
	"view.Document.customers":         "The customers.",
	"view.Document.mrr":               "The monthly recurring revenue.",
	"view.Document.cash":              "The cash.",
	"view.Document.unbilled":          "The usage not yet billed.",
	"view.Document.costs":             "What the service costs each month: the scenario's recurring expenses and overdraft, constants and not observables, then each box's hosting price, the monthly totals and the hosting not yet billed.",
	"view.Document.alerts":            "The player's alert rules, in order, each with its alert's state.",
	"view.Document.result":            "The end-of-game result; null while the game runs.",
	"view.Document.omniscient":        "What the omniscient view adds; left out of the player view.",
	"view.ScenarioInfo.id":            "The scenario's id.",
	"view.ScenarioInfo.title":         "The scenario's title.",
	"view.ScenarioInfo.briefing":      "The briefing, which describes the company.",
	"view.ScenarioInfo.currency":      "The currency the amounts are in.",
	"view.Objective.index":            "The objective's place in the scenario, from 0.",
	"view.Objective.kind":             "Its kind.",
	"view.Objective.params":           "Its parameter block as the scenario's canonical JSON writes it, its keys in byte order.",
	"view.Objective.status":           "Its status.",
	"view.Size.id":                    "The size's id.",
	"view.Size.vcpu":                  "Its virtual CPUs.",
	"view.Size.ram_mb":                "Its memory, in MB.",
	"view.Size.disk_gb":               "Its disk, in GB.",
	"view.Size.price_per_month":       "Its monthly price.",
	"view.Box.id":                     "The box's id.",
	"view.Box.kind":                   "Its kind.",
	"view.Box.label":                  "Its label.",
	"view.Box.size":                   "The size it runs at.",
	"view.Box.action":                 "The action in progress the view shows on it: the player's own, or on a site box the rebuild, reinstall or boot the view shows; null when none.",
	"view.Box.metrics":                "Each observable its sensors grant, by short name (cpu, mem; disk on a box holding data and on a NAS): an integer percent, null for no data.",
	"view.Box.capacity_gb":            "On a box with a disk gauge (disk among its metrics): its disk's capacity, in GB: its size's disk, or on a site its array's usable capacity. Left out otherwise.",
	"view.Box.data":                   "Each data the box holds, by name and never by size; left out when it holds none.",
	"view.BoxData.id":                 "The data's id.",
	"view.BoxData.name":               "Its name, data.<id>, as policies and observables give it.",
	"view.BoxData.label":              "The name the player's view shows beside it: the data's label, its id when the scenario gives none.",
	"view.Document.lanes":             "Every lane, each traffic source's traffic along its call tree: each segment's journeys in scenario then file order (the player view leaves out a segment not active), then the workloads in file order. No number: a lane's figures are the omniscient stream's.",
	"view.Document.third_parties":     "The third parties outside the service, in file order; left out when the map has none.",
	"view.Lane.source":                "Where the lane's traffic comes from.",
	"view.Lane.journey":               "A segment's journey's id; left out for a segment's single journey and for a workload.",
	"view.Lane.workload":              "A workload's id; left out for a segment's journey.",
	"view.Lane.label":                 "The journey's or the workload's label; left out for a segment's single journey, which its segment's label names.",
	"view.Lane.route":                 "Each call of the lane's call tree, in call order.",
	"view.Lane.monitored":             "Whether a sensor gives the lane's figures: false, its dots decorative and marked not monitored.",
	"view.LaneSource.kind":            "segment, internal (a workload with no source) or third_party (a workload its third party sends).",
	"view.LaneSource.id":              "The segment's id, the workload's for internal traffic, or the third party's.",
	"view.LaneSource.label":           "Its label.",
	"view.RouteCall.step":             "The call's step id in its tree: its box's id when the scenario names none.",
	"view.RouteCall.box":              "The box it calls.",
	"view.RouteCall.from":             "The other end of the line it crosses: the calling box, or for the tree's first call the segment or third party it comes from; left out for internal traffic's first step, which no one calls.",
	"view.RouteCall.depth":            "Its depth in the call tree, 0 for the first call.",
	"view.ThirdParty.id":              "The third party's id.",
	"view.ThirdParty.label":           "Its label.",
	"view.BoxAction.kind":             "The action, an open string. Known values: restart, resize; on a site box rebuild, reinstall, boot.",
	"view.BoxAction.size":             "For a resize, the new size; left out otherwise.",
	"view.BoxAction.up_at":            "The instant the box is due up.",
	"view.BoxAction.started_tick":     "The tick it started at: the player's action's; for a boot, the tick the box began restarting.",
	"view.BoxAction.done_tick":        "The tick it completes at: up_at's tick.",
	"view.Line.from":                  "The box the line leaves.",
	"view.Line.to":                    "The box it reaches.",
	"view.Segment.id":                 "The segment's id.",
	"view.Segment.label":              "Its label.",
	"view.Segment.price_per_month":    "Its monthly price per customer.",
	"view.Segment.utc_offset":         "Its customers' fixed UTC offset, as the scenario writes it: a client shows times in the segment's local time from it.",
	"view.Segment.customers":          "Its customers: a contract segment's active accounts whose term has started.",
	"view.Segment.kind":               "Its kind.",
	"view.Segment.active":             "Whether it is active; a segment not yet active is left out of the player view.",
	"view.Segment.mrr":                "Its monthly recurring revenue, also the business observable <segment>.mrr.",
	"view.Segment.billing_period":     "An anniversary segment's billing period, month or year; left out for any other.",
	"view.Segment.annual_price":       "A yearly segment's price per customer per year; left out for any other.",
	"view.Segment.won":                "The customers won since the start: every customer who joined, whatever brought them.",
	"view.Segment.won_acquisition":    "Of won, those won by acquisition.",
	"view.Segment.won_push":           "Of won, those won from marketing pushes.",
	"view.Segment.won_offer":          "Of won, those brought by offers.",
	"view.Segment.lost_unhappy":       "The customers lost since the start, unhappy with the service.",
	"view.Segment.lost_other":         "The customers lost since the start, for other reasons.",
	"view.Segment.accounts":           "A contract segment's accounts, every one that has been in the game, in list order (the file's, then those offers added); left out for any other kind.",
	"view.Segment.customers_start":    "Its customers at the start: its accounts, for a contract segment; 0 for a segment an offer activated.",
	"view.Account.id":                 "The account's id in its segment.",
	"view.Account.label":              "Its label.",
	"view.Account.users":              "Its users, who make its traffic.",
	"view.Account.contract_value":     "Its contract value per year.",
	"view.Account.term_months":        "Its term, in months.",
	"view.Account.term_start":         "Its current term's start, which may be after now for an account an offer added.",
	"view.Account.renewal":            "An active account's renewal: its current term's end; left out once lost.",
	"view.Account.invoicing":          "How it is invoiced: annual, quarterly or monthly.",
	"view.Account.payment_terms_days": "The days it takes to pay an invoice.",
	"view.Account.outlook":            "An active account's outlook from its latest renewal_upcoming notice of the current term; left out before one, and once lost.",
	"view.Account.status":             "active, or lost.",
	"view.Account.lost_at":            "A lost account's instant of loss; left out while active.",
	"view.Account.cause":              "Why a lost account left; left out while active.",
	"view.Document.offers":            "Every offer that has opened, in opening order, open or answered; empty when none.",
	"view.Document.receivables":       "The open invoices.",
	"view.Document.upcoming":          "The cash movements due in the next 30 days that the company knows of, in date order; empty when none.",
	"view.Offer.id":                   "The offer's id: its event's.",
	"view.Offer.category":             "Its category.",
	"view.Offer.title":                "Its title.",
	"view.Offer.offer":                "What it offers, in words.",
	"view.Offer.requirements":         "What it requires, in words; left out when it says nothing.",
	"view.Offer.opened":               "The instant it opened.",
	"view.Offer.deadline":             "The instant it lapses unless answered.",
	"view.Offer.status":               "Its status.",
	"view.Offer.answered":             "The instant it was accepted, declined or lapsed; left out while open.",
	"view.Offer.effects":              "What accepting it does, in order: each effect's kind, its fields as the scenario gives them (an added objective's offsets resolved once accepted), and text, the server's sentence describing it.",
	"view.Receivables.total":          "The open invoices' total.",
	"view.Receivables.invoices":       "The open invoices, in the order they are paid.",
	"view.Invoice.segment":            "The contract segment's id.",
	"view.Invoice.account":            "The account's id.",
	"view.Invoice.amount":             "Its amount.",
	"view.Invoice.issued":             "The instant it was issued.",
	"view.Invoice.due":                "The instant it is due.",
	"view.Upcoming.date":              "The batch's instant, a 00:00 UTC.",
	"view.Upcoming.kind":              "The movement's kind. Known values: subscription_revenue, invoice_payment, recurring_expense, service_fee, hosting_charge; a later version may add others.",
	"view.Upcoming.subject":           "Its subject: a segment, account, expense line, part or box, by its id.",
	"view.Upcoming.label":             "The server's words for it.",
	"view.Upcoming.amount":            "Its amount, signed: positive in, negative out.",
	"view.Upcoming.estimate":          "Whether it is an estimate: subscription revenue and hosting.",
	"view.Expense.due":                "When it is paid: first_of_month or last_working_day.",
	"view.Catalogue.sizes":            "The sizes, in catalogue order.",
	"view.Costs.recurring_expenses":   "The recurring expense lines, in scenario order.",
	"view.Costs.overdraft":            "The overdraft allowed.",
	"view.Costs.boxes":                "Each box's monthly hosting price at its size, the new one from the start of a resize, in scenario order.",
	"view.Costs.hosting_per_month":    "The monthly hosting total: the sum of the boxes' prices.",
	"view.Costs.expenses_per_month":   "The monthly expenses total: the sum of the recurring expense lines.",
	"view.Costs.total_per_month":      "The total monthly cost: hosting, expenses and service fees.",
	"view.Costs.service_fees":         "With a hardware block only: a row per internet line and support contract paid for, in booking order; none for a line on a shared site, which the rent covers.",
	"view.Costs.unbilled":             "The hosting not yet billed this month.",
	"view.BoxCost.id":                 "The box's id.",
	"view.BoxCost.price_per_month":    "Its monthly hosting price; 0.00 for a box on a site.",
	"view.BoxCost.owned":              "true for a box on a site, owned and not billed hosting; left out otherwise.",
	"view.BoxCost.price_gb_month":     "Cloud object storage's price per GB-month, its monthly price being 0.00; left out for any other box.",
	"view.BoxCost.month_to_date":      "Cloud object storage's charge so far this month: the month's stored GB-days so far over its days, times the price per GB-month. Left out for any other box and before a day of the month is counted.",
	"view.BoxCost.estimate":           "true beside month_to_date: the charge so far is an estimate of the bill on the 1st. Left out otherwise.",
	"view.ServiceFee.subject":         "The line's id, or the box of the support contract.",
	"view.ServiceFee.label":           "The server's words: the model's label and its site's or box's.",
	"view.ServiceFee.amount":          "The monthly fee it pays.",

	"view.Document.sites":              "With a hardware block only: the sites, in scenario order.",
	"view.Document.player":             "With a hardware block only: where the player is.",
	"view.Document.inventory":          "With a hardware block only: each site's asset inventory, in scenario order.",
	"view.Document.shop":               "With a hardware block only: the shop, its part models and sizes.",
	"view.Document.suppliers":          "With a hardware block only: the suppliers, kept for the whole game.",
	"view.Document.tickets":            "With a hardware block only: every repair ticket of the game, in opening order.",
	"view.Supplier.id":                 "The supplier's id: its kind and what it is one per (landlord:<site>, isp:<model>, vendor:<model>).",
	"view.Supplier.kind":               "Its kind, an open string. Known values: landlord, isp, vendor.",
	"view.Supplier.label":              "Its label.",
	"view.Supplier.covers":             "What it covers.",
	"view.Supplier.clock":              "Its repair clock in the server's words.",
	"view.Supplier.business_hours":     "When its clock counts business hours: those of each site it covers, a ticket counting its part's site's; left out otherwise.",
	"view.Covers.sites":                "The sites it covers, by id, in scenario order.",
	"view.Covers.parts":                "The parts it covers, by id, in the game's part order.",
	"view.SiteHours.site":              "The site's id.",
	"view.SiteHours.from":              "Its business hours' start, local time.",
	"view.SiteHours.to":                "Their end, local time.",
	"view.Ticket.id":                   "The ticket's id, ticket-<n> from 1 in opening order.",
	"view.Ticket.supplier":             "The supplier it was opened with, by id.",
	"view.Ticket.part":                 "The part it is about, by id.",
	"view.Ticket.part_label":           "The part's label.",
	"view.Ticket.about":                "What the player said it is about: down, slow or other; null when not said.",
	"view.Ticket.opened":               "The instant it was opened.",
	"view.Ticket.status":               "Its status, an open string. Known values: open, resolved, no_fault_found, known_incident; a closed ticket's says how it ended.",
	"view.Ticket.expected_by":          "The instant it is expected by, from its supplier's clock.",
	"view.Ticket.known_incident_at":    "The instant it became a known incident; null when it did not.",
	"view.Ticket.closed":               "The instant it closed; null while open.",
	"view.Site.id":                     "The site's id.",
	"view.Site.label":                  "Its label.",
	"view.Site.kind":                   "Its kind, an open string. Known values: office, shared.",
	"view.Site.utc_offset":             "Its local time's UTC offset.",
	"view.Site.local_time":             "The game's instant in the site's local time, RFC 3339 with its offset.",
	"view.Site.business_hours":         "Its business hours, Monday to Friday, local time.",
	"view.Site.travel":                 "What going there takes, from anywhere.",
	"view.Site.remote_hands":           "Its remote hands, who act on it at once, with their cost; null when it has none.",
	"view.Site.contractor":             "Its contractor, with the cost of an intervention; null when it has none.",
	"view.Site.attended":               "Whether someone is on it: the player, or its remote hands.",
	"view.Site.known":                  "Whether its hardware's state is known: attended, or covered by the hardware_health sensor and reached.",
	"view.Hours.from":                  "Local HH:MM.",
	"view.Hours.to":                    "Local HH:MM.",
	"view.Travel.time":                 "Seconds.",
	"view.Travel.cost":                 "A trip's cost.",
	"view.Cost.cost":                   "An intervention's cost.",
	"view.PlayerPlace.site":            "The site the player is on; null when elsewhere or travelling.",
	"view.PlayerPlace.travelling":      "The site the player is travelling to; null when not travelling.",
	"view.PlayerPlace.arriving":        "The instant they arrive; null when not travelling.",
	"view.PlayerPlace.then":            "The actions waiting for their arrival, in the order they will apply.",
	"view.PlayerPlace.started_at":      "The site the player started on; null when they started elsewhere.",
	"view.Waiting.action":              "The action.",
	"view.Waiting.target":              "Its target's id.",
	"view.Waiting.at":                  "The arrival instant it applies at.",
	"view.Inventory.site":              "The site's id.",
	"view.Inventory.parts":             "Its installed parts, in the game's part order: the scenario's, then those installed in play.",
	"view.Inventory.arrays":            "Each site box's disk array, in scenario order.",
	"view.Inventory.power":             "Its power, an open string (known values: on, battery, off); null where not known.",
	"view.Inventory.battery_ends":      "On battery where its power is known, the instant its UPS runs out if the cut lasts; null otherwise.",
	"view.Inventory.spares":            "Its spares on the shelf, by model in the scenario's order.",
	"view.Inventory.orders":            "What is on its way to it: the orders in transit, then the lines subscribed and not yet installed.",
	"view.KindFields.capacity_gb":      "A disk's capacity, in GB.",
	"view.KindFields.medium":           "A disk's medium: hdd or ssd.",
	"view.KindFields.runtime":          "A UPS's runtime, in seconds.",
	"view.KindFields.class":            "An internet line's class: consumer, pro or enterprise.",
	"view.KindFields.provider":         "An internet line's or a support contract's provider.",
	"view.KindFields.repair":           "An internet line's repair clock, in the server's words.",
	"view.KindFields.response":         "A support contract's response clock, in the server's words.",
	"view.Part.id":                     "The part's id.",
	"view.Part.model":                  "Its model's id.",
	"view.Part.model_label":            "Its model's label.",
	"view.Part.label":                  "The part's label, naming its kind, id and where it is.",
	"view.Part.kind":                   "Its part kind.",
	"view.Part.price":                  "A part bought once: its model's price now; left out for an internet line.",
	"view.Part.monthly":                "An internet line only: the monthly fee it pays, fixed when it was subscribed; null on a shared site, whose rent covers it.",
	"view.Part.box":                    "The box it is in; null for a part of the site itself.",
	"view.Part.installed":              "The instant it was installed.",
	"view.Part.retires":                "Its expected retirement: installed plus its model's service life; null for a model without one.",
	"view.Part.status":                 "Its status, an open string (known values: working, failed); null where not known.",
	"view.Part.pending":                "The action waiting for the player's arrival on it; null when none.",
	"view.Part.failure_curve":          "Its model's failure curve for the preset, where the scenario discloses it; left out otherwise.",
	"view.Pending.action":              "The action.",
	"view.Pending.at":                  "The arrival instant it applies at.",
	"view.Array.box":                   "The box's id.",
	"view.Array.level":                 "Its array level.",
	"view.Array.state":                 "Its state, an open string (known values: ok, degraded, rebuilding, lost); null where not known.",
	"view.Array.rebuild":               "The rebuild in progress where known; null otherwise.",
	"view.Rebuild.progress":            "How far it is, in whole percent.",
	"view.Rebuild.ends":                "The instant it ends.",
	"view.Spare.model":                 "The model's id.",
	"view.Spare.model_label":           "Its label.",
	"view.Spare.count":                 "The spares on the shelf.",
	"view.Order.model":                 "The model's id.",
	"view.Order.model_label":           "Its label.",
	"view.Order.count":                 "How many: 1 for a line.",
	"view.Order.arriving":              "The instant it is delivered, or the line installed.",
	"view.FailureCurve.unit":           "Its rates' unit: afr, a percent a year, or per_year, outages a year.",
	"view.FailureCurve.bands":          "Its bands, in increasing age.",
	"view.CurveBand.from":              "The age the band starts at, in seconds.",
	"view.CurveBand.rate":              "Its rate, in the curve's unit.",
	"view.Shop.models":                 "The part models, in the scenario's order: those marked shown and more (every one, hidden too, in the omniscient view).",
	"view.Shop.sizes":                  "The sizes as the catalogue lists them, each with its mark.",
	"view.ShopModel.id":                "The model's id.",
	"view.ShopModel.label":             "Its label.",
	"view.ShopModel.kind":              "Its part kind.",
	"view.ShopModel.price":             "Its price now: at order, or a month for an internet line or a support contract.",
	"view.ShopModel.lead_time":         "Order to delivery, or to installation for a line, in seconds; left out for a kind that takes none.",
	"view.ShopModel.mark":              "Its shop mark: shown (orderable), more (not orderable, with its reason), or hidden (omniscient view only).",
	"view.ShopModel.reason":            "Why it cannot be bought, with more; left out otherwise.",
	"view.ShopModel.sites":             "The sites where it may be ordered or installed, by id.",
	"view.ShopModel.failure_curve":     "Its failure curve for the preset, where the scenario discloses it; left out otherwise.",
	"view.ShopSize.mark":               "Its shop mark: shown, more (never in a resize listing) or hidden (once in a box's resize list).",
	"view.ShopSize.reason":             "Why it cannot be had, with more; left out otherwise.",
	"view.OmniscientPart.hardware":     "With a hardware block only: the hardware's hidden state.",
	"view.OmniscientHardware.parts":    "Each part's status and next failure, in the game's part order.",
	"view.OmniscientHardware.rebuilds": "Each rebuild in progress and whether its unrecoverable-read-error draw hit.",
	"view.OmniscientHardware.boxes":    "Each box's cause, in scenario order.",
	"view.PartTruth.id":                "The part's id.",
	"view.PartTruth.status":            "Its status: working or failed.",
	"view.PartTruth.next_failure":      "The instant of its drawn failure; null for none before the end.",
	"view.RebuildDraw.box":             "The box's id.",
	"view.RebuildDraw.ure_hit":         "Whether the draw hit: the array is lost at the rebuild's end.",
	"view.BoxCause.id":                 "The box's id.",
	"view.BoxCause.cause":              "Why it is down or does not serve, an open string (known values: crash, part, power, unreachable, array_lost); null when it serves.",
	"view.Expense.id":                  "The expense line's id.",
	"view.Expense.label":               "Its label.",
	"view.Expense.amount":              "Its monthly amount.",
	"view.Alert.rule":                  "The rule's id.",
	"view.Alert.condition":             "The rule's condition, as set.",
	"view.Alert.state":                 "Its alert's state.",

	"session.Result.omniscient":                           "What the omniscient view adds; left out of the player view.",
	"view.Result.outcome":                                 "won or lost.",
	"view.Result.reason":                                  "Why the game ended.",
	"view.Result.failures":                                "The failures that lost it.",
	"view.Result.end":                                     "The instant the game ended.",
	"view.Result.cash":                                    "The cash at the end.",
	"view.Result.lowest_balance":                          "The lowest balance over the game.",
	"view.Result.unbilled":                                "The usage not yet billed at the end.",
	"view.Result.hardware_costs":                          "What owned hardware cost over the game; absent without a hardware block.",
	"view.HardwareCosts.purchases":                        "The parts bought.",
	"view.HardwareCosts.travel":                           "The trips to sites.",
	"view.HardwareCosts.interventions":                    "The interventions, remote hands and contractors together.",
	"view.HardwareCosts.service_fees":                     "The internet lines' and support contracts' monthly fees.",
	"view.Result.objectives":                              "Each objective's status at the end.",
	"view.Result.segments":                                "Each segment's figures.",
	"view.Result.mrr":                                     "The monthly recurring revenue at the end, in total.",
	"view.ObjectiveResult.index":                          "The objective's place in the scenario, from 0.",
	"view.ObjectiveResult.kind":                           "Its kind.",
	"view.ObjectiveResult.status":                         "Its status at the end.",
	"view.SegmentResult.id":                               "The segment's id.",
	"view.SegmentResult.customers_start":                  "Its customers at the start.",
	"view.SegmentResult.customers_end":                    "Its customers at the end.",
	"view.SegmentResult.won":                              "The customers won.",
	"view.SegmentResult.lost_unhappy":                     "The customers lost unhappy with the service.",
	"view.SegmentResult.lost_other":                       "The customers lost otherwise.",
	"view.SegmentResult.not_won":                          "The customers not won because of the service.",
	"view.SegmentResult.mrr_start":                        "Its monthly recurring revenue at the start.",
	"view.SegmentResult.mrr_end":                          "Its monthly recurring revenue at the end.",
	"view.SegmentResult.kind":                             "Its kind.",
	"view.SegmentResult.won_acquisition":                  "Of won, those won by acquisition.",
	"view.SegmentResult.won_push":                         "Of won, those won from marketing pushes.",
	"view.SegmentResult.won_offer":                        "Of won, those brought by offers.",
	"view.SegmentResult.accounts":                         "A contract segment's accounts with their outcomes, in list order; left out for any other kind.",
	"view.SegmentResult.renewed":                          "A contract segment's accounts renewed; left out for any other kind.",
	"view.SegmentResult.lost_accounts":                    "A contract segment's accounts lost; left out for any other kind.",
	"view.SegmentResult.pending":                          "A contract segment's accounts pending; left out for any other kind.",
	"view.AccountResult.id":                               "The account's id.",
	"view.AccountResult.label":                            "Its label.",
	"view.AccountResult.outcome":                          "renewed (in the game, not lost since), lost, pending (its renewal at or after the end, its renewal_upcoming given) or in_term.",
	"view.AccountResult.cause":                            "A lost account's cause; left out otherwise.",
	"view.OmniscientResult.reputation":                    "The company's reputation at the end.",
	"view.OmniscientSegment.remembered":                   "Its remembered satisfaction at the end.",
	"view.OmniscientResult.segments":                      "Each segment's hidden figures.",
	"view.OmniscientSegment.id":                           "The segment's id.",
	"view.OmniscientSegment.satisfaction":                 "Its satisfaction at the end.",
	"view.OmniscientSegment.bad_service_customer_minutes": "Its customer-minutes of bad service over the game.",

	"view.OmniscientPart.seed":               "The scenario's seed.",
	"view.OmniscientPart.gm_notes":           "The scenario's notes for the game master.",
	"view.OmniscientPart.boxes":              "Each box's whole state.",
	"view.OmniscientPart.events":             "The scenario's events, each with its drawn tick and its outcome.",
	"view.OmniscientPart.observables":        "Each omniscient-only observable by its name: a number, null for no data.",
	"view.OmniscientPart.result":             "What the omniscient result adds; null while the game runs.",
	"view.OmniscientPart.segments":           "Each segment's hidden figures, every segment's, in scenario order.",
	"view.OmniscientPart.reputation":         "The company's reputation.",
	"view.OmniscientSegmentState.id":         "The segment's id.",
	"view.OmniscientSegmentState.remembered": "Its remembered satisfaction.",
	"view.OmniscientSegmentState.worst":      "Its worst episode remembered.",
	"view.OmniscientSegmentState.grievances": "Its grievances.",
	"view.OmniscientSegmentState.not_won":    "Its customers not won since the start.",
	"view.BoxStatus.id":                      "The box's id.",
	"view.BoxStatus.state":                   "Its state. Known values: up, down, restarting, resizing; a later version may add others.",
	"view.BoxStatus.size":                    "The size it runs at.",
	"view.BoxStatus.billed_size":             "The size it is billed at: the new one from a resize's start.",
	"view.BoxStatus.own_action":              "The player's own restart or resize is in progress.",
	"view.BoxStatus.pending_tick":            "The tick of its pending completion; null when none.",
	"view.Event.id":                          "The event's id.",
	"view.Event.kind":                        "Its kind.",
	"view.Event.target":                      "The box it strikes.",
	"view.Event.expect":                      "What the scenario declares of it.",
	"view.Event.tick":                        "Its drawn tick.",
	"view.Event.time":                        "The tick's instant.",
	"view.Event.outcome":                     "Its outcome so far.",

	"avail.Listing.api":              "The listing's version.",
	"avail.Listing.tick":             "The tick the game is at.",
	"avail.Listing.actions":          "The actions the player may take now: boxes in scenario order, then sites in file order, then parts in the part list's order, then open offers, kinds in the scenario's availability order on each. Empty once the game has ended.",
	"avail.Listing.more_locked":      "Some action of the build is locked by the scenario.",
	"avail.ListedAction.kind":        "The action.",
	"avail.ListedAction.target":      "The box, site or part it acts on, or the offer it answers, by its id.",
	"avail.ListedAction.target_kind": "What target names: box, offer, site or part.",
	"avail.ListedAction.label":       "The action, for people.",
	"avail.ListedAction.params":      "Its parameters by name, each with the choices it takes; {} when there is none.",
	"avail.ListedAction.supplier":    "open_ticket's: the part's supplier, who the repair ticket goes to. Left out for any other action.",
	"avail.ListedAction.expected_by": "open_ticket's: the instant the repair ticket would be expected by, opened now, from the supplier's clock. Left out for any other action.",
	"avail.ListedAction.cost":        "open_ticket's: what the repair ticket costs, 0.00. Left out for any other action.",
	"avail.ListedAction.cost_note":   "open_ticket's: why the cost is what it is, included (the line's and the contract's fees, and the landlord's rent, cover it). Left out for any other action.",
	"avail.ListedAction.disk_in_use": "resize's, on a box with a disk gauge: its disk in use as the gauge's last reading gives it. Left out otherwise.",
	"avail.DiskInUse.percent":        "The box's disk gauge's last reading, an integer percent; null for no data.",
	"avail.DiskInUse.used_gb":        "The GB that reading stands for of the box's disk: percent times disk_gb over 100; null for no data.",
	"avail.DiskInUse.disk_gb":        "The box's disk now, in GB.",
	"avail.Option.too_small":         "resize's: true on a size whose disk cannot hold the box's disk in use (refused disk_too_small); left out otherwise, and on every size while the reading is no data.",
	"avail.Supplier.id":              "The supplier's id: its kind, a colon, then its shared site's or its model's id (landlord:office, isp:isp-pro, vendor:support-nbd).",
	"avail.Supplier.kind":            "The supplier's kind: landlord, isp or vendor; an open string.",
	"avail.Supplier.label":           "The supplier's name, for people.",
	"avail.ParamChoice.type":         "enum, or the parameter's registry type's name.",
	"avail.ParamChoice.values":       "An enum's values, each an object with its id first: a size with its figures, a doer (by) with its delay and cost, any other value with its id alone; left out for any other type.",
	"avail.ParamChoice.optional":     "The parameter may be left out: by then takes its first value, the default doer; any other is then not given. Left out when the parameter is required.",
	"avail.Option.id":                "The value's id: a size's, a part model's, a doer's (self, remote_hands, contractor), or an enum's value (open_ticket's about: down, slow, other).",
	"avail.Option.label":             "A part model's label.",
	"avail.Option.price":             "A part model's price in the shop now: per part, or per month for an internet line.",
	"avail.Option.lead_time":         "A part model's lead time in the shop now, in whole seconds: order to delivery, or a line's subscription to its installation.",
	"avail.Option.max_count":         "order_part's: the most parts of the model the order may take now, 10 or what is left under 20 at the site; count must not exceed it.",
	"avail.Option.vcpu":              "A size's virtual CPUs.",
	"avail.Option.ram_mb":            "A size's memory, in MB.",
	"avail.Option.disk_gb":           "A size's disk, in GB.",
	"avail.Option.price_per_month":   "A size's monthly price.",
	"avail.Option.delay":             "A doer's whole seconds until the action applies: 0 at once, the travel time (or what is left of it) for the player from afar.",
	"avail.Option.cost":              "A doer's cost: the intervention's, the trip's for the player from afar, 0.00 for the player on site or on their way there.",

	"httpapi.errorDocument.api":     "The API's version.",
	"httpapi.errorDocument.code":    "The refusal's stable code.",
	"httpapi.errorDocument.message": "What was refused and why, for people.",
	"httpapi.errorDocument.path":    "The path of what was refused, where it applies.",
	"httpapi.errorDocument.result":  "For game_ended only: the ended game's result.",

	"httpapi.createBody.scenario":          "The id of a scenario the server holds.",
	"httpapi.createBody.scenario_document": "A scenario document, as JSON; author servers only.",
	"httpapi.createBody.save":              "A save document; author servers only.",
	"httpapi.speedBody.speed":              "The speed: 1, 10, 100, 1000 or 10000 as a number, or max.",
	"httpapi.speedBody.until":              "For max only: the bound to run until, an RFC 3339 instant or month-end, the default.",
	"view.BoxData.targets":                 "The data's tier: the RPO and the RTO the business asks, in seconds, each absent for none; absent when the scenario gives no tier.",
	"view.Targets.rpo_seconds":             "The tier's RPO, the most data worth of time the business accepts to lose, in seconds.",
	"view.Targets.rto_seconds":             "The tier's RTO, the longest the business accepts to wait for a restore, in seconds.",
	"view.Box.encrypted":                   "True from the tick ransomware's ransom note is given until an image restore or a reinstall clears it; absent otherwise.",
	"view.Document.durability":             "The backups, with the durability section only: policies, copies, restores, outcomes, removable disks and the egress.",
	"view.Durability.policies":             "The backup policies, in creation order, each with its estimate, run reports and next run.",
	"view.Durability.copies":               "The copies kept, in the order they were made, as the player may know them: never whether one is usable.",
	"view.Durability.restores":             "The restores, tests, image restores and reinstalls in progress, in box order.",
	"view.Durability.restore_outcomes":     "The outcomes of the last 64 restores and tests that ended, oldest first.",
	"view.Durability.disks":                "The removable disks, in the part list's order, with the copy each holds and where it is.",
	"view.Durability.egress":               "The month's egress so far.",
	"view.Policy.id":                       "The policy's id.",
	"view.Policy.settings":                 "The policy's settings, named as set_policy's parameters.",
	"view.Policy.saved":                    "The instant the policy was last saved; absent for one of the starting state not saved since.",
	"view.Policy.estimate":                 "The policy's estimate, a projection from the game as it is now.",
	"view.Policy.next_run":                 "The instant of the next scheduled run; absent for a continuous policy.",
	"view.Policy.running":                  "The run in progress, with its progress share; absent when none runs.",
	"view.Policy.window":                   "A continuous policy's restorable window, shown in place of a progress share; absent for another policy or while there is none.",
	"view.Policy.reports":                  "The policy's last runs' reports, oldest first.",
	"view.PolicySettings.what":             "What the policy protects: data.<id>, image.<box> or copies.<policy>.",
	"view.PolicySettings.kind":             "full, incremental or continuous.",
	"view.PolicySettings.method":           "image or dump, for a database's data.",
	"view.PolicySettings.full_every":       "An incremental policy's full copy, every so often; absent for another kind.",
	"view.PolicySettings.every":            "How often a full or incremental policy runs; absent for a continuous one.",
	"view.PolicySettings.at":               "The UTC time of day, HH:MM, the runs are scheduled from; absent for a continuous policy.",
	"view.PolicySettings.where":            "The targets, in order: an object storage box, a database box, the source's box or removable.<box>.",
	"view.PolicySettings.retention":        "How long copies are kept.",
	"view.PolicySettings.object_lock":      "How long a copy on object storage cannot be deleted; absent for none.",
	"view.PolicySettings.throttle_mb_s":    "The rate a run asks of its source, in MB/s; absent for the source disk's own.",
	"view.PolicySettings.test_every":       "How often the latest copy is tested; absent for none.",
	"view.PolicySettings.test_into":        "The box a test restores into; absent for none.",
	"view.PolicySettings.carry_to":         "The site a courier carries each written removable disk to; absent for none.",
	"view.RunProgress.target":              "The target the run is writing.",
	"view.RunProgress.started":             "The instant the run started.",
	"view.RunProgress.progress":            "The share of the run's expected size already moved, from 0 to 1: the backup tool's own report.",
	"view.Window.from":                     "The oldest point in time a restore can reach.",
	"view.Window.to":                       "The close of the last log segment shipped whole.",
	"view.RunReport.start":                 "The run's start; a skipped run's scheduled instant.",
	"view.RunReport.end":                   "The run's end.",
	"view.RunReport.gb":                    "The run's size in GB, the backup tool's own report.",
	"view.RunReport.outcome":               "succeeded, failed, skipped or stopped.",
	"view.RunReport.reason":                "A failure's reason; absent otherwise.",
	"view.RunReport.target":                "A failure's target; absent otherwise.",
	"view.Estimate.projection":             "Always true: the figures are a projection, not a promise.",
	"view.Estimate.run_gb":                 "What a run moves, in GB.",
	"view.Estimate.source_mb_s":            "The source disk's rate, in MB/s.",
	"view.Estimate.asked_mb_s":             "The rate a run asks of the source, in MB/s.",
	"view.Estimate.disk_seconds":           "The run's duration at the asked rate, in seconds; null when it cannot end.",
	"view.Estimate.restore_seconds":        "A restore from the latest copy at the first target, untested, at today's rates with nothing else moving, in seconds; null when it cannot end.",
	"view.Estimate.worst_rpo_seconds":      "The worst-case RPO, in seconds.",
	"view.Estimate.targets":                "Each target's lines, in the policy's order.",
	"view.TargetEstimate.target":           "The target.",
	"view.TargetEstimate.copies":           "The copies kept there under retention.",
	"view.TargetEstimate.gb":               "The space they take, in GB.",
	"view.TargetEstimate.free_gb":          "The target's free space now, in GB; null for no limit.",
	"view.TargetEstimate.storage_monthly":  "What the copies cost a month on cloud object storage.",
	"view.TargetEstimate.egress_gb":        "What a run takes out of the cloud to reach the target, in GB.",
	"view.TargetEstimate.egress_per_run":   "What that egress costs a run.",
	"view.TargetEstimate.line_mb_s":        "The slowest line on the way, in MB/s; null for none (a local copy).",
	"view.TargetEstimate.line_seconds":     "The transfer's duration over that line, in seconds; null when it cannot end.",
	"view.Copy.policy":                     "The policy that made the copy.",
	"view.Copy.what":                       "What it protects.",
	"view.Copy.target":                     "Where it is kept.",
	"view.Copy.at":                         "Its point in time.",
	"view.Copy.gb":                         "Its size in GB.",
	"view.Copy.locked_until":               "The instant its lock ends; absent for none.",
	"view.Copy.test":                       "untested, proved or failed: the outcome of the last test; whether an untested copy is usable stays hidden.",
	"view.Copy.disk":                       "On a removable disk, the disk's part id.",
	"view.Copy.site":                       "The site that disk rests at; absent in its box.",
	"view.Copy.carried_to":                 "The site a courier carries that disk to; absent for none.",
	"view.Restore.box":                     "The box the restore runs on.",
	"view.Restore.what":                    "What it restores: data.<id> or image.<box>.",
	"view.Restore.mode":                    "full, partial or point_in_time.",
	"view.Restore.phase":                   "start, fetch, copy, log or replay.",
	"view.Restore.test":                    "Whether it is a test.",
	"view.Restore.progress":                "The share of the copy already moved, from 0 to 1.",
	"view.Restore.paused":                  "Whether the copy is paused, a line or the copy's target being down.",
	"view.Restore.policy":                  "The copy it reads, as the restore named it; absent for a reinstall.",
	"view.Restore.from":                    "The copy it reads, as the restore named it; absent for a reinstall.",
	"view.Restore.at":                      "The copy it reads, as the restore named it; absent for a reinstall.",

	"avail.RestoreOffer.reinstall_seconds": "The reinstall's duration in seconds, the box's reinstall_time; absent when reinstall is false.",
	"view.Restore.expected_end":            "The instant the restore is expected to end, worked out on each read from where it stands, at nominal rates from now; absent when the end is not known (a phase with no rate).",
	"view.RemovableDisk.part":              "The disk's part id.",
	"view.RemovableDisk.box":               "The box the disk belongs to.",
	"view.RemovableDisk.at":                "The site it rests at; absent in its box.",
	"view.RemovableDisk.policy":            "The policy of the copy it holds; absent for none.",
	"view.RemovableDisk.point":             "The copy's point in time; absent for none.",
	"view.RemovableDisk.carried_to":        "The site a courier carries it to; absent for none.",
	"view.RemovableDisk.arrives":           "When the courier arrives; absent for none.",
	"view.RemovableDisk.offline":           "Whether the disk is away from its box.",
	"view.Egress.used_gb":                  "The GB that left the cloud for a site this calendar month.",
	"view.Egress.free_gb":                  "The free GB a month gives.",
	"view.Egress.per_gb":                   "The price of a GB past the free ones.",
	"view.Egress.charged":                  "Whether the free GB are used up: egress is now charged.",
	"view.OmniscientPart.durability":       "The backups' hidden state, with the durability section only.",
	"avail.ListedAction.restore":           "A restore's offer: the choices of its parameters on this box.",
	"avail.ListedAction.policy":            "set_policy's offer: exactly what it would accept in the game's state now. Left out for any other action.",
	"avail.PolicyOffer.whats":              "Each what a policy may protect now: every data, every server's and database's image, the copies of every policy.",
	"avail.PolicyOffer.sites":              "The sites a removable target may be carried to (carry_to); empty without a hardware block.",
	"avail.PolicyOffer.max_policies":       "The policy cap.",
	"avail.PolicyOffer.limit_reached":      "Whether the game holds that many policies: a creation is then refused too_many_policies.",
	"avail.PolicyWhat.what":                "data.<id>, image.<box> or copies.<policy>.",
	"avail.PolicyWhat.kinds":               "The kinds it may take: full for an image or copies; for a data, full and incremental, and continuous once a full or incremental policy is on that data.",
	"avail.PolicyWhat.methods":             "The methods it may take: image and dump for a data, image otherwise.",
	"avail.PolicyWhat.where":               "The targets it may take, in order: object storage boxes, database boxes other than the source, the source's own box, then removable.<box> for every site box.",
	"avail.PolicyWhat.test_into":           "The boxes a test may restore into: of the source's kind, not the source; for copies, the box holding what that policy protects.",
	"avail.PolicyWhat.source_mb_s":         "The source disk's rate in MB/s, the throttle's default and the estimate's source_mb_s; null for none.",
	"avail.ParamChoice.min":                "set_policy's: the parameter's lower bound as the registry writes it; absent for none.",
	"avail.ParamChoice.max":                "set_policy's: the parameter's upper bound as the registry writes it; absent for none.",
	"avail.ParamChoice.unit":               "set_policy's: what a number counts; absent for a duration, whose bounds carry their unit.",
	"avail.ParamChoice.max_items":          "set_policy's: the most items a list takes; absent for none.",
	"avail.ParamChoice.presets":            "set_policy's: the durations the editor offers; the server still takes any value within the bounds.",
	"view.Policy.broken":                   "True while a broken backup on what the policy protects is revealed and not ended; absent otherwise.",
	"view.Policy.shipping":                 "A continuous policy's shipping state: shipping, or stopped from the shipping_stopped notice until the shipping_caught_up one; absent for another policy.",
	"avail.RestoreOffer.whats":             "What the box's restore may restore: the data it holds, and, down for a lost array or encryption, its image when a copy looks usable.",
	"avail.RestoreOffer.reinstall":         "Whether the box can be reinstalled: a restore with what: image.<box> alone.",
	"avail.RestoreWhat.what":               "data.<id> or image.<box>.",
	"avail.RestoreWhat.modes":              "The modes that apply: full always, partial only for a data with a lost share the team told of, point_in_time only with a restorable window.",
	"avail.RestoreWhat.copies":             "The copies a restore may read, each named by policy, at and from.",
	"avail.RestoreWhat.windows":            "The restorable windows of the continuous policies, for point_in_time.",
	"avail.RestoreWhat.tests":              "The boxes that can take a test (into): same kind, up, with room, not the source.",
	"avail.RestoreCopy.policy":             "The restore's policy parameter.",
	"avail.RestoreCopy.from":               "The restore's from parameter: the copy's target.",
	"avail.RestoreCopy.at":                 "The restore's at parameter: the copy's point in time.",
	"avail.RestoreCopy.gb":                 "The copy's size in GB.",
	"avail.RestoreCopy.locked_until":       "The instant its lock ends; absent for none.",
	"avail.RestoreCopy.test":               "untested, proved or failed; whether an untested copy is usable stays hidden.",
	"avail.RestoreCopy.disk":               "On a removable disk, the disk's part id.",
	"avail.RestoreCopy.site":               "The site that disk rests at; absent in its box.",
	"avail.RestoreCopy.carried_to":         "The site a courier carries that disk to; absent for none.",
	"avail.RestoreWindow.policy":           "The continuous policy.",
	"avail.RestoreWindow.from":             "The oldest point in time a restore can reach.",
	"avail.RestoreWindow.to":               "The close of the last log segment shipped whole.",
	"avail.RestoreWindow.targets":          "The targets holding a full copy of the data a point in time reads first (from).",
	"httpapi.actBody.kind":                 "The action, a kind of the actions listing.",
	"httpapi.actBody.target":               "The box it acts on, or the offer it answers, by its id.",
	"httpapi.actBody.params":               "Its parameters by name; none when left out.",
	"httpapi.estimateBody.target":          "The id of the policy the settings would replace; absent for a new policy.",
	"httpapi.estimateBody.params":          "set_policy's parameters by name: the settings to estimate; create changes nothing, delete is refused.",
	"httpapi.alertBody.rule":               "The new rule's id.",
	"httpapi.alertBody.condition":          "Its condition.",
	"httpapi.joinBody.lease":               "true to start a lease: the server leaves the game once no stream has held it for 30 seconds. A join without it, or with false, has no lease.",
}

func apiConst() []any { return []any{"type", "integer", "const", API} }

func tick() []any { return []any{"type", "integer", "minimum", 0} }

func count() []any { return []any{"type", "integer", "minimum", 0} }

func instant() []any { return []any{"type", "string", "pattern", instantSyntax} }

func amount() []any { return []any{"type", "string", "pattern", moneySyntax} }

// nullable is a string schema's key-value pairs admitting null too.
func nullable(kv []any) []any {
	out := append([]any{}, kv...)
	out[1] = []string{"string", "null"}
	return out
}

func oneOfStrings(values []string) []any { return []any{"type", "string", "enum", values} }

// overrides are the fields whose schema says more than their Go type.
var overrides = map[string][]any{
	"httpapi.GameRef.api":               apiConst(),
	"httpapi.Listing.api":               apiConst(),
	"httpapi.GameEntry.status":          oneOfStrings(statuses),
	"httpapi.GameEntry.tick":            tick(),
	"httpapi.GameEntry.time":            instant(),
	"httpapi.GameEntry.outcome":         {"type", []string{"string", "null"}, "enum", []any{"won", "lost", nil}},
	"httpapi.GameEntry.created":         {"type", "string", "pattern", createdSyntax},
	"httpapi.GameStatus.api":            apiConst(),
	"httpapi.GameStatus.status":         oneOfStrings(statuses),
	"httpapi.GameStatus.tick":           tick(),
	"httpapi.GameStatus.time":           instant(),
	"httpapi.GameStatus.lease":          {"type", "string", "pattern", leaseSyntax},
	"httpapi.Speed.target":              oneOfStrings(speedTargets),
	"httpapi.WaitDocument.api":          apiConst(),
	"httpapi.WaitDocument.reason":       oneOfStrings([]string{"alert", "offer", "arrived", "ended", "until_reached", "stopped", "timeout"}),
	"httpapi.WaitDocument.since":        tick(),
	"httpapi.WaitDocument.tick":         tick(),
	"httpapi.WaitDocument.time":         instant(),
	"httpapi.WaitDocument.status":       oneOfStrings(statuses),
	"httpapi.Accepted.api":              apiConst(),
	"httpapi.Accepted.tick":             tick(),
	"httpapi.NoticesDocument.api":       apiConst(),
	"httpapi.NoticesDocument.tick":      tick(),
	"httpapi.LedgerDocument.api":        apiConst(),
	"httpapi.LedgerDocument.tick":       tick(),
	"httpapi.AlertLogDocument.api":      apiConst(),
	"httpapi.AlertLogDocument.tick":     tick(),
	"httpapi.AlertsDocument.api":        apiConst(),
	"httpapi.AlertsDocument.tick":       tick(),
	"httpapi.AlertsDocument.limit":      {"type", "integer", "const", AlertLimit},
	"httpapi.AlertRule.op":              oneOfStrings([]string{"<", "<=", ">", ">=", "=nodata"}),
	"httpapi.AlertRule.value":           {"type", []string{"string", "null"}},
	"httpapi.AlertRule.observed":        {"type", []string{"number", "string", "null"}},
	"httpapi.AlertRule.since":           instant(),
	"httpapi.ScenariosDocument.api":     apiConst(),
	"httpapi.ScenarioEntry.start":       instant(),
	"httpapi.ScenarioEntry.end":         instant(),
	"view.ObjectiveSpec.index":          count(),
	"view.ObjectiveSpec.params":         {"type", "object"},
	"httpapi.NoticeEntry.n":             {"type", "integer", "minimum", 1},
	"httpapi.LedgerEntry.n":             {"type", "integer", "minimum", 1},
	"httpapi.AlertEntry.n":              {"type", "integer", "minimum", 1},
	"httpapi.NoticeEntry.tick":          tick(),
	"httpapi.NoticeEntry.time":          instant(),
	"httpapi.NoticeEntry.severity":      oneOfStrings([]string{"info", "warning", "critical"}),
	"httpapi.NoticeEntry.kind":          oneOfStrings(noticeKindNames()),
	"httpapi.LedgerEntry.tick":          tick(),
	"httpapi.LedgerEntry.time":          instant(),
	"httpapi.LedgerEntry.amount":        amount(),
	"httpapi.LedgerEntry.balance_after": amount(),
	"httpapi.AlertEntry.tick":           tick(),
	"httpapi.AlertEntry.time":           instant(),
	"httpapi.AlertEntry.state":          oneOfStrings(alertStates),
	"httpapi.AlertEntry.unit":           oneOfStrings(units),
	"httpapi.AlertEntry.value":          {"type", []string{"number", "string", "null"}},
	"httpapi.History.api":               apiConst(),
	"httpapi.History.unit":              oneOfStrings(units),
	"httpapi.Sample.time":               instant(),
	"httpapi.Sample.value":              {"type", []string{"number", "string", "null"}},

	"view.Document.api":                   apiConst(),
	"view.Document.view":                  oneOfStrings([]string{"player", "omniscient"}),
	"view.Document.tick":                  tick(),
	"view.Document.time":                  instant(),
	"view.Document.start":                 instant(),
	"view.Document.end":                   instant(),
	"view.Document.status":                oneOfStrings([]string{"running", "ended"}),
	"view.Document.until":                 {"type", []string{"string", "null"}, "pattern", instantSyntax},
	"view.Document.customers":             count(),
	"view.Document.mrr":                   amount(),
	"view.Document.cash":                  amount(),
	"view.Document.unbilled":              amount(),
	"view.Objective.index":                count(),
	"view.Objective.params":               {"type", "object"},
	"view.Objective.status":               oneOfStrings([]string{"pending", "met", "failed", "unresolved"}),
	"view.Size.price_per_month":           amount(),
	"view.Box.metrics":                    {"type", "object", "additionalProperties", newObj("type", []string{"integer", "null"})},
	"view.BoxAction.up_at":                instant(),
	"view.Policy.saved":                   instant(),
	"view.Policy.next_run":                instant(),
	"view.RunProgress.started":            instant(),
	"view.Window.from":                    instant(),
	"view.Window.to":                      instant(),
	"view.RunReport.start":                instant(),
	"view.RunReport.end":                  instant(),
	"view.Copy.at":                        instant(),
	"view.Copy.locked_until":              instant(),
	"view.RestoreOutcome.time":            instant(),
	"view.RestoreOutcome.at":              instant(),
	"view.Restore.at":                     instant(),
	"view.RemovableDisk.point":            instant(),
	"view.RemovableDisk.arrives":          instant(),
	"view.OmniscientCopy.at":              instant(),
	"avail.RestoreCopy.at":                instant(),
	"avail.RestoreCopy.locked_until":      instant(),
	"avail.RestoreWindow.from":            instant(),
	"avail.RestoreWindow.to":              instant(),
	"view.Copy.test":                      oneOfStrings([]string{"untested", "proved", "failed"}),
	"avail.RestoreCopy.test":              oneOfStrings([]string{"untested", "proved", "failed"}),
	"view.RunReport.outcome":              oneOfStrings([]string{"succeeded", "failed", "skipped", "stopped"}),
	"view.RestoreOutcome.mode":            oneOfStrings([]string{"full", "partial", "point_in_time"}),
	"view.Restore.mode":                   oneOfStrings([]string{"full", "partial", "point_in_time"}),
	"view.Restore.phase":                  oneOfStrings([]string{"start", "fetch", "copy", "log", "replay"}),
	"view.OmniscientTransfer.kind":        oneOfStrings([]string{"run", "shipping", "restore", "replay"}),
	"view.PolicySettings.kind":            oneOfStrings([]string{"full", "incremental", "continuous"}),
	"view.PolicySettings.method":          oneOfStrings([]string{"image", "dump"}),
	"view.TargetEstimate.storage_monthly": amount(),
	"view.TargetEstimate.egress_per_run":  amount(),
	"view.BoxAction.started_tick":         tick(),
	"view.BoxAction.done_tick":            tick(),
	"view.Segment.price_per_month":        amount(),
	"view.Segment.utc_offset":             {"type", "string", "pattern", utcOffsetSyntax},
	"view.Segment.customers":              count(),
	"view.Costs.overdraft":                amount(),
	"view.Costs.hosting_per_month":        amount(),
	"view.Costs.expenses_per_month":       amount(),
	"view.Costs.total_per_month":          amount(),
	"view.Costs.unbilled":                 amount(),
	"view.BoxCost.price_per_month":        amount(),
	"view.BoxCost.price_gb_month":         {"type", "string", "pattern", exactSyntax},
	"view.BoxCost.month_to_date":          amount(),
	"view.BoxCost.estimate":               {"type", "boolean", "const", true},
	"view.Box.capacity_gb":                count(),
	"view.RouteCall.depth":                count(),
	"view.Lane.monitored":                 {"type", "boolean"},
	"view.LaneSource.kind":                oneOfStrings([]string{"segment", "internal", "third_party"}),
	"avail.DiskInUse.percent":             {"type", []string{"integer", "null"}, "minimum", 0, "maximum", 100},
	"avail.DiskInUse.used_gb":             {"type", []string{"number", "null"}, "minimum", 0},
	"avail.DiskInUse.disk_gb":             count(),
	"avail.Option.too_small":              {"type", "boolean", "const", true},
	"view.Expense.amount":                 amount(),
	"view.Expense.due":                    oneOfStrings([]string{"first_of_month", "last_working_day"}),

	"view.Segment.mrr":             amount(),
	"view.Segment.billing_period":  oneOfStrings([]string{"month", "year"}),
	"view.Segment.annual_price":    amount(),
	"view.Segment.won":             count(),
	"view.Segment.won_acquisition": count(),
	"view.Segment.won_push":        count(),
	"view.Segment.won_offer":       count(),
	"view.Segment.lost_unhappy":    count(),
	"view.Segment.lost_other":      count(),
	"view.Account.contract_value":  amount(),
	"view.Account.term_start":      instant(),
	"view.Account.renewal":         instant(),
	"view.Account.invoicing":       oneOfStrings([]string{"annual", "quarterly", "monthly"}),
	"view.Account.outlook":         oneOfStrings([]string{"on_track", "at_risk"}),
	"view.Account.status":          oneOfStrings([]string{"active", "lost"}),
	"view.Account.lost_at":         instant(),
	"view.Account.cause":           oneOfStrings([]string{"unhappy", "other"}),
	"view.Offer.opened":            instant(),
	"view.Offer.deadline":          instant(),
	"view.Offer.status":            oneOfStrings([]string{"open", "accepted", "declined", "lapsed"}),
	"view.Offer.answered":          instant(),
	"view.Offer.effects": {"type", "array", "items", newObj("type", "object",
		"properties", newObj("kind", newObj("type", "string"), "text", newObj("type", "string")),
		"required", []string{"kind", "text"})},
	"view.Receivables.total":             amount(),
	"view.Invoice.amount":                amount(),
	"view.Invoice.issued":                instant(),
	"view.Invoice.due":                   instant(),
	"view.Upcoming.date":                 instant(),
	"view.Upcoming.kind":                 {"type", "string"},
	"view.Upcoming.amount":               amount(),
	"view.Mode.on":                       instant(),
	"view.Mode.judged":                   oneOfStrings([]string{"whole_game", "renewal", "push"}),
	"view.Count.of":                      count(),
	"view.Segment.customers_start":       count(),
	"view.ListedSegment.customers_start": count(),
	"view.Period.from":                   instant(),
	"view.Period.to":                     instant(),

	"view.ListedSegment.utc_offset": {"type", "string", "pattern", utcOffsetSyntax},
	"view.Alert.state":              oneOfStrings([]string{"resolved", "firing", "acknowledged"}),

	"view.Result.outcome":                {"type", "string", "enum", []string{"won", "lost"}},
	"view.Result.failures":               {"type", "array", "items", newObj("type", "string", "pattern", `^(bankrupt|objective_failed:[0-9]+)$`)},
	"view.Result.end":                    instant(),
	"view.Result.cash":                   amount(),
	"view.Result.lowest_balance":         amount(),
	"view.Result.unbilled":               amount(),
	"view.HardwareCosts.purchases":       amount(),
	"view.HardwareCosts.travel":          amount(),
	"view.HardwareCosts.interventions":   amount(),
	"view.HardwareCosts.service_fees":    amount(),
	"view.ServiceFee.amount":             amount(),
	"view.Site.utc_offset":               {"type", "string", "pattern", utcOffsetSyntax},
	"view.Site.local_time":               {"type", "string", "pattern", localTimeSyntax},
	"view.Hours.from":                    {"type", "string", "pattern", hhmmSyntax},
	"view.Hours.to":                      {"type", "string", "pattern", hhmmSyntax},
	"view.Travel.time":                   count(),
	"view.Travel.cost":                   amount(),
	"view.Cost.cost":                     amount(),
	"view.PlayerPlace.arriving":          nullable(instant()),
	"view.Waiting.at":                    instant(),
	"view.SiteHours.from":                {"type", "string", "pattern", hhmmSyntax},
	"view.SiteHours.to":                  {"type", "string", "pattern", hhmmSyntax},
	"view.Ticket.about":                  {"type", []string{"string", "null"}, "enum", []any{"down", "slow", "other", nil}},
	"view.Ticket.opened":                 instant(),
	"view.Ticket.expected_by":            instant(),
	"view.Ticket.known_incident_at":      nullable(instant()),
	"view.Ticket.closed":                 nullable(instant()),
	"httpapi.ScenarioEntry.player_at":    {"type", []string{"string", "null"}},
	"view.Inventory.battery_ends":        nullable(instant()),
	"view.Part.price":                    amount(),
	"view.Part.monthly":                  nullable(amount()),
	"view.Part.installed":                instant(),
	"view.Part.retires":                  nullable(instant()),
	"view.Pending.at":                    instant(),
	"view.Rebuild.progress":              {"type", "integer", "minimum", 0, "maximum", 100},
	"view.Rebuild.ends":                  instant(),
	"view.Spare.count":                   count(),
	"view.Order.count":                   count(),
	"view.Order.arriving":                instant(),
	"view.FailureCurve.unit":             oneOfStrings([]string{"afr", "per_year"}),
	"view.CurveBand.from":                count(),
	"view.ShopModel.price":               amount(),
	"view.ShopModel.lead_time":           count(),
	"view.ShopModel.mark":                oneOfStrings([]string{"shown", "more", "hidden"}),
	"view.ShopSize.mark":                 oneOfStrings([]string{"shown", "more", "hidden"}),
	"view.PartTruth.status":              oneOfStrings([]string{"working", "failed"}),
	"view.PartTruth.next_failure":        nullable(instant()),
	"view.Result.mrr":                    amount(),
	"view.SegmentResult.mrr_start":       amount(),
	"view.SegmentResult.mrr_end":         amount(),
	"view.ObjectiveResult.index":         count(),
	"view.ObjectiveResult.status":        oneOfStrings([]string{"pending", "met", "failed", "unresolved"}),
	"view.SegmentResult.customers_start": count(),
	"view.SegmentResult.customers_end":   count(),

	"view.SegmentResult.won_acquisition": count(),
	"view.SegmentResult.won_push":        count(),
	"view.SegmentResult.won_offer":       count(),
	"view.SegmentResult.renewed":         count(),
	"view.SegmentResult.lost_accounts":   count(),
	"view.SegmentResult.pending":         count(),
	"view.AccountResult.outcome":         oneOfStrings([]string{"renewed", "lost", "pending", "in_term"}),
	"view.AccountResult.cause":           oneOfStrings([]string{"unhappy", "other"}),

	"view.BoxStatus.state": {"type", "string"},
	"view.Event.tick":      tick(),
	"view.Event.time":      instant(),
	"view.Event.outcome":   oneOfStrings([]string{"not_fired", "fired_with_effect", "fired_without_effect", "left_out"}),

	"avail.Listing.api":              apiConst(),
	"avail.Listing.tick":             tick(),
	"avail.ParamChoice.type":         oneOfStrings([]string{"enum", "integer", "decimal", "money", "duration", "instant", "identifier", "list", "utc_offset"}),
	"avail.Option.price_per_month":   amount(),
	"avail.Option.cost":              amount(),
	"avail.Option.price":             amount(),
	"avail.Option.lead_time":         {"type", "integer", "minimum", 0},
	"avail.Option.max_count":         {"type", "integer", "minimum", 1, "maximum", 10},
	"avail.ListedAction.cost":        amount(),
	"avail.ListedAction.expected_by": instant(),

	"avail.Option.delay": {"type", "integer", "minimum", 0},

	"httpapi.errorDocument.api":  apiConst(),
	"httpapi.errorDocument.code": oneOfStrings(errorCodes),

	"httpapi.createBody.scenario":          {"type", "string"},
	"httpapi.createBody.scenario_document": {"$ref", "scenario-v1.schema.json"},
	"httpapi.createBody.save":              {"$ref", "save-v1.schema.json"},
	"httpapi.speedBody.speed":              {"type", []string{"integer", "string"}, "enum", []any{1, 10, 100, 1000, 10000, "max"}},
	"httpapi.speedBody.until":              {"type", "string", "anyOf", []any{newObj("format", "date-time"), newObj("const", "month-end")}},
	"httpapi.joinBody.lease":               {"type", "boolean"},
}

// optional are the request bodies' fields a client may leave out, whose
// Go types say nothing of it.
var optional = map[string]bool{
	"httpapi.createBody.scenario":          true,
	"httpapi.createBody.scenario_document": true,
	"httpapi.createBody.save":              true,
	"httpapi.speedBody.until":              true,
	"httpapi.actBody.params":               true,
	"httpapi.estimateBody.target":          true,
	"httpapi.estimateBody.params":          true,
	"httpapi.joinBody.lease":               true,
}

// document is a def of the schema: a response document or a request body.
type document struct {
	name string
	typ  reflect.Type // nil for a def given by hand
	doc  string
	hand *obj // the def's schema, when typ is nil
}

// responses are the documents the routes answer, in the order of the
// schema's oneOf.
var responses = []document{
	{"game_ref", reflect.TypeFor[GameRef](), "POST /v1/games (status 201) and DELETE /v1/games/{id}: the game created or deleted.", nil},
	{"listing", reflect.TypeFor[Listing](), "GET /v1/games: the server's games, in creation order.", nil},
	{"state", reflect.TypeFor[view.Document](), "GET /v1/games/{id}?view=: the state document in the view.", nil},
	{"game_status", reflect.TypeFor[GameStatus](), "POST /v1/games/{id}/join, POST /v1/games/{id}/leave and PUT /v1/games/{id}/speed: the game as it then stands.", nil},
	{"wait", reflect.TypeFor[WaitDocument](), "GET /v1/games/{id}/wait: why the wait returned, where the game stands, and what happened since its since.", nil},
	{"actions", reflect.TypeFor[avail.Listing](), "GET /v1/games/{id}/actions: the actions listing.", nil},
	{"accepted", reflect.TypeFor[Accepted](), "POST /v1/games/{id}/actions, POST /v1/games/{id}/alerts, DELETE /v1/games/{id}/alerts/{rule} and POST /v1/games/{id}/alerts/{rule}/ack: the tick the submission is stamped with.", nil},
	{"notices", reflect.TypeFor[NoticesDocument](), "GET /v1/games/{id}/notices?since=: the notices journal from since.", nil},
	{"ledger", reflect.TypeFor[LedgerDocument](), "GET /v1/games/{id}/ledger?since=: the ledger journal from since.", nil},
	{"alert_log", reflect.TypeFor[AlertLogDocument](), "GET /v1/games/{id}/alert-log?since=: the alert log from since.", nil},
	{"alerts", reflect.TypeFor[AlertsDocument](), "GET /v1/games/{id}/alerts: the alert rules, each with its alert's state, and the game's limit on them.", nil},
	{"history", reflect.TypeFor[History](), "GET /v1/games/{id}/history/{observable}?from=&to=: an observable's minute samples.", nil},
	{"result", reflect.TypeFor[*session.Result](), "GET /v1/games/{id}/result?view=: the end-of-game result in the view; null while the game runs.", nil},
	{"save", nil, "GET /v1/games/{id}/save: the save document.", newObj("$ref", "save-v1.schema.json")},
	{"policy_estimate", reflect.TypeFor[view.Estimate](), "POST /v1/games/{id}/policies/estimate: the estimate of an unsaved policy, a projection.", nil},
	{"scenarios", reflect.TypeFor[ScenariosDocument](), "GET /v1/scenarios: the scenarios a player can start.", nil},
	{"error", reflect.TypeFor[errorDocument](), "Any route's refusal: a stable code, a message for people, the path where it applies, and for game_ended the result.", nil},
}

// requests are the request bodies the routes take.
var requests = []document{
	{"create_request", reflect.TypeFor[createBody](), "POST /v1/games's body: exactly one of scenario, scenario_document and save, or, on a playtest server only, none: the server's own scenario.", nil},
	{"speed_request", reflect.TypeFor[speedBody](), "PUT /v1/games/{id}/speed's body.", nil},
	{"action_request", reflect.TypeFor[actBody](), "POST /v1/games/{id}/actions's body.", nil},
	{"alert_request", reflect.TypeFor[alertBody](), "POST /v1/games/{id}/alerts's body.", nil},
	{"estimate_request", reflect.TypeFor[estimateBody](), "POST /v1/games/{id}/policies/estimate's body.", nil},
	{"join_request", reflect.TypeFor[joinBody](), "POST /v1/games/{id}/join's body, which a join may leave out.", nil},
}

// Schema is the HTTP API's JSON Schema (draft 2020-12), generated from the
// documents' types: one response document, any of them; the request
// bodies are in its $defs. It is what archgm schema api prints and
// schema/api-v1.schema.json holds.
func Schema() ([]byte, error) {
	defs := newObj()
	var oneOf []any
	used := map[string]bool{}
	for _, d := range append(append([]document{}, responses...), requests...) {
		def := newObj("description", d.doc)
		s := d.hand
		if d.typ != nil {
			var err error
			if s, err = schemaOf(d.typ, false, used); err != nil {
				return nil, err
			}
		}
		for _, k := range s.keys {
			def.set(k, s.vals[k])
		}
		if d.typ == reflect.TypeFor[createBody]() {
			def.set("oneOf", []any{
				newObj("required", []string{"scenario"}),
				newObj("required", []string{"scenario_document"}),
				newObj("required", []string{"save"}),
				newObj("maxProperties", 0),
			})
		}
		defs.set(d.name, def)
	}
	for _, d := range responses {
		oneOf = append(oneOf, newObj("$ref", "#/$defs/"+d.name))
	}
	for _, m := range []map[string]bool{described(), overridden(), optional} {
		for k := range m { // checking each: the order is irrelevant
			if !used[k] {
				return nil, fmt.Errorf("httpapi: schema: %s describes no field", k)
			}
		}
	}
	o := newObj(
		"$schema", "https://json-schema.org/draft/2020-12/schema",
		"title", fmt.Sprintf("arch_gm HTTP API documents (version %d)", API),
		"description", "Generated by archgm schema api from the engine's types; do not edit. "+
			"One document a route of the HTTP API answers; the request bodies are in $defs.",
		"oneOf", oneOf,
		"$defs", defs,
	)
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(o); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// described is the docs' keys.
func described() map[string]bool {
	out := make(map[string]bool, len(docs))
	for k := range docs { // building a set: the order is irrelevant
		out[k] = true
	}
	return out
}

// overridden is the overrides' keys.
func overridden() map[string]bool {
	out := make(map[string]bool, len(overrides))
	for k := range overrides { // building a set: the order is irrelevant
		out[k] = true
	}
	return out
}

var rawMessage = reflect.TypeFor[json.RawMessage]()

// schemaOf is Go type t's schema; a pointer admits null unless omitted
// when empty. used collects the descriptions and overrides read.
func schemaOf(t reflect.Type, omitEmpty bool, used map[string]bool) (*obj, error) {
	switch {
	case t == rawMessage:
		return newObj(), nil
	case t.Kind() == reflect.Pointer:
		o, err := schemaOf(t.Elem(), false, used)
		if err != nil || omitEmpty {
			return o, err
		}
		return o.set("type", []string{o.vals["type"].(string), "null"}), nil
	case t.Kind() == reflect.Struct:
		return closedObject(t, used)
	case t.Kind() == reflect.Slice:
		items, err := schemaOf(t.Elem(), false, used)
		if err != nil {
			return nil, err
		}
		return newObj("type", "array", "items", items), nil
	case t.Kind() == reflect.Map && t.Key().Kind() == reflect.String:
		values, err := schemaOf(t.Elem(), false, used)
		if err != nil {
			return nil, err
		}
		return newObj("type", "object", "additionalProperties", values), nil
	case t.Kind() == reflect.String:
		return newObj("type", "string"), nil
	case t.Kind() == reflect.Int || t.Kind() == reflect.Int64:
		return newObj("type", "integer"), nil
	case t.Kind() == reflect.Float64:
		return newObj("type", "number"), nil
	case t.Kind() == reflect.Bool:
		return newObj("type", "boolean"), nil
	}
	return nil, fmt.Errorf("httpapi: schema: no schema for type %v", t)
}

// closedObject is struct type t's schema: its JSON fields, embedded
// structs' included, in order, each described; every field required
// unless omitted when empty or optional; no other property.
func closedObject(t reflect.Type, used map[string]bool) (*obj, error) {
	properties := newObj()
	required := []string{}
	if err := addFields(t, properties, &required, used); err != nil {
		return nil, err
	}
	o := newObj("type", "object", "properties", properties, "required", required, "additionalProperties", false)
	if t == reflect.TypeFor[NoticeEntry]() {
		o.set("oneOf", noticeKinds())
	}
	return o, nil
}

// noticeKindNames are the notice kinds, the closed list of view.NoticeKinds.
func noticeKindNames() []string {
	out := make([]string, 0, len(view.NoticeKinds))
	for _, k := range view.NoticeKinds {
		out = append(out, k.Kind)
	}
	return out
}

// noticeKinds are a notice's alternatives, one per kind of
// view.NoticeKinds: its fields' names, in their order.
func noticeKinds() []any {
	out := make([]any, 0, len(view.NoticeKinds))
	for _, k := range view.NoticeKinds {
		fields := fieldList(k.Fields, k.Optional)
		if k.Variant != nil {
			fields = newObj("anyOf", []any{fields, fieldList(k.Variant, nil)})
		}
		out = append(out, newObj("description", k.Kind+": its fields, in order.",
			"properties", newObj("kind", newObj("const", k.Kind), "fields", fields)))
	}
	return out
}

// fieldList is a notice's fields' schema: names, in their order, then any
// of optional.
func fieldList(names, optional []string) *obj {
	prefix := make([]any, 0, len(names))
	for _, f := range names {
		prefix = append(prefix, newObj("properties", newObj("name", newObj("const", f))))
	}
	fields := newObj("prefixItems", prefix)
	if len(optional) > 0 {
		fields.set("items", newObj("properties", newObj("name", newObj("enum", optional))))
	} else {
		fields.set("items", false)
	}
	return fields.set("minItems", len(names)).set("maxItems", len(names)+len(optional))
}

func addFields(t reflect.Type, properties *obj, required *[]string, used map[string]bool) error {
	for i := range t.NumField() {
		f := t.Field(i)
		name, opts, _ := strings.Cut(f.Tag.Get("json"), ",")
		if f.Anonymous && name == "" {
			if err := addFields(f.Type, properties, required, used); err != nil {
				return err
			}
			continue
		}
		key := t.String() + "." + name
		used[key] = true
		doc, ok := docs[key]
		if !ok {
			return fmt.Errorf("httpapi: schema: %s has no description", key)
		}
		omitEmpty := opts == "omitempty"
		p := describe(doc)
		if kv, ok := overrides[key]; ok {
			for j := 0; j+1 < len(kv); j += 2 {
				p.set(kv[j].(string), kv[j+1])
			}
		} else {
			s, err := schemaOf(f.Type, omitEmpty, used)
			if err != nil {
				return fmt.Errorf("%s: %w", key, err)
			}
			for _, k := range s.keys {
				p.set(k, s.vals[k])
			}
		}
		properties.set(name, p)
		if !omitEmpty && !optional[key] {
			*required = append(*required, name)
		}
	}
	return nil
}

// obj is a JSON object that keeps its keys in the order they were set.
type obj struct {
	keys []string
	vals map[string]any
}

func newObj(kv ...any) *obj {
	o := &obj{vals: map[string]any{}}
	for i := 0; i+1 < len(kv); i += 2 {
		o.set(kv[i].(string), kv[i+1])
	}
	return o
}

func (o *obj) set(k string, v any) *obj {
	if _, ok := o.vals[k]; !ok {
		o.keys = append(o.keys, k)
	}
	o.vals[k] = v
	return o
}

func (o *obj) MarshalJSON() ([]byte, error) {
	var b bytes.Buffer
	b.WriteByte('{')
	for i, k := range o.keys {
		if i > 0 {
			b.WriteByte(',')
		}
		kb, err := json.Marshal(k)
		if err != nil {
			return nil, err
		}
		b.Write(kb)
		b.WriteByte(':')
		var vb bytes.Buffer
		enc := json.NewEncoder(&vb)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(o.vals[k]); err != nil {
			return nil, err
		}
		b.Write(bytes.TrimSuffix(vb.Bytes(), []byte("\n")))
	}
	b.WriteByte('}')
	return b.Bytes(), nil
}

func describe(doc string, kv ...any) *obj { return newObj(append([]any{"description", doc}, kv...)...) }

func init() { maps.Copy(docs, view.SharedDocs) }
