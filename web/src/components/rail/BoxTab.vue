<script lang="ts">
// The Box tab's panel (screens/box-details; flows/act-on-a-box): the
// selected box's kind, label and id, the player's action in progress on
// it, its gauges, exactly the listing's actions for it (and the inert
// "more actions locked" entry when the listing says more exist), the
// alert rules on it, its size and price, its share of the monthly cost,
// and its history. Every figure is the server's; the actions are the
// listing's, never decided here. A restart is sent in one click; a resize
// only from its confirmation. A refusal shows its words under the control
// that sent it, or under the actions' head once the listing drops that
// control, and is never resent. Actions and sizes an accepted offer
// unlocks appear in place with the re-read listing, unmarked, and the
// locked entry follows it.
// @spec-link [[req_ui_game_screen]]
// @spec-link [[rule_availability_widened_by_offers]]
// @spec-link [[ui_game_screen_regions]]
// @spec-link [[rule_ui_offers_exactly_the_listing]]
// @spec-link [[rule_unavailable_actions_absent]]
// @spec-link [[rule_resize_price_shown_first]]
// @spec-link [[rule_ui_holds_no_rule]]
// @spec-link [[rule_ui_shows_refusals_in_words]]
// @spec-link [[rule_ui_reads_player_view_only]]
// @spec-link [[rule_no_data_never_looks_like_zero]]
import type { GameStore } from "../../stores/game";
import type { ChartRange } from "../HistoryChart.vue";

// Each chart keeps its range for as long as the game screen is open
// (screens/box-details, History Chart: Range), across tab switches.
const chartRanges = new WeakMap<GameStore, { cpu: ChartRange; mem: ChartRange }>();
</script>

<script setup lang="ts">
import { computed, nextTick, reactive, ref, useId, useTemplateRef, watch } from "vue";
import * as api from "../../api/client";
import {
  actionWord,
  actionsFor,
  controlOf,
  progressWords,
  sendAction,
  sizeWords,
  type ActionControl,
  type ActionEntry,
  type Sent,
} from "../../actions";
import { amount, memory, percentRange, shortTime } from "../../format";
import { controlsPresent, useGameScreen, type TabRequest } from "../../gameScreen";
import { useLateLoading } from "../../loading";
import { fill, messages } from "../../messages";
import type { FieldWords } from "../../refusals";
import { showWrongAddress } from "../../router";
import MetricGauge, { type GaugeReading } from "../Gauge.vue";
import HistoryChart, { type ChartThreshold } from "../HistoryChart.vue";
import ProgressLine from "../Progress.vue";
import ResizeDialog from "../ResizeDialog.vue";
import ShareBar from "../ShareBar.vue";
import TermTip from "../TermTip.vue";

defineProps<{ request: TabRequest & { tab: "box" } }>();

const b = messages.box;
const screen = useGameScreen();
const { model, store, mode, wait, stale } = screen;
const id = useId();

// --- The box ----------------------------------------------------------------------

/**
 * The selected box: the store's selection, which the map sets with the
 * request that opens this tab and clears on its own (a second click,
 * Escape), so it is what the tab shows.
 */
const boxId = computed<string | null>(() => model.selectedBox);
const state = computed(() => model.state);
const box = computed(() => state.value?.boxes.find((x) => x.id === boxId.value) ?? null);
const currency = computed(() => state.value?.scenario.currency ?? "USD");
const money = (decimal: string) => amount(decimal, currency.value);

const kindWords = (kind: string) => b.kinds[kind] ?? kind;

/** The controls that change the game are on the page (Playing, Reconnecting). */
const controls = computed(() => controlsPresent(mode.value));
const reconnecting = computed(() => mode.value === "reconnecting");

function clearSelection(): void {
  store.selectBox(null);
  screen.showTab({ tab: "box", box: null });
}

function deselect(): void {
  const was = boxId.value;
  clearSelection();
  if (was === null) return;
  // Focus moves to the box on the map that was selected.
  void nextTick(() => {
    const target = document.querySelector<HTMLElement | SVGElement>(
      `[data-region="map"] [data-box="${CSS.escape(was)}"] .map-box-hit`,
    );
    target?.focus();
  });
}

// Escape in the panel deselects, unless something open in it took it first
// (a select, a term tip, the dialog); focus stays where it was.
function onEscape(event: KeyboardEvent): void {
  if (event.defaultPrevented || event.target instanceof HTMLSelectElement) return;
  if (dialogOpen.value) return;
  clearSelection();
}

// --- Progress ------------------------------------------------------------------------

const action = computed(() => box.value?.action ?? null);
const progressText = useTemplateRef<HTMLElement>("progressText");
const progress = computed(() => {
  const a = action.value;
  const s = state.value;
  const x = box.value;
  if (a === null || s === null || x === null) return null;
  return {
    text: progressWords(a, s.time),
    label: fill(b.progressLabel, { action: actionWord(a), box: x.label }),
    valueText: fill(b.upAt, { time: shortTime(a.up_at, s.time) }),
    from: a.started_tick,
    to: a.done_tick,
    at: s.tick,
  };
});

// After an accepted action, focus goes to the progress line once the state
// carries the action.
let focusProgress = false;
function focusProgressLine(): void {
  focusProgress = false;
  void nextTick(() => progressText.value?.focus());
}
watch(action, (now) => {
  if (now !== null && focusProgress) focusProgressLine();
});

// --- Gauges -------------------------------------------------------------------------

type Metric = "cpu" | "mem";
const METRICS: readonly Metric[] = ["cpu", "mem"];

/** The metric's reading: the last frame's, or the state's value before any frame. */
function reading(metric: Metric): GaugeReading | null {
  const x = box.value;
  if (x === null) return null;
  const frame = model.frame?.observables[`${x.id}.${metric}`];
  if (frame !== undefined) return frame;
  const last = x.metrics[metric] ?? null;
  return { last, min: null, max: null, samples: 1, nodata_minutes: last === null ? 1 : 0 };
}

function rangeLine(r: GaugeReading | null): string | null {
  if (r === null || r.last === null) return b.rangeNoData;
  if (r.min === null || r.max === null) return null;
  return fill(b.range, { range: percentRange(r.min, r.max) });
}

type Rule = NonNullable<typeof model.alerts>["alerts"][number];

/** The player's rules whose condition names this box's cpu or mem. */
const rules = computed<Rule[]>(() => {
  const x = box.value;
  if (x === null) return [];
  return (model.alerts?.alerts ?? []).filter(
    (r) => r.observable === `${x.id}.cpu` || r.observable === `${x.id}.mem`,
  );
});
const unacknowledged = (r: Rule) => r.state === "firing" && !r.acknowledged;
const acknowledged = (r: Rule) => r.state === "acknowledged" || r.acknowledged;

function gaugeAlert(metric: Metric): { alert: "firing" | "acknowledged" | null; nodata: boolean } {
  const on = rules.value.filter((r) => r.observable.endsWith(`.${metric}`));
  const firing = on.filter(unacknowledged);
  const acked = on.filter(acknowledged);
  const active = firing.length > 0 ? firing : acked;
  return {
    alert: firing.length > 0 ? "firing" : acked.length > 0 ? "acknowledged" : null,
    nodata: active.some((r) => r.op === "=nodata"),
  };
}

const gauges = computed(() => {
  const x = box.value;
  if (x === null) return [];
  return METRICS.filter((m) => m in x.metrics).map((metric) => {
    const r = reading(metric);
    return {
      metric,
      label: metric === "cpu" ? b.cpu : b.mem,
      reading: r,
      range: rangeLine(r),
      ...gaugeAlert(metric),
    };
  });
});

const rulesLine = computed(() => {
  const all = rules.value;
  if (all.length === 0) return null;
  let words = fill(b.rules, { n: all.length });
  const firing = all.filter(unacknowledged).length;
  const acked = all.filter(acknowledged).length;
  if (firing > 0) words += fill(b.rulesFiring, { n: firing });
  if (acked > 0) words += fill(b.rulesAcknowledged, { n: acked });
  return words;
});

// --- Actions -------------------------------------------------------------------------

const entries = computed(() =>
  boxId.value === null ? null : actionsFor(model.actions, boxId.value),
);
const actionsFailed = computed(() => model.parts.actions.status === "failed");
const actionsLoading = computed(() => !actionsFailed.value && entries.value === null);
const lateActions = useLateLoading(actionsLoading);
const actionControls = computed<ActionControl[]>(() => (entries.value ?? []).map(controlOf));
const moreLocked = computed(() => model.actions?.more_locked === true);
/**
 * The shared hint under the Actions head: the controls wait while
 * reconnecting, and a failed listing's Try again while a connection is on
 * its way (screens/game, A Failed Part's Try Again).
 */
const actionsHint = computed<string | null>(() => {
  if (reconnecting.value) return b.reconnecting;
  return actionsFailed.value ? wait.value : null;
});

/** A refusal's words, under the control of the action it refused. */
const refusal = ref<{ box: string; kind: string; words: FieldWords } | null>(null);
const busy = ref<string | null>(null);
const refusalShown = computed(() =>
  refusal.value !== null && refusal.value.box === boxId.value ? refusal.value : null,
);
/** A refusal whose action the re-read listing no longer offers: shown under the head. */
const orphanRefusal = computed(() => {
  const r = refusalShown.value;
  if (r === null) return null;
  return actionControls.value.some((c) => c.entry.kind === r.kind) ? null : r;
});
const refusalFor = (entry: ActionEntry) =>
  refusalShown.value?.kind === entry.kind ? refusalShown.value : null;

const ids = {
  hint: `${id}-reconnect`,
  refusal: (kind: string) => `${id}-refusal-${kind}`,
  ownHint: (kind: string) => `${id}-hint-${kind}`,
  range: (metric: string) => `${id}-range-${metric}`,
};

function describedBy(entry: ActionEntry, own?: string): string | undefined {
  const parts: string[] = [];
  if (reconnecting.value) parts.push(ids.hint);
  if (own !== undefined) parts.push(own);
  if (refusalFor(entry) !== null) parts.push(ids.refusal(entry.kind));
  return parts.length === 0 ? undefined : parts.join(" ");
}

const actionButtons = new Map<string, HTMLElement>();
function setButton(kind: string, el: unknown): void {
  if (el instanceof HTMLElement) actionButtons.set(kind, el);
  else actionButtons.delete(kind);
}
const orphanWords = useTemplateRef<HTMLElement>("orphanWords");

/**
 * Focus to an action's control; to the refusal's words under the head when
 * the listing has already taken the control away (screens/box-details,
 * Focus Management: Refused control gone).
 */
const focusButton = (kind: string) => () => {
  const button = actionButtons.get(kind);
  if (button !== undefined) button.focus();
  else if (orphanRefusal.value?.kind === kind) orphanWords.value?.focus();
};

// A re-read listing takes the refused control away, or brings it back:
// focus follows the refusal from the control to its words under the head,
// and back, but only if it is where the refusal was; if the player moved it
// elsewhere, it stays there. Checked before the panel re-renders, while the
// leaving element still holds focus.
watch(
  () => orphanRefusal.value?.kind ?? null,
  (orphan, was) => {
    const kind = orphan ?? was;
    if (kind === null) return;
    const focused = document.activeElement;
    const held =
      orphan !== null
        ? focused !== null && focused === actionButtons.get(kind)
        : focused !== null && focused === orphanWords.value && refusalShown.value?.kind === kind;
    if (held) void nextTick(focusButton(kind));
  },
  { flush: "pre" },
);

/**
 * What an action's answer does (flows/act-on-a-box, Routing Rules):
 * accepted, re-read the state and the listing and move focus to the
 * progress line; refused, show the words under the control, re-read the
 * listing, and give focus back to the control (or its words, once gone).
 */
function answered(entry: ActionEntry, sent: Sent): void {
  store.reread("actions");
  if (sent.accepted) {
    store.reread("state");
    focusProgress = true;
    if (action.value !== null) focusProgressLine();
    return;
  }
  if (sent.words === "wrong-address") {
    showWrongAddress();
    return;
  }
  refusal.value = { box: entry.target, kind: entry.kind, words: sent.words };
  void nextTick(focusButton(entry.kind));
}

async function send(entry: ActionEntry): Promise<void> {
  if (busy.value !== null || reconnecting.value || box.value === null) return;
  refusal.value = null;
  busy.value = entry.kind;
  const sent = await sendAction(model.id, entry, box.value.label);
  busy.value = null;
  answered(entry, sent);
}

// --- Resize ----------------------------------------------------------------------------

/** The size chosen in the select; the first of the listing's by default. */
const chosen = ref<string | null>(null);
const resize = computed(() => {
  const c = actionControls.value.find((x) => x.kind === "resize");
  return c?.kind === "resize" ? c : null;
});
watch(
  () => [boxId.value, resize.value?.sizes.map((s) => s.id).join(",")] as const,
  () => {
    const sizes = resize.value?.sizes ?? [];
    if (!sizes.some((s) => s.id === chosen.value)) chosen.value = sizes[0]?.id ?? null;
  },
  { immediate: true },
);
const chosenSize = computed(() => resize.value?.sizes.find((s) => s.id === chosen.value) ?? null);
const boxPrice = computed(() => {
  const x = box.value;
  if (x === null) return null;
  return state.value?.costs.boxes.find((c) => c.id === x.id)?.price_per_month ?? null;
});

const dialogOpen = ref(false);
const resizing = ref(false);

function review(): void {
  if (reconnecting.value || busy.value !== null || chosenSize.value === null) return;
  dialogOpen.value = true;
}

function closeDialog(): void {
  dialogOpen.value = false;
  void nextTick(focusButton("resize"));
}

async function confirmResize(): Promise<void> {
  const c = resize.value;
  const size = chosenSize.value;
  if (c === null || size === null || box.value === null || busy.value !== null) return;
  refusal.value = null;
  resizing.value = true;
  busy.value = c.entry.kind;
  const sent = await sendAction(model.id, c.entry, box.value.label, { size: size.id });
  busy.value = null;
  resizing.value = false;
  // The dialog closes on the answer (Cancel, before it, withdrew nothing).
  dialogOpen.value = false;
  answered(c.entry, sent);
}

// Another box, or the controls leaving (Watching, Ended, Game left): the
// dialog closes without sending, and a shown refusal is cleared.
watch(boxId, () => {
  dialogOpen.value = false;
  refusal.value = null;
});
watch(controls, (present) => {
  if (!present) dialogOpen.value = false;
});

// --- Size, share, history -----------------------------------------------------------------

const specs = computed(() => {
  const x = box.value;
  if (x === null) return [];
  return [
    { key: "size", label: b.specSize, value: x.size.id, term: false },
    { key: "vcpu", label: b.vcpu, value: String(x.size.vcpu), term: true },
    { key: "memory", label: b.memory, value: memory(x.size.ram_mb), term: false },
    { key: "disk", label: b.disk, value: fill(b.gigabytes, { n: x.size.disk_gb }), term: false },
  ];
});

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
  return {
    text: fill(b.shareText, { box: money(price), total: money(s.costs.total_per_month) }),
    parts,
  };
});

function rangesOf(of: GameStore): { cpu: ChartRange; mem: ChartRange } {
  const held = chartRanges.get(of);
  if (held !== undefined) return held;
  const fresh = reactive<{ cpu: ChartRange; mem: ChartRange }>({ cpu: "24h", mem: "24h" });
  chartRanges.set(of, fresh);
  return fresh;
}
const chartRange = rangesOf(store);

const charts = computed(() => {
  const x = box.value;
  if (x === null) return [];
  return METRICS.filter((m) => m in x.metrics).map((metric) => {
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
      caption: metric === "cpu" ? b.cpuHistory : b.memHistory,
      subject: metric === "cpu" ? b.cpuHistorySubject : b.memHistorySubject,
      thresholds,
      read: async (from: string) => (await api.getHistory(model.id, observable, from)).samples,
    };
  });
});
</script>

<template>
  <p v-if="box === null" class="empty-state" data-box-tab="none">
    {{ b.noneBefore }}<TermTip term="box">{{ b.noneTerm }}</TermTip
    >{{ b.noneAfter }}
  </p>
  <section
    v-else
    :key="box.id"
    :aria-labelledby="`${id}-title`"
    :data-box="box.id"
    data-box-tab="details"
    @keydown.esc="onEscape"
  >
    <div class="panel spread">
      <div class="cluster">
        <span class="kind-tag">{{ kindWords(box.kind) }}</span>
        <h2 :id="`${id}-title`" class="panel-figure">{{ box.label }}</h2>
        <span class="data ink-2">{{ box.id }}</span>
      </div>
      <button
        type="button"
        class="btn btn-quiet btn-sm"
        :aria-label="fill(b.deselectLabel, { box: box.label })"
        @click="deselect"
      >
        {{ b.deselect }}
      </button>
    </div>

    <div v-if="progress" class="panel stack" data-part="progress">
      <p ref="progressText" class="data" tabindex="-1">{{ progress.text }}</p>
      <ProgressLine
        :from="progress.from"
        :to="progress.to"
        :at="progress.at"
        :label="progress.label"
        :value-text="progress.valueText"
      />
    </div>

    <div class="panel stack" data-part="gauges">
      <h3 class="panel-head">
        <TermTip term="utilisation">{{ b.utilisation }}</TermTip>
      </h3>
      <div v-for="gauge in gauges" :key="gauge.metric" class="stack" :data-metric="gauge.metric">
        <MetricGauge
          :label="gauge.label"
          :reading="gauge.reading"
          :alert="gauge.alert"
          :nodata-alert="gauge.nodata"
          :stale="stale"
          :aria-describedby="gauge.range === null ? undefined : ids.range(gauge.metric)"
        />
        <p v-if="gauge.range !== null" :id="ids.range(gauge.metric)" class="stat-sub">
          {{ gauge.range }}
        </p>
      </div>
    </div>

    <div v-if="controls" class="panel stack-lg" data-part="actions">
      <h3 class="panel-head">
        <TermTip term="action">{{ b.actions }}</TermTip>
      </h3>
      <p v-if="actionsHint !== null" :id="ids.hint" class="field-hint">{{ actionsHint }}</p>
      <p
        v-if="orphanRefusal"
        :id="ids.refusal(orphanRefusal.kind)"
        ref="orphanWords"
        class="field-error"
        tabindex="-1"
        :data-refusal="orphanRefusal.kind"
      >
        {{ orphanRefusal.words.text }}
        <span v-if="orphanRefusal.words.codeText" class="data">{{
          orphanRefusal.words.codeText
        }}</span>
      </p>

      <p v-if="actionsFailed" class="load-error">
        {{ b.actionsNotLoaded }}
        <button
          type="button"
          class="btn btn-sm"
          :aria-disabled="wait !== null ? 'true' : undefined"
          :aria-describedby="wait !== null ? ids.hint : undefined"
          @click="wait === null && store.reread('actions')"
        >
          {{ messages.tryAgain }}
        </button>
      </p>
      <div v-else-if="actionsLoading" class="stack" data-part="actions-loading">
        <div class="skeleton"></div>
        <div class="skeleton"></div>
        <p v-if="lateActions" class="loading-line">{{ messages.loading }}</p>
      </div>
      <template v-else>
        <template v-for="control in actionControls" :key="control.entry.kind">
          <div
            v-if="control.kind === 'send'"
            class="stack"
            data-action
            :data-kind="control.entry.kind"
          >
            <button
              :ref="(el) => setButton(control.entry.kind, el)"
              type="button"
              class="btn"
              :aria-busy="busy === control.entry.kind ? 'true' : undefined"
              :aria-disabled="reconnecting ? 'true' : undefined"
              :aria-describedby="
                describedBy(
                  control.entry,
                  control.restart ? ids.ownHint(control.entry.kind) : undefined,
                )
              "
              @click="send(control.entry)"
            >
              {{ control.entry.label }}
            </button>
            <p v-if="control.restart" :id="ids.ownHint(control.entry.kind)" class="field-hint">
              {{ b.restartHint }}
            </p>
            <p
              v-if="refusalFor(control.entry)"
              :id="ids.refusal(control.entry.kind)"
              class="field-error"
            >
              {{ refusalFor(control.entry)?.words.text }}
              <span v-if="refusalFor(control.entry)?.words.codeText" class="data">{{
                refusalFor(control.entry)?.words.codeText
              }}</span>
            </p>
          </div>

          <div
            v-else-if="control.kind === 'resize'"
            class="stack field"
            data-action
            :data-kind="control.entry.kind"
          >
            <span class="field-label">{{ control.entry.label }}</span>
            <template v-if="control.sizes.length > 0">
              <select
                v-model="chosen"
                class="select"
                :aria-label="b.newSize"
                :aria-disabled="reconnecting ? 'true' : undefined"
                :aria-describedby="reconnecting ? ids.hint : undefined"
              >
                <option v-for="size in control.sizes" :key="size.id" :value="size.id">
                  {{ sizeWords(size, currency) }}
                </option>
              </select>
              <div class="cluster">
                <button
                  :ref="(el) => setButton(control.entry.kind, el)"
                  type="button"
                  class="btn"
                  :aria-busy="busy === control.entry.kind ? 'true' : undefined"
                  :aria-disabled="reconnecting ? 'true' : undefined"
                  :aria-describedby="describedBy(control.entry)"
                  @click="review"
                >
                  {{ b.reviewResize }}
                </button>
              </div>
            </template>
            <p v-else class="field-hint">{{ b.noOtherSize }}</p>
            <p
              v-if="refusalFor(control.entry)"
              :id="ids.refusal(control.entry.kind)"
              class="field-error"
            >
              {{ refusalFor(control.entry)?.words.text }}
              <span v-if="refusalFor(control.entry)?.words.codeText" class="data">{{
                refusalFor(control.entry)?.words.codeText
              }}</span>
            </p>
          </div>

          <div v-else class="stack" data-action :data-kind="control.entry.kind">
            <p>{{ control.entry.label }}</p>
            <p class="field-hint">{{ b.cannotSet }}</p>
          </div>
        </template>

        <p v-if="actionControls.length === 0" class="empty-state" data-part="actions-none">
          {{ action ? b.returnWhenUp : b.noActions }}
        </p>
        <p v-if="moreLocked" class="ink-2" data-part="locked">
          <span aria-hidden="true">{{ b.lockedGlyph }}</span><TermTip term="locked action">{{
            b.moreLocked
          }}</TermTip>
        </p>
      </template>
      <span class="visually-hidden" aria-live="polite">{{ refusalShown?.words.text ?? "" }}</span>
    </div>

    <div class="panel spread" data-part="rules">
      <button
        v-if="rulesLine"
        type="button"
        class="link"
        @click="screen.showTab({ tab: 'alerts' })"
      >
        {{ rulesLine }}
      </button>
      <p v-else class="ink-2">
        {{ b.rulesNoneBefore }}<TermTip term="alert rule">{{ b.rulesNoneTerm }}</TermTip
        >{{ b.rulesNoneAfter }}
      </p>
      <button
        v-if="controls && box"
        type="button"
        class="btn btn-quiet btn-sm"
        data-part="new-rule"
        :aria-disabled="reconnecting ? 'true' : undefined"
        :aria-describedby="reconnecting ? ids.hint : undefined"
        @click="!reconnecting && screen.showTab({ tab: 'alerts', newRuleOn: box.id })"
      >
        {{ b.newRuleOnBox }}
      </button>
    </div>

    <div class="panel" data-part="size">
      <h3 class="panel-head">
        <TermTip term="size">{{ b.size }}</TermTip>
        <span
          v-if="boxPrice !== null"
          class="panel-figure"
          :data-stale="stale ? 'true' : undefined"
          >{{ fill(b.perMonth, { amount: money(boxPrice) }) }}</span
        >
      </h3>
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

    <div v-if="share" class="panel stack" data-part="share">
      <h3 class="panel-head">{{ b.share }}</h3>
      <p class="data">{{ share.text }}</p>
      <ShareBar :parts="share.parts" />
    </div>

    <div v-if="state" class="panel stack-lg" data-part="history">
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
      />
    </div>

    <ResizeDialog
      v-if="dialogOpen && controls && resize && chosenSize && boxPrice !== null"
      :title="resize.entry.label"
      :current="{ size: box.size, price: boxPrice }"
      :chosen="chosenSize"
      :currency="currency"
      :busy="resizing"
      :reconnecting="reconnecting"
      :hint-id="ids.hint"
      @cancel="closeDialog"
      @confirm="confirmResize"
    />
  </section>
</template>
