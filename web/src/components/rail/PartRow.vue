<script setup lang="ts">
// A part row (screens/site, Part Row), one per installed part or free
// place, placed by the Site tab and the Box tab alike: the part's name,
// its model facts, its status ("not known" for null, never working), its
// open repair ticket's wait, its pending swap's wait, exactly the
// listing's actions on it (absent in Watching, Ended and Game left), the
// row's refusal, More info (installed, a line's repair clock, expected
// retirement, the disclosed failure curve) and the repair form, inline as
// the row's last part. The panel holds which form is open (one at a time):
// the row asks for it with update:form. Open repair ticket asks the screen
// for the Suppliers drawer at a new repair ticket and sends nothing.
// @spec-link [[req_ui_sites_and_hardware]]
import { computed, nextTick, ref, useId, useTemplateRef, watch } from "vue";
import type { ActionEntry } from "../../actions";
import { distance, gameDate, wait } from "../../format";
import { controlsPresent, useGameScreen, type Mode } from "../../gameScreen";
import { openTicketOf, type HardwarePart } from "../../hardware";
import { fill, messages } from "../../messages";
import {
  curveRows,
  isLandlords,
  kindTerm,
  modelFigures,
  nameParts,
  partName,
  placeName,
  statusChip,
  ticketSupplier,
  type FreePlace,
} from "../../partRow";
import type { FieldWords } from "../../refusals";
import TermTip from "../TermTip.vue";
import RepairForm from "./RepairForm.vue";

const props = withDefaults(
  defineProps<{
    /** The part; absent for a free place. */
    part?: HardwarePart | undefined;
    /** The free place, with its install_part entry among the entries; absent for a part. */
    place?: FreePlace | undefined;
    /** The listing's entries targeting it, in the listing's order. */
    entries: readonly ActionEntry[];
    mode: Mode;
    /** The kind of the entry whose repair form is open in this row; null when none. */
    form?: string | null;
    /** The first row of its kind in the panel: its kind word is a term. */
    markKind?: boolean;
    /** The panel's first part row: its More info's labels are terms. */
    markMore?: boolean;
  }>(),
  { part: undefined, place: undefined, form: null, markKind: false, markMore: false },
);

const emit = defineEmits<{
  /** Opens the repair form of an entry kind, or closes it (null): the panel keeps one open. */
  "update:form": [kind: string | null];
  /** An accepted swap or install: the panel's status words. */
  sent: [words: string];
}>();

const p = messages.parts;
const screen = useGameScreen();
const { model } = screen;
const id = useId();
const ids = {
  more: `${id}-more`,
  refusal: (kind: string) => `${id}-refusal-${kind}`,
  hint: (kind: string) => `${id}-hint-${kind}`,
  reconnect: `${id}-reconnect`,
  form: `${id}-form`,
};

const state = computed(() => model.state);
const clock = computed(() => state.value?.time ?? "");
const currency = computed(() => state.value?.scenario.currency ?? "USD");
// @spec-link [[rule_unavailable_actions_absent]]
const controls = computed(() => controlsPresent(props.mode));
const reconnecting = computed(() => props.mode === "reconnecting");

// --- The head --------------------------------------------------------------------------

const name = computed(() =>
  props.part !== undefined
    ? partName(props.part)
    : props.place !== undefined
      ? placeName(props.place, state.value)
      : "",
);
const nameWords = computed(() =>
  props.part === undefined ? { kind: null, rest: name.value } : nameParts(props.part),
);
const term = computed(() =>
  props.part === undefined || !props.markKind ? undefined : kindTerm(props.part.kind),
);
// @spec-link [[rule_part_shows_its_model_facts]]
const landlords = computed(
  () => props.part !== undefined && isLandlords(state.value, props.part.id),
);
// @spec-link [[rule_part_shows_its_model_facts]]
const figures = computed(() =>
  props.part === undefined ? null : modelFigures(props.part, currency.value, landlords.value),
);
// @spec-link [[rule_hardware_status_known_only_where_someone_looks]]
const chip = computed(() => (props.part === undefined ? null : statusChip(props.part.status)));

/** The part's open repair ticket's wait: "expected by … · … left". */
const ticketLine = computed(() => {
  const part = props.part;
  if (part === undefined || clock.value === "") return null;
  const ticket = openTicketOf(state.value, part.id);
  if (ticket === undefined) return null;
  const w = wait(ticket.expected_by, clock.value);
  return { text: fill(p.ticketLine, { at: w.at }), left: w.left };
});

/** A swap waiting for the player's arrival: "Swap on arrival · arrives … · … left". */
// @spec-link [[rule_pending_swap_shown]]
const pendingLine = computed(() => {
  const pending = props.part?.pending ?? null;
  if (pending === null || clock.value === "") return null;
  const w = wait(pending.at, clock.value);
  const action = p.pendingActions[pending.action] ?? pending.action;
  return { text: fill(p.pendingLine, { action, at: w.at }), left: w.left };
});

// --- More info --------------------------------------------------------------------------

const moreOpen = ref(false);
// Closed by default, and closed again whenever the selection changes.
watch(
  () => [model.selectedBox, model.selectedSite],
  () => {
    moreOpen.value = false;
  },
);

const dated = (instant: string) =>
  fill(p.dated, { date: gameDate(instant), distance: distance(instant, clock.value) });
const repairClock = computed(() => {
  const part = props.part;
  if (part === undefined || part.kind !== "isp_line" || landlords.value) return null;
  return part.repair ?? null;
});
const curve = computed(() =>
  props.part?.failure_curve === undefined ? null : curveRows(props.part.failure_curve),
);

// --- Actions ---------------------------------------------------------------------------

// @spec-link [[rule_ui_offers_exactly_the_listing]]
const KNOWN = new Set(["swap_part", "install_part", "open_ticket"]);
const FORMS = new Set(["swap_part", "install_part"]);

const openEntry = computed(() =>
  props.form === null ? undefined : props.entries.find((e) => e.kind === props.form),
);
const playerSite = computed(() => state.value?.player?.site ?? null);

const buttons = new Map<string, HTMLElement>();
function setButton(kind: string, el: unknown): void {
  if (el instanceof HTMLElement) buttons.set(kind, el);
  else buttons.delete(kind);
}
const nameEl = useTemplateRef<HTMLElement>("nameEl");
const headWords = useTemplateRef<HTMLElement>("headWords");

/** A refused swap or install's words, kept by the row. */
const refusal = ref<{ kind: string; words: FieldWords } | null>(null);
/** Shown under the actions, the refused button's description, while its form is closed. */
// @spec-link [[rule_ui_shows_refusals_in_words]]
const refusalUnderActions = computed(() => {
  const x = refusal.value;
  if (x === null || props.form === x.kind) return null;
  return props.entries.some((e) => e.kind === x.kind) ? x : null;
});
/** Shown under the row's head once the listing no longer offers the refused action. */
// @spec-link [[rule_ui_shows_refusals_in_words]]
const refusalUnderHead = computed(() => {
  const x = refusal.value;
  if (x === null) return null;
  return props.entries.some((e) => e.kind === x.kind) ? null : x;
});

function describedBy(entry: ActionEntry): string | undefined {
  const parts: string[] = [];
  if (entry.kind === "open_ticket") parts.push(ids.hint(entry.kind));
  else if (reconnecting.value) parts.push(ids.reconnect);
  if (refusalUnderActions.value?.kind === entry.kind) parts.push(ids.refusal(entry.kind));
  return parts.length === 0 ? undefined : parts.join(" ");
}

function toggleForm(entry: ActionEntry): void {
  if (reconnecting.value) return;
  if (props.form === entry.kind) {
    closeForm(entry.kind);
    return;
  }
  refusal.value = null;
  emit("update:form", entry.kind);
}

/** Closes the form; focus returns to the button that opened it. */
function closeForm(kind: string): void {
  emit("update:form", null);
  void nextTick(() => buttons.get(kind)?.focus());
}

function onSent(kind: string, words: string): void {
  emit("sent", words);
  closeForm(kind);
}

function onRefused(kind: string, words: FieldWords): void {
  refusal.value = { kind, words };
}

/** The open repair ticket button's hint: the supplier and when it would be expected. */
function ticketHint(entry: ActionEntry): { text: string; left: string | null } {
  const supplier = ticketSupplier(state.value, entry);
  let text: string;
  let left: string | null = null;
  if (entry.expected_by !== undefined && clock.value !== "") {
    const w = wait(entry.expected_by, clock.value);
    text = fill(p.openTicketHint, { supplier: supplier.label, at: w.at });
    left = w.left;
  } else {
    text = fill(p.openTicketClock, {
      supplier: supplier.label,
      clock: supplier.clock ?? "",
    }).trim();
  }
  return { text: reconnecting.value ? `${messages.reconnecting} ${text}` : text, left };
}

// @spec-link [[specification_ui_v04_screen_slots]]
function openTicket(entry: ActionEntry): void {
  if (reconnecting.value || props.part === undefined) return;
  const supplier = ticketSupplier(state.value, entry);
  screen.openSuppliers(
    { at: "new", supplier: supplier.id, part: props.part.id },
    buttons.get(entry.kind) ?? null,
  );
}

// The listing stops offering the open form's action: the form closes, its
// refusal's words go under the row's head and take focus if the form held
// it, else focus goes to the row's name.
watch(openEntry, (now, was) => {
  if (now !== undefined || was === undefined || props.form === null) return;
  emit("update:form", null);
  void nextTick(() => {
    if (refusalUnderHead.value !== null) headWords.value?.focus();
    else if (document.activeElement === document.body) nameEl.value?.focus();
  });
});

// A re-read listing that takes away the focused button moves focus to the
// row's name (after an accepted swap or install, the action leaves).
watch(
  () => props.entries.map((e) => e.kind).join(" "),
  () => {
    const focused = document.activeElement;
    const held = [...buttons.entries()].find(([, el]) => el === focused)?.[0];
    if (held === undefined) return;
    void nextTick(() => {
      if (!buttons.has(held)) {
        if (refusalUnderHead.value?.kind === held) headWords.value?.focus();
        else nameEl.value?.focus();
      }
    });
  },
  { flush: "pre" },
);

// Watching, Ended and Game left: an open form closes without sending.
watch(controls, (now) => {
  if (!now && props.form !== null) emit("update:form", null);
});
</script>

<template>
  <div
    class="part-row"
    :data-part-id="part?.id"
    :data-place="place === undefined ? undefined : (place.box ?? place.site)"
  >
    <div class="part-row-head">
      <div class="part-row-title">
        <span ref="nameEl" class="part-row-name" tabindex="-1" data-part="name"
          ><template v-if="nameWords.kind !== null"
            ><TermTip v-if="term !== undefined" :term="term">{{ nameWords.kind }}</TermTip
            ><template v-else>{{ nameWords.kind }}</template></template
          >{{ nameWords.rest }}</span
        >
        <template v-if="part !== undefined">
          <span class="part-row-model" data-part="model">{{ part.model_label }}</span>
          <span v-if="figures !== null" class="text-sm ink-2" data-part="figures">{{
            figures
          }}</span>
          <span v-if="landlords" class="kind-tag" data-part="landlords">{{ p.landlords }}</span>
        </template>
      </div>
      <span v-if="chip !== null" class="chip" :class="chip.cls" data-part="status">{{
        chip.text
      }}</span>
    </div>

    <p
      v-if="refusalUnderHead !== null"
      ref="headWords"
      class="field-error"
      tabindex="-1"
      data-part="head-refusal"
    >
      {{ refusalUnderHead.words.text }}
      <span v-if="refusalUnderHead.words.codeText" class="data">{{
        refusalUnderHead.words.codeText
      }}</span>
    </p>

    <p v-if="ticketLine !== null" class="field-hint" data-part="ticket-line">
      {{ ticketLine.text
      }}<span v-if="ticketLine.left !== null" class="wait-left">{{ ticketLine.left }}</span>
    </p>
    <p v-if="pendingLine !== null" class="field-hint" data-part="pending-line">
      {{ pendingLine.text
      }}<span v-if="pendingLine.left !== null" class="wait-left">{{ pendingLine.left }}</span>
    </p>

    <template v-if="controls && entries.length > 0">
      <div class="part-row-actions" data-part="actions">
        <template v-for="entry in entries" :key="entry.kind">
          <button
            v-if="FORMS.has(entry.kind)"
            :ref="(el) => setButton(entry.kind, el)"
            type="button"
            class="btn btn-sm"
            :aria-label="entry.kind === 'swap_part' ? fill(p.swapLabel, { part: name }) : undefined"
            :aria-expanded="form === entry.kind ? 'true' : 'false'"
            :aria-controls="form === entry.kind ? ids.form : undefined"
            :aria-disabled="reconnecting ? 'true' : undefined"
            :aria-describedby="describedBy(entry)"
            :data-kind="entry.kind"
            @click="toggleForm(entry)"
          >
            {{ entry.kind === "swap_part" ? p.swap : p.install }}
          </button>
          <div v-else-if="entry.kind === 'open_ticket'" class="stack" :data-kind="entry.kind">
            <button
              :ref="(el) => setButton(entry.kind, el)"
              type="button"
              class="btn btn-sm"
              :aria-label="fill(p.openTicketLabel, { part: name })"
              :aria-controls="screen.drawer.value === 'suppliers' ? 'drawer-suppliers' : undefined"
              :aria-disabled="reconnecting ? 'true' : undefined"
              :aria-describedby="describedBy(entry)"
              @click="openTicket(entry)"
            >
              {{ p.openTicket }}
            </button>
            <p :id="ids.hint(entry.kind)" class="field-hint">
              {{ ticketHint(entry).text
              }}<span v-if="ticketHint(entry).left !== null" class="wait-left">{{
                ticketHint(entry).left
              }}</span>
            </p>
          </div>
          <span v-else-if="!KNOWN.has(entry.kind)" class="field-hint" :data-kind="entry.kind">{{
            entry.label
          }}</span>
        </template>
        <span v-if="reconnecting" :id="ids.reconnect" class="visually-hidden">{{
          messages.reconnecting
        }}</span>
      </div>
      <div aria-live="polite">
        <p
          v-if="refusalUnderActions !== null"
          :id="ids.refusal(refusalUnderActions.kind)"
          class="field-error"
          data-part="refusal"
        >
          {{ refusalUnderActions.words.text }}
          <span v-if="refusalUnderActions.words.codeText" class="data">{{
            refusalUnderActions.words.codeText
          }}</span>
        </p>
      </div>
    </template>

    <template v-if="part !== undefined">
      <button
        type="button"
        class="part-more-toggle"
        :aria-expanded="moreOpen ? 'true' : 'false'"
        :aria-controls="ids.more"
        :aria-label="fill(p.moreInfoLabel, { part: name })"
        data-part="more-toggle"
        @click="moreOpen = !moreOpen"
      >
        {{ p.moreInfo }}
      </button>
      <div v-show="moreOpen" :id="ids.more" class="part-more-body" data-part="more">
        <dl class="facts data">
          <dt>
            <TermTip v-if="markMore" term="install date">{{ p.installed }}</TermTip><template
              v-else
              >{{ p.installed }}</template
            >
          </dt>
          <dd data-fact="installed">{{ dated(part.installed) }}</dd>
          <template v-if="repairClock !== null">
            <dt>{{ p.repairClock }}</dt>
            <dd data-fact="repair-clock">{{ repairClock }}</dd>
          </template>
          <template v-if="part.retires !== null">
            <dt>
              <TermTip v-if="markMore" term="service life, expected retirement date">{{
                p.retires
              }}</TermTip><template v-else>{{ p.retires }}</template>
            </dt>
            <dd data-fact="retires">{{ dated(part.retires) }}</dd>
          </template>
          <template v-if="curve !== null">
            <dt>
              <TermTip v-if="markMore" term="failure curve">{{ p.failureCurve }}</TermTip><template
                v-else
                >{{ p.failureCurve }}</template
              >
            </dt>
            <dd data-fact="failure-curve">
              <template v-if="curve.length === 1 && curve[0]?.age === null">{{
                curve[0]?.rate
              }}</template>
              <table v-else class="data-table failure-curve">
                <caption class="visually-hidden">
                  {{
                    fill(p.curveCaption, { part: name })
                  }}
                </caption>
                <tbody>
                  <tr v-for="row in curve" :key="row.age ?? ''">
                    <th scope="row">{{ row.age }}</th>
                    <td class="num">{{ row.rate }}</td>
                  </tr>
                </tbody>
              </table>
            </dd>
          </template>
        </dl>
      </div>
    </template>

    <div v-if="openEntry !== undefined && controls" :id="ids.form">
      <RepairForm
        :entry="openEntry"
        :part="part"
        :place="place"
        :player-site="playerSite"
        :mode="mode"
        @sent="onSent(openEntry.kind, $event)"
        @cancelled="closeForm(openEntry.kind)"
        @refused="onRefused(openEntry.kind, $event)"
      />
    </div>
  </div>
</template>
