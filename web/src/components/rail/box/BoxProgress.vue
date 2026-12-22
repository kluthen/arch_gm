<script setup lang="ts">
// The Box tab's progress lines (screens/box-details): the player's action in
// progress on the box, and the restores writing into it. Every figure is the
// server's; a rebuild's bar is the Hardware part's.
// @spec-link [[specification_ui_v04_screen_slots]]
import { computed } from "vue";
import { actionWord, progressWords } from "../../../actions";
import { shortTime } from "../../../format";
import { fill, messages } from "../../../messages";
import ProgressLine from "../../Progress.vue";
import { elRef, useBoxContext } from "./context";

const b = messages.box;
const { state, box, action, restoreLines, progressText: progressTextRef } = useBoxContext();

// @spec-link [[rule_ui_holds_no_rule]]
// @spec-link [[rule_hardware_work_shown_on_box]]
const progress = computed(() => {
  const a = action.value;
  const s = state.value;
  const x = box.value;
  // A rebuild leaves the box serving: its bar is the Hardware part's.
  if (a === null || s === null || x === null || a.kind === "rebuild") return null;
  return {
    text: progressWords(a, s.time),
    label: fill(b.progressLabel, { action: actionWord(a), box: x.label }),
    valueText: fill(a.kind === "reinstall" ? b.reinstallEnds : b.upAt, {
      time: shortTime(a.up_at, s.time),
    }),
    from: a.started_tick,
    to: a.done_tick,
    at: s.tick,
  };
});
const setProgressText = elRef(progressTextRef);
</script>

<template>
  <div v-if="progress" class="panel stack" data-part="progress">
    <p :ref="setProgressText" class="data" tabindex="-1" data-part="progress-text">
      {{ progress.text }}
    </p>
    <ProgressLine
      :from="progress.from"
      :to="progress.to"
      :at="progress.at"
      :label="progress.label"
      :value-text="progress.valueText"
    />
  </div>

  <div
    v-for="line in restoreLines"
    :key="line.key"
    class="panel stack"
    data-part="restore-progress"
    :data-kind="line.kind"
  >
    <p class="data" tabindex="-1" data-part="progress-text">{{ line.text }}</p>
    <ProgressLine
      :from="0"
      :to="1"
      :at="line.percent / 100"
      :label="line.label"
      :value-text="line.valueText"
      :paused="line.paused"
    />
  </div>
</template>
