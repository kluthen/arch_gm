<script setup lang="ts">
// The Box tab's resize control (flows/act-on-a-box): the listing's sizes in
// a select, the server's disk in use and its too-small marks, and the
// confirmation (BoxResizeDialog, rendered at the end of the Box tab) that
// shows both sizes and the price before anything is sent. A resize is sent
// only from the confirmation.
// @spec-link [[specification_ui_v04_screen_slots]]
import { computed } from "vue";
import { sizeWords, type ActionControl, type SizeOption } from "../../../actions";
import { percent } from "../../../format";
import { fill, messages } from "../../../messages";
import { useBoxContext } from "./context";

defineProps<{ control: Extract<ActionControl, { kind: "resize" }> }>();

const b = messages.box;
const {
  currency,
  reconnecting,
  ids,
  busy,
  refusalFor,
  describedBy,
  setButton,
  dialogOpen,
  chosen,
  resize,
  chosenSize,
  diskInUse,
} = useBoxContext();

/** Every size offered is marked: nothing can be chosen. */
const noSizeHolds = computed(() => {
  const sizes = resize.value?.sizes ?? [];
  return sizes.length > 0 && sizes.every((s) => s.too_small === true);
});
// @spec-link [[rule_ui_holds_no_rule]]
// @spec-link [[rule_resize_offer_shows_disk_usage]]
const diskInUseWords = computed(() => {
  const d = diskInUse.value;
  if (d === null) return null;
  if (d.percent === null || d.used_gb === null) return b.diskInUseNoData;
  return fill(b.diskInUse, {
    used: fill(b.gigabytes, { n: d.used_gb }),
    disk: fill(b.gigabytes, { n: d.disk_gb }),
    percent: percent(d.percent),
  });
});
// @spec-link [[rule_resize_offer_shows_disk_usage]]
const sizeOptionWords = (size: SizeOption) =>
  sizeWords(
    size,
    currency.value,
    diskInUse.value === null ? undefined : { usedGb: diskInUse.value.used_gb },
  );

/** The select is described by the disk-in-use hint, and the reconnect hint while it waits. */
const selectDescribedBy = computed(() => {
  const parts = [
    ...(diskInUseWords.value === null ? [] : [ids.diskInUse]),
    ...(reconnecting.value ? [ids.hint] : []),
  ];
  return parts.length === 0 ? undefined : parts.join(" ");
});

// @spec-link [[rule_resize_price_shown_first]]
function review(): void {
  if (reconnecting.value || busy.value !== null || chosenSize.value === null) return;
  dialogOpen.value = true;
}
</script>

<!-- @spec-link [[rule_ui_shows_refusals_in_words]] -->
<template>
  <div class="stack field" data-action :data-kind="control.entry.kind">
    <span class="field-label">{{ control.entry.label }}</span>
    <template v-if="control.sizes.length > 0">
      <p v-if="diskInUseWords" :id="ids.diskInUse" class="field-hint" data-part="disk-in-use">
        {{ diskInUseWords }}
      </p>
      <select
        v-model="chosen"
        class="select"
        :aria-label="b.newSize"
        :disabled="noSizeHolds"
        :aria-disabled="reconnecting ? 'true' : undefined"
        :aria-describedby="selectDescribedBy"
      >
        <option
          v-for="size in control.sizes"
          :key="size.id"
          :value="size.id"
          :disabled="size.too_small === true"
        >
          {{ sizeOptionWords(size) }}
        </option>
      </select>
      <p v-if="noSizeHolds" class="field-hint" data-part="no-size-holds">
        {{ b.noSizeHolds }}
      </p>
      <div v-else class="cluster">
        <button
          :ref="(el) => setButton(control.entry.kind, el)"
          type="button"
          class="btn"
          :aria-busy="busy === control.entry.kind ? 'true' : undefined"
          :aria-disabled="reconnecting ? 'true' : undefined"
          :aria-describedby="describedBy(control.entry)"
          @click="review"
        >
          {{ b.reviewResize }}
        </button>
      </div>
    </template>
    <p v-else class="field-hint">{{ b.noOtherSize }}</p>
    <p v-if="refusalFor(control.entry)" :id="ids.refusal(control.entry.kind)" class="field-error">
      {{ refusalFor(control.entry)?.words.text }}
      <span v-if="refusalFor(control.entry)?.words.codeText" class="data">{{
        refusalFor(control.entry)?.words.codeText
      }}</span>
    </p>
  </div>
</template>
