<script setup lang="ts">
// A control's short description in a .tip (ui_common.css 4.11: .tip also
// serves short descriptions of a control): Leave game's, the full speed
// reason, the "+n" local times. It opens on hover or focus of what it
// wraps and closes on Escape, blur or the pointer leaving; one tip at a
// time, shared with the term tips. The description itself is the
// control's accessible description, by the id the slot receives.
import { onBeforeUnmount, ref, useId, useTemplateRef, watch } from "vue";
import { shownTip } from "../glossary";
import { tokenPx } from "../tokens";

// A boolean prop left out reads false in Vue: describe defaults to true.
const props = withDefaults(
  defineProps<{
    /** The description; no tip opens while it is empty. */
    text: string;
    /** The tip's lines, when it shows the description one item per line. */
    lines?: readonly string[];
    /**
     * False when the description is already on screen under its own id (the
     * speed reason) or already in the control's name (the "+n" local times).
     */
    describe?: boolean;
  }>(),
  { describe: true },
);

defineSlots<{ default(props: { describedBy: string }): unknown }>();

// @spec-link [[rule_ui_accessibility]]
const id = useId();
const me = Symbol("control tip");
const shown = ref(false);
const place = ref({ top: 0, left: 0 });
const anchor = useTemplateRef<HTMLElement>("anchor");
const tip = useTemplateRef<HTMLElement>("tip");

function open(): void {
  if (props.text === "") return;
  shownTip.value = me;
  shown.value = true;
}

function close(): void {
  shown.value = false;
  if (shownTip.value === me) shownTip.value = null;
}

// @spec-link [[rule_ui_accessibility]]
function onKey(event: KeyboardEvent): void {
  if (event.key === "Escape" && shown.value) {
    close();
    event.stopPropagation();
  }
}

watch(shownTip, (now) => {
  if (now !== me) shown.value = false;
});

// Below what it wraps, moved left to stay inside the window.
watch(
  shown,
  (isShown) => {
    const box = tip.value;
    const at = anchor.value;
    if (!isShown || box === null || at === null) return;
    const gap = tokenPx("--space-1");
    const margin = tokenPx("--space-2");
    const rect = at.getBoundingClientRect();
    const size = box.getBoundingClientRect();
    const left = Math.max(margin, Math.min(rect.left, window.innerWidth - margin - size.width));
    place.value = { top: rect.bottom + gap + window.scrollY, left: left + window.scrollX };
  },
  { flush: "post" },
);

onBeforeUnmount(close);
</script>

<template>
  <span
    ref="anchor"
    @pointerenter="open"
    @pointerleave="close"
    @focusin="open"
    @focusout="close"
    @keydown="onKey"
  >
    <slot v-bind="{ describedBy: id }" />
    <span v-if="describe" :id="id" class="visually-hidden">{{ text }}</span>
    <Teleport to="body">
      <div
        v-if="shown"
        ref="tip"
        class="tip"
        aria-hidden="true"
        :style="{ top: `${place.top}px`, left: `${place.left}px` }"
      >
        <template v-if="lines">
          <span v-for="(line, i) in lines" :key="i" class="block">{{ line }}</span>
        </template>
        <template v-else>{{ text }}</template>
      </div>
    </Teleport>
  </span>
</template>
