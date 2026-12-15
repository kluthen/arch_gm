<script setup lang="ts">
// The Box tab's resize control (flows/act-on-a-box): the listing's sizes in
// a select, the server's disk in use and its too-small marks, and the
// confirmation that shows both sizes and the price before anything is sent.
// A resize is sent only from the confirmation.
// @spec-link [[rule_ui_holds_no_rule]]
// @spec-link [[rule_resize_price_shown_first]]
// @spec-link [[rule_resize_offer_shows_disk_usage]]
// @spec-link [[rule_ui_shows_refusals_in_words]]
// @spec-link [[specification_ui_v04_screen_slots]]
import { computed, nextTick, ref, watch } from "vue";
import { sendAction, sizeWords, type ActionControl, type SizeOption } from "../../../actions";
import { percent } from "../../../format";
import { useGameScreen } from "../../../gameScreen";
import { fill, messages } from "../../../messages";
import { diskTooSmallContext } from "../../../refusals";
import ResizeDialog from "../../ResizeDialog.vue";
import { useBoxContext } from "./context";

defineProps<{ control: Extract<ActionControl, { kind: "resize" }> }>();

const b = messages.box;
const { model } = useGameScreen();
const {
  box,
  boxId,
  boxPrice,
  currency,
  controls,
  reconnecting,
  ids,
  busy,
  refusal,
  refusalFor,
  describedBy,
  setButton,
  focusButton,
  answered,
  actionControls,
  dialogOpen,
} = useBoxContext();

/** The size chosen in the select; the first of the listing's by default. */
const chosen = ref<string | null>(null);
const resize = computed(() => {
  const c = actionControls.value.find((x) => x.kind === "resize");
  return c?.kind === "resize" ? c : null;
});
// The default is the first size not marked too small; a size the server marks
// after it was chosen is no longer the choice.
watch(
  () =>
    [
      boxId.value,
      resize.value?.sizes.map((s) => `${s.id}${s.too_small === true ? "!" : ""}`).join(","),
    ] as const,
  () => {
    const sizes = resize.value?.sizes ?? [];
    if (!sizes.some((s) => s.id === chosen.value && s.too_small !== true)) {
      chosen.value = (sizes.find((s) => s.too_small !== true) ?? sizes[0])?.id ?? null;
    }
  },
  { immediate: true },
);
const chosenSize = computed(() => {
  const size = resize.value?.sizes.find((s) => s.id === chosen.value) ?? null;
  return size?.too_small === true ? null : size;
});
/** Every size offered is marked: nothing can be chosen. */
const noSizeHolds = computed(() => {
  const sizes = resize.value?.sizes ?? [];
  return sizes.length > 0 && sizes.every((s) => s.too_small === true);
});
/** The offer's disk in use, the server's figures (on a box with a DISK gauge). */
const diskInUse = computed(() => resize.value?.entry.disk_in_use ?? null);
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

const resizing = ref(false);

function review(): void {
  if (reconnecting.value || busy.value !== null || chosenSize.value === null) return;
  dialogOpen.value = true;
}

function closeDialog(): void {
  dialogOpen.value = false;
  void nextTick(focusButton("resize"));
}

async function confirmResize(): Promise<void> {
  const c = resize.value;
  const size = chosenSize.value;
  if (c === null || size === null || box.value === null || busy.value !== null) return;
  refusal.value = null;
  resizing.value = true;
  busy.value = c.entry.kind;
  const sent = await sendAction(
    model.id,
    c.entry,
    box.value.label,
    { size: size.id },
    diskTooSmallContext(box.value.label, size.id, c.sizes),
  );
  busy.value = null;
  resizing.value = false;
  // The dialog closes on the answer (Cancel, before it, withdrew nothing).
  dialogOpen.value = false;
  answered(c.entry, sent);
}
</script>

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

  <ResizeDialog
    v-if="dialogOpen && controls && resize && chosenSize && boxPrice !== null && box"
    :title="resize.entry.label"
    :current="{ size: box.size, price: boxPrice }"
    :chosen="chosenSize"
    :currency="currency"
    :disk-in-use="diskInUse"
    :busy="resizing"
    :reconnecting="reconnecting"
    :hint-id="ids.hint"
    @cancel="closeDialog"
    @confirm="confirmResize"
  />
</template>
