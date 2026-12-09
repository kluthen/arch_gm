<script setup lang="ts">
// The Customers tab (screens/customers-and-cash): customers in total and
// per segment, MRR, cash and the overdraft, each with its history, and
// the bankruptcy sentence. Every figure is the state's or the latest
// frame's, written by the Formats; satisfaction is hidden and never
// shown. Opened for a segment activated on the map, the panel scrolls
// that segment to the top at once; a click moves focus to its heading,
// the map's keys leave focus on the map.
// @spec-link [[rule_ui_holds_no_rule]]
// @spec-link [[rule_ui_reads_player_view_only]]
// @spec-link [[rule_business_observables_history]]
// @spec-link [[req_ui_game_screen]]
// @spec-link [[ui_game_screen_regions]]
import { computed, nextTick, onMounted, useId, useTemplateRef, watch } from "vue";
import { amount, count, localTime, utcOffset, wholeNumber } from "../../format";
import { chartWaits, useGameScreen, type TabRequest } from "../../gameScreen";
import { fill, messages } from "../../messages";
import HistoryChart from "../HistoryChart.vue";
import TermTip from "../TermTip.vue";
import { historyRead, thresholdsFor } from "./business";

const props = defineProps<{ request: TabRequest & { tab: "customers" } }>();

defineOptions({ name: "CustomersTab" });

const m = messages.customers;
const screen = useGameScreen();
const { model, mode, live, stale } = screen;
const id = useId();

const state = computed(() => model.state);
const currency = computed(() => state.value?.scenario.currency ?? "USD");
const money = (decimal: string) => amount(decimal, currency.value);
const down = computed(() => chartWaits(mode.value, live.value));

/** A chart's read and the player's rules on its observable. */
function chart(observable: string) {
  return {
    read: historyRead(model.id, observable),
    thresholds: thresholdsFor(model.alerts, observable),
  };
}

const charts = computed(() => ({
  customers: chart("customers"),
  mrr: chart("mrr"),
  cash: chart("cash"),
}));

// The segments as the state holds them: its customers follow the frames'
// segments, so a segment agrees with the map and the total.
const segments = computed(() => {
  const s = state.value;
  if (s === null) return [];
  return s.segments.map((seg) => ({
    id: seg.id,
    label: seg.label,
    customers: wholeNumber(seg.customers),
    customersName: count(seg.customers, m.customer, m.customersWord),
    price: fill(m.priceValue, { amount: money(seg.price_per_month) }),
    local: fill(m.localValue, {
      time: localTime(s.time, seg.utc_offset),
      offset: utcOffset(seg.utc_offset),
    }),
    caption: fill(m.segmentCaption, { segment: seg.label }),
    subject: fill(m.segmentSubject, { segment: seg.label }),
    ...chart(`${seg.id}.customers`),
  }));
});

/** The bound below which cash is bankruptcy: the overdraft as sent, with a minus sign. */
const bankruptcyBound = computed(() => {
  const s = state.value;
  if (s === null) return "";
  const overdraft = s.costs.overdraft;
  return /^0+(?:\.0+)?$/.test(overdraft) ? money(overdraft) : money(`-${overdraft}`);
});

// --- Opening at a segment -----------------------------------------------------------

const root = useTemplateRef<HTMLElement>("root");

async function open(): Promise<void> {
  await nextTick();
  const scroller = root.value?.closest<HTMLElement>(".layout-rail-scroll") ?? null;
  const wanted = props.request.segment;
  const section =
    wanted === undefined
      ? null
      : (root.value?.querySelector<HTMLElement>(`#${CSS.escape(`segment-${wanted}`)}`) ?? null);
  if (section === null) {
    if (scroller !== null) scroller.scrollTop = 0;
    return;
  }
  if (scroller !== null) {
    scroller.scrollTop +=
      section.getBoundingClientRect().top - scroller.getBoundingClientRect().top;
  }
  if (props.request.activation === "click") {
    section.querySelector<HTMLElement>("h3")?.focus({ preventScroll: true });
  }
}

onMounted(() => void open());
watch(
  () => props.request,
  () => void open(),
);
</script>

<template>
  <div ref="root">
    <section class="panel stack" :aria-labelledby="`${id}-customers`">
      <h2 :id="`${id}-customers`" class="panel-head">
        <span
          ><TermTip term="customer">{{ m.customers }}</TermTip
          ><template v-if="stale">{{ messages.data.lastKnown }}</template></span
        >
        <span
          class="panel-figure"
          data-figure="customers"
          :data-stale="stale ? 'true' : undefined"
          >{{ state ? wholeNumber(state.customers) : messages.data.noData }}</span
        >
      </h2>
      <HistoryChart
        v-if="state"
        :caption="m.customers"
        :subject="m.customersSubject"
        kind="count"
        :read="charts.customers.read"
        :clock="state.time"
        :start="state.start"
        :thresholds="charts.customers.thresholds"
        :stale="stale"
        :reconnecting="down"
      />
    </section>

    <section class="panel stack-lg" :aria-labelledby="`${id}-segments`">
      <h2 :id="`${id}-segments`" class="panel-head">
        <TermTip term="segment">{{ m.segments }}</TermTip>
      </h2>
      <section
        v-for="seg in segments"
        :id="`segment-${seg.id}`"
        :key="seg.id"
        class="stack"
        :aria-labelledby="`${id}-segment-${seg.id}`"
      >
        <div class="spread">
          <h3 :id="`${id}-segment-${seg.id}`" class="section-title" tabindex="-1">
            {{ seg.label }}
          </h3>
          <span
            class="panel-figure"
            :data-figure="`segment-${seg.id}`"
            :data-stale="stale ? 'true' : undefined"
            :aria-label="seg.customersName"
            >{{ seg.customers }}</span
          >
        </div>
        <dl class="facts data">
          <dt>{{ m.price }}</dt>
          <dd data-fact="price">{{ seg.price }}</dd>
          <dt>{{ m.localTime }}</dt>
          <dd data-fact="local-time">{{ seg.local }}</dd>
        </dl>
        <HistoryChart
          v-if="state"
          :caption="seg.caption"
          :subject="seg.subject"
          kind="count"
          :read="seg.read"
          :clock="state.time"
          :start="state.start"
          :thresholds="seg.thresholds"
          :stale="stale"
          :reconnecting="down"
        />
      </section>
    </section>

    <section class="panel stack" :aria-labelledby="`${id}-mrr`">
      <h2 :id="`${id}-mrr`" class="panel-head">
        <span
          ><TermTip term="MRR">{{ m.mrr }}</TermTip
          ><template v-if="stale">{{ messages.data.lastKnown }}</template></span
        >
        <span class="panel-figure" data-figure="mrr" :data-stale="stale ? 'true' : undefined">{{
          state ? money(state.mrr) : messages.data.noData
        }}</span>
      </h2>
      <HistoryChart
        v-if="state"
        :caption="m.mrr"
        :subject="m.mrr"
        kind="money"
        :currency="currency"
        :read="charts.mrr.read"
        :clock="state.time"
        :start="state.start"
        :thresholds="charts.mrr.thresholds"
        :stale="stale"
        :reconnecting="down"
      />
    </section>

    <section class="panel stack" :aria-labelledby="`${id}-cash`">
      <h2 :id="`${id}-cash`" class="panel-head">
        <span
          ><TermTip term="cash">{{ m.cash }}</TermTip
          ><template v-if="stale">{{ messages.data.lastKnown }}</template></span
        >
        <span class="panel-figure" data-figure="cash" :data-stale="stale ? 'true' : undefined">{{
          state ? money(state.cash) : messages.data.noData
        }}</span>
      </h2>
      <dl class="facts data">
        <dt>
          <TermTip term="overdraft">{{ m.overdraft }}</TermTip>
        </dt>
        <dd data-fact="overdraft">
          {{ state ? money(state.costs.overdraft) : messages.data.noData }}
        </dd>
      </dl>
      <p v-if="state" class="field-hint" data-part="bankruptcy">
        <TermTip term="bankruptcy">{{ m.bankruptcy }}</TermTip>{{
          fill(m.bankruptcyRest, { bound: bankruptcyBound })
        }}
      </p>
      <HistoryChart
        v-if="state"
        :caption="m.cash"
        :subject="m.cashSubject"
        kind="money"
        :currency="currency"
        :read="charts.cash.read"
        :clock="state.time"
        :start="state.start"
        :thresholds="charts.cash.thresholds"
        :stale="stale"
        :reconnecting="down"
      />
    </section>
  </div>
</template>
