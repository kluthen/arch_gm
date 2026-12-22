<script setup lang="ts">
// The restore dialog (screens/restore): opened by Restore… in the Box tab's
// backups part, one form and never steps. What to restore, from which copy
// (or a point in time), in which mode, into which box, then one sentence of
// what that does, then the send. Into the box itself it is a recovery; into
// another box a restore test; on a box down for a lost array or encrypted
// it brings the box back by its image or a reinstall. Everything it offers
// is the listing's restore entry and the state's copies: it holds no rule,
// the server refuses what is not possible, in words, and an untested copy's
// usability is never shown.
// @spec-link [[rule_restoring_box_state]]
// @spec-link [[rule_ui_holds_no_rule]]
import { computed, nextTick, onMounted, reactive, ref, useId, useTemplateRef, watch } from "vue";
import { boxLabel, boxOf } from "../boxes";
import { siteLabel } from "../hardware";
import { copies as stateCopies, siteOfBoxId, type PolicyEntry } from "../durability";
import {
  copyKey,
  copyKind,
  lockWords,
  provedTime,
  whatWords,
  whereWords,
  type OfferedCopy,
  type OfferedWhat,
  type RestoreOffer,
} from "../durability/restores";
import { duration } from "../durability/words";
import { sendRestore } from "../durability/requests";
import { shortTime } from "../format";
import { controlsPresent, useGameScreen } from "../gameScreen";
import { fill, messages } from "../messages";
import type { FieldWords } from "../refusals";
import { showWrongAddress } from "../router";
import CopyChip from "./CopyChip.vue";
import DialogAlerts from "./DialogAlerts.vue";
import TermTip from "./TermTip.vue";

const props = defineProps<{
  /** The box the dialog was opened on: the one the restore writes into. */
  box: string;
  /** The listing's restore entry on it. */
  entry: PolicyEntry;
  /** Reconnecting: Restore and Acknowledge are aria-disabled. */
  reconnecting: boolean;
  /** The reconnect hint's id, for the controls it describes. */
  hintId?: string | undefined;
}>();
const emit = defineEmits<{ close: [result: "cancel" | "restore" | { test: string }] }>();

const r = messages.restore;
const screen = useGameScreen();
const { model } = screen;
const ids = {
  title: useId(),
  hint: useId(),
  consequence: useId(),
  window: useId(),
};
const dialog = useTemplateRef<HTMLDialogElement>("dialog");
const cancelEl = useTemplateRef<HTMLButtonElement>("cancelEl");

// The dialog keeps the choices it opened with: the listing re-read while it
// is open changes nothing here, and the server refuses what is no longer possible.
// @spec-link [[specification_ui_v05_durability_slices]]
const offer: RestoreOffer = JSON.parse(
  JSON.stringify(props.entry.restore ?? { whats: [], reinstall: false }),
) as RestoreOffer;
const view = computed(() => model.state);
const currency = computed(() => model.state?.scenario.currency ?? "USD");
const clock = computed(() => model.state?.time ?? "");
const boxState = computed(() => boxOf(view.value, props.box));
const label = (id: string) => boxLabel(view.value, id);
const boxName = computed(() => label(props.box));

// --- What -----------------------------------------------------------------------------

const imageWhat = `image.${props.box}`;
/** A box brought back: down for a lost array or encrypted, its image or a reinstall. */
const bringBack = boxState.value?.encrypted === true || offer.reinstall;
const imageOffered = offer.whats.find((w) => w.what === imageWhat && w.copies.length > 0);
/** No usable image left: the reinstall. */
const reinstall = bringBack && imageOffered === undefined;
/** The reinstall's line: the box's reinstall time as the offer gives it, when it does. */
const reinstallWords =
  offer.reinstall_seconds === undefined
    ? r.reinstall
    : fill(r.reinstallTakes, { time: duration(offer.reinstall_seconds) });
const whatChoices = computed<OfferedWhat[]>(() =>
  bringBack ? (imageOffered === undefined ? [] : [imageOffered]) : offer.whats,
);
const what = ref(whatChoices.value[0]?.what ?? imageWhat);
const offered = computed(() => offer.whats.find((w) => w.what === what.value));
const whatWordsOf = (id: string) => (view.value === null ? id : whatWords(view.value, id));
/** A what as the choice words it: "Orders (data.orders)", "Main database's image". */
const whatLine = (id: string) =>
  id.startsWith("image.")
    ? whatWordsOf(id)
    : fill(r.whatData, { label: whatWordsOf(id), name: id });

// --- Into -----------------------------------------------------------------------------

const imageWhatIsUp = computed(() => what.value.startsWith("image.") && !bringBack);
// @spec-link [[rule_restore_test]]
const tests = computed(() => offered.value?.tests ?? []);
const intoChoices = computed(() => [...(imageWhatIsUp.value ? [] : [props.box]), ...tests.value]);
const into = ref<string>(props.box);
watch(
  intoChoices,
  (now) => {
    if (!now.includes(into.value)) into.value = now[0] ?? props.box;
  },
  { immediate: true },
);
// @spec-link [[rule_restore_button]]
// @spec-link [[rule_restore_test]]
const isTest = computed(() => !bringBack && into.value !== props.box);

// --- Copies ---------------------------------------------------------------------------

interface Row {
  readonly key: string;
  readonly policy: string;
  readonly from: string;
  readonly at: string;
  readonly gb: number;
  readonly lockedUntil: string | undefined;
  readonly test: "untested" | "proved" | "failed";
  readonly disk: string | undefined;
  readonly site: string | undefined;
  readonly carriedTo: string | undefined;
  readonly enabled: boolean;
  readonly reason: string;
}

/** Newest first: every copy of the what the state lists, each enabled when the offer lists it. */
const rows = computed<Row[]>(() => {
  const w = offered.value;
  if (w === undefined || view.value === null) return [];
  const byKey = new Map<string, Row>();
  const asRow = (c: OfferedCopy, listed: boolean): Row => ({
    key: copyKey(c.policy, c.from, c.at),
    policy: c.policy,
    from: c.from,
    at: c.at,
    gb: c.gb,
    lockedUntil: c.locked_until,
    test: c.test,
    disk: c.disk,
    site: c.site,
    carriedTo: c.carried_to,
    enabled: listed && c.test !== "failed",
    reason: c.test === "failed" ? r.reasonUnusable : r.reasonChain,
  });
  for (const c of stateCopies(view.value).filter((x) => x.what === w.what)) {
    const key = copyKey(c.policy, c.target, c.at);
    byKey.set(
      key,
      asRow(
        {
          policy: c.policy,
          from: c.target,
          at: c.at,
          gb: c.gb,
          ...(c.locked_until === undefined ? {} : { locked_until: c.locked_until }),
          test: c.test,
          ...(c.disk === undefined ? {} : { disk: c.disk }),
          ...(c.site === undefined ? {} : { site: c.site }),
          ...(c.carried_to === undefined ? {} : { carried_to: c.carried_to }),
        },
        false,
      ),
    );
  }
  for (const c of w.copies) byKey.set(copyKey(c.policy, c.from, c.at), asRow(c, true));
  return [...byKey.values()].sort((a, b) =>
    a.at === b.at ? (a.from < b.from ? -1 : 1) : Date.parse(b.at) - Date.parse(a.at),
  );
});

/** The continuous policy's restorable window of this what: a point in time may be chosen. */
const window_ = computed(() =>
  offered.value?.modes.includes("point_in_time") === true ? offered.value.windows[0] : undefined,
);
const choice = ref<string>("");
const pit = computed(() => choice.value === "pit");
watch(
  [rows, what],
  () => {
    if (choice.value === "pit" && window_.value !== undefined) return;
    const stay = rows.value.find((x) => x.key === choice.value && x.enabled);
    choice.value = stay?.key ?? rows.value.find((x) => x.enabled)?.key ?? "";
  },
  { immediate: true },
);
const chosen = computed(() => rows.value.find((x) => x.key === choice.value));

const date = ref("");
const time = ref("");
const windowEnd = computed(() => window_.value?.to ?? "");
watch(
  window_,
  (w) => {
    if (w === undefined || date.value !== "") return;
    date.value = w.to.slice(0, 10);
    time.value = w.to.slice(11, 16);
  },
  { immediate: true },
);
const pitInstant = computed(() =>
  date.value === "" || time.value === "" ? "" : `${date.value}T${time.value}:00Z`,
);
/** The chosen time lies in the restorable window (the minute it starts and the minute it ends in). */
const inWindow = computed(() => {
  const w = window_.value;
  if (w === undefined || pitInstant.value === "") return false;
  const at = Date.parse(pitInstant.value);
  return at >= Date.parse(w.from) && at <= Date.parse(w.to);
});
const windowWords = computed(() => {
  const w = window_.value;
  return w === undefined
    ? ""
    : fill(r.windowHint, {
        from: shortTime(w.from, clock.value),
        to: shortTime(w.to, clock.value),
      });
});

// --- Mode -----------------------------------------------------------------------------

// @spec-link [[rule_restore_modes]]
const modes = computed<string[]>(() =>
  (offered.value?.modes ?? []).filter((x) => x === "full" || x === "partial"),
);
const mode = ref<string>("full");
watch(
  modes,
  (now) => {
    if (!now.includes(mode.value)) mode.value = now[0] ?? "full";
  },
  { immediate: true },
);
const modeShown = computed(() => !reinstall && !bringBack && !isTest.value);
const modeWords = (m: string): string =>
  m === "partial" ? fill(r.modePartial, { what: whatWordsOf(what.value) }) : r.modeFull;

// --- The consequence -------------------------------------------------------------------

const boxIsDatabase = computed(() => boxState.value?.kind === "database");
const copyTime = computed(() => {
  if (pit.value) return pitInstant.value === "" ? "" : shortTime(pitInstant.value, clock.value);
  return chosen.value === undefined ? "" : shortTime(chosen.value.at, clock.value);
});
/** The copy the consequence reads its test state from: a point in time starts from the latest full copy. */
const basis = computed(() => {
  if (!pit.value) return chosen.value;
  const w = window_.value;
  return rows.value.find((x) => x.enabled && (w?.targets ?? []).includes(x.from)) ?? undefined;
});
const proved = computed(() => {
  const b = basis.value;
  return b === undefined || view.value === null || b.test !== "proved"
    ? null
    : provedTime(view.value, { policy: b.policy, what: what.value });
});
/** What the restore does to the box, by its kind: the sentence's first half. */
// @spec-link [[rule_restore_modes]]
const effect = computed(() => {
  const v = { box: boxName.value, time: copyTime.value, what: whatWordsOf(what.value) };
  const image = what.value.startsWith("image.");
  const imageWords = boxIsDatabase.value ? r.cImage : r.cImageServer;
  if (reinstall) return fill(boxIsDatabase.value ? r.cReinstall : r.cReinstallServer, v);
  if (bringBack) return fill(imageWords, v);
  if (isTest.value) return fill(image ? r.cImageTest : r.cTest, { box: label(into.value) });
  if (image) return fill(imageWords, v);
  return fill(mode.value === "partial" && !pit.value ? r.cPartial : r.cFull, v);
});
/** What is known of the copy: untested, proved at a time, or carried to another site. */
const copyNote = computed(() => {
  const parts: string[] = [];
  const b = basis.value;
  if (b?.test === "untested") parts.push(r.cUntested);
  else if (proved.value !== null) parts.push(fill(r.cProved, { time: proved.value }));
  const disk = b?.disk;
  if (disk !== undefined && b?.site !== undefined && view.value !== null) {
    const owner = view.value.durability?.disks.find((d) => d.part === disk)?.box;
    const to = owner === undefined ? undefined : siteOfBoxId(view.value, owner);
    parts.push(
      fill(r.cCarried, {
        from: siteLabel(view.value, b.site),
        to: to === undefined ? "" : siteLabel(view.value, to),
      }),
    );
  }
  return parts;
});
const consequence = computed(() =>
  (reinstall ? [effect.value] : [effect.value, ...copyNote.value]).join(" "),
);

// --- The send button -------------------------------------------------------------------

const noCopy = computed(
  () => !reinstall && what.value !== "" && rows.value.length === 0 && window_.value === undefined,
);
const sendWords = computed(() =>
  reinstall ? r.sendReinstall : isTest.value ? r.sendTest : r.send,
);
const sendClass = computed(() => (isTest.value ? "btn btn-primary" : "btn btn-danger"));
const sendShown = computed(
  () =>
    reinstall || (!noCopy.value && what.value !== "" && (chosen.value !== undefined || pit.value)),
);

const title = computed(() =>
  fill(bringBack ? r.titleBack : r.titleRestore, { box: boxName.value }),
);

// --- Sending ----------------------------------------------------------------------------

const busy = ref(false);
const errors = reactive<Record<string, FieldWords | undefined>>({});
const errorEls = reactive<Record<string, HTMLElement | null>>({});

/** The fieldset a refusal's path names; the others, and none, are the form's. */
// @spec-link [[rule_ui_shows_refusals_in_words]]
function fieldFor(path: string | undefined): string {
  const name = (path ?? "").replace(/^params\./, "");
  if (name === "policy" || name === "from" || name === "copy" || name === "at") return "copy";
  if (name === "mode") return "mode";
  if (name === "into") return "into";
  return "general";
}

// @spec-link [[rule_restore_button]]
function params(): Record<string, string> {
  if (reinstall) return { what: imageWhat };
  const w = what.value;
  if (pit.value && window_.value !== undefined) {
    return {
      what: w,
      mode: "point_in_time",
      policy: window_.value.policy,
      at: pitInstant.value,
      from: window_.value.targets[0] ?? "",
      ...(isTest.value ? { into: into.value } : {}),
    };
  }
  const c = chosen.value;
  return {
    what: w,
    ...(modeShown.value ? { mode: mode.value } : {}),
    policy: c?.policy ?? "",
    at: c?.at ?? "",
    from: c?.from ?? "",
    ...(isTest.value ? { into: into.value } : {}),
  };
}

// @spec-link [[rule_ui_shows_refusals_in_words]]
async function send(): Promise<void> {
  if (busy.value || props.reconnecting || !sendShown.value) return;
  if (pit.value && !inWindow.value) {
    errors["copy"] = { text: r.outOfWindow };
    void nextTick(() => errorEls["copy"]?.focus());
    return;
  }
  busy.value = true;
  for (const k of Object.keys(errors)) delete errors[k];
  const sent = await sendRestore(model.id, props.box, params(), {
    box: boxName.value,
    into: label(into.value),
  });
  busy.value = false;
  if (sent.accepted) {
    emit("close", isTest.value ? { test: label(into.value) } : "restore");
    return;
  }
  if (sent.words === "wrong-address") {
    showWrongAddress();
    return;
  }
  const key = fieldFor(sent.path);
  errors[key] = sent.words;
  void nextTick(() => errorEls[key]?.focus());
}

// --- Opening, keys ---------------------------------------------------------------------

onMounted(() => {
  dialog.value?.showModal();
  const first =
    dialog.value?.querySelector<HTMLElement>(
      '[data-field="what"] input:checked, [data-field="copy"] input:checked',
    ) ?? cancelEl.value;
  first?.focus();
});

function onCancel(event: Event): void {
  // Escape closes a date or time picker first (the browser's); otherwise the dialog, as Cancel.
  event.preventDefault();
  emit("close", "cancel");
}

// Game left, Ended, Watching: the dialog closes without sending.
watch(
  () => controlsPresent(screen.mode.value),
  (present) => {
    if (!present) emit("close", "cancel");
  },
);
</script>

<template>
  <dialog
    ref="dialog"
    class="dialog restore-dialog"
    data-dialog="restore"
    :aria-labelledby="ids.title"
    @cancel="onCancel"
    @keydown.esc.stop
  >
    <DialogAlerts :currency="currency" :reconnecting="reconnecting" :hint-id="ids.hint" />
    <div :id="ids.title" class="dialog-head">{{ title }}</div>
    <form class="dialog-body" @submit.prevent="send">
      <fieldset class="restore-fieldset" data-field="what">
        <legend class="field-label">{{ bringBack ? r.whatBack : r.what }}</legend>
        <p v-if="reinstall" data-part="reinstall">{{ reinstallWords }}</p>
        <p v-else-if="whatChoices.length === 1 && bringBack">{{ r.itsImage }}</p>
        <p v-else-if="whatChoices.length === 1" data-part="what-only">
          {{ whatLine(whatChoices[0]?.what ?? "") }}
        </p>
        <template v-else>
          <label v-for="w in whatChoices" :key="w.what" class="choice">
            <input v-model="what" type="radio" name="what" :value="w.what" />
            <span>{{ whatLine(w.what) }}</span>
          </label>
        </template>
      </fieldset>

      <fieldset v-if="!reinstall" class="restore-fieldset" data-field="copy">
        <legend class="field-label">{{ r.copy }}</legend>
        <p v-if="noCopy" data-part="no-copy">
          {{ fill(r.noCopy, { what: whatWordsOf(what) }) }}
        </p>
        <ul v-else class="copy-pick">
          <li v-for="(row, i) in rows" :key="row.key">
            <label class="copy-row" :data-copy="row.key">
              <input
                v-model="choice"
                type="radio"
                name="copy"
                :value="row.key"
                :disabled="!row.enabled"
                :aria-labelledby="`${ids.title}-t${i}`"
                :aria-describedby="`${ids.title}-k${i} ${ids.title}-s${i} ${ids.title}-f${i}`"
              />
              <span class="copy-when">
                <span :id="`${ids.title}-t${i}`">{{
                  view === null ? row.at : shortTime(row.at, clock)
                }}</span>{{ " "
                }}<span :id="`${ids.title}-k${i}`" class="ink-2">{{
                  view === null
                    ? ""
                    : fill(r.kindWith, {
                        kind: copyKind(view, row.policy, what),
                        policy: row.policy,
                      })
                }}</span
                >{{ " "
                }}<CopyChip
                  :id="`${ids.title}-s${i}`"
                  :test="row.test"
                  :proved="view === null ? null : provedTime(view, { policy: row.policy, what })"
                />
                <template v-if="!row.enabled"
                  >{{ " " }}<span class="ink-2">{{ row.reason }}</span></template
                >
              </span>
              <span :id="`${ids.title}-f${i}`" class="copy-facts">
                <span>{{ fill(messages.box.gigabytes, { n: row.gb }) }}</span>
                <span
                  >{{ r.factsSep
                  }}{{
                    view === null
                      ? row.from
                      : whereWords(view, {
                          target: row.from,
                          disk: row.disk,
                          site: row.site,
                          carried_to: row.carriedTo,
                        })
                  }}</span
                >
                <span>{{ r.factsSep }}{{ lockWords(row.lockedUntil, clock) }}</span>
              </span>
            </label>
          </li>
        </ul>
        <template v-if="window_ !== undefined">
          <label class="choice">
            <input v-model="choice" type="radio" name="copy" value="pit" data-part="pit" />
            <span>{{ r.pointInTime }}</span>
          </label>
          <div v-if="pit" class="cluster">
            <div class="field">
              <label class="field-label" :for="`${ids.title}-date`">{{ r.date }}</label>
              <input
                :id="`${ids.title}-date`"
                v-model="date"
                class="input data"
                type="date"
                :min="window_.from.slice(0, 10)"
                :max="windowEnd.slice(0, 10)"
                :aria-describedby="ids.window"
              />
            </div>
            <div class="field">
              <label class="field-label" :for="`${ids.title}-time`">{{ r.time }}</label>
              <input
                :id="`${ids.title}-time`"
                v-model="time"
                class="input data"
                type="time"
                :aria-invalid="inWindow ? undefined : 'true'"
                :aria-describedby="ids.window"
              />
            </div>
          </div>
          <div v-if="pit" :id="ids.window" class="field-hint">
            <TermTip term="restorable window">{{ r.windowTerm }}</TermTip>{{ windowWords }}
          </div>
        </template>
        <p
          v-if="errors['copy']"
          :ref="(el) => (errorEls['copy'] = el as HTMLElement | null)"
          class="field-error"
          tabindex="-1"
          data-part="error-copy"
        >
          {{ errors["copy"].text }}
          <span v-if="errors['copy'].codeText" class="data">{{ errors["copy"].codeText }}</span>
        </p>
      </fieldset>

      <fieldset v-if="modeShown && !noCopy" class="restore-fieldset" data-field="mode">
        <legend class="field-label">{{ r.mode }}</legend>
        <p v-if="pit">{{ r.modePit }}</p>
        <p v-else-if="modes.length <= 1">{{ modeWords(modes[0] ?? "full") }}</p>
        <template v-else>
          <label v-for="m in modes" :key="m" class="choice">
            <input v-model="mode" type="radio" name="mode" :value="m" />
            <span>{{ modeWords(m) }}</span>
          </label>
        </template>
        <p
          v-if="errors['mode']"
          :ref="(el) => (errorEls['mode'] = el as HTMLElement | null)"
          class="field-error"
          tabindex="-1"
        >
          {{ errors["mode"].text }}
        </p>
      </fieldset>

      <fieldset v-if="!noCopy" class="restore-fieldset" data-field="into">
        <legend class="field-label">{{ r.into }}</legend>
        <p v-if="bringBack || reinstall">{{ boxName }}</p>
        <p v-else-if="intoChoices.length === 1">
          {{ fill(into === box ? r.intoRecovery : r.intoTest, { box: label(into) }) }}
        </p>
        <template v-else>
          <label v-for="b in intoChoices" :key="b" class="choice">
            <input v-model="into" type="radio" name="into" :value="b" />
            <span>{{ fill(b === box ? r.intoRecovery : r.intoTest, { box: label(b) }) }}</span>
          </label>
        </template>
        <p
          v-if="errors['into']"
          :ref="(el) => (errorEls['into'] = el as HTMLElement | null)"
          class="field-error"
          tabindex="-1"
          data-part="error-into"
        >
          {{ errors["into"].text }}
        </p>
      </fieldset>

      <p
        v-if="!noCopy"
        :id="ids.consequence"
        class="restore-consequence"
        aria-live="polite"
        data-part="consequence"
      >
        {{ consequence }}
      </p>
      <p
        v-if="errors['general']"
        :ref="(el) => (errorEls['general'] = el as HTMLElement | null)"
        class="field-error"
        tabindex="-1"
        data-part="restore-error"
      >
        {{ errors["general"].text }}
        <span v-if="errors['general'].codeText" class="data">{{ errors["general"].codeText }}</span>
      </p>
    </form>
    <div class="dialog-foot">
      <span v-if="reconnecting" :id="ids.hint" class="field-hint">{{ r.reconnecting }}</span>
      <button ref="cancelEl" type="button" class="btn" @click="emit('close', 'cancel')">
        {{ r.cancel }}
      </button>
      <button
        v-if="sendShown"
        type="button"
        :class="sendClass"
        data-part="send"
        :aria-busy="busy ? 'true' : undefined"
        :aria-disabled="reconnecting ? 'true' : undefined"
        :aria-describedby="reconnecting ? ids.hint : ids.consequence"
        @click="send"
      >
        {{ sendWords }}
      </button>
    </div>
  </dialog>
</template>
