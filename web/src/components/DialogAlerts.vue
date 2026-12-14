<script setup lang="ts">
// A modal dialog's alert slot (screens/box-details, Resize Confirmation:
// Alert slot): the dialog's backdrop covers the alert strip, so the dialog
// carries the firing, unacknowledged alerts itself, each with its
// Acknowledge, no "Rules", and "+n more firing" as plain text.
// @spec-link [[rule_ui_shows_refusals_in_words]]
// @spec-link [[rule_ui_holds_no_rule]]
import { computed, ref, watch } from "vue";
import * as api from "../api/client";
import { Unreachable, requestError } from "../api/client";
import { gameNames, ruleWords } from "../condition";
import { amount, percent, shortTime, wholeNumber } from "../format";
import { useGameScreen } from "../gameScreen";
import { useLostAck } from "../lostAck";
import { fill, messages } from "../messages";
import { fieldWords, type FieldWords } from "../refusals";
import { showWrongAddress } from "../router";
import { tokenPx } from "../tokens";

const props = defineProps<{
  currency: string;
  /** Reconnecting: Acknowledge is aria-disabled. */
  reconnecting: boolean;
  /** The reconnect hint's id, describing the disabled controls. */
  hintId?: string;
}>();
/** An acknowledged row left while focus was in the slot: the dialog takes it. */
const emit = defineEmits<{ left: [] }>();

const r = messages.resize;
const { model, store } = useGameScreen();

type Rule = NonNullable<typeof model.alerts>["alerts"][number];

const names = computed(() => gameNames(model.state));
const firing = computed<Rule[]>(() =>
  (model.alerts?.alerts ?? [])
    .filter((a) => a.state === "firing" && !a.acknowledged)
    .sort((x, y) =>
      x.since === y.since ? (x.rule < y.rule ? -1 : 1) : Date.parse(y.since) - Date.parse(x.since),
    ),
);
const rowsMax = (() => {
  const max = tokenPx("--alert-rows-max");
  return max > 0 ? max : Number.POSITIVE_INFINITY;
})();
const shown = computed(() => firing.value.slice(0, rowsMax));
const more = computed(() => Math.max(0, firing.value.length - shown.value.length));

// The rows firing when the dialog opened are steady; a later one enters with the strip's motion.
const steady = new Set<string>(firing.value.map((a) => a.rule));

const money = (decimal: string) => amount(decimal, props.currency);
function observedWords(rule: Rule): string {
  const v = rule.observed;
  if (v === null) return messages.data.noData;
  if (typeof v === "string") return money(v);
  return /\.(cpu|mem)$/.test(rule.observable) ? percent(v) : wholeNumber(v);
}
const firedWords = (rule: Rule) =>
  model.state === null ? null : shortTime(rule.since, model.state.time);
const holds = (rule: Rule) => model.state?.held_by.includes(rule.rule) ?? false;

const acking = ref<string | null>(null);
const ackError = ref<{ rule: string; words: FieldWords } | null>(null);
const lose = useLostAck(store, (rule) => {
  ackError.value = { rule, words: { text: messages.alerts.notSent } };
});

async function acknowledge(rule: string): Promise<void> {
  if (acking.value !== null || props.reconnecting) return;
  acking.value = rule;
  ackError.value = null;
  try {
    await api.ackAlert(model.id, rule);
  } catch (err) {
    const error = requestError(err);
    if (error instanceof Unreachable) {
      lose(rule);
      return;
    }
    const words = fieldWords(error, { op: "alert-action", rule });
    if (words === "wrong-address") showWrongAddress();
    else ackError.value = { rule, words };
  } finally {
    acking.value = null;
  }
}

watch(
  () => firing.value.map((a) => a.rule),
  (now, before) => {
    if (before.some((rule) => !now.includes(rule))) emit("left");
  },
);
</script>

<template>
  <div v-if="shown.length > 0" class="dialog-alert-slot">
    <div
      v-for="alert in shown"
      :key="alert.rule"
      class="alert-row"
      :data-rule="alert.rule"
      :data-new="steady.has(alert.rule) ? undefined : 'true'"
    >
      <span class="chip chip-alert">{{ r.alertTag }}</span>
      <span class="data bold">{{ alert.rule }}</span>
      <span class="alert-row-condition"
        ><template v-if="ruleWords(alert, names)">{{ ruleWords(alert, names) }}</template
        ><span class="alert-row-meta">{{
          ruleWords(alert, names)
            ? fill(messages.strip.raw, { condition: alert.condition })
            : alert.condition
        }}</span></span
      >
      <span class="alert-row-meta">{{ fill(r.observed, { value: observedWords(alert) }) }}</span>
      <span v-if="firedWords(alert)" class="alert-row-meta">{{
        fill(r.fired, { time: firedWords(alert) ?? "" })
      }}</span>
      <span v-if="holds(alert)" class="alert-row-meta">{{ r.holds }}</span>
      <span class="alert-row-actions">
        <button
          type="button"
          class="btn btn-alert btn-sm"
          :aria-label="fill(r.acknowledgeLabel, { rule: alert.rule })"
          :aria-busy="acking === alert.rule ? 'true' : undefined"
          :aria-disabled="reconnecting ? 'true' : undefined"
          :aria-describedby="reconnecting ? hintId : undefined"
          @click="acknowledge(alert.rule)"
        >
          {{ r.acknowledge }}
        </button>
      </span>
      <p v-if="ackError?.rule === alert.rule" class="field-error">
        {{ ackError.words.text }}
        <span v-if="ackError.words.codeText" class="data">{{ ackError.words.codeText }}</span>
      </p>
    </div>
    <div v-if="more > 0" class="alert-more">{{ fill(r.moreFiring, { n: more }) }}</div>
  </div>
</template>
