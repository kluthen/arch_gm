<script setup lang="ts">
// The game clock (screens/game, Top Bar: Clock): the game instant in UTC
// with its weekday, each segment's local time from its UTC offset (two at
// most, one in Projection mode below wide, then "+n"), and the game's
// start and end dates over its progress line. Every figure is replaced as
// frames come, with no tween; it is not a live region.
// @spec-link [[req_ui_game_screen]]
// @spec-link [[rule_ui_legible_when_projected]]
import { computed } from "vue";
import { display } from "../display";
import { gameDate, gameInstant, localTime, utcOffset } from "../format";
import { useGameScreen } from "../gameScreen";
import { fill, messages } from "../messages";
import { useWide } from "../viewport";
import ControlTip from "./ControlTip.vue";
import ProgressLine from "./Progress.vue";

defineOptions({ name: "GameClock" });

const c = messages.clock;
const { model } = useGameScreen();
const wide = useWide();

const state = computed(() => model.state);
const shownCount = computed(() => (display.value === "projection" && !wide.value ? 1 : 2));

const locals = computed(() => {
  const s = state.value;
  if (s === null) return [];
  return s.segments.map((segment) =>
    fill(c.local, {
      segment: segment.label,
      time: localTime(s.time, segment.utc_offset),
      offset: utcOffset(segment.utc_offset),
    }),
  );
});
const shown = computed(() => locals.value.slice(0, shownCount.value));
const hidden = computed(() => locals.value.slice(shownCount.value));
const hiddenLabel = computed(() =>
  fill(c.moreLabel, {
    more: fill(c.more, { n: hidden.value.length }),
    times: hidden.value.join(", "),
  }),
);

const progress = computed(() => {
  const s = state.value;
  if (s === null) return null;
  return {
    from: Date.parse(s.start),
    to: Date.parse(s.end),
    at: Date.parse(s.time),
    text: fill(c.progressValue, {
      now: gameInstant(s.time),
      start: gameDate(s.start),
      end: gameDate(s.end),
    }),
  };
});
</script>

<template>
  <div class="clock" role="group" :aria-label="c.label">
    <template v-if="state">
      <span class="clock-main">{{ gameInstant(state.time) }}</span>
      <span v-if="locals.length > 0" class="clock-sub"
        >{{ shown.join(" · ")
        }}<template v-if="hidden.length > 0">
          ·
          <ControlTip :text="hiddenLabel" :lines="hidden">
            <template #default="{ describedBy }">
              <button
                type="button"
                class="btn btn-quiet clock-more data"
                :aria-label="hiddenLabel"
                :aria-describedby="describedBy"
              >
                {{ fill(c.more, { n: hidden.length }) }}
              </button>
            </template>
          </ControlTip>
        </template></span
      >
      <span class="clock-sub"
        >{{ gameDate(state.start) }} <span aria-hidden="true">{{ messages.dates.arrow }}</span><span
          class="visually-hidden"
          >{{ messages.dates.to }}</span
        >
        {{ gameDate(state.end) }}</span
      >
      <ProgressLine
        v-if="progress"
        neutral
        :from="progress.from"
        :to="progress.to"
        :at="progress.at"
        :label="c.progress"
        :value-text="progress.text"
      />
    </template>
    <template v-else>
      <div class="skeleton"></div>
      <div class="skeleton"></div>
      <div class="skeleton"></div>
    </template>
  </div>
</template>
