<script setup lang="ts">
// A game term with its definition one action away (screens/glossary, Term
// Tip): a button.term around the term's words as the screen writes them,
// described by its hidden definition; its tip opens on hover after
// --tip-delay, at once on keyboard focus, is pinned by a click, Enter or
// Space, and closes on Escape, blur, a click outside a pinned tip, or the
// pointer leaving term and tip for --tip-close-delay. One tip at a time.
import { computed, onBeforeUnmount, ref, useTemplateRef, watch } from "vue";
import { definitionId, entryFor, headTerm, shownTip } from "../glossary";
import { messages } from "../messages";
import { tokenMs, tokenPx } from "../tokens";

const props = defineProps<{
  /** The glossary key of the term ("alert rule"); the slot holds its words. */
  term: string;
}>();

const entry = computed(() => entryFor(props.term));
const me = Symbol(props.term);
const shown = computed(() => shownTip.value === me);
const pinned = ref(false);
// After Escape, the tip stays closed until the pointer or focus leaves and
// comes back.
const suppressed = ref(false);
const place = ref({ top: 0, left: 0 });

const trigger = useTemplateRef<HTMLButtonElement>("trigger");
const tip = useTemplateRef<HTMLElement>("tip");

let openTimer: ReturnType<typeof setTimeout> | undefined;
let closeTimer: ReturnType<typeof setTimeout> | undefined;

function clearTimers(): void {
  clearTimeout(openTimer);
  clearTimeout(closeTimer);
  openTimer = undefined;
  closeTimer = undefined;
}

function open(): void {
  clearTimers();
  shownTip.value = me;
}

function close(): void {
  clearTimers();
  pinned.value = false;
  if (shownTip.value === me) {
    shownTip.value = null;
  }
}

function closeLater(): void {
  clearTimeout(closeTimer);
  closeTimer = setTimeout(close, tokenMs("--tip-close-delay"));
}

// @spec-link [[rule_on_screen_definitions_from_lexicon]]
function onTermEnter(): void {
  clearTimeout(closeTimer);
  if (suppressed.value || shown.value) {
    return;
  }
  clearTimeout(openTimer);
  openTimer = setTimeout(open, tokenMs("--tip-delay"));
}

function onLeave(): void {
  clearTimeout(openTimer);
  suppressed.value = false;
  if (shown.value && !pinned.value) {
    closeLater();
  }
}

function onTipEnter(): void {
  clearTimeout(closeTimer);
}

/** Whether focus came from the keyboard; true where the browser cannot say. */
// @spec-link [[rule_ui_accessibility]]
function focusVisible(element: Element): boolean {
  try {
    return element.matches(":focus-visible");
  } catch {
    return true;
  }
}

// @spec-link [[rule_on_screen_definitions_from_lexicon]]
function onFocus(event: FocusEvent): void {
  if (!suppressed.value && focusVisible(event.target as Element)) {
    open();
  }
}

function onBlur(): void {
  suppressed.value = false;
  close();
}

// A click, a tap, Enter or Space (a button's click) pins, or unpins and closes.
// @spec-link [[rule_on_screen_definitions_from_lexicon]]
function onClick(): void {
  if (pinned.value) {
    close();
    return;
  }
  suppressed.value = false;
  pinned.value = true;
  open();
}

// Escape closes the tip wherever focus is, and goes no further: one Escape,
// one thing closed.
// @spec-link [[rule_ui_accessibility]]
function onDocumentKey(event: KeyboardEvent): void {
  if (event.key === "Escape" && shown.value) {
    event.stopPropagation();
    close();
    suppressed.value = true;
  }
}

function onDocumentPointer(event: PointerEvent): void {
  const target = event.target as Node | null;
  if (
    pinned.value &&
    target !== null &&
    !trigger.value?.contains(target) &&
    !tip.value?.contains(target)
  ) {
    close();
  }
}

// Below the term, its left edge on the term's, --space-1 away; above it
// when there is no room below; moved left to stay --space-2 inside the
// window. Placed before the browser draws it.
function placeTip(): void {
  const term = trigger.value;
  const box = tip.value;
  if (term === null || box === null) {
    return;
  }
  const gap = tokenPx("--space-1");
  const margin = tokenPx("--space-2");
  const rect = term.getBoundingClientRect();
  const size = box.getBoundingClientRect();
  let top = rect.bottom + gap;
  if (top + size.height > window.innerHeight && rect.top - gap - size.height >= 0) {
    top = rect.top - gap - size.height;
  }
  const left = Math.max(margin, Math.min(rect.left, window.innerWidth - margin - size.width));
  place.value = { top: top + window.scrollY, left: left + window.scrollX };
}

watch(
  shown,
  (isShown) => {
    if (isShown) {
      placeTip();
      document.addEventListener("keydown", onDocumentKey, true);
      document.addEventListener("pointerdown", onDocumentPointer, true);
    } else {
      // Another tip opened, or this one closed.
      pinned.value = false;
      document.removeEventListener("keydown", onDocumentKey, true);
      document.removeEventListener("pointerdown", onDocumentPointer, true);
    }
  },
  { flush: "post" },
);

onBeforeUnmount(() => {
  close();
  document.removeEventListener("keydown", onDocumentKey, true);
  document.removeEventListener("pointerdown", onDocumentPointer, true);
});
</script>

<!-- @spec-link [[rule_ui_accessibility]] -->
<template>
  <template v-if="entry">
    <button
      ref="trigger"
      type="button"
      class="term"
      :data-term="entry.key"
      :aria-describedby="definitionId(entry.key)"
      :aria-expanded="shown ? 'true' : 'false'"
      @pointerenter="onTermEnter"
      @pointerleave="onLeave"
      @focus="onFocus"
      @blur="onBlur"
      @click="onClick"
    >
      <slot />
    </button>
    <Teleport to="body">
      <div
        v-if="shown"
        ref="tip"
        class="tip"
        aria-hidden="true"
        :style="{ top: `${place.top}px`, left: `${place.left}px` }"
        @pointerenter="onTipEnter"
        @pointerleave="onLeave"
        @mousedown.prevent
      >
        <span class="tip-term">{{ headTerm(entry.term) }}</span>
        <span>{{ entry.definition }}</span>
        <span v-if="entry.game" class="tip-note">{{ messages.glossary.tipNote }}</span>
      </div>
    </Teleport>
  </template>
  <slot v-else />
</template>
