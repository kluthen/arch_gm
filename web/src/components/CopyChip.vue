<script setup lang="ts">
// A copy's state chip (screens/box-details, Copies and Runs: State cell;
// screens/restore, Copy state): "● PROVED" with the test's measured restore
// time, "○ UNTESTED", "◆ FAILED TEST". The outcome of the last test and
// nothing more: an untested copy is never "OK", and no chip says whether a
// copy is usable.
import { computed } from "vue";
import { copyChip } from "../durability/restores";

// @spec-link [[rule_ui_holds_no_rule]]
const props = defineProps<{
  /** The outcome of the copy's last test. */
  test: "untested" | "proved" | "failed";
  /** A proved copy's measured restore time, as the server gave it, in words. */
  proved?: string | null;
  /** The chip's id, for a row that describes itself by it. */
  id?: string;
}>();

// @spec-link [[rule_restore_test]]
const chip = computed(() => copyChip(props.test, props.proved ?? null));
</script>

<template>
  <span :id="id" class="copy-state" :data-test="test"
    ><span :class="['chip', chip.cls]">{{ chip.text }}</span
    ><template v-if="chip.sub !== null"
      >{{ " " }}<span class="stat-sub">{{ chip.sub }}</span></template
    ></span
  >
</template>
