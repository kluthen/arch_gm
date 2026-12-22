<script setup lang="ts">
// The rail (screens/game, Rail): the four fixed figures, the objectives,
// then the tab bar and the shown tab's panel, which alone scrolls. The
// screen owns which tab is shown: the tab bar asks it, and the panel
// receives only what opened its tab. Every figure is the server's,
// written by the Formats; the UI adds nothing up.
// @spec-link [[req_ui_game_screen]]
import { isAcknowledged, isUnacknowledged } from "../acknowledge";
import { computed, ref, useId } from "vue";
import { amount, wholeNumber } from "../format";
import { TABS, useGameScreen, type Tab, type TabRequest } from "../gameScreen";
import { fill, messages } from "../messages";
import { openCount } from "../offers";
import Objectives from "./Objectives.vue";
import AlertsTab from "./rail/AlertsTab.vue";
import BoxTab from "./rail/BoxTab.vue";
import CostsTab from "./rail/CostsTab.vue";
import CustomersTab from "./rail/CustomersTab.vue";
import OffersTab from "./rail/OffersTab.vue";
import SiteTab from "./rail/SiteTab.vue";
import DataStat from "./Stat.vue";
import TermTip from "./TermTip.vue";

const props = defineProps<{
  /** What opened the shown tab. */
  request: TabRequest;
  /** Shown data is marked not current (Reconnecting). */
  stale: boolean;
}>();

defineOptions({ name: "GameRail" });

const g = messages.game;
const screen = useGameScreen();
const { model } = screen;
const id = useId();

const state = computed(() => model.state);
const money = (decimal: string) => amount(decimal, state.value?.scenario.currency ?? "USD");
// @spec-link [[rule_no_data_never_looks_like_zero]]
const figures = computed(() => {
  const s = state.value;
  if (s === null) return null;
  return {
    customers: wholeNumber(s.customers),
    mrr: money(s.mrr),
    cash: money(s.cash),
    overdraft: money(s.costs.overdraft),
    monthly: money(s.costs.total_per_month),
  };
});

// --- Tab bar ---------------------------------------------------------------------

const shown = computed<Tab>(() => props.request.tab);
// The first tab follows the map's selection: "Site" on the selected site,
// "Box" while a box or nothing is selected; one tab, one stored value.
const site = computed(() => model.selectedSite);
// @spec-link [[specification_ui_v04_screen_slots]]
const tabLabel = (tab: Tab) => (tab === "box" && site.value !== null ? g.tabSite : g.tabs[tab]);
const roving = ref<Tab | null>(null);
const tabRefs = ref<Partial<Record<Tab, HTMLButtonElement>>>({});
function setTabRef(tab: Tab, el: unknown): void {
  if (el instanceof HTMLButtonElement) tabRefs.value[tab] = el;
  else delete tabRefs.value[tab];
}

// @spec-link [[ui_game_screen_regions]]
function select(tab: Tab): void {
  if (tab !== shown.value) screen.showTab({ tab });
}

function onKey(event: KeyboardEvent, tab: Tab): void {
  const at = TABS.indexOf(tab);
  let next: number | null = null;
  if (event.key === "ArrowRight") next = (at + 1) % TABS.length;
  else if (event.key === "ArrowLeft") next = (at - 1 + TABS.length) % TABS.length;
  else if (event.key === "Home") next = 0;
  else if (event.key === "End") next = TABS.length - 1;
  if (next === null) return;
  event.preventDefault();
  const target = TABS[next];
  if (target === undefined) return;
  roving.value = target;
  select(target);
  tabRefs.value[target]?.focus();
}

// The Alerts tab's badge: firing alerts, unacknowledged first.
const badge = computed(() => {
  const rules = model.alerts?.alerts ?? [];
  const firing = rules.filter(isUnacknowledged).length;
  if (firing > 0) return { alert: true, n: firing };
  const acknowledged = rules.filter(isAcknowledged).length;
  return acknowledged > 0 ? { alert: false, n: acknowledged } : null;
});

// The Offers tab's badge: the open offers (screens/game, Rail: Offers tab badge).
const offersOpen = computed(() => openCount(state.value));

function tabName(tab: Tab): string | undefined {
  if (tab === "offers") {
    const n = offersOpen.value;
    if (n === 0) return undefined;
    return fill(n === 1 ? g.tabOffersOne : g.tabOffersMany, { tab: g.tabs.offers, n });
  }
  if (tab !== "alerts" || badge.value === null) return undefined;
  const words = badge.value.alert ? g.tabFiring : g.tabAcknowledged;
  return fill(words, { tab: g.tabs.alerts, n: badge.value.n });
}
</script>

<!-- @spec-link [[ui_game_screen_regions]] -->
<!-- @spec-link [[specification_ui_v04_screen_slots]] -->
<template>
  <aside class="layout-rail" data-region="rail" :aria-label="g.railLabel">
    <section class="panel" data-region="rail-summary" :aria-labelledby="`${id}-business`">
      <h2 :id="`${id}-business`" class="visually-hidden">{{ g.businessHeading }}</h2>
      <div class="stat-grid">
        <DataStat :value="figures?.customers ?? null" :stale="stale">
          <template #label
            ><TermTip term="customer">{{ g.customers }}</TermTip></template
          >
        </DataStat>
        <DataStat :value="figures?.mrr ?? null" :stale="stale">
          <template #label
            ><TermTip term="MRR">{{ g.mrr }}</TermTip></template
          >
        </DataStat>
        <DataStat :value="figures?.cash ?? null" :stale="stale">
          <template #label
            ><TermTip term="cash">{{ g.cash }}</TermTip></template
          >
          <template #sub
            ><TermTip term="overdraft">{{ g.overdraft }}</TermTip>
            {{ figures?.overdraft ?? messages.data.noData }}</template
          >
        </DataStat>
        <DataStat :value="figures?.monthly ?? null" :stale="stale">
          <template #label
            ><TermTip term="monthly cost">{{ g.monthlyCost }}</TermTip></template
          >
        </DataStat>
      </div>
    </section>
    <Objectives />
    <div class="tabs" role="tablist" :aria-label="g.tabsLabel" data-region="rail-tabs">
      <button
        v-for="tab in TABS"
        :id="`${id}-tab-${tab}`"
        :key="tab"
        :ref="(el) => setTabRef(tab, el)"
        type="button"
        class="tab"
        role="tab"
        :data-tab="tab"
        :aria-selected="shown === tab ? 'true' : 'false'"
        :aria-controls="`${id}-panel`"
        :aria-label="tabName(tab)"
        :tabindex="shown === tab ? 0 : -1"
        @click="select(tab)"
        @keydown="onKey($event, tab)"
      >
        {{ tabLabel(tab)
        }}<span
          v-if="tab === 'alerts' && badge"
          class="tab-badge"
          :class="{ 'tab-badge-alert': badge.alert }"
          aria-hidden="true"
          >{{ fill(badge.alert ? g.badgeFiring : g.badgeAcknowledged, { n: badge.n }) }}</span
        ><span
          v-if="tab === 'offers' && offersOpen > 0"
          class="tab-badge tab-badge-offer"
          aria-hidden="true"
          >{{ fill(g.badgeOffers, { n: offersOpen }) }}</span
        >
      </button>
    </div>
    <div
      :id="`${id}-panel`"
      class="layout-rail-scroll"
      role="tabpanel"
      :aria-labelledby="`${id}-tab-${shown}`"
      tabindex="0"
    >
      <template v-if="request.tab === 'box'">
        <SiteTab v-if="site !== null" :site="site" />
        <BoxTab v-else :request="request" />
      </template>
      <CostsTab v-else-if="request.tab === 'costs'" :request="request" />
      <CustomersTab v-else-if="request.tab === 'customers'" :request="request" />
      <OffersTab v-else-if="request.tab === 'offers'" :request="request" />
      <AlertsTab v-else :request="request" />
    </div>
  </aside>
</template>
