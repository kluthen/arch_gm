<script setup lang="ts">
// The resize confirmation (screens/box-details, Resize Confirmation;
// flows/act-on-a-box, Resizing): modal, it shows the box's current size
// and price beside the chosen size's, and the downtime, before anything is
// sent. Its backdrop covers the alert strip, so it carries the firing,
// unacknowledged alerts itself, each with its Acknowledge. The Box tab
// sends the resize; Cancel and Escape close it and send nothing.
// @spec-link [[rule_resize_price_shown_first]]
// @spec-link [[rule_ui_shows_refusals_in_words]]
// @spec-link [[rule_ui_holds_no_rule]]
import { computed, nextTick, onMounted, ref, useId, useTemplateRef, watch } from "vue";
import * as api from "../api/client";
import { Unreachable, requestError } from "../api/client";
import type { Size } from "../actions";
import { amount, memory, percent, shortTime, wholeNumber } from "../format";
import { gameNames, ruleWords } from "../condition";
import { useGameScreen } from "../gameScreen";
import { useLostAck } from "../lostAck";
import { fill, messages } from "../messages";
import { fieldWords, type FieldWords } from "../refusals";
import { showWrongAddress } from "../router";
import { tokenPx } from "../tokens";

const props = defineProps<{
  /** The listing entry's label: the dialog's title. */
  title: string;
  /** The box's current size and its monthly price from the costs block. */
  current: { readonly size: Size; readonly price: string };
  /** The chosen size, with its price from the listing. */
  chosen: Size;
  currency: string;
  /**
   * The offer's disk in use, the server's figures, on a box with a DISK
   * gauge: the dialog's "Disk in use" row. Absent on a box without one.
   */
  diskInUse?: { readonly used_gb: number | null } | null;
  /** The resize is being sent. */
  busy: boolean;
  /** Reconnecting: Resize and Acknowledge are aria-disabled. */
  reconnecting: boolean;
  /** The reconnect hint's id, describing the disabled controls. */
  hintId?: string;
}>();
const emit = defineEmits<{ cancel: []; confirm: [] }>();

const r = messages.resize;
const b = messages.box;
const { model, store } = useGameScreen();
const titleId = useId();
const dialog = useTemplateRef<HTMLDialogElement>("dialog");
const cancelButton = useTemplateRef<HTMLButtonElement>("cancelButton");

const money = (decimal: string) => amount(decimal, props.currency);

/** "31 GB of 40 GB", the server's GB in use against a size's disk; "no data" with none. */
const inUseOf = (diskGb: number): string =>
  props.diskInUse?.used_gb == null
    ? r.inUseNoData
    : fill(r.inUseOf, {
        used: fill(b.gigabytes, { n: props.diskInUse.used_gb }),
        disk: fill(b.gigabytes, { n: diskGb }),
      });

const rows = computed(() => [
  { key: "size", label: b.specSize, now: props.current.size.id, next: props.chosen.id },
  {
    key: "vcpu",
    label: b.vcpu,
    now: String(props.current.size.vcpu),
    next: String(props.chosen.vcpu),
  },
  {
    key: "memory",
    label: b.memory,
    now: memory(props.current.size.ram_mb),
    next: memory(props.chosen.ram_mb),
  },
  {
    key: "disk",
    label: b.disk,
    now: fill(b.gigabytes, { n: props.current.size.disk_gb }),
    next: fill(b.gigabytes, { n: props.chosen.disk_gb }),
  },
  ...(props.diskInUse == null
    ? []
    : [
        {
          key: "disk-in-use",
          label: r.diskInUse,
          now: inUseOf(props.current.size.disk_gb),
          next: inUseOf(props.chosen.disk_gb),
        },
      ]),
  {
    key: "price",
    label: r.monthlyPrice,
    now: money(props.current.price),
    next: money(props.chosen.price_per_month),
  },
]);

// --- The alert slot ---------------------------------------------------------

type Rule = NonNullable<typeof model.alerts>["alerts"][number];

const names = computed(() => gameNames(model.state));

/** Firing, unacknowledged alerts, newest firing first, then by rule id. */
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
const shownAlerts = computed(() => firing.value.slice(0, rowsMax));
const moreFiring = computed(() => Math.max(0, firing.value.length - shownAlerts.value.length));

// A row that enters while the dialog is open enters with the strip's
// motion; the rows already firing when it opened are steady.
const steady = new Set<string>();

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

// After an acknowledged row leaves, focus moves to Cancel; a new row never
// takes focus.
watch(
  () => firing.value.map((a) => a.rule),
  (now, before) => {
    const gone = before.filter((rule) => !now.includes(rule));
    const active = document.activeElement;
    const inSlot = active instanceof HTMLElement && active.closest(".dialog-alert-slot") !== null;
    if (gone.length > 0 && (inSlot || active === document.body || active === null)) {
      void nextTick(() => cancelButton.value?.focus());
    }
  },
);

// --- Opening, keys --------------------------------------------------------------

onMounted(() => {
  for (const a of firing.value) steady.add(a.rule);
  dialog.value?.showModal();
  cancelButton.value?.focus();
});

function onCancel(event: Event): void {
  // Escape: the dialog is closed by its owner, as Cancel closes it.
  event.preventDefault();
  emit("cancel");
}

// Focus stays in the dialog: Tab cycles over its buttons.
function onTab(event: KeyboardEvent): void {
  const buttons = [...(dialog.value?.querySelectorAll<HTMLElement>("button") ?? [])];
  const first = buttons[0];
  const last = buttons[buttons.length - 1];
  if (first === undefined || last === undefined) return;
  if (event.shiftKey && document.activeElement === first) {
    event.preventDefault();
    last.focus();
  } else if (!event.shiftKey && document.activeElement === last) {
    event.preventDefault();
    first.focus();
  }
}

function confirm(): void {
  if (!props.busy && !props.reconnecting) emit("confirm");
}
</script>

<template>
  <dialog
    ref="dialog"
    class="dialog"
    data-dialog="resize"
    :aria-labelledby="titleId"
    @cancel="onCancel"
    @keydown.tab="onTab"
    @keydown.esc.stop
  >
    <div v-if="shownAlerts.length > 0" class="dialog-alert-slot">
      <div
        v-for="alert in shownAlerts"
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
      <div v-if="moreFiring > 0" class="alert-more">
        {{ fill(r.moreFiring, { n: moreFiring }) }}
      </div>
    </div>
    <div :id="titleId" class="dialog-head">{{ title }}</div>
    <div class="dialog-body">
      <table class="data-table">
        <thead>
          <tr>
            <td></td>
            <th scope="col">{{ r.now }}</th>
            <th scope="col">{{ r.newSize }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="row in rows" :key="row.key" :data-row="row.key">
            <th scope="row">{{ row.label }}</th>
            <td class="num">{{ row.now }}</td>
            <td class="num">{{ row.next }}</td>
          </tr>
        </tbody>
      </table>
      <p>{{ r.downtime }}</p>
    </div>
    <div class="dialog-foot">
      <button ref="cancelButton" type="button" class="btn" @click="emit('cancel')">
        {{ r.cancel }}
      </button>
      <button
        type="button"
        class="btn btn-primary"
        :aria-busy="busy ? 'true' : undefined"
        :aria-disabled="reconnecting ? 'true' : undefined"
        :aria-describedby="reconnecting ? hintId : undefined"
        @click="confirm"
      >
        {{ r.resize }}
      </button>
    </div>
  </dialog>
</template>
