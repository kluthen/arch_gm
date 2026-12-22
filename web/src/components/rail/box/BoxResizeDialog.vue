<script setup lang="ts">
// The Box tab's resize confirmation (flows/act-on-a-box): both sizes and the
// price before anything is sent. It is rendered at the end of the Box tab,
// not in the Actions part, so it stays open while the listing reloads or
// fails. A resize is sent only from here.
// @spec-link [[rule_resize_offer_shows_disk_usage]]
import ResizeDialog from "../../ResizeDialog.vue";
import { useBoxContext } from "./context";

const {
  box,
  boxPrice,
  currency,
  controls,
  reconnecting,
  ids,
  dialogOpen,
  resize,
  chosenSize,
  diskInUse,
  resizing,
  closeDialog,
  confirmResize,
} = useBoxContext();
</script>

<!-- @spec-link [[rule_resize_price_shown_first]] -->
<!-- @spec-link [[rule_ui_holds_no_rule]] -->
<template>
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
