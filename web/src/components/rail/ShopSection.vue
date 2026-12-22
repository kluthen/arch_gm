<script setup lang="ts">
// The Site tab's shop (screens/site, Shop): the game's one shop, its
// models whose sites include this site, those shown grouped by kind
// (disks, power supplies, switches, UPS, internet lines), each with its
// model facts, price, lead time and disclosed failure curve, then the
// "More" disclosure listing those not available now with the game
// master's reason and no order control. A hidden model is never hinted.
// "Order…" is the listing's order_part entry for the model; its form
// sends the count as typed, once, and shows a refusal in words, never
// resent. The UI multiplies nothing and checks no count: the server's
// price, lead time and bound are written as sent.
// @spec-link [[req_ui_sites_and_hardware]]
import { computed, nextTick, ref, useId, watch } from "vue";
import { orderOption, sendAction, type ActionEntry } from "../../actions";
import { amount, leadTime, wholeField } from "../../format";
import { controlsPresent, useGameScreen, type Mode } from "../../gameScreen";
import { shopModelsFor, siteLabel, type ShopModel } from "../../hardware";
import { fill, messages } from "../../messages";
import { curveRows, modelFigures } from "../../partRow";
import type { FieldWords } from "../../refusals";
import { showWrongAddress } from "../../router";
import { definitionId } from "../../glossary";

const props = defineProps<{
  /** The site's id. */
  site: string;
  /** The listing's order_part entry for the site; undefined when not offered (or not read). */
  entry: ActionEntry | undefined;
  mode: Mode;
  /** The model whose order form is open; null when none (the panel keeps one form open). */
  open: string | null;
}>();

const emit = defineEmits<{
  /** Opens a model's order form, or closes it (null). */
  "update:open": [model: string | null];
  /** An accepted order: the panel's status words. */
  sent: [words: string];
}>();

const s = messages.shop;
const { model, store } = useGameScreen();
const id = useId();
const ids = {
  heading: `${id}-heading`,
  more: `${id}-more`,
  count: `${id}-count`,
  refusal: `${id}-refusal`,
  reconnect: `${id}-reconnect`,
};

const state = computed(() => model.state);
const currency = computed(() => state.value?.scenario.currency ?? "USD");
const controls = computed(() => controlsPresent(props.mode));
const reconnecting = computed(() => props.mode === "reconnecting");
const siteName = computed(() => siteLabel(state.value, props.site));

// --- The models --------------------------------------------------------------------

const GROUPS = ["disk", "psu", "switch", "ups", "isp_line"] as const;

const models = computed(() => shopModelsFor(state.value, props.site));
// @spec-link [[rule_shop_lists_what_can_be_bought_now]]
const groups = computed(() =>
  GROUPS.map((kind) => ({
    kind,
    title: s.groups[kind] ?? kind,
    models: models.value.filter((m) => m.mark === "shown" && m.kind === kind),
  })).filter((g) => g.models.length > 0),
);
// @spec-link [[rule_shop_lists_what_can_be_bought_now]]
const more = computed(() =>
  models.value.filter((m) => m.mark === "more" && (GROUPS as readonly string[]).includes(m.kind)),
);
const empty = computed(() => groups.value.length === 0 && more.value.length === 0);

/** A model's figures by kind: a disk's capacity and medium, a UPS's runtime, a line's class. */
function figures(m: ShopModel): string | null {
  if (m.kind === "isp_line") {
    const line = m.class === undefined ? { kind: m.kind } : { kind: m.kind, class: m.class };
    return modelFigures(line, currency.value);
  }
  return modelFigures(m, currency.value);
}
// @spec-link [[rule_ui_holds_no_rule]]
const price = (m: ShopModel) =>
  m.kind === "isp_line"
    ? fill(s.monthly, { amount: amount(m.price, currency.value) })
    : amount(m.price, currency.value);
// @spec-link [[rule_ui_holds_no_rule]]
function lead(m: ShopModel): string | null {
  if (m.lead_time === undefined) return null;
  return fill(m.kind === "isp_line" ? s.installed : s.arrives, { lead: leadTime(m.lead_time) });
}
// @spec-link [[rule_failure_curve_disclosure]]
const curve = (m: ShopModel) => (m.failure_curve === undefined ? null : curveRows(m.failure_curve));

/** The listing's option for a model: its Order… control; none for a line or a model not offered. */
// @spec-link [[rule_ui_offers_exactly_the_listing]]
const option = (m: ShopModel) =>
  m.kind === "isp_line" ? undefined : orderOption(props.entry, m.id);

const moreOpen = ref(false);
// Closed by default, and closed again whenever the selection changes.
watch(
  () => [model.selectedBox, model.selectedSite],
  () => {
    moreOpen.value = false;
  },
);

// --- The order form ------------------------------------------------------------------

/** The count as the input holds it: v-model gives a number input's value as a number. */
const count = ref<string | number>("1");
const sending = ref(false);
// @spec-link [[rule_ui_shows_refusals_in_words]]
const refusal = ref<FieldWords | null>(null);
const buttons = new Map<string, HTMLElement>();
function setButton(modelId: string, el: unknown): void {
  if (el instanceof HTMLElement) buttons.set(modelId, el);
  else buttons.delete(modelId);
}
// The form sits in the open model's item, inside the list's v-for: its
// elements are held by function refs.
let countEl: HTMLElement | null = null;
let refusalEl: HTMLElement | null = null;
const holdCount = (el: unknown) => {
  countEl = el instanceof HTMLElement ? el : null;
};
const holdRefusal = (el: unknown) => {
  refusalEl = el instanceof HTMLElement ? el : null;
};

const openModel = computed(() => models.value.find((m) => m.id === props.open));
const openOption = computed(() =>
  openModel.value === undefined ? undefined : option(openModel.value),
);
const countLabel = computed(() => wholeField(String(count.value).trim()) ?? "…");
const orderLine = computed(() => {
  const o = openOption.value;
  if (o === undefined) return "";
  return fill(s.orderLine, {
    count: countLabel.value,
    price: amount(o.price ?? "0.00", currency.value),
    lead: leadTime(o.lead_time ?? 0),
  });
});

function toggle(m: ShopModel): void {
  if (reconnecting.value) return;
  if (props.open === m.id) {
    close(m.id);
    return;
  }
  count.value = "1";
  refusal.value = null;
  emit("update:open", m.id);
  void nextTick(() => countEl?.focus());
}

/** Closes the form; focus returns to its Order…. */
function close(modelId: string): void {
  if (sending.value) return;
  emit("update:open", null);
  void nextTick(() => buttons.get(modelId)?.focus());
}

function onEscape(event: KeyboardEvent): void {
  if (event.defaultPrevented || props.open === null) return;
  event.preventDefault();
  close(props.open);
}

/** The count as typed: a whole number is sent as one, anything else as written. */
function countParam(): string | number {
  const typed = String(count.value).trim();
  return wholeField(typed) ?? typed;
}

// @spec-link [[rule_order_part_action]]
// @spec-link [[rule_ui_shows_refusals_in_words]]
async function place(): Promise<void> {
  const m = openModel.value;
  const entry = props.entry;
  if (m === undefined || entry === undefined || sending.value || reconnecting.value) return;
  if (!controls.value) return;
  refusal.value = null;
  sending.value = true;
  const n = countParam();
  const sent = await sendAction(model.id, entry, siteName.value, { model: m.id, count: n });
  sending.value = false;
  store.reread("actions");
  if (sent.accepted) {
    store.reread("state");
    emit("sent", fill(s.sent, { count: n, model: m.label }));
    close(m.id);
    return;
  }
  if (sent.words === "wrong-address") {
    showWrongAddress();
    return;
  }
  refusal.value = sent.words;
  void nextTick(() => refusalEl?.focus());
}

// The listing stops offering the open model, or the controls leave
// (Watching, Ended, Game left): the form closes without sending.
watch(openOption, (now) => {
  if (now === undefined && props.open !== null && !sending.value) emit("update:open", null);
});
watch(controls, (now) => {
  if (!now && props.open !== null) emit("update:open", null);
});
</script>

<template>
  <div class="panel stack-lg" data-part="shop" @keydown.esc="onEscape">
    <h3 :id="ids.heading" class="panel-head" :aria-describedby="definitionId('shop')">
      {{ fill(s.heading, { site: siteName }) }}
    </h3>

    <section
      v-for="group in groups"
      :key="group.kind"
      class="stack"
      :aria-labelledby="`${id}-group-${group.kind}`"
      :data-group="group.kind"
    >
      <h4 :id="`${id}-group-${group.kind}`" class="group-head">{{ group.title }}</h4>
      <div v-for="m in group.models" :key="m.id" class="shop-item" :data-model="m.id">
        <span data-shop="label">{{ m.label }}</span>
        <div class="shop-item-figures">
          <span v-if="figures(m) !== null" data-shop="figures">{{ figures(m) }} · </span
          ><span data-shop="price">{{ price(m) }}</span
          ><span v-if="lead(m) !== null" data-shop="lead"> · {{ lead(m) }}</span>
        </div>
        <table v-if="curve(m) !== null" class="data-table failure-curve" data-shop="curve">
          <caption class="visually-hidden">
            {{
              fill(messages.parts.curveCaption, { part: m.label })
            }}
          </caption>
          <tbody>
            <tr v-for="row in curve(m)" :key="row.age ?? ''">
              <th v-if="row.age !== null" scope="row">{{ row.age }}</th>
              <td class="num">{{ row.rate }}</td>
            </tr>
          </tbody>
        </table>
        <template v-if="controls && option(m) !== undefined">
          <button
            :ref="(el) => setButton(m.id, el)"
            type="button"
            class="btn btn-sm"
            :aria-label="fill(s.orderLabel, { model: m.label })"
            :aria-expanded="open === m.id ? 'true' : 'false'"
            :aria-controls="open === m.id ? `${id}-form` : undefined"
            :aria-disabled="reconnecting ? 'true' : undefined"
            :aria-describedby="reconnecting ? `${ids.reconnect}-${m.id}` : undefined"
            data-shop="order"
            @click="toggle(m)"
          >
            {{ s.order }}
          </button>
          <span v-if="reconnecting" :id="`${ids.reconnect}-${m.id}`" class="visually-hidden">{{
            messages.reconnecting
          }}</span>
          <form
            v-if="open === m.id && openOption !== undefined"
            :id="`${id}-form`"
            class="order-form"
            :aria-busy="sending ? 'true' : undefined"
            novalidate
            data-shop="order-form"
            @submit.prevent="place"
          >
            <div class="field">
              <label :for="ids.count" class="field-label">{{ s.count }}</label>
              <input
                :id="ids.count"
                :ref="holdCount"
                v-model="count"
                class="input"
                type="number"
                min="1"
                :max="openOption.max_count"
                :aria-disabled="sending ? 'true' : undefined"
                :readonly="sending"
              />
            </div>
            <p class="order-line" data-shop="order-line">{{ orderLine }}</p>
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
                data-shop="place"
              >
                <span v-if="sending" class="spinner" aria-hidden="true"></span>{{ s.place }}
              </button>
              <button
                type="button"
                class="btn"
                :aria-disabled="sending ? 'true' : undefined"
                data-shop="cancel"
                @click="close(m.id)"
              >
                {{ s.cancel }}
              </button>
              <span v-if="reconnecting" :id="ids.reconnect" class="visually-hidden">{{
                messages.reconnecting
              }}</span>
            </div>
            <div aria-live="polite">
              <p
                v-if="refusal !== null"
                :id="ids.refusal"
                :ref="holdRefusal"
                class="field-error"
                tabindex="-1"
                data-shop="refusal"
              >
                {{ refusal.text }}
                <span v-if="refusal.codeText" class="data">{{ refusal.codeText }}</span>
              </p>
            </div>
          </form>
        </template>
      </div>
    </section>

    <template v-if="more.length > 0">
      <button
        type="button"
        class="shop-more-toggle"
        :aria-expanded="moreOpen ? 'true' : 'false'"
        :aria-controls="ids.more"
        data-shop="more-toggle"
        @click="moreOpen = !moreOpen"
      >
        {{ fill(s.more, { n: more.length }) }}
      </button>
      <div v-show="moreOpen" :id="ids.more" class="shop-more-list" data-shop="more">
        <div v-for="m in more" :key="m.id" class="shop-item" data-mark="more" :data-model="m.id">
          <span data-shop="label">{{ m.label }}</span>
          <div class="shop-item-figures">
            <span v-if="figures(m) !== null" data-shop="figures">{{ figures(m) }} · </span
            ><span data-shop="price">{{ price(m) }}</span
            ><span v-if="lead(m) !== null" data-shop="lead"> · {{ lead(m) }}</span>
          </div>
          <p v-if="m.reason !== undefined" class="shop-reason" data-shop="reason">
            {{ m.reason }}
          </p>
        </div>
      </div>
    </template>

    <p v-if="empty" class="empty-state" data-shop="empty">{{ s.empty }}</p>
  </div>
</template>
