<script setup lang="ts">
// The Box tab's panel (screens/box-details; flows/act-on-a-box): the
// selected box's kind, label and id, the player's action in progress on
// it, its gauges, exactly the listing's actions for it (and the inert
// "more actions locked" entry when the listing says more exist), the
// alert rules on it, its size and price, its share of the monthly cost,
// and its history. Every figure is the server's; the actions are the
// listing's, never decided here. A restart is sent in one click; a resize
// only from its confirmation. A refusal shows its words under the control
// that sent it, or under the actions' head once the listing drops that
// control, and is never resent. Actions and sizes an accepted offer
// unlocks appear in place with the re-read listing, unmarked, and the
// locked entry follows it. A box on a site adds its Hardware part: its
// site, its array's state and the rebuild the box's action shows, its
// part rows with their listing entries, the free bay's install and
// "Rebuild array"; a remote restart or rebuild that cannot reach the box
// is worded by the notices, never here, so a box that cannot be reached
// and a box that is down look alike. An owned box has no hosting charge.
// @spec-link [[req_ui_game_screen]]
// @spec-link [[rule_availability_widened_by_offers]]
// @spec-link [[ui_game_screen_regions]]
// @spec-link [[rule_ui_offers_exactly_the_listing]]
// @spec-link [[rule_unavailable_actions_absent]]
// @spec-link [[rule_resize_price_shown_first]]
// @spec-link [[rule_ui_shows_refusals_in_words]]
// @spec-link [[rule_ui_reads_player_view_only]]
// @spec-link [[rule_no_data_never_looks_like_zero]]
// @spec-link [[req_ui_sites_and_hardware]]
// @spec-link [[rule_restart_on_a_site_box]]
// @spec-link [[rule_rebuild_array_action]]
// @spec-link [[rule_site_box_never_resized]]
// @spec-link [[rule_hardware_work_shown_on_box]]
// @spec-link [[rule_array_levels_and_states]]
// @spec-link [[rule_swap_part_action]]
// @spec-link [[rule_install_part_action]]
// @spec-link [[specification_ui_v04_store_slices]]
// @spec-link [[specification_ui_v04_screen_slots]]
// v0.5: a database's and a NAS's DISK gauge, with its capacity and a chart,
// cloud object storage's "not monitored" line, the Data part's names, object
// storage's billing, and the resize offer's disk in use with its too-small
// marks (the server's refusal behind them).
// @spec-link [[rule_disk_gauge_host_metric]]
// @spec-link [[rule_resize_offer_shows_disk_usage]]
// @spec-link [[rule_object_storage_kind]]
// @spec-link [[specification_ui_v05_store_slices]]
// The backups part (BackupsPart.vue) takes the place the Box tab keeps for it,
// after the actions.
// @spec-link [[specification_v05_durability_view]]
// The split into parts: box/BoxProgress, BoxGauges, BoxHardware, BoxActions
// (with BoxResize), BoxHistory (size, data, share, history); what they
// share is box/context.ts.
import { computed, nextTick } from "vue";
import { isAcknowledged, isUnacknowledged } from "../../acknowledge";
import type { TabRequest } from "../../gameScreen";
import { fill, messages } from "../../messages";
import { kindWord } from "../map/Box.vue";
import TermTip from "../TermTip.vue";
import BackupsPart from "./BackupsPart.vue";
import BoxActions from "./box/BoxActions.vue";
import BoxGauges from "./box/BoxGauges.vue";
import BoxHardware from "./box/BoxHardware.vue";
import BoxHistory from "./box/BoxHistory.vue";
import BoxProgress from "./box/BoxProgress.vue";
import BoxResizeDialog from "./box/BoxResizeDialog.vue";
import { provideBoxContext } from "./box/context";

defineProps<{ request: TabRequest & { tab: "box" } }>();

const b = messages.box;
const {
  screen,
  id,
  box,
  boxId,
  isStorage,
  cloudStorage,
  controls,
  reconnecting,
  rules,
  ids,
  dialogOpen,
} = provideBoxContext();
const { store } = screen;

const kindWords = (kind: string) => b.kinds[kind] ?? kind;

function clearSelection(): void {
  store.selectBox(null);
  screen.showTab({ tab: "box", box: null });
}

function deselect(): void {
  const was = boxId.value;
  clearSelection();
  if (was === null) return;
  // Focus moves to the box on the map that was selected.
  void nextTick(() => {
    const target = document.querySelector<HTMLElement | SVGElement>(
      `[data-region="map"] [data-box="${CSS.escape(was)}"] .map-box-hit`,
    );
    target?.focus();
  });
}

// Escape in the panel deselects, unless something open in it took it first
// (a select, a term tip, the dialog, a repair form); focus moves to the box
// on the map as with Deselect, the panel being replaced.
function onEscape(event: KeyboardEvent): void {
  if (event.defaultPrevented || event.target instanceof HTMLSelectElement) return;
  if (dialogOpen.value) return;
  deselect();
}

// @spec-link [[rule_ui_holds_no_rule]]
const rulesLine = computed(() => {
  const all = rules.value;
  if (all.length === 0) return null;
  let words = fill(b.rules, { n: all.length });
  const firing = all.filter(isUnacknowledged).length;
  const acked = all.filter(isAcknowledged).length;
  if (firing > 0) words += fill(b.rulesFiring, { n: firing });
  if (acked > 0) words += fill(b.rulesAcknowledged, { n: acked });
  return words;
});
</script>

<template>
  <p v-if="box === null" class="empty-state" data-box-tab="none">
    {{ b.noneBefore }}<TermTip term="box">{{ b.noneTerm }}</TermTip
    >{{ b.noneAfter }}
  </p>
  <section
    v-else
    :key="box.id"
    :aria-labelledby="`${id}-title`"
    :aria-describedby="box.encrypted === true ? `${id}-encrypted` : undefined"
    :data-box="box.id"
    data-box-tab="details"
    @keydown.esc="onEscape"
  >
    <div class="panel spread">
      <div class="cluster">
        <span class="kind-tag"
          ><TermTip v-if="isStorage" :term="cloudStorage ? 'object storage' : 'NAS'">{{
            kindWord(box.kind, !cloudStorage)
          }}</TermTip
          ><template v-else>{{ kindWords(box.kind) }}</template></span
        >
        <h2 :id="`${id}-title`" class="panel-figure" tabindex="-1" data-part="panel-title">
          {{ box.label }}
        </h2>
        <span class="data ink-2">{{ box.id }}</span>
      </div>
      <button
        type="button"
        class="btn btn-quiet btn-sm"
        :aria-label="fill(b.deselectLabel, { box: box.label })"
        @click="deselect"
      >
        {{ b.deselect }}
      </button>
      <div
        v-if="box.encrypted === true"
        :id="`${id}-encrypted`"
        class="encrypted-line"
        data-part="encrypted-line"
      >
        <span class="chip chip-crit">{{ b.encryptedChip }}</span>
        <p>
          <TermTip term="ransomware">{{ b.ransomware }}</TermTip>{{ b.encryptedRest }}
        </p>
      </div>
    </div>

    <BoxProgress />

    <BoxGauges />

    <BoxHardware />

    <BoxActions v-if="controls" />

    <BackupsPart
      v-if="box"
      :box="box.id"
      :controls="controls"
      :reconnecting="reconnecting"
      :hint-id="ids.hint"
    />

    <div class="panel spread" data-part="rules">
      <button
        v-if="rulesLine"
        type="button"
        class="link"
        @click="screen.showTab({ tab: 'alerts' })"
      >
        {{ rulesLine }}
      </button>
      <p v-else class="ink-2">
        {{ b.rulesNoneBefore }}<TermTip term="alert rule">{{ b.rulesNoneTerm }}</TermTip
        >{{ b.rulesNoneAfter }}
      </p>
      <button
        v-if="controls && box"
        type="button"
        class="btn btn-quiet btn-sm"
        data-part="new-rule"
        :aria-disabled="reconnecting ? 'true' : undefined"
        :aria-describedby="reconnecting ? ids.hint : undefined"
        @click="!reconnecting && screen.showTab({ tab: 'alerts', newRuleOn: box.id })"
      >
        {{ b.newRuleOnBox }}
      </button>
    </div>

    <BoxHistory />

    <BoxResizeDialog />
  </section>
</template>
