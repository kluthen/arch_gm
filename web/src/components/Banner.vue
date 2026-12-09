<script setup lang="ts">
// A banner (ui_common.css 4.12; screens/game, Banners): its glyph, a bold
// lead word, its text, then one or two actions at the right, and a refusal
// of one of its actions as a .field-error line after its text. It appears
// and goes without motion and never takes focus; the region holding the
// banners is the polite live region.
defineOptions({ name: "AppBanner" });

defineProps<{
  /** info: watching, waiting, game left; ended; warn: reconnecting; crit: unreachable. */
  tone: "info" | "ended" | "warn" | "crit";
  /** The glyph before the lead ("○", "●", "◆"); the glyph slot replaces it. */
  glyph?: string;
  /** The lead ("Watching."); the lead slot replaces it (a lead holding a term). */
  lead?: string;
  /** A refused action's words, and an unknown refusal's code. */
  refusal?: { readonly text: string; readonly codeText?: string } | null;
}>();
</script>

<template>
  <div class="banner" :class="`banner-${tone}`">
    <span aria-hidden="true"
      ><slot name="glyph">{{ glyph }}</slot></span
    >
    <div>
      <span class="banner-lead"
        ><slot name="lead">{{ lead }}</slot></span
      >
      {{ " " }}<slot />
      <p v-if="refusal" class="field-error">
        {{ refusal.text }}
        <span v-if="refusal.codeText" class="data">{{ refusal.codeText }}</span>
      </p>
    </div>
    <div v-if="$slots.actions" class="banner-actions">
      <slot name="actions" />
    </div>
  </div>
</template>
