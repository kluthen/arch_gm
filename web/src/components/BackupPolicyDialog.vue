<script setup lang="ts">
// The backup policy editor (screens/backup-policy; flows/protect-and-restore,
// Setting a Policy): a modal dialog to create, change or delete one policy,
// its settings in the spec's order, each setting that cannot apply absent,
// never disabled, and the server's estimate of the draft beside them, with
// the data's tier. The listing's set_policy entry gives the kinds and the
// methods; the state gives the whats, the destinations, the test boxes and
// the sites; the estimate and every refusal are the server's. Save and
// Delete send once; a refusal is worded under the field its path names.
// @spec-link [[rule_estimate_reveals_nothing_hidden]]
// @spec-link [[specification_ui_v05_durability_slices]]
import { computed, nextTick, onMounted, reactive, ref, useId, useTemplateRef, watch } from "vue";
import { sendPolicy } from "../actions";
import {
  boundsOf,
  carrySites,
  destinationChoices,
  destinationFact,
  draftOf,
  isBroken,
  isObjectStorage,
  kindsFor,
  methodApplies,
  methodsFor,
  newDraft,
  params,
  presetsOf,
  sourceRate,
  suggestedName,
  testBoxes,
  whatChoices,
  withValue,
  type Draft,
} from "../durability/editor";
import { inBounds, reading, useEstimate } from "../durability/estimate";
import {
  policies,
  sourceBox,
  tierOfWhat,
  type Policy,
  type PolicyEntry,
  type View,
} from "../durability";
import { settingWords } from "../durability/words";
import { whatWords } from "../durability/restores";
import { boxLabel } from "../boxes";
import { useGameScreen } from "../gameScreen";
import { fill, messages } from "../messages";
import type { FieldWords } from "../refusals";
import { showWrongAddress } from "../router";
import { joinAnd } from "../suppliers";
import DialogAlerts from "./DialogAlerts.vue";
import PolicyEstimate from "./PolicyEstimate.vue";
import TermTip from "./TermTip.vue";

const props = defineProps<{
  /** New policy (opened from a box) or Edit (opened on a policy). */
  mode: "new" | "edit";
  /** The box it was opened from: What is preset to its first data, or its image. */
  box: string;
  /** The policy being edited. */
  policy?: Policy | undefined;
  /** The listing's set_policy entry. */
  entry: PolicyEntry;
  /** Reconnecting: Save, Delete and Acknowledge are aria-disabled. */
  reconnecting: boolean;
}>();
const emit = defineEmits<{
  close: [];
  saved: [name: string, tick: number | undefined];
  deleted: [name: string, tick: number | undefined];
}>();

const p = messages.policy;
const { model, store } = useGameScreen();
const ids = {
  title: useId(),
  hint: useId(),
  broken: useId(),
  name: useId(),
  what: useId(),
  kind: useId(),
  fullEvery: useId(),
  method: useId(),
  every: useId(),
  at: useId(),
  dest: useId(),
  retention: useId(),
  lockDays: useId(),
  throttle: useId(),
  testEvery: useId(),
  testInto: useId(),
  carry: useId(),
};
const dialog = useTemplateRef<HTMLDialogElement>("dialog");
const nameEl = useTemplateRef<HTMLInputElement>("nameEl");
const whatEl = useTemplateRef<HTMLSelectElement>("whatEl");
const cancelEl = useTemplateRef<HTMLButtonElement>("cancelEl");
const deleteEl = useTemplateRef<HTMLButtonElement>("deleteEl");
const keepEl = useTemplateRef<HTMLButtonElement>("keepEl");

const view = computed<View>(() => model.state ?? { boxes: [] });
const currency = computed(() => model.state?.scenario.currency ?? "USD");
const edit = computed(() => props.mode === "edit");

// --- The draft -------------------------------------------------------------------

// @spec-link [[rule_backup_policy]]
const draft: Draft = reactive(
  props.policy !== undefined && edit.value
    ? draftOf(props.policy, props.entry)
    : newDraft(view.value, props.box, props.entry),
);
const nameTouched = ref(edit.value);
if (!edit.value) draft.name = suggestedName(draft.what, draft.kind);
watch(
  () => [draft.what, draft.kind] as const,
  ([what, kind]) => {
    if (!nameTouched.value) draft.name = suggestedName(what, kind);
  },
);

const source = computed(() => sourceBox(view.value, draft.what));
// @spec-link [[rule_ui_offers_exactly_the_listing]]
const whats = computed(() => whatChoices(view.value, props.entry));
// @spec-link [[rule_ui_offers_exactly_the_listing]]
const kinds = computed(() => kindsFor(props.entry, draft.what));
const broken = computed(() => edit.value && props.policy !== undefined && isBroken(props.policy));
const brokenWords = computed(() =>
  fill(p.brokenNote, { what: whatWords(view.value, props.policy?.settings.what ?? "") }),
);
const saveDescribed = computed(() => {
  const named = [broken.value ? ids.broken : "", props.reconnecting ? ids.hint : ""];
  return named.filter((x) => x !== "").join(" ") || undefined;
});
const imageLike = computed(
  () => draft.what.startsWith("image.") || draft.what.startsWith("copies."),
);
const whatKind = computed<"data" | "image" | "copies">(() =>
  draft.what.startsWith("image.") ? "image" : draft.what.startsWith("copies.") ? "copies" : "data",
);
watch(kinds, (now) => {
  if (!now.includes(draft.kind)) draft.kind = (now[0] ?? "full") as Draft["kind"];
});
const continuous = computed(() => draft.kind === "continuous");
const incremental = computed(() => draft.kind === "incremental");
const methodShown = computed(() => methodApplies(props.entry, draft.what));
const methods = computed(() => methodsFor(props.entry, draft.what));
const allDestinations = computed(() => destinationChoices(view.value, props.entry, draft.what));
const maxItems = computed(() => props.entry.params.where?.max_items ?? 1);
// The number fields' bounds, units and the selects' presets are the listing's.
const retentionBounds = computed(() => boundsOf(props.entry.params.retention));
const lockBounds = computed(() => boundsOf(props.entry.params.object_lock));
const throttleBounds = computed(() => boundsOf(props.entry.params.throttle_mb_s));
const boundsWords = (b: { min?: number; max?: number }) => ({ min: b.min ?? "", max: b.max ?? "" });
/** The rows shown: a continuous policy ships to one destination, the others kept, not sent. */
const rows = computed(() => (continuous.value ? draft.where.slice(0, 1) : draft.where));
const lockedBoxes = computed(() =>
  rows.value.filter((w) => isObjectStorage(view.value, w)).map((w) => boxLabel(view.value, w)),
);
const lockShown = computed(() => lockedBoxes.value.length > 0);
const removableShown = computed(() => rows.value.some((w) => w.startsWith("removable.")));
const testOptions = computed(() => testBoxes(view.value, props.entry, draft.what));
const sites = computed(() => carrySites(view.value, props.entry));
const tier = computed(() => tierOfWhat(view.value, draft.what));
// @spec-link [[rule_unavailable_actions_absent]]
const applies = computed(() => ({
  method: methodShown.value,
  lockOn: lockShown.value,
  test: testOptions.value.length > 0,
  carry: removableShown.value,
}));

function optionsFor(row: number) {
  const taken = new Set(draft.where.filter((_, i) => i !== row));
  return allDestinations.value.filter((c) => !taken.has(c.value) || c.value === draft.where[row]);
}
const fact = (target: string) =>
  destinationFact(view.value, source.value, target, draft.carryTo !== "");

// A test is offered into the first box that can take it once checked.
watch(
  () => draft.test,
  (on) => {
    if (on && draft.testInto === "") draft.testInto = testOptions.value[0]?.value ?? "";
  },
);
// A continuous policy ships one destination; the others come back with the other kinds.
const logDropped = computed(
  () =>
    edit.value &&
    props.policy?.settings.kind === "continuous" &&
    draft.kind === "continuous" &&
    (draft.what !== props.policy.settings.what ||
      draft.where[0] !== props.policy.settings.where[0]),
);

// --- Destinations -----------------------------------------------------------------

function focusSelect(row: number): void {
  void nextTick(() =>
    dialog.value?.querySelector<HTMLElement>(`[data-dest-select="${row}"]`)?.focus(),
  );
}
function focusDest(row: number, which: "up" | "down" | "remove"): void {
  void nextTick(() =>
    dialog.value
      ?.querySelector<HTMLElement>(`[data-dest-row="${row}"] [data-dest-${which}]`)
      ?.focus(),
  );
}
function move(row: number, by: -1 | 1, which: "up" | "down"): void {
  const to = row + by;
  const a = draft.where[row];
  const b = draft.where[to];
  if (a === undefined || b === undefined) return;
  draft.where[row] = b;
  draft.where[to] = a;
  // Focus stays on the same button of the moved row; when it left, on the other.
  const last = draft.where.length - 1;
  const other = which === "up" ? "down" : "up";
  const gone = (which === "up" && to === 0) || (which === "down" && to === last);
  focusDest(to, gone ? other : which);
}
function removeRow(row: number): void {
  draft.where.splice(row, 1);
  focusSelect(Math.min(row, draft.where.length - 1));
}
function addRow(): void {
  const next = allDestinations.value.find((c) => !draft.where.includes(c.value));
  if (next === undefined) return;
  draft.where.push(next.value);
  focusSelect(draft.where.length - 1);
}
const canAdd = computed(
  () =>
    !continuous.value &&
    draft.where.length < maxItems.value &&
    allDestinations.value.length > draft.where.length,
);

// --- Radiogroups --------------------------------------------------------------------

function arrows(
  event: KeyboardEvent,
  values: readonly string[],
  current: string,
  set: (v: string) => void,
): void {
  const step =
    event.key === "ArrowRight" || event.key === "ArrowDown"
      ? 1
      : event.key === "ArrowLeft" || event.key === "ArrowUp"
        ? -1
        : 0;
  if (step === 0) return;
  event.preventDefault();
  const i = values.indexOf(current);
  const next = values[(i + step + values.length) % values.length];
  if (next === undefined) return;
  set(next);
  const group = (event.currentTarget as HTMLElement | null)?.closest<HTMLElement>(
    "[role=radiogroup]",
  );
  void nextTick(() => group?.querySelector<HTMLElement>('[aria-checked="true"]')?.focus());
}
const setKind = (v: string) => (draft.kind = v as Draft["kind"]);
const setMethod = (v: string) => (draft.method = v as Draft["method"]);

// --- Validity and refusals -------------------------------------------------------------

const numbersWrong = computed(() => ({
  retention: !inBounds(draft.retention, retentionBounds.value),
  lock: lockShown.value && draft.lock && !inBounds(draft.lockDays, lockBounds.value),
  throttle: String(draft.throttle).trim() !== "" && !inBounds(draft.throttle, throttleBounds.value),
}));
const anyNumberWrong = computed(() => Object.values(numbersWrong.value).some(Boolean));

/** The refusals shown under their fields, by field; they stay until the field changes. */
const fieldErrors = reactive<Record<string, FieldWords>>({});
const saveError = ref<FieldWords | null>(null);

const FIELD_OF: Readonly<Record<string, string>> = {
  target: "name",
  what: "what",
  kind: "kind",
  full_every: "fullEvery",
  method: "method",
  every: "every",
  at: "at",
  where: "where",
  retention: "retention",
  object_lock: "lockDays",
  throttle_mb_s: "throttle",
  test_every: "testEvery",
  test_into: "testInto",
  carry_to: "carry",
};
/** The field a refusal's path names: `where.1`, `retention`, `params.retention`, `target`. */
// @spec-link [[rule_ui_shows_refusals_in_words]]
function fieldOf(path: string | undefined): string | null {
  if (path === undefined) return null;
  const bare = path.replace(/^params\./, "").split(".")[0] ?? "";
  return FIELD_OF[bare] ?? null;
}

const values = computed<Record<string, string>>(() => ({
  name: draft.name,
  what: draft.what,
  kind: draft.kind,
  fullEvery: draft.fullEvery,
  method: draft.method,
  every: draft.every,
  at: draft.at,
  where: draft.where.join(","),
  retention: draft.retention,
  lockDays: `${draft.lock}${draft.lockDays}`,
  throttle: draft.throttle,
  testEvery: `${draft.test}${draft.testEvery}`,
  testInto: draft.testInto,
  carry: draft.carryTo,
}));
// A refusal stays until its field changes.
watch(values, (now, before) => {
  for (const key of Object.keys(fieldErrors)) {
    if (now[key] !== before[key]) delete fieldErrors[key];
  }
});
const blocked = computed(() => anyNumberWrong.value || Object.keys(fieldErrors).length > 0);

/** The first field marked, in the settings' order. */
const ORDER = [
  "name",
  "what",
  "kind",
  "fullEvery",
  "method",
  "every",
  "at",
  "where",
  "retention",
  "lockDays",
  "throttle",
  "testEvery",
  "testInto",
  "carry",
];
function focusFirstMarked(): void {
  void nextTick(() => {
    const key = ORDER.find((k) => fieldErrors[k] !== undefined);
    if (key === undefined) {
      dialog.value?.querySelector<HTMLElement>('[data-part="save-error"]')?.focus();
      return;
    }
    dialog.value
      ?.querySelector<HTMLElement>(
        `[data-field="${key}"] [aria-invalid="true"], [data-field="${key}"] input, [data-field="${key}"] select`,
      )
      ?.focus();
  });
}

// --- The estimate --------------------------------------------------------------------------

const request = computed(() => {
  if (blocked.value) return null;
  const body = params(draft, applies.value, edit.value ? false : true);
  return edit.value ? { target: draft.name, params: body } : { params: body };
});
const hold = computed(() => props.reconnecting);
// @spec-link [[rule_policy_estimate]]
const { state: estimate, retry } = useEstimate(model.id, request, hold);
// An estimate refused on a field marks it, as a Save refused.
watch(estimate, (now) => {
  if (now.kind !== "refused") return;
  const key = fieldOf(now.path);
  if (key !== null) fieldErrors[key] = now.words;
});
const lines = computed(() =>
  estimate.value.kind === "ready" || estimate.value.kind === "loading"
    ? estimate.value.lines
    : null,
);
// @spec-link [[rule_ui_holds_no_rule]]
const strip = computed(() =>
  lines.value === null ? null : reading(lines.value, tier.value, currency.value),
);
const sourcePlaceholder = computed(() => sourceRate(props.entry, draft.what));

// --- Save and delete -------------------------------------------------------------------------

const busy = ref<"save" | "delete" | null>(null);
const confirming = ref(false);

// @spec-link [[rule_ui_shows_refusals_in_words]]
async function finish(
  sent: Awaited<ReturnType<typeof sendPolicy>>,
  then: () => void,
): Promise<void> {
  busy.value = null;
  if (sent.accepted) {
    store.reread("state");
    store.reread("actions");
    then();
    return;
  }
  if (sent.words === "wrong-address") {
    showWrongAddress();
    return;
  }
  const key = fieldOf(sent.path);
  if (key === null) saveError.value = sent.words;
  else fieldErrors[key] = sent.words;
  confirming.value = false;
  focusFirstMarked();
}

// @spec-link [[rule_set_policy_action]]
async function save(): Promise<void> {
  if (busy.value !== null || props.reconnecting || anyNumberWrong.value) return;
  busy.value = "save";
  saveError.value = null;
  const name = draft.name;
  const sent = await sendPolicy(
    model.id,
    props.entry,
    name,
    params(draft, applies.value, !edit.value),
    { policies: policies(model.state).length },
  );
  await finish(sent, () => emit("saved", name, sent.tick));
}

// @spec-link [[rule_set_policy_action]]
async function remove(): Promise<void> {
  if (busy.value !== null || props.reconnecting || props.policy === undefined) return;
  busy.value = "delete";
  saveError.value = null;
  const name = props.policy.id;
  const sent = await sendPolicy(model.id, props.entry, name, { delete: true });
  await finish(sent, () => emit("deleted", name, sent.tick));
}

function askDelete(): void {
  confirming.value = true;
  void nextTick(() => keepEl.value?.focus());
}
function keep(): void {
  confirming.value = false;
  void nextTick(() => deleteEl.value?.focus());
}

// --- Opening, keys -----------------------------------------------------------------------------

onMounted(() => {
  dialog.value?.showModal();
  (edit.value ? whatEl.value : nameEl.value)?.focus();
});
function onCancel(event: Event): void {
  // Escape closes the delete confirm first; otherwise the dialog, as Cancel.
  event.preventDefault();
  if (confirming.value) keep();
  else emit("close");
}
function afterAlert(): void {
  void nextTick(() => cancelEl.value?.focus());
}

const deleteWords = computed(() =>
  fill(props.policy?.settings.kind === "continuous" ? p.deleteAskContinuous : p.deleteAsk, {
    policy: props.policy?.id ?? "",
  }),
);
const title = computed(() =>
  edit.value
    ? fill(p.titleEdit, { policy: props.policy?.id ?? "" })
    : fill(p.titleNew, { box: boxLabel(view.value, props.box) }),
);
const describe = (key: string) =>
  fieldErrors[key] === undefined ? undefined : `${ids.dest}-${key}-error`;
const kindWords = (k: string) =>
  messages.backups.kinds[k as keyof typeof messages.backups.kinds] ?? k;
</script>

<!-- @spec-link [[rule_on_screen_definitions_from_lexicon]] -->
<template>
  <dialog
    ref="dialog"
    class="dialog dialog-wide"
    data-dialog="backup-policy"
    :aria-labelledby="ids.title"
    @cancel="onCancel"
    @keydown.esc.stop
  >
    <DialogAlerts
      :currency="currency"
      :reconnecting="reconnecting"
      :hint-id="ids.hint"
      @left="afterAlert"
    />
    <div :id="ids.title" class="dialog-head">{{ title }}</div>
    <div class="dialog-body">
      <div class="policy-editor">
        <form class="policy-settings" novalidate @submit.prevent>
          <!-- Broken note -->
          <p v-if="broken" :id="ids.broken" class="policy-broken" data-part="policy-broken">
            <span class="glyph" aria-hidden="true">◆ </span>{{ brokenWords }}
          </p>

          <!-- Name -->
          <div class="field" data-field="name">
            <template v-if="edit">
              <span class="field-label">{{ p.name }}</span>
              <p class="data">{{ policy?.id }}</p>
              <p class="field-hint">{{ p.nameFixed }}</p>
            </template>
            <template v-else>
              <label class="field-label" :for="ids.name">{{ p.name }}</label>
              <input
                :id="ids.name"
                ref="nameEl"
                v-model="draft.name"
                class="input data"
                type="text"
                autocomplete="off"
                :aria-invalid="fieldErrors.name ? 'true' : undefined"
                :aria-describedby="describe('name')"
                @input="nameTouched = true"
              />
              <p class="field-hint">{{ p.nameHint }}</p>
              <p v-if="fieldErrors.name" :id="describe('name')" class="field-error">
                {{ fieldErrors.name.text }}
              </p>
            </template>
          </div>

          <!-- What -->
          <div class="field" data-field="what">
            <label class="field-label" :for="ids.what">{{ p.what }}</label>
            <select
              :id="ids.what"
              ref="whatEl"
              v-model="draft.what"
              class="select"
              :aria-invalid="fieldErrors.what ? 'true' : undefined"
              :aria-describedby="describe('what')"
            >
              <optgroup v-if="whats.data.length > 0" :label="p.groupData">
                <option v-for="c in whats.data" :key="c.value" :value="c.value">
                  {{ c.words }}
                </option>
              </optgroup>
              <optgroup v-if="whats.images.length > 0" :label="p.groupImages">
                <option v-for="c in whats.images" :key="c.value" :value="c.value">
                  {{ c.words }}
                </option>
              </optgroup>
              <optgroup v-if="whats.copies.length > 0" :label="p.groupCopies">
                <option v-for="c in whats.copies" :key="c.value" :value="c.value">
                  {{ c.words }}
                </option>
              </optgroup>
            </select>
            <p v-if="whatKind === 'copies'" class="field-hint">
              {{ p.copiesHintBefore }}<TermTip term="3-2-1 rule">{{ p.copiesHintTerm }}</TermTip
              >{{ p.copiesHintAfter }}
            </p>
            <p v-if="fieldErrors.what" :id="describe('what')" class="field-error">
              {{ fieldErrors.what.text }}
            </p>
          </div>

          <!-- Kind -->
          <div class="field" data-field="kind">
            <template v-if="imageLike">
              <span class="field-label"
                ><TermTip term="full backup">{{ p.kind }}</TermTip></span
              >
              <p data-part="kind-fixed">{{ p.kindImage }}</p>
            </template>
            <template v-else>
              <span :id="ids.kind" class="field-label">{{ p.kind }}</span>
              <div class="seg-control view-switch" role="radiogroup" :aria-labelledby="ids.kind">
                <button
                  v-for="k in kinds"
                  :key="k"
                  type="button"
                  class="seg-option"
                  role="radio"
                  :aria-checked="draft.kind === k ? 'true' : 'false'"
                  :tabindex="draft.kind === k ? 0 : -1"
                  :data-kind="k"
                  @click="setKind(k)"
                  @keydown="arrows($event, kinds, draft.kind, setKind)"
                >
                  {{ kindWords(k) }}
                </button>
              </div>
              <p v-if="continuous" class="field-hint">
                {{ p.continuousHintBefore
                }}<TermTip term="log segment">{{ p.continuousHintTerm }}</TermTip
                >{{ p.continuousHintAfter }}
              </p>
            </template>
          </div>

          <!-- Full every -->
          <div v-if="incremental" class="field" data-field="fullEvery">
            <label class="field-label" :for="ids.fullEvery">{{ p.fullEvery }}</label>
            <select
              :id="ids.fullEvery"
              v-model="draft.fullEvery"
              class="select"
              :aria-invalid="fieldErrors.fullEvery ? 'true' : undefined"
              :aria-describedby="describe('fullEvery')"
            >
              <option
                v-for="v in withValue(presetsOf(entry, 'full_every'), draft.fullEvery)"
                :key="v"
                :value="v"
              >
                {{ settingWords(v) }}
              </option>
            </select>
            <p class="field-hint">{{ p.fullEveryHint }}</p>
            <p v-if="fieldErrors.fullEvery" :id="describe('fullEvery')" class="field-error">
              {{ fieldErrors.fullEvery.text }}
            </p>
          </div>

          <!-- Method -->
          <div v-if="methodShown" class="field" data-field="method">
            <span :id="ids.method" class="field-label">{{ p.method }}</span>
            <div class="seg-control view-switch" role="radiogroup" :aria-labelledby="ids.method">
              <button
                v-for="k in methods"
                :key="k"
                type="button"
                class="seg-option"
                role="radio"
                :aria-checked="draft.method === k ? 'true' : 'false'"
                :tabindex="draft.method === k ? 0 : -1"
                :data-method="k"
                @click="setMethod(k)"
                @keydown="arrows($event, methods, draft.method, setMethod)"
              >
                {{ k === "image" ? p.methodPhysical : p.methodLogical }}
              </button>
            </div>
            <p class="field-hint">
              <TermTip term="physical backup">{{ p.physical }}</TermTip>{{ p.methodHintMid
              }}<TermTip term="logical backup">{{ p.logical }}</TermTip
              >{{ p.methodHintAfter }}
            </p>
            <p v-if="fieldErrors.method" class="field-error">{{ fieldErrors.method.text }}</p>
          </div>

          <!-- When -->
          <div v-if="!continuous" class="stack">
            <div class="cluster">
              <div class="field" data-field="every">
                <label class="field-label" :for="ids.every">{{ p.every }}</label>
                <select
                  :id="ids.every"
                  v-model="draft.every"
                  class="select"
                  :aria-invalid="fieldErrors.every ? 'true' : undefined"
                  :aria-describedby="describe('every')"
                >
                  <option
                    v-for="v in withValue(presetsOf(entry, 'every'), draft.every)"
                    :key="v"
                    :value="v"
                  >
                    {{ settingWords(v) }}
                  </option>
                </select>
                <p v-if="fieldErrors.every" :id="describe('every')" class="field-error">
                  {{ fieldErrors.every.text }}
                </p>
              </div>
              <div class="field" data-field="at">
                <label class="field-label" :for="ids.at">{{ p.at }}</label>
                <input
                  :id="ids.at"
                  v-model="draft.at"
                  class="input data"
                  type="time"
                  :aria-invalid="fieldErrors.at ? 'true' : undefined"
                  :aria-describedby="describe('at')"
                />
                <p v-if="fieldErrors.at" :id="describe('at')" class="field-error">
                  {{ fieldErrors.at.text }}
                </p>
              </div>
            </div>
            <p class="field-hint">{{ p.whenHint }}</p>
          </div>

          <!-- Destinations -->
          <fieldset class="field" data-field="where">
            <legend class="field-label">
              <TermTip term="backup destination">{{
                continuous ? p.destination : p.destinations
              }}</TermTip>
            </legend>
            <ol class="dest-list">
              <li v-for="(w, i) in rows" :key="i" class="dest-row" :data-dest-row="i">
                <span class="dest-num">{{ i + 1 }}</span>
                <select
                  class="select"
                  :aria-label="fill(p.destLabel, { n: i + 1 })"
                  :value="w"
                  :data-dest-select="i"
                  :aria-invalid="fieldErrors.where ? 'true' : undefined"
                  @change="draft.where[i] = ($event.target as HTMLSelectElement).value"
                >
                  <option v-for="c in optionsFor(i)" :key="c.value" :value="c.value">
                    {{ c.words }}
                  </option>
                </select>
                <span class="dest-facts" data-part="dest-facts">{{ fact(w) }}</span>
                <span v-if="!continuous" class="dest-buttons">
                  <button
                    v-if="i > 0"
                    type="button"
                    class="btn btn-quiet btn-sm"
                    data-dest-up
                    :aria-label="fill(p.moveUp, { n: i + 1 })"
                    @click="move(i, -1, 'up')"
                  >
                    {{ p.up }}
                  </button>
                  <button
                    v-if="i < draft.where.length - 1"
                    type="button"
                    class="btn btn-quiet btn-sm"
                    data-dest-down
                    :aria-label="fill(p.moveDown, { n: i + 1 })"
                    @click="move(i, 1, 'down')"
                  >
                    {{ p.down }}
                  </button>
                  <button
                    v-if="draft.where.length > 1"
                    type="button"
                    class="btn btn-quiet btn-sm"
                    data-dest-remove
                    :aria-label="fill(p.removeDest, { n: i + 1 })"
                    @click="removeRow(i)"
                  >
                    {{ p.remove }}
                  </button>
                </span>
              </li>
            </ol>
            <p class="field-hint">
              {{ continuous ? p.destinationsHintContinuous : p.destinationsHint }}
            </p>
            <p v-if="logDropped" class="field-hint" data-part="log-dropped">
              {{ p.logDroppedBefore
              }}<TermTip term="restorable window">{{ p.logDroppedTerm }}</TermTip
              >{{ p.logDroppedAfter }}
            </p>
            <button
              v-if="canAdd"
              type="button"
              class="btn btn-sm"
              data-part="add-dest"
              @click="addRow"
            >
              {{ p.addDest }}
            </button>
            <p v-if="fieldErrors.where" :id="describe('where')" class="field-error">
              {{ fieldErrors.where.text }}
            </p>
          </fieldset>

          <!-- Retention -->
          <div class="field" data-field="retention">
            <label class="field-label" :for="ids.retention"
              ><TermTip term="retention">{{ p.retention }}</TermTip></label
            >
            <span class="input-suffix">
              <input
                :id="ids.retention"
                v-model="draft.retention"
                class="input data"
                type="number"
                :min="retentionBounds.min"
                :max="retentionBounds.max"
                :aria-invalid="numbersWrong.retention || fieldErrors.retention ? 'true' : undefined"
                :aria-describedby="describe('retention')"
              /><span>{{ p.days }}</span>
            </span>
            <p class="field-hint">{{ p.retentionHint }}</p>
            <p v-if="numbersWrong.retention" class="field-error" data-part="number-error">
              {{ fill(p.daysError, boundsWords(retentionBounds)) }}
            </p>
            <p v-else-if="fieldErrors.retention" :id="describe('retention')" class="field-error">
              {{ fieldErrors.retention.text }}
            </p>
          </div>

          <!-- Object lock -->
          <div v-if="lockShown" class="field" data-field="lockDays">
            <label class="choice">
              <input v-model="draft.lock" type="checkbox" data-part="lock" />
              <span
                ><TermTip term="object lock">{{ p.lock }}</TermTip
                >{{ fill(p.lockOn, { boxes: joinAnd(lockedBoxes) }) }}</span
              >
            </label>
            <span v-if="draft.lock" class="input-suffix">
              <input
                :id="ids.lockDays"
                v-model="draft.lockDays"
                class="input data"
                type="number"
                :aria-label="p.lockDaysLabel"
                :min="lockBounds.min"
                :max="lockBounds.max"
                :aria-invalid="numbersWrong.lock || fieldErrors.lockDays ? 'true' : undefined"
                :aria-describedby="describe('lockDays')"
              /><span>{{ p.days }}</span>
            </span>
            <p class="field-hint">{{ p.lockHint }}</p>
            <p v-if="numbersWrong.lock" class="field-error" data-part="number-error">
              {{ fill(p.daysError, boundsWords(lockBounds)) }}
            </p>
            <p v-else-if="fieldErrors.lockDays" :id="describe('lockDays')" class="field-error">
              {{ fieldErrors.lockDays.text }}
            </p>
          </div>

          <!-- Throttle -->
          <div class="field" data-field="throttle">
            <label class="field-label" :for="ids.throttle">{{ p.throttle }}</label>
            <span class="input-suffix">
              <input
                :id="ids.throttle"
                v-model="draft.throttle"
                class="input data"
                type="number"
                :min="throttleBounds.min"
                :max="throttleBounds.max"
                :placeholder="sourcePlaceholder"
                :aria-invalid="numbersWrong.throttle || fieldErrors.throttle ? 'true' : undefined"
                :aria-describedby="describe('throttle')"
              /><span>{{ p.mbps }}</span>
            </span>
            <p class="field-hint">
              {{ p.throttleHint
              }}<template v-if="draft.method === 'dump' && methodShown">
                {{ p.throttleDump }}</template
              >
            </p>
            <p v-if="numbersWrong.throttle" class="field-error" data-part="number-error">
              {{ fill(p.mbpsError, boundsWords(throttleBounds)) }}
            </p>
            <p v-else-if="fieldErrors.throttle" :id="describe('throttle')" class="field-error">
              {{ fieldErrors.throttle.text }}
            </p>
          </div>

          <!-- Testing -->
          <div class="field" data-field="testInto">
            <template v-if="testOptions.length > 0">
              <label class="choice">
                <input v-model="draft.test" type="checkbox" data-part="test" />
                <span
                  ><TermTip term="restore test">{{ p.test }}</TermTip></span
                >
              </label>
              <div v-if="draft.test" class="cluster">
                <div class="field" data-field="testEvery">
                  <label class="field-label" :for="ids.testEvery">{{ p.every }}</label>
                  <select :id="ids.testEvery" v-model="draft.testEvery" class="select">
                    <option
                      v-for="v in withValue(presetsOf(entry, 'test_every'), draft.testEvery)"
                      :key="v"
                      :value="v"
                    >
                      {{ settingWords(v) }}
                    </option>
                  </select>
                </div>
                <div class="field">
                  <label class="field-label" :for="ids.testInto">{{ p.into }}</label>
                  <select
                    :id="ids.testInto"
                    v-model="draft.testInto"
                    class="select"
                    :aria-invalid="fieldErrors.testInto ? 'true' : undefined"
                    :aria-describedby="describe('testInto')"
                  >
                    <option v-for="c in testOptions" :key="c.value" :value="c.value">
                      {{ c.words }}
                    </option>
                  </select>
                </div>
              </div>
              <p class="field-hint">{{ p.testHint }}</p>
            </template>
            <p v-else class="field-hint" data-part="no-test-box">{{ p.testNone }}</p>
            <p v-if="fieldErrors.testInto" :id="describe('testInto')" class="field-error">
              {{ fieldErrors.testInto.text }}
            </p>
            <p v-else-if="fieldErrors.testEvery" class="field-error">
              {{ fieldErrors.testEvery.text }}
            </p>
          </div>

          <!-- Carry to -->
          <div v-if="removableShown" class="field" data-field="carry">
            <label class="field-label" :for="ids.carry"
              ><TermTip term="courier">{{ p.carry }}</TermTip></label
            >
            <select
              :id="ids.carry"
              v-model="draft.carryTo"
              class="select"
              :aria-invalid="fieldErrors.carry ? 'true' : undefined"
              :aria-describedby="describe('carry')"
            >
              <option value="">{{ p.carryNot }}</option>
              <option v-for="s in sites" :key="s.value" :value="s.value">{{ s.words }}</option>
            </select>
            <p class="field-hint">{{ p.carryHint }}</p>
            <p v-if="fieldErrors.carry" :id="describe('carry')" class="field-error">
              {{ fieldErrors.carry.text }}
            </p>
          </div>

          <!-- Delete -->
          <div v-if="edit">
            <button
              v-if="!confirming"
              ref="deleteEl"
              type="button"
              class="btn btn-danger btn-sm"
              data-part="delete-policy"
              :aria-busy="busy === 'delete' ? 'true' : undefined"
              :aria-disabled="reconnecting ? 'true' : undefined"
              :aria-describedby="reconnecting ? ids.hint : undefined"
              @click="askDelete"
            >
              {{ p.deleteStart }}
            </button>
            <div v-else class="inline-confirm" data-part="delete-confirm" role="group">
              <span>{{ deleteWords }}</span>
              <button
                type="button"
                class="btn btn-danger btn-sm"
                data-part="delete-confirmed"
                :aria-busy="busy === 'delete' ? 'true' : undefined"
                :aria-disabled="reconnecting ? 'true' : undefined"
                :aria-describedby="reconnecting ? ids.hint : undefined"
                @click="remove"
              >
                {{ p.deleteConfirm }}
              </button>
              <button
                ref="keepEl"
                type="button"
                class="btn btn-sm"
                data-part="delete-keep"
                @click="keep"
              >
                {{ p.deleteKeep }}
              </button>
            </div>
          </div>
        </form>

        <PolicyEstimate
          :estimate="estimate"
          :view="view"
          :tier="tier"
          :what-kind="whatKind"
          :continuous="continuous"
          :currency="currency"
          @retry="retry"
        />
      </div>
    </div>
    <div class="dialog-foot">
      <p v-if="saveError" class="field-error" data-part="save-error" tabindex="-1">
        {{ saveError.text }}
        <span v-if="saveError.codeText" class="data">{{ saveError.codeText }}</span>
      </p>
      <p v-if="reconnecting" :id="ids.hint" class="field-hint">{{ p.reconnecting }}</p>
      <div
        class="estimate-strip"
        data-part="estimate-strip"
        aria-hidden="true"
        :data-pending="estimate.kind === 'loading' ? 'true' : undefined"
      >
        <template v-if="strip !== null && estimate.kind !== 'none' && estimate.kind !== 'refused'">
          <span
            class="tier-check"
            :data-meets="strip.rpo.meets === null ? undefined : String(strip.rpo.meets)"
            >{{ fill(p.stripRpo, { figure: strip.rpo.figure })
            }}<template v-if="strip.rpo.meets !== null"
              >{{ p.targetSep
              }}<span class="tier-verdict">{{
                strip.rpo.meets ? p.verdictWithin : p.verdictOver
              }}</span></template
            ></span
          >{{ p.targetSep
          }}<span
            class="tier-check"
            :data-meets="strip.rto.meets === null ? undefined : String(strip.rto.meets)"
            >{{ fill(p.stripRestore, { figure: strip.rto.figure })
            }}<template v-if="strip.rto.meets !== null"
              >{{ p.targetSep
              }}<span class="tier-verdict">{{
                strip.rto.meets ? p.verdictWithin : p.verdictOver
              }}</span></template
            ></span
          >{{ p.targetSep
          }}<span
            >{{ strip.money }} <span class="estimate">{{ messages.formats.estimate }}</span></span
          >
        </template>
      </div>
      <div class="cluster">
        <button ref="cancelEl" type="button" class="btn" data-part="cancel" @click="emit('close')">
          {{ p.cancel }}
        </button>
        <button
          type="button"
          class="btn btn-primary"
          data-part="save"
          :aria-busy="busy === 'save' ? 'true' : undefined"
          :aria-disabled="reconnecting ? 'true' : undefined"
          :aria-describedby="saveDescribed"
          @click="save"
        >
          {{ p.save }}
        </button>
      </div>
    </div>
  </dialog>
</template>
