<script setup lang="ts">
// The share bar (ui_common.css 4.10; screens/costs, Share bar;
// screens/box-details, Share): one segment per part, each sized by its own
// costs-block amount as a flex-grow factor, the server's decimal string
// as it is (the lengths are presentation, not a figure: nothing is added
// up), the selected box's segment in the select colour. Hidden from
// assistive technology: the share's words beside it say the same.
// @spec-link [[rule_ui_holds_no_rule]]
defineOptions({ name: "ShareBar" });

defineProps<{
  /** The parts in the screen's order: a box's monthly price, the expenses total. */
  parts: readonly { readonly key: string; readonly amount: string; readonly selected?: boolean }[];
}>();

// A negative amount is no length: its segment takes no room.
const grow = (amount: string) => ({ flexGrow: amount.startsWith("-") ? "0" : amount });
</script>

<template>
  <div class="share-bar" aria-hidden="true">
    <i
      v-for="part in parts"
      :key="part.key"
      :data-key="part.key"
      :data-selected="part.selected ? 'true' : undefined"
      :style="grow(part.amount)"
    ></i>
  </div>
</template>
