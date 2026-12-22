<script setup lang="ts">
// The Site tab (screens/site; flows/repair-hardware): the rail's first tab
// while a site is selected, on the site the game screen passes it. Its
// head (kind, label, id, local time and business hours, attended), where
// the player is and going on site, who can help there, its power, network
// and boxes with their arrays, each part a Part Row and each free place
// the listing offers an install in a Part Row of its own, the spares and
// orders in transit, the open repair tickets on its parts, and the shop.
// Every figure, date and status is the server's: a null status, array
// state or power is "not known", never working. The actions are exactly
// the listing's for this site and its parts; at most one repair or order
// form is open in the panel.
// @spec-link [[req_ui_sites_and_hardware]]
// @spec-link [[rule_ui_holds_no_rule]]
import { computed, nextTick, ref, useId, useTemplateRef, watch } from "vue";
import { boxInstallEntry, sendAction, siteEntry, type ActionEntry } from "../../actions";
import { amount, count, localTime, span, utcOffset, wait as waitWords } from "../../format";
import { controlsPresent, useGameScreen } from "../../gameScreen";
import { definitionId } from "../../glossary";
import {
  arrayOf,
  hardwarePart,
  hasSuppliers,
  partEntries,
  partsOfBox,
  partsOfSite,
  siteInventory,
  siteLabel,
  siteOf,
  siteOfBox,
  supplierOf,
  type HardwarePart,
} from "../../hardware";
import { useLateLoading } from "../../loading";
import { fill, messages } from "../../messages";
import { partName, type FreePlace } from "../../partRow";
import type { FieldWords } from "../../refusals";
import { showWrongAddress } from "../../router";
import ProgressLine from "../Progress.vue";
import TermTip from "../TermTip.vue";
import PartRow from "./PartRow.vue";
import ShopSection from "./ShopSection.vue";

// @spec-link [[specification_ui_v04_screen_slots]]
const props = defineProps<{
  /** The selected site's id. */
  site: string;
}>();

const t = messages.site;
const screen = useGameScreen();
const { model, store, mode, wait } = screen;
const id = useId();
const ids = {
  title: `${id}-title`,
  travel: `${id}-travel`,
  reconnect: `${id}-reconnect`,
  whereRefusal: `${id}-where-refusal`,
};

const state = computed(() => model.state);
const clock = computed(() => state.value?.time ?? "");
const currency = computed(() => state.value?.scenario.currency ?? "USD");
const money = (decimal: string) => amount(decimal, currency.value);
const shown = computed(() => siteOf(state.value, props.site) ?? null);
const inventory = computed(() => siteInventory(state.value, props.site));
const player = computed(() => state.value?.player);
const controls = computed(() => controlsPresent(mode.value));
const reconnecting = computed(() => mode.value === "reconnecting");

/** The rail's wait (Formats: Wait): "11:22:00 UTC" and " · 40 min left". */
const waitOf = (instant: string): { at: string; left: string | null } =>
  clock.value === "" ? { at: instant, left: null } : waitWords(instant, clock.value);

/** The panel's answers, said by site-status. */
const status = ref("");

// --- Selection ---------------------------------------------------------------------

function clearSelection(): void {
  store.selectSite(null);
  screen.showTab({ tab: "box", site: null });
}

/** Focus to the site's head on the map; to the map when the head is not there. */
function focusMap(site: string): void {
  void nextTick(() => {
    const head = document.querySelector<HTMLElement | SVGElement>(
      `[data-region="map"] [data-site="${CSS.escape(site)}"] .map-site-hit`,
    );
    if (head !== null) head.focus();
    else document.querySelector<HTMLElement>('[data-region="map"]')?.focus();
  });
}

function deselect(): void {
  const was = props.site;
  clearSelection();
  focusMap(was);
}

// Escape in the panel deselects, unless something open in it took it first
// (a term tip, a select, a repair or order form); focus moves to the map as
// with Deselect, the panel being replaced.
function onEscape(event: KeyboardEvent): void {
  if (event.defaultPrevented || event.target instanceof HTMLSelectElement) return;
  deselect();
}

// A re-read view that no longer holds the site: the selection clears and
// focus moves to the map.
watch(
  () => state.value !== null && shown.value === null,
  (gone) => {
    if (gone) deselect();
  },
  { immediate: true },
);

// --- Head --------------------------------------------------------------------------

const KIND_TERMS: Readonly<Record<string, string>> = {
  office: "office",
  shared: "shared premises",
};
const kindWords = computed(() => {
  const k = shown.value?.kind ?? "";
  return t.kinds[k] ?? k;
});
const kindTerm = computed(() => KIND_TERMS[shown.value?.kind ?? ""]);
const siteClock = computed(() => {
  const s = shown.value;
  if (s === null || clock.value === "") return null;
  return {
    time: fill(t.clock, {
      time: localTime(clock.value, s.utc_offset),
      offset: utcOffset(s.utc_offset),
    }),
    hours: fill(t.businessHours, { from: s.business_hours.from, to: s.business_hours.to }),
  };
});
const attendedReason = computed(() =>
  player.value?.site === props.site ? t.attendedHere : t.attendedHands,
);

// --- The listing -------------------------------------------------------------------

const listing = computed(() => model.actions);
const listingFailed = computed(() => model.parts.actions.status === "failed");
const listingLoading = computed(() => !listingFailed.value && listing.value === null);
const lateListing = useLateLoading(listingLoading);

/** The entries targeting a part, in the listing's order; none before the listing is read. */
// @spec-link [[rule_ui_offers_exactly_the_listing]]
const entriesOf = (part: string): ActionEntry[] =>
  listing.value === null ? [] : partEntries(listing.value, part);

// --- Where you are -----------------------------------------------------------------

const whereLine = computed(() => {
  const p = player.value;
  if (p === undefined) return null;
  if (p.travelling !== null && p.arriving !== null) {
    const w = waitOf(p.arriving);
    if (p.travelling === props.site) {
      return { text: fill(t.whereTravellingHere, { at: w.at }), left: w.left };
    }
    const to = siteLabel(state.value, p.travelling);
    return { text: fill(t.whereTravelling, { site: to, at: w.at }), left: w.left };
  }
  if (p.site === props.site) return { text: t.whereHere, left: null };
  if (p.site !== null) {
    const at = siteLabel(state.value, p.site);
    return { text: fill(t.whereAt, { site: at }), left: null };
  }
  return { text: t.whereElsewhere, left: null };
});

// @spec-link [[rule_go_on_site_action]]
const goEntry = computed(() => siteEntry(listing.value, props.site, "go_on_site"));
const travelHint = computed(() => {
  const s = shown.value;
  if (s === null) return "";
  return fill(t.travel, { time: span(s.travel.time), cost: money(s.travel.cost) });
});
const going = ref(false);
// @spec-link [[rule_ui_shows_refusals_in_words]]
const whereRefusal = ref<FieldWords | null>(null);
const whereEl = useTemplateRef<HTMLElement>("whereEl");
const goDescribedBy = computed(() =>
  [ids.travel, reconnecting.value ? ids.reconnect : "", whereRefusal.value ? ids.whereRefusal : ""]
    .filter((x) => x !== "")
    .join(" "),
);

// @spec-link [[rule_go_on_site_action]]
// @spec-link [[rule_ui_shows_refusals_in_words]]
async function goOnSite(): Promise<void> {
  const entry = goEntry.value;
  const s = shown.value;
  if (entry === undefined || s === null || going.value || reconnecting.value) return;
  whereRefusal.value = null;
  going.value = true;
  const sent = await sendAction(model.id, entry, s.label);
  going.value = false;
  store.reread("actions");
  if (sent.accepted) {
    store.reread("state");
    status.value = fill(t.onYourWay, { site: s.label });
    void nextTick(() => whereEl.value?.focus());
    return;
  }
  if (sent.words === "wrong-address") {
    showWrongAddress();
    return;
  }
  whereRefusal.value = sent.words;
}

// --- Help --------------------------------------------------------------------------

const help = computed(() => {
  const s = shown.value;
  if (s === null) return null;
  return {
    hands:
      s.remote_hands === null
        ? t.none
        : fill(t.remoteHandsCost, { amount: money(s.remote_hands.cost) }),
    contractor:
      s.contractor === null ? t.none : fill(t.contractorCost, { amount: money(s.contractor.cost) }),
    landlord: s.kind === "shared",
  };
});

// --- Power and network -------------------------------------------------------------

const power = computed(() => inventory.value?.power ?? null);
// @spec-link [[rule_hardware_status_known_only_where_someone_looks]]
const powerChip = computed(() => {
  const p = power.value;
  if (p === "on") return null;
  if (p === null) return { cls: "chip-unknown", text: t.powerUnknown };
  return t.powerChips[p] ?? { cls: "chip-unknown", text: p.replaceAll("_", " ").toUpperCase() };
});
// @spec-link [[rule_battery_ends_shown]]
const batteryLine = computed(() => {
  const ends = inventory.value?.battery_ends ?? null;
  if (power.value !== "battery" || ends === null) return null;
  const w = waitOf(ends);
  return { text: fill(t.batteryEnds, { at: w.at }), left: w.left };
});

const siteParts = computed(() => partsOfSite(state.value, props.site));
const upsParts = computed(() => siteParts.value.filter((p) => p.kind === "ups"));
const networkParts = computed(() => [
  ...siteParts.value.filter((p) => p.kind === "switch"),
  ...siteParts.value.filter((p) => p.kind === "isp_line"),
  ...siteParts.value.filter((p) => !["switch", "isp_line", "ups"].includes(p.kind)),
]);

/** The listing's install on the site itself: under Power when all its models are UPS, else under Network. */
const siteInstall = computed(() => siteEntry(listing.value, props.site, "install_part"));
const kindOfModel = (modelId: string) =>
  state.value?.shop?.models.find((m) => m.id === modelId)?.kind;
const upsPlace = computed(() => {
  const values = siteInstall.value?.params.model?.values ?? [];
  return values.length > 0 && values.every((v) => kindOfModel(v.id) === "ups");
});
const sitePlace = computed<FreePlace>(() => ({ site: props.site }));

// --- Boxes ---------------------------------------------------------------------------

const boxes = computed(() =>
  (state.value?.boxes ?? []).filter((b) => siteOfBox(state.value, b.id) === props.site),
);

/** A box's disks, then its power supplies, then any other part. */
function boxParts(box: string): HardwarePart[] {
  const parts = partsOfBox(state.value, box);
  return [
    ...parts.filter((p) => p.kind === "disk"),
    ...parts.filter((p) => p.kind === "psu"),
    ...parts.filter((p) => p.kind !== "disk" && p.kind !== "psu"),
  ];
}

interface ArrayWork {
  text: string;
  left: string | null;
  label: string;
  from: number;
  to: number;
  at: number;
}

// @spec-link [[rule_hardware_status_known_only_where_someone_looks]]
const arrays = computed(() =>
  boxes.value.map((b) => {
    const a = arrayOf(state.value, b.id);
    if (a === undefined) return { box: b.id, summary: null, work: null };
    const disks = partsOfBox(state.value, b.id).filter((p) => p.kind === "disk").length;
    const chip =
      a.state === null
        ? { cls: "chip-unknown", text: t.arrayUnknown }
        : (t.arrayStates[a.state] ?? {
            cls: "chip-unknown",
            text: a.state.replaceAll("_", " ").toUpperCase(),
          });
    return {
      box: b.id,
      summary: {
        level: t.levels[a.level] ?? a.level,
        disks: count(disks, t.disks[0], t.disks[1]),
        chip,
      },
      work: arrayWork(b, a),
    };
  }),
);
const arrayFor = (box: string) => arrays.value.find((a) => a.box === box);

type Box = NonNullable<typeof state.value>["boxes"][number];

/** The work on a box's array: its rebuild or reinstall, else the array's own rebuild; none once lost. */
function arrayWork(b: Box, a: NonNullable<ReturnType<typeof arrayOf>>): ArrayWork | null {
  const s = state.value;
  if (s === null || a.state === "lost") return null;
  const action = b.action ?? null;
  if (action !== null && (action.kind === "rebuild" || action.kind === "reinstall")) {
    const w = waitOf(action.up_at);
    const rebuild = action.kind === "rebuild";
    return {
      text: fill(rebuild ? t.rebuilding : t.reinstalling, { at: w.at }),
      left: w.left,
      label: fill(rebuild ? t.rebuildLabel : t.reinstallLabel, { box: b.label }),
      from: action.started_tick,
      to: action.done_tick,
      at: s.tick,
    };
  }
  if (a.state === "rebuilding" && a.rebuild !== null) {
    const w = waitOf(a.rebuild.ends);
    return {
      text: fill(t.rebuilding, { at: w.at }),
      left: w.left,
      label: fill(t.rebuildLabel, { box: b.label }),
      from: 0,
      to: 100,
      at: a.rebuild.progress,
    };
  }
  return null;
}

function openBox(box: string): void {
  store.selectBox(box);
  screen.showTab({ tab: "box", box });
  // The Box tab fills the link's place: focus stays in the tab's panel.
  void nextTick(() => document.querySelector<HTMLElement>(".layout-rail-scroll")?.focus());
}

// --- Part rows: one form at a time, terms marked once -------------------------------

/** The open form: its row (a part's id, a free place's key, or a shop model) and kind. */
const form = ref<{ row: string; kind: string } | null>(null);
const formOf = (row: string) => (form.value?.row === row ? form.value.kind : null);
function setForm(row: string, kind: string | null): void {
  if (kind !== null) form.value = { row, kind };
  else if (form.value?.row === row) form.value = null;
}
const shopOpen = computed(() =>
  form.value?.kind === "order" ? form.value.row.slice("shop:".length) : null,
);
function setShop(modelId: string | null): void {
  if (modelId !== null) form.value = { row: `shop:${modelId}`, kind: "order" };
  else if (form.value?.kind === "order") form.value = null;
}

watch(
  () => props.site,
  () => {
    form.value = null;
    whereRefusal.value = null;
    status.value = "";
  },
);

/** The parts in the panel's order: the first of a kind marks its kind word, the first marks More info's labels. */
const order = computed(() => [
  ...upsParts.value,
  ...networkParts.value,
  ...boxes.value.flatMap((b) => boxParts(b.id)),
]);
const firstOfKind = computed(() => {
  const seen = new Map<string, string>();
  for (const p of order.value) if (!seen.has(p.kind)) seen.set(p.kind, p.id);
  return new Set(seen.values());
});
const firstPart = computed(() => order.value[0]?.id ?? null);

function onSent(words: string): void {
  status.value = words;
}

// --- Spares, orders, repair tickets ----------------------------------------------------

const spares = computed(() => (inventory.value?.spares ?? []).filter((s) => s.count > 0));
const orders = computed(() =>
  (inventory.value?.orders ?? []).map((o, i) => {
    const w = waitOf(o.arriving);
    return {
      key: `${i}-${o.model}`,
      what: fill(t.shelfRow, { count: o.count, model: o.model_label }),
      at: fill(t.orderArrives, { at: w.at }),
      left: w.left,
    };
  }),
);

const tickets = computed(() =>
  (state.value?.tickets ?? [])
    .filter((x) => x.closed === null && hardwarePart(state.value, x.part)?.site === props.site)
    .toSorted((a, b) => Date.parse(b.opened) - Date.parse(a.opened))
    .map((x) => {
      const found = hardwarePart(state.value, x.part);
      const name = found === undefined ? x.part : partName(found.part);
      const w = waitOf(x.expected_by);
      return {
        id: x.id,
        name,
        supplier: supplierOf(state.value, x.supplier)?.label ?? x.supplier,
        chip: t.ticketStatuses[x.status] ?? {
          cls: "chip-neutral",
          glyph: "",
          text: x.status.replaceAll("_", " ").toUpperCase(),
        },
        due: fill(t.ticketDue, { at: w.at }),
        left: w.left,
      };
    }),
);
const suppliersListed = computed(() => hasSuppliers(state.value));
/** The drawer an opener controls is on the page only while open. */
const suppliersOpen = computed(() => screen.drawer.value === "suppliers");

// @spec-link [[specification_ui_v04_screen_slots]]
function openTicket(ticket: string, event: MouseEvent): void {
  screen.openSuppliers({ at: "ticket", ticket }, event.currentTarget as HTMLElement);
}
// @spec-link [[specification_ui_v04_screen_slots]]
function openAll(event: MouseEvent): void {
  screen.openSuppliers({ at: "top" }, event.currentTarget as HTMLElement);
}

// @spec-link [[rule_ui_offers_exactly_the_listing]]
const moreLocked = computed(() => listing.value?.more_locked === true);
const orderEntry = computed(() => siteEntry(listing.value, props.site, "order_part"));
</script>

<template>
  <section
    v-if="shown !== null"
    :key="shown.id"
    :aria-labelledby="ids.title"
    data-panel="site"
    :data-site="shown.id"
    @keydown.esc="onEscape"
  >
    <div role="status" class="visually-hidden" data-part="site-status">{{ status }}</div>

    <div class="site-head panel" data-part="head">
      <div class="spread">
        <div class="cluster">
          <span
            class="kind-tag"
            :aria-describedby="kindTerm === undefined ? undefined : definitionId(kindTerm)"
            data-part="kind"
            >{{ kindWords }}</span
          >
          <h2 :id="ids.title" class="panel-figure" tabindex="-1" data-part="panel-title">
            {{ shown.label }}
          </h2>
          <span class="data ink-2" data-part="site-id">{{ shown.id }}</span>
        </div>
        <button
          type="button"
          class="btn btn-quiet btn-sm"
          :aria-label="fill(t.deselectLabel, { site: shown.label })"
          @click="deselect"
        >
          {{ t.deselect }}
        </button>
      </div>
      <p v-if="siteClock !== null" class="site-head-time" data-part="site-clock">
        {{ siteClock.time }}<TermTip term="business hours">{{ t.businessHoursTerm }}</TermTip
        >{{ siteClock.hours }}
      </p>
      <div v-if="shown.attended" class="cluster" data-part="attended">
        <span class="chip chip-neutral"
          ><TermTip term="attended">{{ t.attended }}</TermTip></span
        >
        <span class="text-sm ink-2">{{ attendedReason }}</span>
      </div>
    </div>

    <p v-if="listingFailed" class="load-error" data-part="listing-error">
      {{ t.listingError }}
      <button
        type="button"
        class="btn btn-sm"
        :aria-disabled="wait !== null ? 'true' : undefined"
        :aria-describedby="wait !== null ? ids.reconnect : undefined"
        @click="wait === null && store.reread('actions')"
      >
        {{ messages.tryAgain }}
      </button>
    </p>

    <div class="panel stack" data-part="where">
      <h3 class="panel-head" :aria-describedby="definitionId('on site')">{{ t.where }}</h3>
      <p v-if="whereLine !== null" ref="whereEl" class="data" tabindex="-1" data-part="where-line">
        {{ whereLine.text
        }}<span v-if="whereLine.left !== null" class="wait-left">{{ whereLine.left }}</span>
      </p>
      <template v-if="controls">
        <div v-if="listingLoading" class="stack" data-part="go-loading">
          <div class="skeleton"></div>
          <p v-if="lateListing" class="loading-line">{{ messages.loading }}</p>
        </div>
        <div v-else-if="goEntry !== undefined" class="stack" data-part="go-on-site">
          <button
            type="button"
            class="btn"
            :aria-label="fill(t.goOnSiteLabel, { site: shown.label })"
            :aria-busy="going ? 'true' : undefined"
            :aria-disabled="reconnecting ? 'true' : undefined"
            :aria-describedby="goDescribedBy"
            @click="goOnSite"
          >
            {{ t.goOnSite }}
          </button>
          <p :id="ids.travel" class="field-hint">{{ travelHint }}</p>
        </div>
      </template>
      <p
        v-if="reconnecting || (listingFailed && wait !== null)"
        :id="ids.reconnect"
        class="field-hint"
        data-part="reconnect-hint"
      >
        {{ reconnecting ? messages.reconnecting : wait }}
      </p>
      <div aria-live="polite">
        <p
          v-if="whereRefusal !== null"
          :id="ids.whereRefusal"
          class="field-error"
          data-part="where-refusal"
        >
          {{ whereRefusal.text }}
          <span v-if="whereRefusal.codeText" class="data">{{ whereRefusal.codeText }}</span>
        </p>
      </div>
    </div>

    <div v-if="help !== null" class="panel stack" data-part="help">
      <h3 class="panel-head">{{ t.help }}</h3>
      <dl class="facts data">
        <dt>
          <TermTip term="remote hands">{{ t.remoteHands }}</TermTip>
        </dt>
        <dd data-fact="remote-hands">{{ help.hands }}</dd>
        <dt>
          <TermTip term="contractor">{{ t.contractor }}</TermTip>
        </dt>
        <dd data-fact="contractor">{{ help.contractor }}</dd>
      </dl>
      <p v-if="help.landlord" class="text-sm" data-part="landlord-line">
        {{ t.landlordBefore }}<TermTip term="landlord">{{ t.landlordTerm }}</TermTip
        >{{ t.landlordMiddle }}<TermTip term="repair ticket">{{ t.landlordTicketTerm }}</TermTip
        >{{ t.landlordAfter }}
      </p>
    </div>

    <div class="panel stack" data-part="power">
      <div class="panel-head">
        <h3>{{ t.power }}</h3>
        <span class="panel-head-state" data-part="power-state"
          ><template v-if="powerChip === null">{{ t.powerOn }}</template
          ><span v-else class="chip" :class="powerChip.cls">{{ powerChip.text }}</span></span
        >
      </div>
      <p v-if="batteryLine !== null" class="data" data-part="battery-line">
        {{ batteryLine.text
        }}<span v-if="batteryLine.left !== null" class="wait-left">{{ batteryLine.left }}</span>
      </p>
      <PartRow
        v-for="part in upsParts"
        :key="part.id"
        :part="part"
        :entries="entriesOf(part.id)"
        :mode="mode"
        :form="formOf(part.id)"
        :mark-kind="firstOfKind.has(part.id)"
        :mark-more="firstPart === part.id"
        @update:form="setForm(part.id, $event)"
        @sent="onSent"
      />
      <p v-if="upsParts.length === 0" class="text-sm" data-part="no-ups">
        {{ t.noUpsBefore }}<TermTip term="UPS">{{ t.noUpsTerm }}</TermTip
        >{{ t.noUpsMiddle }}<TermTip term="power cut">{{ t.noUpsCutTerm }}</TermTip
        >{{ t.noUpsAfter }}
      </p>
      <PartRow
        v-if="siteInstall !== undefined && upsPlace"
        :place="sitePlace"
        :entries="[siteInstall]"
        :mode="mode"
        :form="formOf('place:site')"
        @update:form="setForm('place:site', $event)"
        @sent="onSent"
      />
    </div>

    <div class="panel stack" data-part="network">
      <h3 class="panel-head">{{ t.network }}</h3>
      <PartRow
        v-for="part in networkParts"
        :key="part.id"
        :part="part"
        :entries="entriesOf(part.id)"
        :mode="mode"
        :form="formOf(part.id)"
        :mark-kind="firstOfKind.has(part.id)"
        :mark-more="firstPart === part.id"
        @update:form="setForm(part.id, $event)"
        @sent="onSent"
      />
      <PartRow
        v-if="siteInstall !== undefined && !upsPlace"
        :place="sitePlace"
        :entries="[siteInstall]"
        :mode="mode"
        :form="formOf('place:site')"
        @update:form="setForm('place:site', $event)"
        @sent="onSent"
      />
      <p v-if="networkParts.length === 0" class="empty-state" data-part="network-none">
        {{ t.networkNone }}
      </p>
    </div>

    <div v-if="boxes.length > 0" class="panel stack-lg" data-part="boxes">
      <h3 class="panel-head">{{ t.boxes }}</h3>
      <section
        v-for="box in boxes"
        :key="box.id"
        class="stack"
        :aria-labelledby="`${id}-box-${box.id}`"
        :data-box="box.id"
      >
        <div class="spread">
          <h4 :id="`${id}-box-${box.id}`" class="block-head">{{ box.label }}</h4>
          <button
            type="button"
            class="link"
            :aria-label="fill(t.openBoxLabel, { box: box.label })"
            data-part="open-box"
            @click="openBox(box.id)"
          >
            {{ t.openBox }}
          </button>
        </div>
        <div v-if="arrayFor(box.id)?.summary" class="array-summary" data-part="array">
          <div class="spread">
            <span class="data"
              ><TermTip term="RAID, array">{{ arrayFor(box.id)?.summary?.level }}</TermTip> ·
              {{ arrayFor(box.id)?.summary?.disks }}</span
            >
            <span
              class="chip"
              :class="arrayFor(box.id)?.summary?.chip.cls"
              data-part="array-state"
              >{{ arrayFor(box.id)?.summary?.chip.text }}</span
            >
          </div>
          <template v-if="arrayFor(box.id)?.work">
            <ProgressLine
              :from="arrayFor(box.id)?.work?.from ?? 0"
              :to="arrayFor(box.id)?.work?.to ?? 0"
              :at="arrayFor(box.id)?.work?.at ?? 0"
              :label="arrayFor(box.id)?.work?.label ?? ''"
              :value-text="arrayFor(box.id)?.work?.text ?? ''"
            />
            <p class="array-summary-end" data-part="array-work">
              {{ arrayFor(box.id)?.work?.text
              }}<span v-if="arrayFor(box.id)?.work?.left" class="wait-left">{{
                arrayFor(box.id)?.work?.left
              }}</span>
            </p>
          </template>
        </div>
        <PartRow
          v-for="part in boxParts(box.id)"
          :key="part.id"
          :part="part"
          :entries="entriesOf(part.id)"
          :mode="mode"
          :form="formOf(part.id)"
          :mark-kind="firstOfKind.has(part.id)"
          :mark-more="firstPart === part.id"
          @update:form="setForm(part.id, $event)"
          @sent="onSent"
        />
        <PartRow
          v-if="boxInstallEntry(listing, box.id) !== undefined"
          :place="{ site: props.site, box: box.id }"
          :entries="[boxInstallEntry(listing, box.id) as ActionEntry]"
          :mode="mode"
          :form="formOf(`place:${box.id}`)"
          @update:form="setForm(`place:${box.id}`, $event)"
          @sent="onSent"
        />
      </section>
    </div>

    <div class="panel stack" data-part="stock">
      <h3 class="panel-head">
        <TermTip term="spare">{{ t.stockTerm }}</TermTip>{{ t.stockAfter }}
      </h3>
      <h4 class="group-head">{{ t.shelf }}</h4>
      <ul v-if="spares.length > 0" class="stack" data-part="shelf">
        <li v-for="spare in spares" :key="spare.model" class="stock-row">
          {{ fill(t.shelfRow, { count: spare.count, model: spare.model_label }) }}
        </li>
      </ul>
      <p v-else class="empty-state" data-part="shelf-none">{{ t.shelfNone }}</p>
      <h4 class="group-head">{{ t.orders }}</h4>
      <ul v-if="orders.length > 0" class="stack" data-part="orders">
        <li v-for="o in orders" :key="o.key" class="stock-row">
          <span>{{ o.what }}<span class="visually-hidden"> · </span></span>
          <span class="stock-row-figures"
            >{{ o.at }}<span v-if="o.left !== null" class="wait-left">{{ o.left }}</span></span
          >
        </li>
      </ul>
      <p v-else class="empty-state" data-part="orders-none">{{ t.ordersNone }}</p>
    </div>

    <div class="panel stack" data-part="tickets">
      <h3 class="panel-head">
        <TermTip term="repair ticket">{{ t.tickets }}</TermTip>
      </h3>
      <ul v-if="tickets.length > 0" class="stack" data-part="ticket-list">
        <li v-for="x in tickets" :key="x.id" class="repair-ticket" :data-ticket="x.id">
          <div class="repair-ticket-head">
            <span class="kind-tag">{{ t.ticketTag }}</span>
            <span class="repair-ticket-title"
              >{{ x.name
              }}<span class="ink-2">{{
                fill(t.ticketSupplier, { supplier: x.supplier })
              }}</span></span
            >
            <span class="chip ticket-status" :class="x.chip.cls" data-part="ticket-status"
              ><span v-if="x.chip.glyph !== ''" aria-hidden="true">{{ `${x.chip.glyph} ` }}</span
              >{{ x.chip.text }}</span
            >
          </div>
          <p class="repair-ticket-due">
            {{ x.due }}<span v-if="x.left !== null" class="wait-left">{{ x.left }}</span>
          </p>
          <button
            type="button"
            class="btn btn-quiet btn-sm"
            :aria-label="fill(t.openTicketLabel, { part: x.name })"
            :aria-controls="suppliersOpen ? 'drawer-suppliers' : undefined"
            data-part="ticket-open"
            @click="openTicket(x.id, $event)"
          >
            {{ t.openInSuppliers }}
          </button>
        </li>
      </ul>
      <p v-else class="empty-state" data-part="tickets-none">{{ t.ticketsNone }}</p>
      <button
        v-if="suppliersListed"
        type="button"
        class="btn btn-quiet btn-sm tickets-open-all"
        :aria-label="t.openAllLabel"
        :aria-controls="suppliersOpen ? 'drawer-suppliers' : undefined"
        data-part="tickets-open-all"
        @click="openAll"
      >
        {{ t.openInSuppliers }}
      </button>
    </div>

    <div v-if="moreLocked" class="panel" data-part="action-locked">
      <p class="ink-2">
        <span aria-hidden="true">{{ messages.box.lockedGlyph }}</span><TermTip
          term="locked action"
          >{{ messages.box.moreLocked }}</TermTip
        >
      </p>
    </div>

    <ShopSection
      :site="shown.id"
      :entry="orderEntry"
      :mode="mode"
      :open="shopOpen"
      @update:open="setShop"
      @sent="onSent"
    />
  </section>
</template>
