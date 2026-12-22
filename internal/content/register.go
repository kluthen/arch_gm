// Package content holds v0.1's catalogue (MS §11): every registry entry,
// one file per entry, with its parameters, its implementation behind its
// registry's interface and its documentation, registered in one place. The
// simulation plays whatever the set holds through the registries'
// interfaces and never imports this package.
package content

// @spec-link [[req_simplest_catalogue]]
// @spec-link [[rule_registry_entry_contract]]

import "github.com/kluthen/arch_gm/internal/registry"

// Register registers every entry into s, an empty set, and returns the
// first registration refused.
// @spec-link [[module_content]]
func Register(s *registry.Set) error {
	return firstError(
		registerAll(s.Components, server(), database(), objectStorageEntry()),
		registerAll(s.SegmentKinds, selfServeEntry(), contractEntry()),
		registerAll(s.TraitModels,
			weeklyTableEntry(), requestResponseEntry(), asymmetricStockEntry(),
			linearHazardEntry(), steadyRateEntry(), monthlyCalendarEntry(), anniversaryEntry(),
			journeyMixEntry(), noSignalsEntry(), peakEndEntry(), rememberedHazardEntry(), bassEntry(),
			delayedSignalsEntry(), logisticRenewalEntry(), contractInvoiceEntry()),
		registerAll(s.Actions, restartEntry(), resizeEntry(), acceptOfferEntry(), declineOfferEntry(), goOnSiteEntry(),
			rebuildArrayEntry(), openTicketEntry(), orderPartEntry(), swapPartEntry(), installPartEntry(), setPolicyEntry(),
			backupEntry(), restoreEntry()),
		registerAll(s.EventKinds, crashEntry(), marketingPushEntry(), opportunityEntry(), partFailureEntry(),
			catalogueChangeEntry(), powerCutEntry(), networkOutageEntry(),
			dataDeletedEntry(), ransomwareEntry(), regionOutageEntry(), backupBrokenEntry()),
		registerAll(s.EventTimings, timingEntries()...),
		registerAll(s.Objectives, surviveEntry(), customerCountEntry(), keepCashAboveEntry(),
			mrrAtLeastEntry(), customersLostAtMostEntry(), accountRenewsEntry(), pushProspectsLostAtMostEntry(), rpoMetEntry(), rtoMetEntry()),
		registerAll(s.Sensors, hostMetricsBasicEntry(), hardwareHealthEntry()),
		registerAll(s.NoticeKinds, noticeKindEntries()...),
		registerAll(s.LedgerEntryKinds, ledgerEntryKindEntries()...),
		registerAll(s.Effects, effectEntries()...),
		registerAll(s.PartKinds, partKindEntries()...),
		registerAll(s.ArrayLevels, arrayLevelEntries()...),
		registerAll(s.SiteKinds, siteKindEntries()...),
		registerAll(s.SupplierKinds, supplierKindEntries()...),
		registerAll(s.WorkloadDrivers, workloadDriverEntries()...),
	)
}

func registerAll[T any](r *registry.Registry[T], entries ...registry.Entry[T]) error {
	for _, e := range entries {
		if err := r.Register(e); err != nil {
			return err
		}
	}
	return nil
}

func firstError(errs ...error) error {
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}
