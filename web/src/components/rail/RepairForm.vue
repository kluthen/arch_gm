<script setup lang="ts">
// The repair form (screens/site, Repair Form), inline under its part row
// in the Site tab and the Box tab alike, for a swap_part or install_part
// entry: what goes in, who does it, when and at what cost, then one
// confirm. The models and doers are the entry's, in the listing's order,
// the default first; each doer's delay and cost are the server's; the
// spares are the view's. The form computes no delay, cost or price. It
// sends the action once; a refusal shows its words under the confirm and
// is never resent. A re-read listing redraws its options, keeping the
// choice while still offered; the row closes the form when the listing no
// longer offers its action.
// @spec-link [[rule_ui_holds_no_rule]]
import { computed, nextTick, onMounted, ref, useId, useTemplateRef, watch } from "vue";
import { sendAction, type ActionEntry } from "../../actions";
import { amount, leadTime } from "../../format";
import { controlsPresent, useGameScreen, type Mode } from "../../gameScreen";
import { boxLabel } from "../../boxes";
import { hardwarePart, siteLabel, sparesOf, type HardwarePart } from "../../hardware";
import { fill, messages } from "../../messages";
import {
  doerChoices,
  doerCost,
  doerWhen,
  doerWho,
  modelChoices,
  modelOption,
  partName,
  summary,
  type FreePlace,
} from "../../partRow";
import type { FieldWords } from "../../refusals";
import { showWrongAddress } from "../../router";
import TermTip from "../TermTip.vue";

// @spec-link [[specification_ui_v04_screen_slots]]
const props = defineProps<{
  /** The listing's swap_part or install_part entry. */
  entry: ActionEntry;
  /** The part swapped, or the free place a part is installed in. */
  part?: HardwarePart | undefined;
  place?: FreePlace | undefined;
  /** The site the player is on; null when elsewhere or travelling. */
  playerSite: string | null;
  mode: Mode;
}>();

const emit = defineEmits<{
  /** Accepted: the status words ("Swap of Disk d1 sent."). */
  sent: [words: string];
  /** Cancel or Escape: nothing sent. */
  cancelled: [];
  /** Refused: the words, which the row keeps once the form has closed. */
  refused: [words: FieldWords];
}>();

const r = messages.repair;
const { model, store } = useGameScreen();
const id = useId();
const ids = {
  heading: `${id}-heading`,
  model: `${id}-model`,
  modelLabel: `${id}-model-label`,
  refusal: `${id}-refusal`,
  reconnect: `${id}-reconnect`,
};

const state = computed(() => model.state);
const currency = computed(() => state.value?.scenario.currency ?? "USD");
const swap = computed(() => props.part !== undefined);

/** The form's site: the part's, or the free place's. */
const site = computed<string>(() => {
  if (props.place !== undefined) return props.place.site;
  const p = props.part;
  return p === undefined ? "" : (hardwarePart(state.value, p.id)?.site ?? "");
});
const siteName = computed(() => siteLabel(state.value, site.value));
const boxName = (box: string) => boxLabel(state.value, box);
const name = computed(() => (props.part === undefined ? "" : partName(props.part)));

const heading = computed(() => {
  if (props.part !== undefined) return fill(r.swapHeading, { part: name.value });
  const box = props.place?.box;
  return box === undefined
    ? fill(r.installOnSite, { site: siteName.value })
    : fill(r.installInBox, { box: boxName(box) });
});

// --- The choice -------------------------------------------------------------------------

const models = computed(() => modelChoices(props.entry));
// @spec-link [[rule_who_acts_on_a_repair]]
// @spec-link [[rule_ui_offers_exactly_the_listing]]
const doers = computed(() => doerChoices(props.entry));
/** A line's subscription: no doer, its fee and lead time. */
const subscription = computed(() => doers.value.length === 0);

/** A model's facts: the shop's models entry. */
const facts = (modelId: string) => state.value?.shop?.models.find((m) => m.id === modelId);

const options = computed(() =>
  models.value.map((choice) => ({
    id: choice.id,
    text: modelOption(
      choice,
      facts(choice.id),
      sparesOf(state.value, site.value, choice.id)?.count ?? 0,
      currency.value,
    ),
  })),
);

const chosenModel = ref<string>(models.value[0]?.id ?? "");
const chosenDoer = ref<string>(doers.value[0]?.id ?? "");

// A re-read listing keeps the player's choice while it is still offered;
// otherwise the default (the first) is chosen.
watch(models, (now) => {
  if (!now.some((m) => m.id === chosenModel.value)) chosenModel.value = now[0]?.id ?? "";
});
watch(doers, (now) => {
  if (!now.some((d) => d.id === chosenDoer.value)) chosenDoer.value = now[0]?.id ?? "";
});

const modelChoice = computed(() => models.value.find((m) => m.id === chosenModel.value));
const doerChoice = computed(() => doers.value.find((d) => d.id === chosenDoer.value));
const modelLabel = computed(() => {
  const m = modelChoice.value;
  return m === undefined ? "" : (m.label ?? facts(m.id)?.label ?? m.id);
});
const onSite = computed(() => props.playerSite !== null && props.playerSite === site.value);

const lineData = computed(() => {
  const m = modelChoice.value;
  if (m === undefined) return null;
  return fill(r.lineData, {
    monthly: fill(messages.parts.monthly, { amount: amount(m.price ?? "0.00", currency.value) }),
    lead: leadTime(m.lead_time ?? 0),
  });
});

const summaryText = computed(() => {
  const m = modelChoice.value;
  if (m === undefined) return "";
  if (subscription.value) return fill(r.lineSummary, { lead: leadTime(m.lead_time ?? 0) });
  const by = doerChoice.value;
  if (by === undefined) return "";
  return summary({
    kind: swap.value ? "swap" : "install",
    by,
    onSite: onSite.value,
    part: name.value,
    model: modelLabel.value,
    site: siteName.value,
    ...(props.place?.box === undefined ? {} : { box: boxName(props.place.box) }),
    currency: currency.value,
  });
});

/** After a disk swap, the array waits for a rebuild of the part's box. */
const afterSwap = computed(() => {
  const p = props.part;
  if (p === undefined || p.kind !== "disk" || p.box === null) return null;
  return fill(r.afterDiskSwap, { box: boxName(p.box) });
});

const confirmWords = computed(() => {
  if (swap.value) return fill(r.confirmSwap, { part: name.value });
  if (subscription.value) return fill(r.confirmLine, { model: modelLabel.value });
  return fill(r.confirmInstall, { model: modelLabel.value });
});

// --- Sending ------------------------------------------------------------------------------

const sending = ref(false);
const reconnecting = computed(() => props.mode === "reconnecting");
// @spec-link [[rule_ui_shows_refusals_in_words]]
const refusal = ref<FieldWords | null>(null);
const refusalEl = useTemplateRef<HTMLElement>("refusalEl");
const formEl = useTemplateRef<HTMLFormElement>("formEl");
const headingEl = useTemplateRef<HTMLElement>("headingEl");
const selectEl = useTemplateRef<HTMLSelectElement>("selectEl");

const locked = computed(() => sending.value);

function pickModel(event: Event): void {
  const select = event.target as HTMLSelectElement;
  if (locked.value) {
    select.value = chosenModel.value;
    return;
  }
  chosenModel.value = select.value;
}

function pickDoer(event: Event, by: string): void {
  if (locked.value) {
    event.preventDefault();
    return;
  }
  chosenDoer.value = by;
}

function cancel(): void {
  if (sending.value) return;
  emit("cancelled");
}

function onEscape(event: KeyboardEvent): void {
  if (event.defaultPrevented) return;
  event.preventDefault();
  cancel();
}

// @spec-link [[rule_ui_shows_refusals_in_words]]
async function confirm(): Promise<void> {
  if (sending.value || reconnecting.value || !controlsPresent(props.mode)) return;
  const m = modelChoice.value;
  if (m === undefined) return;
  const params: Record<string, string> = { model: m.id };
  if (!subscription.value) {
    const by = doerChoice.value;
    if (by === undefined) return;
    params.by = by.id;
  }
  refusal.value = null;
  sending.value = true;
  const label = swap.value ? name.value : heading.value;
  const sent = await sendAction(model.id, props.entry, label, params);
  sending.value = false;
  store.reread("actions");
  if (sent.accepted) {
    store.reread("state");
    emit("sent", swap.value ? fill(r.sentSwap, { part: name.value }) : r.sentInstall);
    return;
  }
  if (sent.words === "wrong-address") {
    showWrongAddress();
    return;
  }
  refusal.value = sent.words;
  emit("refused", sent.words);
  void nextTick(() => refusalEl.value?.focus());
}

// A re-read listing that takes the focused control away (a doer no longer
// offered) moves focus to the form's heading; otherwise it stays.
watch(
  () => props.entry,
  () => {
    const form = formEl.value;
    const focused = document.activeElement;
    if (form === null || focused === null || !form.contains(focused)) return;
    void nextTick(() => {
      if (!form.contains(document.activeElement)) headingEl.value?.focus();
    });
  },
  { flush: "pre" },
);

onMounted(() => selectEl.value?.focus());
</script>

<template>
  <form
    ref="formEl"
    class="repair-form"
    :aria-labelledby="ids.heading"
    :aria-busy="sending ? 'true' : undefined"
    :data-kind="entry.kind"
    novalidate
    @submit.prevent="confirm"
    @keydown.esc="onEscape"
  >
    <h4 :id="ids.heading" ref="headingEl" class="block-head" tabindex="-1">{{ heading }}</h4>

    <div class="field">
      <span :id="ids.modelLabel" class="field-label">
        <template v-if="swap">{{ r.replacement }}</template>
        <template v-else
          >{{ r.partToInstallBefore }}<TermTip term="part">{{ r.partToInstallTerm }}</TermTip
          >{{ r.partToInstallAfter }}</template
        >
      </span>
      <select
        :id="ids.model"
        ref="selectEl"
        class="select"
        :aria-labelledby="ids.modelLabel"
        :aria-disabled="locked ? 'true' : undefined"
        :value="chosenModel"
        data-part="replacement"
        @change="pickModel"
      >
        <option v-for="option in options" :key="option.id" :value="option.id">
          {{ option.text }}
        </option>
      </select>
    </div>

    <p v-if="subscription && lineData !== null" class="data" data-part="line-data">
      {{ lineData }}
    </p>
    <fieldset v-else class="doer-list" data-part="doers">
      <legend class="field-label">{{ r.doers }}</legend>
      <label v-for="by in doers" :key="by.id" class="doer-option" :data-by="by.id">
        <input
          type="radio"
          :name="`${id}-by`"
          :value="by.id"
          :checked="by.id === chosenDoer"
          :aria-disabled="locked ? 'true' : undefined"
          @click="pickDoer($event, by.id)"
        />
        <span class="doer-who">{{ doerWho(by.id, onSite) }}</span>
        <span class="doer-when">{{ doerWhen(by.delay) }}</span>
        <span class="doer-cost">{{ doerCost(by.cost, currency) }}</span>
      </label>
    </fieldset>

    <p class="repair-summary" aria-live="polite" data-part="summary">
      {{ afterSwap === null ? summaryText : `${summaryText} ${afterSwap}` }}
    </p>

    <div class="cluster">
      <button
        type="submit"
        class="btn btn-primary"
        :aria-busy="sending ? 'true' : undefined"
        :aria-disabled="sending || reconnecting ? 'true' : undefined"
        :aria-describedby="
          [reconnecting ? ids.reconnect : '', refusal !== null ? ids.refusal : '']
            .filter((x) => x !== '')
            .join(' ') || undefined
        "
        data-part="confirm"
      >
        <span v-if="sending" class="spinner" aria-hidden="true"></span>{{ confirmWords }}
      </button>
      <button
        type="button"
        class="btn"
        :aria-disabled="sending ? 'true' : undefined"
        data-part="cancel"
        @click="cancel"
      >
        {{ r.cancel }}
      </button>
      <span v-if="reconnecting" :id="ids.reconnect" class="visually-hidden">{{
        messages.reconnecting
      }}</span>
    </div>
    <div aria-live="polite">
      <p
        v-if="refusal !== null"
        :id="ids.refusal"
        ref="refusalEl"
        class="field-error"
        tabindex="-1"
        data-part="refusal"
      >
        {{ refusal.text }}
        <span v-if="refusal.codeText" class="data">{{ refusal.codeText }}</span>
      </p>
    </div>
  </form>
</template>
