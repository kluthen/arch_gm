<script setup lang="ts">
// The speed group (screens/game, Top Bar: Speed control, Speed readout,
// Speed reason; flows/control-speed): the ladder x1 to x10,000 and Run
// until, the target and achieved speeds, and the reason line. A speed is
// sent once; the pressed option is the target the server reports; held
// options open the held explanation instead of sending; a refusal shows
// in words in place of the reason line and is never resent. The control
// is in the DOM only while this tab plays the game (disabled while
// reconnecting); the readout and the reason stay while watching.
// @spec-link [[rule_speed_ladder]]
// @spec-link [[rule_held_speeds_shown_held]]
// @spec-link [[rule_leave_is_the_only_stop]]
// @spec-link [[rule_ui_shows_refusals_in_words]]
// @spec-link [[specification_game_screen_modes]]
import { computed, nextTick, onBeforeUnmount, ref, useId, useTemplateRef, watch } from "vue";
import * as api from "../api/client";
import { ApiError, Unreachable, requestError } from "../api/client";
import type { SpeedRequest } from "../api/types.gen";
import { achievedSpeed, fieldValues, gameMinute, shortTime } from "../format";
import { gameNames, ruleWords } from "../condition";
import { controlsPresent, useGameScreen } from "../gameScreen";
import { useLostAck } from "../lostAck";
import { fill, messages } from "../messages";
import { fieldWords, refusalWords, type FieldWords } from "../refusals";
import { showWrongAddress } from "../router";
import {
  BEHIND_AFTER_MS,
  BEHIND_SHARE,
  LADDER,
  isMonthEnd,
  ladderRate,
  reasonWords,
  type LadderTarget,
} from "../speed";
import { tokenPx } from "../tokens";
import ControlTip from "./ControlTip.vue";
import TermTip from "./TermTip.vue";

const s = messages.speed;
const screen = useGameScreen();
const { model, mode, speed } = screen;
const tracked = speed.state;

type Option = LadderTarget | "max";
const OPTIONS: readonly Option[] = [...LADDER, "max"];

const present = computed(() => controlsPresent(mode.value));
const reconnecting = computed(() => mode.value === "reconnecting");
const stopped = computed(() => model.status === "stopped");
const held = computed(() => tracked.held);
const isHeld = (option: Option) => option !== "1" && held.value.length > 0;
const pressed = computed<Option | null>(() => {
  const t = tracked.target;
  return t === "max" || (LADDER as readonly string[]).includes(t ?? "") ? (t as Option) : null;
});
const label = (option: Option) => (option === "max" ? s.runUntil : s.ladder[option]);

// --- Readout ----------------------------------------------------------------

const achieved = computed(() => model.frame?.speed?.achieved ?? null);
const behindSince = ref<number | null>(null);
const behind = ref(false);
watch(
  () => model.frame,
  (frame) => {
    const rate = ladderRate(tracked.target);
    const now = frame?.speed?.achieved;
    if (rate === null || now === undefined || now >= rate * BEHIND_SHARE) {
      behindSince.value = null;
      behind.value = false;
      return;
    }
    behindSince.value ??= Date.now();
    behind.value = Date.now() - behindSince.value >= BEHIND_AFTER_MS;
  },
);

const targetLine = computed(() => {
  const t = tracked.target;
  if (t === null) return "";
  return t === "max" ? s.targetRunUntil : fill(s.target, { speed: label(t as Option) });
});

// --- Reason line and refusal -------------------------------------------------

const refusal = ref<FieldWords | null>(null);
const lastRefusalPath = ref<string | undefined>(undefined);
const reasonId = useId();
const now = computed(() => model.state?.time ?? null);
const reason = computed(() => (tracked.line === null ? "" : reasonWords(tracked.line, now.value)));
// "Held" is a term: the held line is written around it.
const heldParts = computed(() => {
  if (tracked.line?.kind !== "held") return null;
  const at = reason.value.indexOf(s.heldWord);
  if (at < 0) return null;
  return { before: reason.value.slice(0, at), after: reason.value.slice(at + s.heldWord.length) };
});
const description = computed(() =>
  refusal.value === null
    ? reason.value
    : [refusal.value.text, refusal.value.codeText ?? ""].filter((x) => x !== "").join(" "),
);

// A speed change by any client ends the refusal's line.
watch(
  () => model.speed,
  (m) => {
    if (m?.reason === "player") refusal.value = null;
  },
);

// --- Sending -------------------------------------------------------------------

const sending = ref<Option | null>(null);
const optionRefs = ref<Partial<Record<Option, HTMLButtonElement>>>({});
const focusOption = (option: Option) => optionRefs.value[option]?.focus();
function setOptionRef(option: Option, el: unknown): void {
  if (el instanceof HTMLButtonElement) optionRefs.value[option] = el;
  else delete optionRefs.value[option];
}

/** What a refusal shows: words, the held explanation, or the whole app's Wrong address. */
function refused(err: unknown, onWords: (w: FieldWords) => void, opener: Option): void {
  const error = requestError(err);
  lastRefusalPath.value = error instanceof ApiError ? error.path : undefined;
  if (!(error instanceof ApiError)) {
    onWords({ text: messages.briefing.unreachable });
    return;
  }
  const refusalKind = refusalWords(error);
  if (refusalKind.kind === "held") {
    if (held.value.length > 0) {
      openHeld(opener);
    } else {
      onWords({ text: refusalKind.text });
    }
    return;
  }
  const words = fieldWords(error, { game: model.id });
  if (words === "wrong-address") {
    showWrongAddress();
    return;
  }
  onWords(words);
}

async function send(option: Option, body: SpeedRequest): Promise<boolean> {
  sending.value = option;
  refusal.value = null;
  try {
    const status = await api.setSpeed(model.id, body);
    speed.accepted(status.speed.target);
    return true;
  } catch (err) {
    refused(err, (w) => (refusal.value = w), option);
    return false;
  } finally {
    sending.value = null;
  }
}

function activate(option: Option): void {
  if (reconnecting.value || sending.value !== null) return;
  if (isHeld(option)) {
    openHeld(option);
    return;
  }
  if (option === "max") {
    if (runUntilOpen.value) closeRunUntil();
    else openRunUntil();
    return;
  }
  if (pressed.value === option) return;
  void send(option, { speed: LADDER_BODY[option] });
}

const LADDER_BODY: Readonly<Record<LadderTarget, SpeedRequest["speed"]>> = {
  "1": 1,
  "10": 10,
  "100": 100,
  "1000": 1000,
  "10000": 10000,
};

// --- Roving focus ----------------------------------------------------------------

const focusable = computed<Option>(() => pressed.value ?? "1");

function onKey(event: KeyboardEvent, option: Option): void {
  const at = OPTIONS.indexOf(option);
  let next: number | null = null;
  if (event.key === "ArrowRight") next = Math.min(OPTIONS.length - 1, at + 1);
  else if (event.key === "ArrowLeft") next = Math.max(0, at - 1);
  else if (event.key === "Home") next = 0;
  else if (event.key === "End") next = OPTIONS.length - 1;
  if (next === null) return;
  event.preventDefault();
  const target = OPTIONS[next];
  if (target !== undefined) {
    roving.value = target;
    focusOption(target);
  }
}
const roving = ref<Option | null>(null);
const tabStop = computed(() => roving.value ?? focusable.value);
watch(focusable, () => (roving.value = null));

// --- Popovers --------------------------------------------------------------------

/** The run-until popover is open. */
const runUntilOpen = ref(false);
/** The held explanation is open, from this option. */
const heldOpener = ref<Option | null>(null);

const group = useTemplateRef<HTMLElement>("group");
const place = ref({ top: 0, left: 0 });
function placePopover(): void {
  const rect = group.value?.getBoundingClientRect();
  if (rect === undefined) return;
  const margin = tokenPx("--space-2");
  place.value = {
    top: rect.bottom + tokenPx("--space-1") + window.scrollY,
    left: Math.max(margin, rect.left) + window.scrollX,
  };
}

function onOutside(event: PointerEvent): void {
  const target = event.target as Node | null;
  if (target === null) return;
  if (popover.value?.contains(target) || group.value?.contains(target)) return;
  if (runUntilOpen.value) closeRunUntil(false);
  if (heldOpener.value !== null) closeHeld(false);
}
const popover = useTemplateRef<HTMLElement>("popover");
const popoverOpen = computed(() => runUntilOpen.value || heldOpener.value !== null);
watch(popoverOpen, (open) => {
  if (open) document.addEventListener("pointerdown", onOutside, true);
  else document.removeEventListener("pointerdown", onOutside, true);
});
onBeforeUnmount(() => document.removeEventListener("pointerdown", onOutside, true));

// Run until (flows/control-speed, Run Until).
const bound = ref<"month" | "instant">("month");
const date = ref("");
const time = ref("");
const instantError = ref<string | null>(null);
const runError = ref<FieldWords | null>(null);
const runTitleId = useId();
const dateId = useId();
const timeId = useId();
const hintId = useId();
const errorId = useId();
const runBusy = ref(false);
const gameEnd = computed(() => (model.state === null ? "" : gameMinute(model.state.end)));

async function openRunUntil(): Promise<void> {
  closeHeld(false);
  const t = model.state?.time ?? null;
  const until = tracked.target === "max" ? tracked.until : null;
  bound.value = until !== null && !isMonthEnd(until, t) ? "instant" : "month";
  const start =
    until !== null && bound.value === "instant" ? until : t === null ? null : nextHour(t);
  if (start !== null) ({ date: date.value, time: time.value } = fieldValues(start));
  instantError.value = null;
  runError.value = null;
  runUntilOpen.value = true;
  placePopover();
  await nextTick();
  popover.value?.querySelector<HTMLInputElement>("input[type=radio]:checked")?.focus();
}

function nextHour(instant: string): string {
  const at = new Date(instant);
  at.setUTCMinutes(0, 0, 0);
  at.setUTCHours(at.getUTCHours() + 1);
  return at.toISOString();
}

function closeRunUntil(refocus = true): void {
  runUntilOpen.value = false;
  if (refocus) focusOption("max");
}

async function run(): Promise<void> {
  if (runBusy.value || reconnecting.value) return;
  instantError.value = null;
  runError.value = null;
  let until = "month-end";
  if (bound.value === "instant") {
    until = `${date.value}T${time.value}:00Z`;
    const at = Date.parse(until);
    const current = model.state === null ? Number.NaN : Date.parse(model.state.time);
    if (Number.isNaN(at) || !(at > current)) {
      instantError.value = s.instantTooEarly;
      return;
    }
  }
  runBusy.value = true;
  // The schema types until as an instant or month-end: either is a string.
  const ok = await send("max", {
    speed: "max",
    until: until as NonNullable<SpeedRequest["until"]>,
  });
  runBusy.value = false;
  if (ok) {
    closeRunUntil();
    return;
  }
  // A refusal of Run shows in the popover, not under the speed group.
  const shown = refusal.value;
  refusal.value = null;
  if (heldOpener.value !== null) {
    runUntilOpen.value = false;
    return;
  }
  if (shown === null) return;
  if (bound.value === "instant" && lastRefusalPath.value === "until")
    instantError.value = shown.text;
  else runError.value = shown;
}

// The held explanation (flows/control-speed, Held).
const heldTitleId = useId();
const heldTitle = useTemplateRef<HTMLElement>("heldTitle");
const acking = ref<string | null>(null);
const ackError = ref<{ rule: string; words: FieldWords } | null>(null);

async function openHeld(option: Option): Promise<void> {
  if (reconnecting.value) return;
  runUntilOpen.value = false;
  heldOpener.value = option;
  ackError.value = null;
  placePopover();
  await nextTick();
  heldTitle.value?.focus();
}

function closeHeld(refocus = true): void {
  const opener = heldOpener.value;
  heldOpener.value = null;
  if (refocus && opener !== null) focusOption(opener);
}

const heldRows = computed(() =>
  held.value.map((rule) => {
    const known = model.alerts?.alerts.find((r) => r.rule === rule);
    const fired =
      known !== undefined && model.state !== null ? shortTime(known.since, model.state.time) : null;
    const words = known === undefined ? null : ruleWords(known, gameNames(model.state));
    return { rule, words, condition: known?.condition ?? "", fired };
  }),
);

// Once no alert holds the speed, the explanation closes and focus returns
// to the option that opened it; nothing is sent.
watch(
  () => held.value.length,
  (count) => {
    if (count === 0 && heldOpener.value !== null) closeHeld();
  },
);

const lose = useLostAck(screen.store, (rule) => {
  ackError.value = { rule, words: { text: messages.alerts.notSent } };
});

async function acknowledge(rule: string): Promise<void> {
  if (acking.value !== null || reconnecting.value) return;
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
    const words =
      error instanceof ApiError
        ? fieldWords(error, { op: "alert-action", rule })
        : { text: messages.briefing.unreachable };
    if (words === "wrong-address") showWrongAddress();
    else ackError.value = { rule, words };
  } finally {
    acking.value = null;
  }
}

function seeRules(): void {
  closeHeld(false);
  screen.showTab({ tab: "alerts", firing: true });
}

// While reconnecting, an open popover closes (flows/connection, Stream Drop).
watch(reconnecting, (now) => {
  if (now) {
    runUntilOpen.value = false;
    heldOpener.value = null;
  }
});

const reconnectingId = useId();
const heldDescId = useId();
function describedBy(option: Option): string | undefined {
  if (reconnecting.value) return reconnectingId;
  if (isHeld(option)) return heldDescId;
  return undefined;
}
</script>

<template>
  <div class="topbar-speed">
    <div
      v-if="present"
      ref="group"
      class="seg-control"
      role="group"
      :aria-label="s.label"
      :aria-describedby="reasonId"
      :aria-busy="sending !== null ? 'true' : undefined"
    >
      <button
        v-for="option in OPTIONS"
        :key="option"
        :ref="(el) => setOptionRef(option, el)"
        type="button"
        class="seg-option"
        :data-speed="option"
        :tabindex="tabStop === option ? 0 : -1"
        :aria-pressed="pressed === option ? 'true' : 'false'"
        :aria-disabled="reconnecting || isHeld(option) ? 'true' : undefined"
        :aria-describedby="describedBy(option)"
        :data-held="isHeld(option) ? 'true' : undefined"
        :data-sending="sending === option ? 'true' : undefined"
        :aria-haspopup="option === 'max' ? 'dialog' : undefined"
        :aria-expanded="option === 'max' ? (runUntilOpen ? 'true' : 'false') : undefined"
        @click="activate(option)"
        @keydown="onKey($event, option)"
      >
        {{ label(option) }}
      </button>
      <span :id="reconnectingId" class="visually-hidden">{{ messages.game.reconnecting }}</span>
      <span :id="heldDescId" class="visually-hidden">{{ s.heldDescription }}</span>
    </div>
    <ControlTip :text="description" :describe="false">
      <div>
        <div v-if="stopped" class="speed-readout">{{ s.stopped }}</div>
        <div v-else class="speed-readout" :data-behind="behind ? 'true' : undefined">
          <div>{{ targetLine }}</div>
          <div v-if="achieved !== null" class="speed-achieved">
            <TermTip term="speed">{{ s.achieved }}</TermTip>
            {{ achievedSpeed(achieved) }}<template v-if="behind">{{ s.behind }}</template>
          </div>
        </div>
        <p v-if="refusal" :id="reasonId" class="field-error" role="alert">
          {{ refusal.text }}
          <span v-if="refusal.codeText" class="data">{{ refusal.codeText }}</span>
        </p>
        <div v-else :id="reasonId" class="speed-reason topbar-detail">
          <template v-if="heldParts"
            >{{ heldParts.before }}<TermTip term="held">{{ s.heldWord }}</TermTip
            >{{ heldParts.after }}</template
          >
          <template v-else>{{ reason }}</template>
        </div>
      </div>
    </ControlTip>

    <Teleport to="body">
      <div
        v-if="runUntilOpen && present"
        ref="popover"
        class="popover"
        role="dialog"
        :aria-labelledby="runTitleId"
        :style="{ top: `${place.top}px`, left: `${place.left}px` }"
        @keydown.esc.stop="closeRunUntil()"
      >
        <form class="stack" @submit.prevent="run">
          <h3 :id="runTitleId" class="popover-title">
            <TermTip term="run until">{{ s.popoverTitle }}</TermTip>
          </h3>
          <p>{{ s.popoverText }}</p>
          <fieldset class="stack" :aria-labelledby="runTitleId">
            <label class="choice">
              <input v-model="bound" type="radio" name="run-until-bound" value="month" />
              {{ s.monthEnd }}
            </label>
            <label class="choice">
              <input v-model="bound" type="radio" name="run-until-bound" value="instant" />
              {{ s.chosenInstant }}
            </label>
          </fieldset>
          <template v-if="bound === 'instant'">
            <div class="cluster">
              <div class="field">
                <label :for="dateId">{{ s.date }}</label>
                <input
                  :id="dateId"
                  v-model="date"
                  class="input"
                  type="date"
                  :aria-invalid="instantError ? 'true' : undefined"
                  :aria-describedby="instantError ? `${hintId} ${errorId}` : hintId"
                />
              </div>
              <div class="field">
                <label :for="timeId">{{ s.time }}</label>
                <input
                  :id="timeId"
                  v-model="time"
                  class="input"
                  type="time"
                  step="60"
                  :aria-invalid="instantError ? 'true' : undefined"
                  :aria-describedby="instantError ? `${hintId} ${errorId}` : hintId"
                />
              </div>
            </div>
            <p :id="hintId" class="field-hint">{{ fill(s.instantHint, { end: gameEnd }) }}</p>
            <p v-if="instantError" :id="errorId" class="field-error">{{ instantError }}</p>
          </template>
          <p v-if="runError" class="field-error" role="alert">
            {{ runError.text }}
            <span v-if="runError.codeText" class="data">{{ runError.codeText }}</span>
          </p>
          <div class="cluster">
            <button type="submit" class="btn btn-primary" :aria-busy="runBusy ? 'true' : undefined">
              {{ s.run }}
            </button>
            <button type="button" class="btn btn-quiet" @click="closeRunUntil()">
              {{ s.cancel }}
            </button>
          </div>
        </form>
      </div>

      <div
        v-if="heldOpener !== null && present"
        ref="popover"
        class="popover"
        role="dialog"
        :aria-labelledby="heldTitleId"
        :style="{ top: `${place.top}px`, left: `${place.left}px` }"
        @keydown.esc.stop="closeHeld()"
      >
        <div class="stack">
          <h3 :id="heldTitleId" ref="heldTitle" class="popover-title" tabindex="-1">
            {{ s.heldTitleBefore }}<TermTip term="held">{{ s.heldTitleTerm }}</TermTip
            >{{ s.heldTitleAfter }}
          </h3>
          <p>{{ s.heldText }}</p>
          <div v-for="row in heldRows" :key="row.rule" class="popover-row" :data-rule="row.rule">
            <span aria-hidden="true">▲</span>
            <span class="data bold">{{ row.rule }}</span>
            <span
              ><template v-if="row.words">{{ row.words }}</template
              ><span class="data">{{
                row.words ? fill(messages.strip.raw, { condition: row.condition }) : row.condition
              }}</span></span
            >
            <span v-if="row.fired">{{ fill(s.fired, { time: row.fired }) }}</span>
            <button
              type="button"
              class="btn btn-alert btn-sm"
              :aria-busy="acking === row.rule ? 'true' : undefined"
              @click="acknowledge(row.rule)"
            >
              {{ s.acknowledge }}
            </button>
            <p v-if="ackError?.rule === row.rule" class="field-error">
              {{ ackError.words.text }}
              <span v-if="ackError.words.codeText" class="data">{{ ackError.words.codeText }}</span>
            </p>
          </div>
          <div class="cluster">
            <button type="button" class="btn btn-quiet btn-sm" @click="seeRules">
              {{ s.seeRules }}
            </button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>
