<script setup lang="ts">
// The glossary drawer (screens/glossary, Glossary Drawer): every glossary
// term with its meaning, narrowed by a filter. Non-modal, inside
// .layout-game-body. Opening it moves focus to the filter; Close or Escape
// anywhere in it emits close, and the opener ("Terms", or "View" while the
// top bar is folded) closes it and takes focus back. Closing clears the
// filter: it reopens on the full list, at the top.
import { computed, onMounted, ref, useId, useTemplateRef } from "vue";
import { glossary, headTerm } from "../glossary";
import { fill, messages } from "../messages";

const emit = defineEmits<{ close: [] }>();

const words = messages.glossary;
const headingId = useId();
const filterId = useId();
const filter = ref("");
const input = useTemplateRef<HTMLInputElement>("input");

// @spec-link [[rule_on_screen_definitions_from_lexicon]]
const sorted = [...glossary].sort((a, b) =>
  a.term.localeCompare(b.term, "en", { sensitivity: "base" }),
);

// An entry stays when the filter, case ignored, is found in its term or in
// one of its other forms; the definitions are not searched.
const listed = computed(() => {
  const wanted = filter.value.toLowerCase();
  if (wanted === "") {
    return sorted;
  }
  return sorted.filter((entry) =>
    [entry.term, ...entry.forms].some((form) => form.toLowerCase().includes(wanted)),
  );
});

const count = computed(() =>
  filter.value === ""
    ? fill(words.count, { n: sorted.length })
    : fill(words.countFiltered, { m: listed.value.length, n: sorted.length }),
);

onMounted(() => input.value?.focus());
</script>

<!-- @spec-link [[rule_on_screen_definitions_from_lexicon]] -->
<template>
  <div
    id="drawer-glossary"
    class="drawer"
    role="dialog"
    aria-modal="false"
    :aria-labelledby="headingId"
    @keydown.esc="emit('close')"
  >
    <div class="drawer-head">
      <h2 :id="headingId" class="section-title">{{ words.title }}</h2>
      <button type="button" class="btn btn-quiet btn-sm" @click="emit('close')">
        {{ words.close }}
      </button>
    </div>
    <div class="stack-lg drawer-body" tabindex="0" role="group" :aria-label="words.listLabel">
      <p class="ink-2">{{ words.lead }}</p>
      <div class="field">
        <label :for="filterId">{{ words.filterLabel }}</label>
        <input
          :id="filterId"
          ref="input"
          v-model="filter"
          class="input"
          type="text"
          autocomplete="off"
        />
      </div>
      <p class="field-hint" aria-live="polite">{{ count }}</p>
      <dl v-if="listed.length > 0" class="term-list">
        <template v-for="entry in listed" :key="entry.key">
          <dt>
            {{ headTerm(entry.term) }}
            <span v-if="entry.game" class="ink-2">{{ words.gameWord }}</span>
          </dt>
          <dd>{{ entry.definition }}</dd>
        </template>
      </dl>
      <p v-else class="empty-state">{{ fill(words.empty, { filter }) }}</p>
    </div>
  </div>
</template>
