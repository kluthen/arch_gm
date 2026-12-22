<script setup lang="ts">
// The new alert rule form (screens/alert-rules, New Rule Form; Composing
// the Condition; flows/alerts, Setting a Rule): Watch, Condition, Value
// and Rule id, the preview, then Set rule. It composes the condition in
// v0.1's syntax and checks only that the required fields are filled: the
// server judges the value, the id and the condition, and a refusal shows
// under the field it concerns. Set rule stays busy until the rule is
// listed or a refusal arrives. The draft lives in the tab's kept state.
// @spec-link [[req_ui_alert_rules]]
import { computed, nextTick, onBeforeUnmount, ref, useId, useTemplateRef, watch } from "vue";
import * as api from "../api/client";
import { ApiError, Unreachable, requestError } from "../api/client";
import { alertsTabState, type RuleField } from "../alertsTab";
import {
  OPS,
  compose,
  conditionWords,
  gameNames,
  observable,
  opAfterChoice,
  opsFor,
  proposedRuleId,
  unitOf,
  valueHint,
  valueWords,
  watchGroups,
} from "../condition";
import { countOf, currencySymbol } from "../format";
import { boxOf } from "../boxes";
import { useGameScreen } from "../gameScreen";
import { fill, messages } from "../messages";
import { fieldWords, type FieldWords } from "../refusals";
import { showWrongAddress } from "../router";
import { segmentMrr, signalValue } from "../stores/game";

const props = defineProps<{
  /** The rules endpoint's limit, for too_many_rules. */
  limit: number;
  /** Reconnecting: Set rule waits, aria-disabled, described by the hint. */
  reconnecting: boolean;
  /** The "Reconnecting…" hint's id. */
  hintId: string;
}>();
const emit = defineEmits<{ set: [rule: string]; cancel: [] }>();

defineOptions({ name: "RuleForm" });

const a = messages.alerts;
const screen = useGameScreen();
const { model, store } = screen;
const draft = alertsTabState(store).draft;
const id = useId();
const ids = {
  title: `${id}-title`,
  watch: `${id}-watch`,
  condition: `${id}-condition`,
  value: `${id}-value`,
  valueHint: `${id}-value-hint`,
  rule: `${id}-rule`,
  ruleHint: `${id}-rule-hint`,
  formError: `${id}-form-error`,
};
const errorId = (field: RuleField) => `${id}-${field}-error`;

const names = computed(() => gameNames(model.state));
// @spec-link [[rule_alert_conditions_on_signals]]
const groups = computed(() =>
  watchGroups(model.hello?.observables.map((o) => o.name) ?? [], names.value),
);
const chosen = computed(() =>
  draft.observable === "" ? null : observable(draft.observable, names.value),
);
const ops = computed(() =>
  chosen.value === null ? OPS.filter((op) => op !== "=nodata") : opsFor(chosen.value),
);
const unit = computed(() => (chosen.value === null ? null : unitOf(chosen.value)));
const currency = computed(() => names.value.currency);
const valueShown = computed(() => draft.op !== "=nodata");

/** What a signal counts, for the Value field's unit and hint and the now line. */
const signal = computed(() => chosen.value?.signal);

// @spec-link [[rule_hardware_health_sensor]]
const hint = computed(() => {
  // A hardware observable's hint is its values in words; it has no unit.
  const values = chosen.value === null ? null : valueHint(chosen.value);
  if (values !== null) return values;
  if (signal.value === "tickets") return a.hintTickets;
  if (signal.value === "mentions") return a.hintMentions;
  switch (unit.value) {
    case "percent":
      return a.hintPercent;
    case "count":
      return a.hintCustomers;
    case "money":
      return a.hintMoney;
    default:
      return null;
  }
});

// --- Following the choices ------------------------------------------------------

// An observable chosen takes its kind's condition, or keeps the player's.
watch(
  () => draft.observable,
  () => {
    if (chosen.value !== null) draft.op = opAfterChoice(chosen.value, draft.op);
  },
  { immediate: true },
);

// The rule id follows the condition until the player types in it.
watch(
  () => [draft.observable, draft.op, draft.value, draft.ruleTyped] as const,
  () => {
    if (!draft.ruleTyped) draft.rule = proposedRuleId(draft.observable, draft.op, draft.value);
  },
  { immediate: true },
);

function onRuleInput(): void {
  draft.ruleTyped = draft.rule !== "";
}

// An error clears when the player changes the field it sits under.
watch(
  () => draft.observable,
  () => delete draft.errors.watch,
);
watch(
  () => draft.op,
  () => delete draft.errors.condition,
);
watch(
  () => draft.value,
  () => delete draft.errors.value,
);
watch(
  () => draft.rule,
  () => {
    if (draft.ruleTyped) delete draft.errors.rule;
  },
);

// --- Preview --------------------------------------------------------------------

const complete = computed(
  () =>
    chosen.value !== null &&
    draft.op !== "" &&
    (draft.op === "=nodata" || draft.value.trim() !== ""),
);
const raw = computed(() =>
  complete.value && draft.op !== "" ? compose(draft.observable, draft.op, draft.value) : null,
);
const sentence = computed<{ text: string; done: boolean }>(() => {
  if (chosen.value === null || draft.op === "") return { text: a.sentenceChoose, done: false };
  if (!complete.value) return { text: a.sentenceValue, done: false };
  const words = conditionWords(chosen.value, draft.op, draft.value, currency.value);
  return { text: fill(a.sentence, { words: words ?? raw.value ?? "" }), done: true };
});

/** The observable's latest value, from the frames and the state; never a verdict. */
// @spec-link [[rule_ui_holds_no_rule]]
const now = computed<string | null>(() => {
  const o = chosen.value;
  const s = model.state;
  if (o === null || s === null || unit.value === null) return null;
  let value: number | string | null;
  if (o.kind === "box-metric" && o.box !== undefined && o.metric !== undefined) {
    const frame = model.frame?.observables[o.name];
    const box = boxOf(s, o.box.id);
    value = frame !== undefined ? frame.last : (box?.metrics[o.metric] ?? null);
  } else if (o.kind === "signal") {
    // A signal no frame has carried yet is not yet known, never 0.
    const n = signalValue(model, o.name);
    if (n === null) return fill(a.now, { value: a.notYetKnown });
    return fill(a.now, { value: countOf(n, o.signal === "tickets" ? "ticket" : "mention") });
  } else if (o.kind === "customers") {
    // A count carries its noun, as the map counts a segment: accounts in a contract segment.
    const seg = s.segments.find((x) => x.id === o.segment?.id);
    const n = o.segment === undefined ? s.customers : (seg?.customers ?? null);
    if (n === null) return fill(a.now, { value: messages.data.noData });
    return fill(a.now, { value: countOf(n, seg?.kind === "contract" ? "account" : "customer") });
  } else if (o.kind === "money" && o.segment !== undefined) {
    value = segmentMrr(model, o.segment.id);
  } else if (o.kind === "money") {
    value = o.name === "mrr" ? s.mrr : o.name === "cash" ? s.cash : s.unbilled;
  } else {
    value = model.frame?.observables[o.name]?.last ?? null;
  }
  return fill(a.now, { value: valueWords(unit.value, value, currency.value) });
});

// --- Sending ----------------------------------------------------------------------

const busy = ref(false);
/** The rule accepted, until the rules list it. */
const waitingFor = ref<string | null>(null);
/** A rule whose request got no answer, until the rules are read again. */
let lost: string | null = null;

const fields = {
  watch: useTemplateRef<HTMLSelectElement>("watchEl"),
  condition: useTemplateRef<HTMLSelectElement>("conditionEl"),
  value: useTemplateRef<HTMLInputElement>("valueEl"),
  rule: useTemplateRef<HTMLInputElement>("ruleEl"),
};
const setButton = useTemplateRef<HTMLButtonElement>("setButton");

function focusField(field: RuleField): void {
  fields[field].value?.focus();
}

const listed = (rule: string) => model.alerts?.alerts.some((r) => r.rule === rule) ?? false;

watch(
  () => (waitingFor.value === null ? false : listed(waitingFor.value)),
  (now) => {
    if (!now || waitingFor.value === null) return;
    const rule = waitingFor.value;
    waitingFor.value = null;
    busy.value = false;
    emit("set", rule);
  },
);

// A lost request: once the rules are read again, the rule is listed (it
// was set), or the form says it was not sent. Nothing is resent.
const unlisten = store.listen({
  read: (part) => {
    if (part !== "alerts" || lost === null) return;
    const rule = lost;
    lost = null;
    if (listed(rule)) emit("set", rule);
    else draft.formError = { text: a.notSent };
  },
});
onBeforeUnmount(unlisten);

/** The field a refusal sits under, or null for form-error. */
// @spec-link [[rule_ui_shows_refusals_in_words]]
function refusedField(error: ApiError): RuleField | null {
  switch (error.code) {
    case "unknown_observable":
      return "watch";
    case "invalid_condition":
      return draft.op === "=nodata" ? "condition" : "value";
    case "rule_exists":
      return "rule";
  }
  if (error.path === "rule") return "rule";
  if (error.path === "condition") return draft.op === "=nodata" ? "condition" : "value";
  return null;
}

function required(): RuleField | null {
  const errors: Partial<Record<RuleField, FieldWords>> = {};
  if (draft.observable === "") errors.watch = { text: a.chooseWatch };
  if (draft.op === "") errors.condition = { text: a.chooseCondition };
  if (draft.op !== "=nodata" && draft.value.trim() === "") errors.value = { text: a.enterValue };
  if (draft.rule.trim() === "") errors.rule = { text: a.enterRuleId };
  draft.errors = errors;
  const order: RuleField[] = ["watch", "condition", "value", "rule"];
  return order.find((f) => errors[f] !== undefined) ?? null;
}

// @spec-link [[rule_alert_actions_are_player_actions]]
// @spec-link [[rule_ui_shows_refusals_in_words]]
async function submit(): Promise<void> {
  if (busy.value || props.reconnecting) return;
  draft.formError = null;
  const empty = required();
  if (empty !== null) {
    focusField(empty);
    return;
  }
  if (draft.op === "") return;
  const rule = draft.rule.trim();
  const condition = compose(draft.observable, draft.op, draft.value);
  busy.value = true;
  try {
    await api.setAlert(model.id, { rule, condition });
    if (listed(rule)) {
      busy.value = false;
      emit("set", rule);
    } else {
      waitingFor.value = rule;
    }
  } catch (err) {
    busy.value = false;
    const error = requestError(err);
    if (error instanceof Unreachable) {
      lost = rule;
      return;
    }
    const words = fieldWords(error, { rule, observable: draft.observable, limit: props.limit });
    if (words === "wrong-address") {
      showWrongAddress();
      return;
    }
    const field = error instanceof ApiError ? refusedField(error) : null;
    if (field === null) {
      draft.formError = words;
      setButton.value?.focus();
    } else {
      draft.errors = { [field]: words };
      await nextTick();
      focusField(field);
    }
  }
}

const describedBy = (field: RuleField, ...more: (string | null)[]) =>
  [...more, draft.errors[field] === undefined ? null : errorId(field)]
    .filter((x) => x !== null)
    .join(" ") || undefined;

defineExpose({ focusField });
</script>

<!-- @spec-link [[specification_whole_game_ui_step]] -->
<template>
  <form
    class="panel stack"
    data-part="rule-form"
    :aria-labelledby="ids.title"
    @submit.prevent="submit"
    @keydown.esc="emit('cancel')"
  >
    <h4 :id="ids.title" class="bold">{{ a.formTitle }}</h4>
    <div class="field">
      <label class="field-label" :for="ids.watch">{{ a.watch }}</label>
      <select
        :id="ids.watch"
        ref="watchEl"
        v-model="draft.observable"
        class="select"
        :aria-invalid="draft.errors.watch ? 'true' : undefined"
        :aria-describedby="describedBy('watch')"
      >
        <option value="">{{ a.choose }}</option>
        <optgroup v-for="group in groups" :key="group.label" :label="group.label">
          <option v-for="option in group.options" :key="option.value" :value="option.value">
            {{ option.text }}
          </option>
        </optgroup>
      </select>
      <p v-if="draft.errors.watch" :id="errorId('watch')" class="field-error">
        {{ draft.errors.watch.text }}
        <span v-if="draft.errors.watch.codeText" class="data">{{
          draft.errors.watch.codeText
        }}</span>
      </p>
    </div>
    <div class="stack">
      <div class="field">
        <label class="field-label" :for="ids.condition">{{ a.condition }}</label>
        <select
          :id="ids.condition"
          ref="conditionEl"
          v-model="draft.op"
          class="select"
          :aria-invalid="draft.errors.condition ? 'true' : undefined"
          :aria-describedby="describedBy('condition')"
        >
          <option v-if="chosen === null" value="">{{ a.choose }}</option>
          <option v-for="op in ops" :key="op" :value="op">
            {{ messages.condition.ops[op] }}
          </option>
        </select>
        <p v-if="draft.errors.condition" :id="errorId('condition')" class="field-error">
          {{ draft.errors.condition.text }}
          <span v-if="draft.errors.condition.codeText" class="data">{{
            draft.errors.condition.codeText
          }}</span>
        </p>
      </div>
      <div v-if="valueShown" class="field">
        <label class="field-label" :for="ids.value">{{ a.value }}</label>
        <span class="input-suffix">
          <span v-if="unit === 'money'">{{ currencySymbol(currency) }}</span>
          <input
            :id="ids.value"
            ref="valueEl"
            v-model="draft.value"
            class="input data"
            type="text"
            inputmode="decimal"
            autocomplete="off"
            :aria-invalid="draft.errors.value ? 'true' : undefined"
            :aria-describedby="describedBy('value', hint === null ? null : ids.valueHint)"
          />
          <span v-if="unit === 'percent'">%</span>
          <span v-else-if="signal === 'tickets'">{{ a.unitTickets }}</span>
          <span v-else-if="signal === 'mentions'">{{ a.unitMentions }}</span>
          <span v-else-if="unit === 'count'">{{ a.unitCustomers }}</span>
        </span>
        <p v-if="hint !== null" :id="ids.valueHint" class="field-hint">{{ hint }}</p>
        <p v-if="draft.errors.value" :id="errorId('value')" class="field-error">
          {{ draft.errors.value.text }}
          <span v-if="draft.errors.value.codeText" class="data">{{
            draft.errors.value.codeText
          }}</span>
        </p>
      </div>
    </div>
    <div class="field">
      <label class="field-label" :for="ids.rule">{{ a.ruleId }}</label>
      <input
        :id="ids.rule"
        ref="ruleEl"
        v-model="draft.rule"
        class="input data"
        type="text"
        autocomplete="off"
        spellcheck="false"
        :aria-invalid="draft.errors.rule ? 'true' : undefined"
        :aria-describedby="describedBy('rule', ids.ruleHint)"
        @input="onRuleInput"
      />
      <p :id="ids.ruleHint" class="field-hint">{{ a.ruleIdHint }}</p>
      <p v-if="draft.errors.rule" :id="errorId('rule')" class="field-error">
        {{ draft.errors.rule.text }}
        <span v-if="draft.errors.rule.codeText" class="data">{{ draft.errors.rule.codeText }}</span>
      </p>
    </div>
    <div class="stack" data-part="preview">
      <p :class="sentence.done ? 'ink-1' : 'ink-2'">{{ sentence.text }}</p>
      <p v-if="raw !== null" class="data ink-2">{{ fill(a.raw, { condition: raw }) }}</p>
      <p v-if="now !== null" class="data ink-2">{{ now }}</p>
    </div>
    <p v-if="draft.formError" :id="ids.formError" class="field-error">
      {{ draft.formError.text }}
      <span v-if="draft.formError.codeText" class="data">{{ draft.formError.codeText }}</span>
    </p>
    <div class="cluster">
      <button
        ref="setButton"
        type="submit"
        class="btn btn-primary"
        :aria-busy="busy ? 'true' : undefined"
        :aria-disabled="reconnecting ? 'true' : undefined"
        :aria-describedby="
          [reconnecting ? hintId : null, draft.formError ? ids.formError : null]
            .filter((x) => x !== null)
            .join(' ') || undefined
        "
      >
        {{ a.setRule }}
      </button>
      <button type="button" class="btn btn-quiet" @click="emit('cancel')">{{ a.cancel }}</button>
    </div>
  </form>
</template>
