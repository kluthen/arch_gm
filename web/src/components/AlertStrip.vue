<script setup lang="ts">
// The alert strip (screens/game, Alert Strip; flows/alerts, An Alert
// Fires): one row per firing, unacknowledged alert, newest firing first,
// up to --alert-rows-max, then "+n more firing". Each row says which rule,
// its condition, the observed value, when it fired and that it holds the
// speed at x1, with Acknowledge and Rules. A row for an alert that fires
// while the screen is open enters with its attention (motion.md, Alert
// Attention: three cycles, then steady; none under reduced motion, by
// ui_common.css) and is announced once; a row learned from a read is
// steady and silent. The strip is absent while it has no row. No sound,
// no desktop notification.
// @spec-link [[rule_firing_alert_reaches_player_at_once]]
// @spec-link [[rule_no_sound_no_desktop_notification]]
// @spec-link [[rule_alerts_and_notices_never_look_alike]]
// @spec-link [[rule_firing_alert_drops_speed_to_x1]]
// @spec-link [[rule_ui_shows_refusals_in_words]]
// @spec-link [[ui_game_screen_regions]]
// @spec-link [[specification_whole_game_ui_step]]
import { computed, nextTick, onBeforeUnmount, reactive, ref, useId, watch } from "vue";
import * as api from "../api/client";
import { ApiError, Unreachable, requestError } from "../api/client";
import { gameNames, observedWords, ruleWords } from "../condition";
import { shortTime } from "../format";
import { controlsPresent, useGameScreen } from "../gameScreen";
import { useLostAck } from "../lostAck";
import { fill, messages } from "../messages";
import { fieldWords, type FieldWords } from "../refusals";
import { showWrongAddress } from "../router";
import { tokenPx } from "../tokens";
import TermTip from "./TermTip.vue";

const s = messages.strip;
const screen = useGameScreen();
const { model, store, mode } = screen;
const id = useId();
const names = computed(() => gameNames(model.state));
const controls = computed(() => controlsPresent(mode.value));
const reconnecting = computed(() => mode.value === "reconnecting");

type Rule = NonNullable<typeof model.alerts>["alerts"][number];

/** Firing, unacknowledged alerts: newest firing first, the same tick by rule id. */
const firing = computed<Rule[]>(() =>
  (model.alerts?.alerts ?? [])
    .filter((r) => r.state === "firing" && !r.acknowledged)
    .sort((x, y) => {
      const t = Date.parse(y.since) - Date.parse(x.since);
      if (t !== 0) return t;
      return x.rule < y.rule ? -1 : x.rule > y.rule ? 1 : 0;
    }),
);

const rowsMax = (() => {
  const max = tokenPx("--alert-rows-max");
  return max > 0 ? max : Number.POSITIVE_INFINITY;
})();
const shown = computed(() => firing.value.slice(0, rowsMax));
const more = computed(() => firing.value.length - shown.value.length);

// --- Live firings: attention and announcement --------------------------------------

/** Rules whose row fired while the screen is open: they enter with their attention. */
const fresh = reactive(new Set<string>());
const announcement = ref("");

// A row counted in "+n more firing" has no attention, even once it comes
// into view (screens/game, Alert Strip: More firing).
watch(
  () =>
    firing.value
      .slice(shown.value.length)
      .filter((r) => fresh.has(r.rule))
      .map((r) => r.rule),
  (counted) => {
    for (const rule of counted) fresh.delete(rule);
  },
  { flush: "sync" },
);

const unlisten = store.listen({
  message: (m) => {
    if (m.type !== "alert") return;
    if (m.state !== "firing") {
      fresh.delete(m.rule);
      return;
    }
    fresh.add(m.rule);
    void nextTick(() => {
      const rule = model.alerts?.alerts.find((r) => r.rule === m.rule);
      const words = rule === undefined ? null : ruleWords(rule, names.value);
      announcement.value = fill(s.announce, { rule: m.rule, words: words ?? m.condition });
    });
  },
});
onBeforeUnmount(unlisten);

// --- Rows ------------------------------------------------------------------------------

const rows = computed(() => {
  const clock = model.state?.time ?? null;
  return shown.value.map((r, i) => ({
    rule: r,
    words: ruleWords(r, names.value),
    observed: fill(s.observed, { value: observedWords(r, names.value) }),
    fired: fill(s.fired, { time: clock === null ? r.since : shortTime(r.since, clock) }),
    first: i === 0,
    fresh: fresh.has(r.rule),
  }));
});

// --- Acknowledge ----------------------------------------------------------------------

const acking = ref<string | null>(null);
const ackError = ref<{ rule: string; words: FieldWords } | null>(null);
const ackButtons = new Map<string, HTMLElement>();
function setAck(rule: string, el: unknown): void {
  if (el instanceof HTMLElement) ackButtons.set(rule, el);
  else ackButtons.delete(rule);
}
/** The rule whose Acknowledge was pressed: when its row leaves, focus moves on. */
let acknowledged: string | null = null;
const lose = useLostAck(store, (rule) => {
  ackError.value = { rule, words: { text: messages.alerts.notSent } };
});

async function acknowledge(rule: string): Promise<void> {
  if (acking.value !== null || reconnecting.value) return;
  acking.value = rule;
  ackError.value = null;
  acknowledged = rule;
  try {
    await api.ackAlert(model.id, rule);
  } catch (err) {
    acknowledged = null;
    const error = requestError(err);
    if (error instanceof Unreachable) {
      lose(rule);
      return;
    }
    // Already explained: the row has left, the screen says what happened.
    if (!firing.value.some((r) => r.rule === rule)) return;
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

// After an acknowledged row leaves: the next row's Acknowledge, or, once
// the strip is gone, the speed control's x1 (screens/game, Focus and
// Keyboard: After acknowledging).
watch(
  () => shown.value.map((r) => r.rule),
  (now, before) => {
    for (const rule of before ?? []) if (!now.includes(rule)) fresh.delete(rule);
    const rule = acknowledged;
    if (rule === null || now.includes(rule)) return;
    acknowledged = null;
    const active = document.activeElement;
    const lost = active === null || active === document.body || !active.isConnected;
    if (!lost) return;
    void nextTick(() => {
      const at = (before ?? []).indexOf(rule);
      const next = (before ?? []).slice(at + 1).find((r) => now.includes(r)) ?? now[0];
      if (next !== undefined) ackButtons.get(next)?.focus();
      else document.querySelector<HTMLElement>('.topbar-speed [data-speed="1"]')?.focus();
    });
  },
  { flush: "post" },
);
</script>

<template>
  <section
    v-if="rows.length > 0"
    class="layout-game-alerts alert-strip"
    data-region="alert-strip"
    :aria-label="s.label"
  >
    <div
      v-for="row in rows"
      :key="row.rule.rule"
      class="alert-row"
      :data-rule="row.rule.rule"
      :data-new="row.fresh ? 'true' : undefined"
    >
      <span class="chip chip-alert">{{ s.tag }}</span>
      <span class="data bold">{{ row.rule.rule }}</span>
      <span class="alert-row-condition"
        ><template v-if="row.words">{{ row.words }}</template
        ><span class="alert-row-meta">{{
          row.words ? fill(s.raw, { condition: row.rule.condition }) : row.rule.condition
        }}</span></span
      >
      <span class="alert-row-meta">{{ row.observed }}</span>
      <span class="alert-row-meta">{{ row.fired }}</span>
      <span class="alert-row-meta"
        >{{ s.holdsGlyph }}<TermTip v-if="row.first" term="held">{{ s.holds }}</TermTip
        ><template v-else>{{ s.holds }}</template
        >{{ s.holdsAfter }}</span
      >
      <span class="alert-row-actions">
        <button
          v-if="controls"
          :ref="(el) => setAck(row.rule.rule, el)"
          type="button"
          class="btn btn-alert btn-sm"
          :aria-label="fill(s.acknowledgeLabel, { rule: row.rule.rule })"
          :aria-busy="acking === row.rule.rule ? 'true' : undefined"
          :aria-disabled="reconnecting ? 'true' : undefined"
          :aria-describedby="reconnecting ? `${id}-reconnecting` : undefined"
          @click="acknowledge(row.rule.rule)"
        >
          {{ s.acknowledge }}
        </button>
        <button
          type="button"
          class="btn btn-quiet btn-sm"
          :aria-label="fill(s.rulesLabel, { rule: row.rule.rule })"
          @click="screen.showTab({ tab: 'alerts', rule: row.rule.rule })"
        >
          {{ s.rules }}
        </button>
      </span>
      <p v-if="ackError?.rule === row.rule.rule" class="field-error">
        {{ ackError.words.text }}
        <span v-if="ackError.words.codeText" class="data">{{ ackError.words.codeText }}</span>
      </p>
    </div>
    <div v-if="more > 0" class="alert-more">
      <button
        type="button"
        class="btn btn-quiet btn-sm"
        @click="screen.showTab({ tab: 'alerts', firing: true })"
      >
        {{ fill(s.moreFiring, { n: more }) }}
      </button>
    </div>
    <span v-if="reconnecting" :id="`${id}-reconnecting`" class="visually-hidden">{{
      messages.game.reconnecting
    }}</span>
    <p class="visually-hidden" aria-live="polite">{{ announcement }}</p>
  </section>
</template>
