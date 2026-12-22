package sim

// The site hardware's names that the packages above sim keep reaching in sim
// (only sim imports the packages under it), and the ones sim's own code and
// tests name: its types as aliases, its constants and variables declared
// again from the package's.
//
// @spec-link [[module_simulation]]

import "github.com/kluthen/arch_gm/internal/sim/site"

type (
	// ArrayState is a box's array state (MS v0.4 §8.3), given back by the
	// state, never encoded.
	ArrayState = site.ArrayState
	// PartStatus is one part of the game's part list, as the omniscient view
	// and the tests read it.
	// @spec-link [[specification_sim_site_api]]
	PartStatus = site.PartStatus
	// ShopModel is a model of the shop, as the player view reads it.
	// @spec-link [[specification_sim_site_api]]
	ShopModel = site.ShopModel
	// OwnAction is the player's own restart or resize in progress on a box,
	// or their work on a site box's array.
	// @spec-link [[specification_sim_site_api]]
	OwnAction = site.OwnAction
	// Location is the player's place and trip.
	Location = site.Location
	// Doer is one who may do a repair needing hands on a site.
	Doer = site.Doer
	// Delivery is what is on its way to a site.
	Delivery = site.Delivery
	// Supplier is a supplier of repairs.
	Supplier = site.Supplier
	// SupplierRef names a supplier.
	SupplierRef = site.SupplierRef
	// Ticket is a repair ticket.
	Ticket = site.Ticket
)

// The array states and the place of what stands on no site.
const (
	ArrayOK         = site.ArrayOK
	ArrayDegraded   = site.ArrayDegraded
	ArrayLost       = site.ArrayLost
	ArrayRebuilding = site.ArrayRebuilding
	outside         = site.Outside
)

// The part kinds whose failure acts on a box or a site.
const (
	kindDisk      = site.KindDisk
	kindPSU       = site.KindPSU
	kindUPS       = site.KindUPS
	kindSwitch    = site.KindSwitch
	kindLine      = site.KindLine
	kindRemovable = site.KindRemovable
)

// The supplier kinds.
const (
	SupplierLandlord = site.SupplierLandlord
	SupplierISP      = site.SupplierISP
	SupplierVendor   = site.SupplierVendor
)

// The notice kinds the site hardware emits.
const (
	NoticeArrivedOnSite     = site.NoticeArrivedOnSite
	NoticePartsDelivered    = site.NoticePartsDelivered
	NoticePartSwapped       = site.NoticePartSwapped
	NoticePartInstalled     = site.NoticePartInstalled
	NoticeLineInstalled     = site.NoticeLineInstalled
	NoticeRebuildStarted    = site.NoticeRebuildStarted
	NoticeRebuildFinished   = site.NoticeRebuildFinished
	NoticeRebuildFailed     = site.NoticeRebuildFailed
	NoticeReinstallFinished = site.NoticeReinstallFinished
	NoticeActionFailed      = site.NoticeActionFailed
	NoticeTicketOpened      = site.NoticeTicketOpened
	NoticeTicketUpdated     = site.NoticeTicketUpdated
	NoticeTicketResolved    = site.NoticeTicketResolved
)
