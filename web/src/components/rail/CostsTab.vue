<script setup lang="ts">
// The Costs tab (screens/costs): the total monthly cost, the bill (each
// box's hosting with the selected box marked, a box on a site owned, the
// share bar, the service fees, the recurring expenses and the totals), the
// hosting not yet billed with its
// history, and the ledger, newest first. Every amount is the costs
// block's, a frame's or a ledger entry's, written by the Formats: the
// panel adds nothing up. The share bar's lengths are presentation.
// @spec-link [[req_ui_game_screen]]
import { computed, useId } from "vue";
import { amount, currencySymbol, gameInstant, rowTime } from "../../format";
import { boxOf } from "../../boxes";
import { useGameScreen, type TabRequest } from "../../gameScreen";
import { useLateLoading } from "../../loading";
import { fill, messages } from "../../messages";
import DataTable, { type DataColumn, type DataRow } from "../DataTable.vue";
import HistoryChart from "../HistoryChart.vue";
import { columnsOf } from "../map/layout";
import ShareBar from "../ShareBar.vue";
import TermTip from "../TermTip.vue";
import { historyRead, thresholdsFor } from "./business";

defineProps<{ request: TabRequest & { tab: "costs" } }>();

defineOptions({ name: "CostsTab" });

const c = messages.costs;
const screen = useGameScreen();
// @spec-link [[ui_game_screen_regions]]
const { model, store, wait, stale } = screen;
const id = useId();

const state = computed(() => model.state);
const currency = computed(() => state.value?.scenario.currency ?? "USD");
// @spec-link [[rule_ui_holds_no_rule]]
const money = (decimal: string) => amount(decimal, currency.value);

// --- The bill ---------------------------------------------------------------------

/** The boxes in the map's order: its box columns, each top to bottom. */
const boxOrder = computed(() => {
  const s = state.value;
  if (s === null) return [];
  return columnsOf({ segments: s.segments, boxes: s.boxes, lines: s.lines })
    .filter((col) => col.kind === "box")
    .flatMap((col) => col.ids);
});

const hosting = computed(() => {
  const s = state.value;
  if (s === null) return [];
  const rows = new Map(s.costs.boxes.map((b) => [b.id, b]));
  return boxOrder.value.flatMap((box) => {
    const held = boxOf(s, box);
    const row = rows.get(box);
    if (held === undefined || row === undefined) return [];
    return [
      {
        id: box,
        label: held.label,
        size: held.size.id,
        price: row.price_per_month,
        owned: row.owned === true,
        // Cloud object storage: billed per GB stored, the server's month-to-date estimate.
        storage:
          row.price_gb_month === undefined
            ? null
            : {
                price: row.price_gb_month,
                soFar: row.month_to_date ?? null,
                estimate: row.estimate === true,
              },
        selected: model.selectedBox === box,
      },
    ];
  });
});

/** The cloud object storage rows by box id: their size and Per month cells are in words. */
const storageRows = computed(
  () => new Map(hosting.value.flatMap((b) => (b.storage === null ? [] : [[b.id, b.storage]]))),
);

/** The rows of boxes on a site: owned, their Per month cell in words. */
const ownedRows = computed(() => new Set(hosting.value.filter((b) => b.owned).map((b) => b.id)));

const hostingColumns: DataColumn[] = [
  { key: "box", label: c.box },
  { key: "size", label: c.size, cellClass: "data" },
  { key: "price", label: c.perMonth, num: true },
];

// @spec-link [[rule_player_view_costs_block]]
const hostingRows = computed<DataRow[]>(() => {
  const s = state.value;
  if (s === null) return [];
  return [
    ...hosting.value.map((b) => ({
      key: b.id,
      cells: {
        box: b.label,
        size:
          b.storage === null
            ? b.size
            : fill(c.perGbMonthSize, {
                price: `${currencySymbol(currency.value)}${b.storage.price}`,
              }),
        price: b.owned
          ? c.owned
          : b.storage === null
            ? money(b.price)
            : b.storage.soFar === null
              ? c.billedPerGb
              : fill(c.soFar, { amount: money(b.storage.soFar) }),
      },
      selected: b.selected,
    })),
    {
      key: "hosting-total",
      cells: { box: c.hostingTotal, size: "", price: money(s.costs.hosting_per_month) },
      total: true,
    },
  ];
});

// The internet lines' and support contracts' fees, in the block's order;
// a line on shared premises has none (the rent covers it).
const serviceFees = computed(() =>
  (state.value?.costs.service_fees ?? []).map((f, i) => ({
    key: `fee-${i}`,
    label: f.label,
    amount: f.amount,
  })),
);

const shareParts = computed(() => {
  const s = state.value;
  if (s === null) return [];
  return [
    ...hosting.value.map((b) => ({ key: b.id, amount: b.price, selected: b.selected })),
    ...serviceFees.value.map((f) => ({ key: f.key, amount: f.amount })),
    { key: "expenses", amount: s.costs.expenses_per_month },
  ];
});

const feeColumns: DataColumn[] = [
  { key: "service", label: c.service },
  { key: "amount", label: c.perMonth, num: true },
];

const feeRows = computed<DataRow[]>(() =>
  serviceFees.value.map((f) => ({
    key: f.key,
    cells: { service: f.label, amount: money(f.amount) },
  })),
);

const expenseColumns: DataColumn[] = [
  { key: "expense", label: c.expense },
  { key: "amount", label: c.perMonth, num: true },
];

/**
 * When each expense line is paid, by its row's key, once a line is not
 * due on the 1st (when every line is, no row says it); an unknown rule
 * shows its code.
 */
const expenseDues = computed(() => {
  const lines = state.value?.costs.recurring_expenses ?? [];
  if (lines.every((e) => e.due === "first_of_month"))
    return new Map<string, { words: string; known: boolean }>();
  return new Map(
    lines.map((e) => {
      const words = c.dues[e.due];
      return [`expense-${e.id}`, { words: words ?? e.due, known: words !== undefined }];
    }),
  );
});

// @spec-link [[rule_player_view_costs_block]]
const expenseRows = computed<DataRow[]>(() => {
  const s = state.value;
  if (s === null) return [];
  const lines: DataRow[] = s.costs.recurring_expenses.map((e) => ({
    key: `expense-${e.id}`,
    cells: { expense: e.label, amount: money(e.amount) },
  }));
  if (lines.length === 0) {
    lines.push({ key: "no-expenses", cells: { expense: c.noExpenses, amount: "" } });
  }
  return [
    ...lines,
    {
      key: "expenses-total",
      cells: { expense: c.expensesTotal, amount: money(s.costs.expenses_per_month) },
      total: true,
    },
    {
      key: "total",
      cells: { expense: c.totalMonthly, amount: money(s.costs.total_per_month) },
      total: true,
    },
  ];
});

// --- Unbilled hosting -------------------------------------------------------------

// The state's unbilled is the costs block's as read, then each frame's as
// the game runs: whichever is newer by tick (a stopped game sends no
// frames, so a state read after a reconnection holds it there).
const unbilled = computed(() => (state.value === null ? null : money(state.value.unbilled)));
const readUnbilled = computed(() => historyRead(model.id, "unbilled"));
const unbilledThresholds = computed(() => thresholdsFor(model.alerts, "unbilled"));

// --- The ledger -------------------------------------------------------------------

const ledgerPart = computed(() => model.parts.ledger);
const ledgerFailed = computed(
  () => ledgerPart.value.status === "failed" && model.ledger.length === 0,
);
const ledgerLoading = computed(
  () => !ledgerFailed.value && ledgerPart.value.status !== "loaded" && model.ledger.length === 0,
);
const lateLoading = useLateLoading(() => ledgerLoading.value);

const ledgerColumns: DataColumn[] = [
  { key: "time", label: c.time, cellClass: "data nowrap" },
  { key: "kind", label: c.kind },
  { key: "label", label: c.label },
  { key: "amount", label: c.amount, num: true, cellClass: "nowrap" },
];

interface LedgerLine {
  readonly row: DataRow;
  /** The entry's full instant, read after its row time. */
  readonly instant: string;
  /** The kind has words; an unknown one shows its code. */
  readonly known: boolean;
}

// @spec-link [[rule_hardware_ledger_entry_kinds]]
const ledgerLines = computed<LedgerLine[]>(() =>
  [...model.ledger].reverse().map((e, i) => {
    const words = money(e.amount);
    const kind = c.kinds[e.kind];
    return {
      row: {
        key: e.n === null ? `tick-${e.tick}-${i}` : `n-${e.n}`,
        cells: {
          time: rowTime(e.time),
          kind: kind ?? e.kind,
          label: e.description,
          amount: e.amount.startsWith("-") ? words : fill(c.amountIn, { amount: words }),
        },
      },
      instant: gameInstant(e.time),
      known: kind !== undefined,
    };
  }),
);
const ledgerRows = computed(() => ledgerLines.value.map((l) => l.row));
const ledgerByKey = computed(() => new Map(ledgerLines.value.map((l) => [l.row.key, l])));

function retryLedger(): void {
  if (wait.value === null) store.reread("ledger");
}
</script>

<template>
  <div>
    <section class="panel" :aria-labelledby="`${id}-monthly`">
      <h2 :id="`${id}-monthly`" class="panel-head">
        <span
          ><TermTip term="monthly cost">{{ c.monthlyCost }}</TermTip
          ><template v-if="stale">{{ messages.data.lastKnown }}</template></span
        >
        <span class="panel-figure" data-figure="monthly" :data-stale="stale ? 'true' : undefined">{{
          state ? money(state.costs.total_per_month) : messages.data.noData
        }}</span>
      </h2>
    </section>

    <section class="panel stack" data-part="bill" :aria-label="c.hosting">
      <DataTable :columns="hostingColumns" :rows="hostingRows" data-table="hosting">
        <template #caption
          ><TermTip term="hosting">{{ c.hosting }}</TermTip></template
        >

        <template #cell-box="{ row, value }"
          ><span v-if="row.selected" class="visually-hidden">{{ c.selected }}</span
          >{{ value }}</template
        >
        <template #cell-price="{ row, value }"
          ><span v-if="ownedRows.has(row.key)" class="ink-2">{{ value }}</span
          ><span v-else-if="storageRows.get(row.key)?.soFar === null" class="ink-2">{{
            value
          }}</span
          ><template v-else
            >{{ value
            }}<template v-if="storageRows.get(row.key)?.estimate"
              >{{ " " }}<span class="estimate">{{ messages.formats.estimate }}</span></template
            ></template
          ></template
        >
      </DataTable>
      <ShareBar :parts="shareParts" />
      <DataTable
        v-if="feeRows.length > 0"
        :columns="feeColumns"
        :rows="feeRows"
        data-table="service-fees"
      >
        <template #caption
          ><TermTip term="service fee">{{ c.serviceFees }}</TermTip></template
        >
      </DataTable>
      <DataTable :columns="expenseColumns" :rows="expenseRows" data-table="expenses">
        <template #caption
          ><TermTip term="recurring expense">{{ c.expenses }}</TermTip></template
        >
        <template #cell-expense="{ row, value }"
          >{{ value
          }}<template v-if="expenseDues.get(row.key) !== undefined"
            ><span class="block text-sm ink-2" data-part="due"
              ><span v-if="!expenseDues.get(row.key)?.known" class="data">{{
                expenseDues.get(row.key)?.words
              }}</span
              ><template v-else>{{ expenseDues.get(row.key)?.words }}</template></span
            ></template
          ></template
        >
      </DataTable>
    </section>

    <section class="panel stack" :aria-labelledby="`${id}-unbilled`">
      <h2 :id="`${id}-unbilled`" class="panel-head">
        <span
          ><TermTip term="unbilled hosting">{{ c.unbilled }}</TermTip
          ><template v-if="stale">{{ messages.data.lastKnown }}</template></span
        >
        <span
          class="panel-figure"
          data-figure="unbilled"
          :data-stale="stale ? 'true' : undefined"
          >{{ unbilled ?? messages.data.noData }}</span
        >
      </h2>
      <p class="field-hint">{{ c.unbilledHint }}</p>
      <HistoryChart
        v-if="state"
        :caption="c.unbilled"
        :subject="c.unbilledSubject"
        kind="money"
        :currency="currency"
        :read="readUnbilled"
        :clock="state.time"
        :start="state.start"
        :thresholds="unbilledThresholds"
        :stale="stale"
        :wait="wait"
      />
    </section>

    <section class="panel stack" :aria-labelledby="`${id}-ledger`">
      <h2 :id="`${id}-ledger`" class="panel-head">
        <TermTip term="ledger">{{ c.ledger }}</TermTip>
      </h2>
      <p v-if="ledgerFailed" class="load-error">
        {{ c.ledgerNotLoaded }}
        <button
          type="button"
          class="btn btn-sm"
          :aria-disabled="wait !== null ? 'true' : undefined"
          :aria-describedby="wait !== null ? `${id}-wait` : undefined"
          @click="retryLedger"
        >
          {{ messages.tryAgain }}
        </button>
        <span v-if="wait !== null" :id="`${id}-wait`" class="field-hint">{{ wait }}</span>
      </p>
      <div v-else-if="ledgerLoading" class="stack" aria-busy="true">
        <div class="skeleton"></div>
        <div class="skeleton"></div>
        <div class="skeleton"></div>
        <p v-if="lateLoading" class="loading-line">{{ messages.loading }}</p>
      </div>
      <p v-else-if="ledgerRows.length === 0" class="empty-state">{{ c.ledgerEmpty }}</p>
      <DataTable
        v-else
        :columns="ledgerColumns"
        :rows="ledgerRows"
        :label="c.ledger"
        data-table="ledger"
      >
        <template #cell-time="{ row, value }"
          ><span aria-hidden="true">{{ value }}</span
          ><span class="visually-hidden">{{ ledgerByKey.get(row.key)?.instant }}</span></template
        >
        <template #cell-kind="{ row, value }"
          ><span v-if="ledgerByKey.get(row.key)?.known === false" class="data">{{ value }}</span
          ><template v-else>{{ value }}</template></template
        >
      </DataTable>
    </section>
  </div>
</template>
