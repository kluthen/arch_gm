<script setup lang="ts">
// The Alerts tab (screens/alert-rules; flows/alerts): the rules, each with
// its alert's state, condition, observed value and since when, its hold
// line, Acknowledge and Delete; the new rule form; and the alert log, a
// second view of the same tab. Every state, value and time is the
// server's, from the rules endpoint, the alert log and the stream's alert
// messages: the tab decides no alert's state. It never switches the
// shown tab: the screen passes it what opened it (ui_game_screen_regions).
// @spec-link [[req_ui_alert_rules]]
// @spec-link [[rule_alert_lifecycle]]
// @spec-link [[rule_alerts_listing_fields]]
// @spec-link [[rule_alert_actions_are_player_actions]]
// @spec-link [[rule_ui_shows_refusals_in_words]]
// @spec-link [[rule_ui_holds_no_rule]]
// @spec-link [[rule_ui_accessibility]]
// @spec-link [[ui_game_screen_regions]]
// @spec-link [[specification_game_screen_modes]]
import { computed, nextTick, onBeforeUnmount, reactive, ref, useId, watch } from "vue";
import * as api from "../../api/client";
import { ApiError, Unreachable, requestError } from "../../api/client";
import { alertsTabState, emptyDraft } from "../../alertsTab";
import { gameNames, observedWords, ruleWords, valueWords } from "../../condition";
import { rowTime, shortTime } from "../../format";
import { controlsPresent, useGameScreen, type TabRequest } from "../../gameScreen";
import { useLateLoading } from "../../loading";
import { fill, messages } from "../../messages";
import { fieldWords, type FieldWords } from "../../refusals";
import { showWrongAddress } from "../../router";
import { useCompact } from "../../viewport";
import DataTable, { type DataColumn, type DataRow } from "../DataTable.vue";
import RuleForm from "../RuleForm.vue";
import TermTip from "../TermTip.vue";

type AlertsRequest = TabRequest & { tab: "alerts" };

const props = defineProps<{ request: AlertsRequest }>();

defineOptions({ name: "AlertsTab" });

const a = messages.alerts;
const screen = useGameScreen();
const { model, store, mode, stale } = screen;
const tab = alertsTabState(store);
const draft = tab.draft;
const id = useId();
const ids = {
  rulesHeading: `${id}-rules-heading`,
  logHeading: `${id}-log-heading`,
  hint: `${id}-hint`,
  limit: `${id}-limit`,
};

const names = computed(() => gameNames(model.state));
const controls = computed(() => controlsPresent(mode.value));
const reconnecting = computed(() => mode.value === "reconnecting");

type Rule = NonNullable<typeof model.alerts>["alerts"][number];

const loaded = computed(() => model.alerts !== null);
/** The rules in code-point order of their ids: they never move when their state changes. */
const rules = computed<Rule[]>(() =>
  [...(model.alerts?.alerts ?? [])].sort((x, y) =>
    x.rule < y.rule ? -1 : x.rule > y.rule ? 1 : 0,
  ),
);
const ruleIds = computed(() => rules.value.map((r) => r.rule));
const limit = computed(() => model.alerts?.limit ?? 32);
const atLimit = computed(() => loaded.value && rules.value.length >= limit.value);

const unacknowledged = (r: Rule) => r.state === "firing" && !r.acknowledged;
const acknowledgedFiring = (r: Rule) => r.state === "acknowledged" || r.acknowledged;

// --- A failed read's Try again (screens/game, A Failed Part's Try Again) ----------

/** The words a failed read's Try again waits with, or null when it reads. */
const waitWords = computed<string | null>(() => {
  if (mode.value === "ended") return null;
  switch (model.connection) {
    case "connecting":
      return a.connecting;
    case "reconnecting":
    case "unreachable":
      return a.reconnecting;
    default:
      return null;
  }
});

const rulesFailed = computed(() => !loaded.value && model.parts.alerts.status === "failed");
const rulesLoading = computed(() => !loaded.value && !rulesFailed.value);
const rulesLate = useLateLoading(() => rulesLoading.value);

const logFailed = computed(
  () => model.parts.alertLog.status === "failed" && model.alertLog.length === 0,
);
const logLoading = computed(
  () => !logFailed.value && model.parts.alertLog.status !== "loaded" && model.alertLog.length === 0,
);
const logLate = useLateLoading(() => logLoading.value);

/** The hint under a view's heading: the game's controls wait, or a failed read's Try again does. */
function hintFor(failed: boolean): string | null {
  if (reconnecting.value) return a.reconnecting;
  return failed ? waitWords.value : null;
}
const rulesHint = computed(() => hintFor(rulesFailed.value));
const logHint = computed(() => hintFor(logFailed.value));

function retry(part: "alerts" | "alertLog"): void {
  if (waitWords.value === null) store.reread(part);
}

// --- Announcements ---------------------------------------------------------------

const status = ref("");
function announce(words: string): void {
  status.value = "";
  void nextTick(() => (status.value = words));
}

// --- Focus -------------------------------------------------------------------------

const headings = new Map<string, HTMLElement>();
const deleteButtons = new Map<string, HTMLElement>();
const confirmCancels = new Map<string, HTMLElement>();
function setRef(map: Map<string, HTMLElement>, rule: string, el: unknown): void {
  if (el instanceof HTMLElement) map.set(rule, el);
  else map.delete(rule);
}
const rulesHeadingEl = ref<HTMLElement | null>(null);
const newRuleEl = ref<HTMLButtonElement | null>(null);
const form = ref<InstanceType<typeof RuleForm> | null>(null);

function focusRule(rule: string): void {
  const el = headings.get(rule);
  el?.scrollIntoView({ block: "nearest" });
  el?.focus();
}

function focusHeading(): void {
  rulesHeadingEl.value?.focus();
}

/** The rule whose item holds focus: when its focused control leaves, focus goes on. */
let focusedRule: string | null = null;
function onFocusIn(event: FocusEvent): void {
  const target = event.target instanceof HTMLElement ? event.target : null;
  focusedRule = target?.closest<HTMLElement>("li[data-rule]")?.dataset.rule ?? null;
}

const focusLost = () => {
  const active = document.activeElement;
  return active === null || active === document.body || !active.isConnected;
};

/** After a rule leaves: the next rule's id, else the previous one's, else New rule or the heading. */
function focusAfterDelete(rule: string, before: readonly string[]): void {
  focusedRule = null;
  const at = before.indexOf(rule);
  const now = ruleIds.value;
  const next = before.slice(at + 1).find((r) => now.includes(r));
  const previous = [...before.slice(0, Math.max(0, at))].reverse().find((r) => now.includes(r));
  const target = next ?? previous;
  if (target !== undefined) focusRule(target);
  else if (newRuleEl.value !== null) newRuleEl.value.focus();
  else focusHeading();
}

// When a focused control disappears (Acknowledge on an alert that was
// acknowledged or resolved), focus goes to its rule's id; when the rule
// itself leaves, to its neighbour (Focus and Keyboard).
watch(
  () => rules.value.map((r) => `${r.rule} ${r.state} ${r.acknowledged}`).join("\n"),
  () => {
    const rule = focusedRule;
    const before = [...headings.keys()];
    if (rule === null) return;
    void nextTick(() => {
      if (!focusLost()) return;
      if (headings.has(rule)) focusRule(rule);
      else focusAfterDelete(rule, before);
    });
  },
);

// --- The form ------------------------------------------------------------------------

const formOpen = computed(() => draft.open && controls.value);

async function openForm(): Promise<void> {
  if (!controls.value || reconnecting.value || atLimit.value) return;
  draft.open = true;
  await nextTick();
  form.value?.focusField("watch");
}

function closeForm(): void {
  Object.assign(draft, emptyDraft());
  void nextTick(() => {
    if (newRuleEl.value !== null) newRuleEl.value.focus();
    else focusHeading();
  });
}

async function ruleSet(rule: string): Promise<void> {
  Object.assign(draft, emptyDraft());
  announce(fill(a.ruleSet, { rule }));
  await nextTick();
  focusRule(rule);
}

// An unsent draft is discarded when the game ends (flows/alerts, Routing Rules).
watch(
  () => mode.value === "ended",
  (ended) => {
    if (ended) Object.assign(draft, emptyDraft());
  },
);

// --- Acknowledge and Delete ------------------------------------------------------------

const acking = reactive<Record<string, boolean>>({});
const deleting = reactive<Record<string, boolean>>({});
const confirming = ref<string | null>(null);
const ruleErrors = reactive<Record<string, FieldWords>>({});
/** Requests that got no answer, until the rules are read again. */
const lost = new Map<string, "ack" | "delete">();

// A rule's state change ends its busy Acknowledge and its refusal.
watch(
  () => rules.value.map((r) => [r.rule, `${r.state} ${r.acknowledged}`] as const),
  (now, before) => {
    const was = new Map(before ?? []);
    for (const [rule, state] of now) {
      if (was.get(rule) === state) continue;
      delete acking[rule];
      delete ruleErrors[rule];
    }
  },
);

// What the tab's own actions did, once the stream reports it.
watch(
  () => model.alertLog.length,
  () => {
    const last = model.alertLog.at(-1);
    if (last === undefined) return;
    if (last.state === "acknowledged" && acking[last.rule] === true) {
      delete acking[last.rule];
      announce(fill(a.acknowledged, { rule: last.rule }));
    }
    if (last.state === "deleted" && deleting[last.rule] === true) {
      delete deleting[last.rule];
      if (confirming.value === last.rule) confirming.value = null;
      announce(fill(a.deleted, { rule: last.rule }));
    }
  },
);

// A lost request: once the rules are read again, what happened shows by
// itself; what did not says it was not sent. Nothing is resent.
const unlisten = store.listen({
  read: (part) => {
    if (part !== "alerts" || lost.size === 0) return;
    for (const [rule, kind] of lost) {
      const r = rules.value.find((x) => x.rule === rule);
      if (r === undefined) continue;
      if (kind === "delete" || unacknowledged(r)) ruleErrors[rule] = { text: a.notSent };
    }
    lost.clear();
  },
});
onBeforeUnmount(unlisten);

/** Shows a refused acknowledgement or deletion, unless its control has already gone. */
function refused(rule: string, kind: "ack" | "delete", err: unknown): void {
  const error = requestError(err);
  if (error instanceof Unreachable) {
    lost.set(rule, kind);
    return;
  }
  const r = rules.value.find((x) => x.rule === rule);
  if (r === undefined || (kind === "ack" && !unacknowledged(r))) return; // already explained
  const words =
    error instanceof ApiError
      ? fieldWords(error, { op: "alert-action", rule })
      : { text: messages.briefing.unreachable };
  if (words === "wrong-address") showWrongAddress();
  else ruleErrors[rule] = words;
}

async function acknowledge(rule: string): Promise<void> {
  if (acking[rule] === true || reconnecting.value) return;
  acking[rule] = true;
  delete ruleErrors[rule];
  try {
    await api.ackAlert(model.id, rule);
  } catch (err) {
    delete acking[rule];
    refused(rule, "ack", err);
  }
}

async function askDelete(rule: string): Promise<void> {
  if (reconnecting.value) return;
  delete ruleErrors[rule];
  confirming.value = rule;
  await nextTick();
  confirmCancels.get(rule)?.focus();
}

async function cancelDelete(rule: string): Promise<void> {
  confirming.value = null;
  await nextTick();
  deleteButtons.get(rule)?.focus();
}

async function confirmDelete(rule: string): Promise<void> {
  if (deleting[rule] === true || reconnecting.value) return;
  deleting[rule] = true;
  delete ruleErrors[rule];
  try {
    await api.deleteAlert(model.id, rule);
  } catch (err) {
    delete deleting[rule];
    confirming.value = null;
    refused(rule, "delete", err);
  }
}

function confirmWords(r: Rule): string {
  if (unacknowledged(r)) return fill(a.confirmFiring, { rule: r.rule });
  if (acknowledgedFiring(r)) return fill(a.confirmAcknowledged, { rule: r.rule });
  return fill(a.confirmResolved, { rule: r.rule });
}

// --- The rule items ---------------------------------------------------------------------

interface Item {
  readonly rule: Rule;
  readonly chip: { readonly cls: string; readonly text: string };
  readonly words: string | null;
  readonly observed: string;
  readonly holds: boolean;
  /** "Holds" is a term on the first item that shows it. */
  readonly holdsTerm: boolean;
}

const items = computed<Item[]>(() => {
  const clock = model.state?.time ?? null;
  let termShown = false;
  return rules.value.map((r) => {
    const holds = unacknowledged(r);
    const holdsTerm = holds && !termShown;
    if (holds) termShown = true;
    const chip = holds
      ? { cls: "chip-alert", text: a.chipFiring }
      : acknowledgedFiring(r)
        ? { cls: "chip-warn", text: a.chipAcknowledged }
        : { cls: "chip-ok", text: a.chipResolved };
    const observed = fill(a.observed, {
      value: observedWords(r, names.value),
      time: clock === null ? r.since : shortTime(r.since, clock),
    });
    return {
      rule: r,
      chip,
      words: ruleWords(r, names.value),
      observed: stale.value ? `${a.lastKnown}${observed}` : observed,
      holds,
      holdsTerm,
    };
  });
});

const emptyText = computed(() =>
  mode.value === "ended" ? a.emptyEnded : controls.value ? a.empty : a.emptyWatching,
);

// --- Opening the tab (Opening the Tab) ---------------------------------------------------

let pending: AlertsRequest | null = null;

async function open(request: AlertsRequest): Promise<void> {
  if (request.rule === undefined && request.firing !== true && request.newRuleOn === undefined) {
    return; // Opened by the tab: the view last shown, focus on the tab.
  }
  tab.view = "rules";
  await nextTick();
  if (request.newRuleOn !== undefined) {
    if (!controls.value || atLimit.value) {
      focusHeading();
      return;
    }
    draft.observable = `${request.newRuleOn}.cpu`;
    draft.open = true;
    await nextTick();
    form.value?.focusField("condition");
    return;
  }
  if (request.rule !== undefined && headings.has(request.rule)) {
    focusRule(request.rule);
    return;
  }
  const firing = rules.value.find(unacknowledged);
  if (request.firing === true && firing !== undefined) focusRule(firing.rule);
  else focusHeading();
}

watch(
  () => props.request,
  (request) => {
    if (loaded.value) void open(request);
    else pending = request;
  },
  { immediate: true },
);
watch(loaded, (now) => {
  if (!now || pending === null) return;
  const request = pending;
  pending = null;
  void open(request);
});

// --- The log ------------------------------------------------------------------------------

const compact = useCompact();
const LOG_PAGE = 200;
const logShown = ref(LOG_PAGE);

const logColumns = computed<DataColumn[]>(() => [
  { key: "time", label: a.logTime, cellClass: "data nowrap" },
  { key: "rule", label: a.logRule, cellClass: "data" },
  { key: "change", label: a.logChange, cellClass: "ink-1 nowrap" },
  ...(compact.value ? [] : [{ key: "observed", label: a.logObserved, num: true }]),
]);

const logAll = computed<DataRow[]>(() => {
  const currency = names.value.currency;
  return [...model.alertLog].reverse().map((e, i) => ({
    key: e.n === null ? `tick-${e.tick}-${i}` : `n-${e.n}`,
    cells: {
      time: rowTime(e.time),
      rule: e.rule,
      change: a.changes[e.state] ?? e.state,
      // A deleted rule's entry carries no value: an empty cell.
      observed:
        e.value === null && e.state === "deleted" ? "" : valueWords(e.unit, e.value, currency),
    },
  }));
});
const logRows = computed(() => logAll.value.slice(0, logShown.value));
const logMore = computed(() => Math.min(LOG_PAGE, logAll.value.length - logShown.value));
</script>

<template>
  <div data-part="alerts" @focusin="onFocusIn">
    <div class="panel">
      <div class="seg-control view-switch" role="group" :aria-label="a.viewLabel">
        <button
          type="button"
          class="seg-option"
          :aria-pressed="tab.view === 'rules' ? 'true' : 'false'"
          @click="tab.view = 'rules'"
        >
          {{ a.viewRules }}
        </button>
        <button
          type="button"
          class="seg-option"
          :aria-pressed="tab.view === 'log' ? 'true' : 'false'"
          @click="tab.view = 'log'"
        >
          {{ a.viewLog }}
        </button>
      </div>
    </div>

    <div v-if="tab.view === 'rules'" data-view="rules">
      <div class="panel stack">
        <div class="panel-head">
          <h3 :id="ids.rulesHeading" ref="rulesHeadingEl" tabindex="-1">
            <TermTip term="alert rule">{{ a.rulesHeading }}</TermTip>
          </h3>
          <span class="panel-figure data" data-figure="rules-count">
            <template v-if="loaded">
              <span aria-hidden="true">{{ fill(a.count, { n: rules.length, limit }) }}</span>
              <span class="visually-hidden">{{
                fill(a.countLabel, { n: rules.length, limit })
              }}</span>
            </template>
            <template v-else>{{ a.countLoading }}</template>
          </span>
          <button
            v-if="controls && loaded && !formOpen"
            ref="newRuleEl"
            type="button"
            class="btn btn-sm"
            :aria-disabled="reconnecting || atLimit ? 'true' : undefined"
            :aria-describedby="reconnecting ? ids.hint : atLimit ? ids.limit : undefined"
            @click="openForm"
          >
            {{ a.newRule }}
          </button>
        </div>
        <p v-if="atLimit" :id="ids.limit" class="field-hint">{{ fill(a.limitNote, { limit }) }}</p>
        <p v-if="rulesHint !== null" :id="ids.hint" class="field-hint">{{ rulesHint }}</p>
        <p class="ink-2" data-part="states-key">
          {{ a.keyBefore }}<TermTip term="alert">{{ a.keyAlert }}</TermTip
          >{{ a.keyIs }}<TermTip term="resolved">{{ a.keyResolved }}</TermTip
          >{{ a.keyFiringBefore }}<TermTip term="firing">{{ a.keyFiring }}</TermTip
          >{{ a.keyAcknowledgedBefore }}<TermTip term="acknowledge">{{ a.keyAcknowledged }}</TermTip
          >{{ a.keyAfter }}
        </p>
      </div>

      <RuleForm
        v-if="formOpen"
        ref="form"
        :limit="limit"
        :reconnecting="reconnecting"
        :hint-id="ids.hint"
        @set="ruleSet"
        @cancel="closeForm"
      />

      <p v-if="rulesFailed" class="load-error">
        {{ a.rulesNotLoaded }}
        <button
          type="button"
          class="btn btn-sm"
          :aria-disabled="waitWords !== null ? 'true' : undefined"
          :aria-describedby="waitWords !== null ? ids.hint : undefined"
          @click="retry('alerts')"
        >
          {{ messages.tryAgain }}
        </button>
      </p>
      <div v-else-if="rulesLoading" class="stack" aria-busy="true">
        <div class="skeleton"></div>
        <div class="skeleton"></div>
        <div class="skeleton"></div>
        <p v-if="rulesLate" class="loading-line">{{ messages.loading }}</p>
      </div>
      <p v-else-if="items.length === 0" class="empty-state">{{ emptyText }}</p>
      <ul v-else role="list" data-part="rule-list">
        <li
          v-for="item in items"
          :key="item.rule.rule"
          class="list-row"
          :data-rule="item.rule.rule"
        >
          <div class="list-row-head">
            <h4
              :ref="(el) => setRef(headings, item.rule.rule, el)"
              class="data"
              tabindex="-1"
              data-part="rule-id"
            >
              {{ item.rule.rule }}
            </h4>
            <span class="chip" :class="item.chip.cls">{{ item.chip.text }}</span>
          </div>
          <p data-part="condition">
            <span v-if="item.words !== null" class="ink-1">{{ item.words }} </span><span
              class="data ink-2"
              >{{ item.rule.condition }}</span
            >
          </p>
          <p class="data ink-2" data-part="observed">{{ item.observed }}</p>
          <p v-if="item.holds" class="ink-2" data-part="hold">
            {{ a.holdsGlyph }}<TermTip v-if="item.holdsTerm" term="held">{{ a.holds }}</TermTip
            ><template v-else>{{ a.holds }}</template
            >{{ a.holdsAfter }}
          </p>
          <template v-if="controls">
            <div v-if="confirming === item.rule.rule" class="inline-confirm">
              <span>{{ confirmWords(item.rule) }}</span>
              <button
                type="button"
                class="btn btn-danger btn-sm"
                :aria-busy="deleting[item.rule.rule] ? 'true' : undefined"
                :aria-disabled="reconnecting ? 'true' : undefined"
                :aria-describedby="reconnecting ? ids.hint : undefined"
                @click="confirmDelete(item.rule.rule)"
              >
                {{ a.delete }}
              </button>
              <button
                :ref="(el) => setRef(confirmCancels, item.rule.rule, el)"
                type="button"
                class="btn btn-quiet btn-sm"
                @click="cancelDelete(item.rule.rule)"
                @keydown.esc.stop="cancelDelete(item.rule.rule)"
              >
                {{ a.cancel }}
              </button>
            </div>
            <div v-else class="cluster">
              <button
                v-if="item.holds"
                type="button"
                class="btn btn-alert btn-sm"
                :aria-label="fill(a.acknowledgeLabel, { rule: item.rule.rule })"
                :aria-busy="acking[item.rule.rule] ? 'true' : undefined"
                :aria-disabled="reconnecting ? 'true' : undefined"
                :aria-describedby="reconnecting ? ids.hint : undefined"
                @click="acknowledge(item.rule.rule)"
              >
                {{ a.acknowledge }}
              </button>
              <button
                :ref="(el) => setRef(deleteButtons, item.rule.rule, el)"
                type="button"
                class="btn btn-danger btn-sm"
                :aria-label="fill(a.deleteLabel, { rule: item.rule.rule })"
                :aria-disabled="reconnecting ? 'true' : undefined"
                :aria-describedby="reconnecting ? ids.hint : undefined"
                @click="askDelete(item.rule.rule)"
              >
                {{ a.delete }}
              </button>
            </div>
          </template>
          <p v-if="ruleErrors[item.rule.rule]" class="field-error">
            {{ ruleErrors[item.rule.rule]?.text }}
            <span v-if="ruleErrors[item.rule.rule]?.codeText" class="data">{{
              ruleErrors[item.rule.rule]?.codeText
            }}</span>
          </p>
        </li>
      </ul>
    </div>

    <div v-else data-view="log">
      <div class="panel stack">
        <div class="panel-head">
          <h3 :id="ids.logHeading">
            <TermTip term="alert log">{{ a.logHeading }}</TermTip>
          </h3>
        </div>
        <p v-if="logHint !== null" :id="ids.hint" class="field-hint">{{ logHint }}</p>
      </div>
      <p v-if="logFailed" class="load-error">
        {{ a.logNotLoaded }}
        <button
          type="button"
          class="btn btn-sm"
          :aria-disabled="waitWords !== null ? 'true' : undefined"
          :aria-describedby="waitWords !== null ? ids.hint : undefined"
          @click="retry('alertLog')"
        >
          {{ messages.tryAgain }}
        </button>
      </p>
      <div v-else-if="logLoading" class="stack" aria-busy="true">
        <div class="skeleton"></div>
        <div class="skeleton"></div>
        <div class="skeleton"></div>
        <p v-if="logLate" class="loading-line">{{ messages.loading }}</p>
      </div>
      <p v-else-if="logRows.length === 0" class="empty-state">{{ a.logEmpty }}</p>
      <template v-else>
        <DataTable
          :columns="logColumns"
          :rows="logRows"
          :label="a.logHeading"
          data-table="alert-log"
        >
          <template #cell-change="{ row, value }"
            >{{ value
            }}<template v-if="compact && row.cells.observed"
              ><br /><span class="data ink-2">{{ row.cells.observed }}</span></template
            ></template
          >
        </DataTable>
        <button v-if="logMore > 0" type="button" class="btn btn-sm" @click="logShown += LOG_PAGE">
          {{ fill(a.showMore, { n: logMore }) }}
        </button>
      </template>
    </div>

    <p class="visually-hidden" aria-live="polite" data-part="status">{{ status }}</p>
  </div>
</template>
