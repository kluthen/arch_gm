<script lang="ts">
// The Box tab's size, data, share and history parts (screens/box-details):
// the box's size and price, object storage's billing, the data it holds by
// name, its share of the monthly cost, and a history chart per gauge. Every
// figure is the server's.
// @spec-link [[rule_resize_price_shown_first]]
// @spec-link [[rule_site_box_never_resized]]
// @spec-link [[specification_ui_v05_store_slices]]
// @spec-link [[specification_ui_v04_screen_slots]]
import type { GameStore } from "../../../stores/game";
import type { ChartRange } from "../../HistoryChart.vue";

// Each chart keeps its range for as long as the game screen is open
// (screens/box-details, History Chart: Range), across tab switches.
const chartRanges = new WeakMap<
  GameStore,
  { cpu: ChartRange; mem: ChartRange; disk: ChartRange }
>();
</script>

<script setup lang="ts">
import { computed, reactive } from "vue";
import * as api from "../../../api/client";
import { currencySymbol, memory } from "../../../format";
import { useGameScreen } from "../../../gameScreen";
import { fill, messages } from "../../../messages";
import HistoryChart, { type ChartThreshold } from "../../HistoryChart.vue";
import ShareBar from "../../ShareBar.vue";
import TermTip from "../../TermTip.vue";
import { capacityText, kindWord } from "../../map/Box.vue";
import { useBoxContext, type Metric } from "./context";

const b = messages.box;
const { model, store, mode, wait, stale } = useGameScreen();
const {
  state,
  box,
  money,
  currency,
  isStorage,
  cloudStorage,
  nas,
  array,
  boxCost,
  boxPrice,
  owned,
  metricsOf,
} = useBoxContext();

// @spec-link [[rule_object_storage_kind]]
const specs = computed(() => {
  const x = box.value;
  if (x === null) return [];
  if (cloudStorage.value) {
    return [
      { key: "kind", label: b.specKind, value: kindWord(x.kind, false), term: false },
      { key: "capacity", label: b.specCapacity, value: b.dataNoLimit, term: false },
    ];
  }
  if (nas.value) {
    const arr = array.value;
    return [
      { key: "size", label: b.specSize, value: x.size.id, term: false },
      ...(arr === null
        ? []
        : [
            {
              key: "array",
              label: b.specArray,
              value: fill(b.specArrayValue, { level: arr.level, disks: arr.disks }),
              term: false,
            },
          ]),
      ...(x.capacity_gb === undefined
        ? []
        : [
            {
              key: "capacity",
              label: b.specCapacity,
              value: capacityText(x.capacity_gb),
              term: false,
            },
          ]),
    ];
  }
  return [
    { key: "size", label: b.specSize, value: x.size.id, term: false },
    { key: "vcpu", label: b.vcpu, value: String(x.size.vcpu), term: true },
    { key: "memory", label: b.memory, value: memory(x.size.ram_mb), term: false },
    { key: "disk", label: b.disk, value: fill(b.gigabytes, { n: x.size.disk_gb }), term: false },
  ];
});

/** Cloud object storage's price per GB-month and the server's month-to-date estimate. */
// @spec-link [[rule_object_storage_kind]]
const storageBill = computed(() => {
  const cost = boxCost.value;
  if (!cloudStorage.value || cost === null || cost.price_gb_month === undefined) return null;
  const symbol = currencySymbol(currency.value);
  return {
    price: fill(b.perGbMonth, { price: `${symbol}${cost.price_gb_month}` }),
    soFar:
      cost.month_to_date === undefined
        ? null
        : fill(b.soFar, { amount: money(cost.month_to_date) }),
    estimate: cost.estimate === true,
  };
});

/** The Data part: on a database and on object storage, the data it holds by name. */
// @spec-link [[rule_disk_gauge_host_metric]]
const dataPart = computed(() => {
  const x = box.value;
  if (x === null || (x.kind !== "database" && !isStorage.value)) return null;
  return {
    capacity: cloudStorage.value
      ? b.dataNoLimit
      : x.capacity_gb === undefined
        ? null
        : capacityText(x.capacity_gb),
    items: x.data ?? [],
    hint: cloudStorage.value ? b.dataHintCloud : b.dataHint,
  };
});

// @spec-link [[rule_ui_holds_no_rule]]
const share = computed(() => {
  const s = state.value;
  const price = boxPrice.value;
  const x = box.value;
  if (s === null || price === null || x === null) return null;
  const parts = s.boxes.map((other) => ({
    key: other.id,
    amount: s.costs.boxes.find((c) => c.id === other.id)?.price_per_month ?? "0",
    selected: other.id === x.id,
  }));
  parts.push({ key: "expenses", amount: s.costs.expenses_per_month, selected: false });
  const total = money(s.costs.total_per_month);
  return {
    text: owned.value
      ? fill(b.shareOwned, { total })
      : fill(b.shareText, { box: money(price), total }),
    parts,
  };
});

function rangesOf(of: GameStore): { cpu: ChartRange; mem: ChartRange; disk: ChartRange } {
  const held = chartRanges.get(of);
  if (held !== undefined) return held;
  const fresh = reactive<{ cpu: ChartRange; mem: ChartRange; disk: ChartRange }>({
    cpu: "24h",
    mem: "24h",
    disk: "24h",
  });
  chartRanges.set(of, fresh);
  return fresh;
}
const chartRange = rangesOf(store);

const CHART_WORDS: Readonly<Record<Metric, { caption: string; subject: string }>> = {
  cpu: { caption: b.cpuHistory, subject: b.cpuHistorySubject },
  mem: { caption: b.memHistory, subject: b.memHistorySubject },
  disk: { caption: b.diskHistory, subject: b.diskHistorySubject },
};

// @spec-link [[rule_disk_gauge_host_metric]]
const charts = computed(() => {
  const x = box.value;
  if (x === null) return [];
  return metricsOf(x).map((metric) => {
    const observable = `${x.id}.${metric}`;
    // A rule comparing the observable with a number draws its line; a
    // "no data" rule draws none.
    const thresholds: ChartThreshold[] = (model.alerts?.alerts ?? []).flatMap((r) =>
      r.observable === observable && r.op !== "=nodata" && r.value !== null
        ? [{ id: r.rule, value: r.value }]
        : [],
    );
    return {
      metric,
      observable,
      caption: CHART_WORDS[metric].caption,
      subject: CHART_WORDS[metric].subject,
      thresholds,
      read: async (from: string) => (await api.getHistory(model.id, observable, from)).samples,
    };
  });
});
</script>

<template>
  <div class="panel" data-part="size">
    <h3 class="panel-head">
      <TermTip term="size">{{ b.size }}</TermTip>
      <span v-if="storageBill" class="panel-figure" :data-stale="stale ? 'true' : undefined">{{
        storageBill.price
      }}</span>
      <span v-else-if="owned" class="panel-figure">{{ b.owned }}</span>
      <span
        v-else-if="boxPrice !== null"
        class="panel-figure"
        :data-stale="stale ? 'true' : undefined"
        >{{ fill(b.perMonth, { amount: money(boxPrice) }) }}</span
      >
    </h3>
    <p v-if="storageBill?.soFar" class="stat-sub" data-part="so-far">
      {{ storageBill.soFar
      }}<template v-if="storageBill.estimate"
        >{{ " " }}<span class="estimate">{{ b.estimate }}</span></template
      >
    </p>
    <dl class="facts data">
      <template v-for="spec in specs" :key="spec.key">
        <dt>
          <TermTip v-if="spec.term" term="vCPU">{{ spec.label }}</TermTip><template v-else>{{
            spec.label
          }}</template>
        </dt>
        <dd>{{ spec.value }}</dd>
      </template>
    </dl>
  </div>

  <div v-if="dataPart" class="panel stack" data-part="data">
    <h3 class="panel-head">
      <TermTip term="data size">{{ b.data }}</TermTip>
      <span v-if="dataPart.capacity !== null" class="panel-figure">{{ dataPart.capacity }}</span>
    </h3>
    <ul v-if="dataPart.items.length > 0" class="stack" data-part="data-list">
      <li v-for="item in dataPart.items" :key="item.id" :data-data="item.id">
        {{ item.label }}{{ b.dataNameSeparator }}<span class="data ink-2">{{ item.name }}</span>
      </li>
    </ul>
    <p v-else class="ink-2">{{ b.dataNone }}</p>
    <p class="field-hint">{{ dataPart.hint }}</p>
  </div>

  <div v-if="share" class="panel stack" data-part="share">
    <h3 class="panel-head">{{ b.share }}</h3>
    <p class="data">{{ share.text }}</p>
    <ShareBar :parts="share.parts" />
  </div>

  <div v-if="state && charts.length > 0" class="panel stack-lg" data-part="history">
    <HistoryChart
      v-for="chart in charts"
      :key="chart.observable"
      v-model:range="chartRange[chart.metric]"
      :caption="chart.caption"
      :subject="chart.subject"
      kind="percent"
      :read="chart.read"
      :clock="state.time"
      :start="state.start"
      :thresholds="chart.thresholds"
      :stale="stale"
      :wait="wait"
      :active="mode !== 'ended'"
    >
      <template v-if="chart.metric === 'disk'" #caption
        ><TermTip term="disk usage">{{ chart.caption }}</TermTip></template
      >
    </HistoryChart>
  </div>
</template>
