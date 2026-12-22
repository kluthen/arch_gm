<script setup lang="ts">
// The Box tab's Hardware part, on a box on a site (req_ui_sites_and_hardware):
// its site, its array's state and the rebuild the box's action shows, its
// part rows with their listing entries, the free bay's install and
// "Rebuild array". A remote restart or rebuild that cannot reach the box is
// worded by the notices, never here.
// @spec-link [[req_ui_sites_and_hardware]]
// @spec-link [[rule_restart_on_a_site_box]]
// @spec-link [[rule_array_levels_and_states]]
// @spec-link [[rule_swap_part_action]]
import { computed, nextTick, ref, watch } from "vue";
import { shortTime, wait as waitFor } from "../../../format";
import { useGameScreen } from "../../../gameScreen";
import { partEntries, siteLabel, siteOf } from "../../../hardware";
import { fill, messages } from "../../../messages";
import ProgressLine from "../../Progress.vue";
import TermTip from "../../TermTip.vue";
import PartRow from "../PartRow.vue";
import { useBoxContext } from "./context";

const b = messages.box;
const screen = useGameScreen();
const { model, store, mode } = screen;
const {
  state,
  box,
  boxId,
  siteId,
  action,
  boxParts,
  array,
  openForm,
  hardwareStatus,
  rebuildEntry,
  installEntry,
  controls,
  reconnecting,
  ids,
  busy,
  refusalShown,
  refusalFor,
  describedBy,
  setButton,
  send,
  actionButtons,
} = useBoxContext();

/** The glossary key of a site kind's words; a kind it does not hold is shown as sent. */
const SITE_KIND_TERMS: Readonly<Record<string, string>> = {
  office: "office",
  shared: "shared premises",
};
const site = computed(() => {
  const at = siteId.value;
  if (at === undefined) return undefined;
  const s = siteOf(state.value, at);
  const kind = s?.kind ?? null;
  return {
    id: at,
    label: siteLabel(state.value, at),
    kind: kind === null ? null : { words: b.siteKinds[kind] ?? kind, term: SITE_KIND_TERMS[kind] },
  };
});

function openSite(): void {
  const s = site.value;
  if (s === undefined) return;
  store.selectSite(s.id);
  screen.showTab({ tab: "box", site: s.id });
  // The Site tab fills the link's place: focus stays in the tab's panel.
  void nextTick(() => document.querySelector<HTMLElement>(".layout-rail-scroll")?.focus());
}

/**
 * The rebuild's bar and end: the box's rebuild action, shown whatever the
 * chip says; else the array's own rebuild where the inventory gives it.
 * Gone under a known loss.
 */
// @spec-link [[rule_ui_holds_no_rule]]
// @spec-link [[rule_hardware_work_shown_on_box]]
const rebuild = computed(() => {
  const s = state.value;
  const arr = array.value;
  const x = box.value;
  if (s === null || arr === null || x === null || arr.state === "lost") return null;
  const a = action.value;
  const label = fill(b.rebuildLabel, { box: x.label });
  if (a !== null && a.kind === "rebuild") {
    const w = waitFor(a.up_at, s.time);
    return {
      from: a.started_tick,
      to: a.done_tick,
      at: s.tick,
      label,
      text: fill(b.rebuildEnds, { time: w.at }),
      left: w.left,
      valueText: fill(b.rebuildEndsValue, { time: shortTime(a.up_at, s.time) }),
    };
  }
  if (arr.state === "rebuilding" && arr.rebuild !== null) {
    const w = waitFor(arr.rebuild.ends, s.time);
    return {
      from: 0,
      to: 100,
      at: arr.rebuild.progress,
      label,
      text: fill(b.rebuildEnds, { time: w.at }),
      left: w.left,
      valueText: fill(b.rebuildEndsValue, { time: shortTime(arr.rebuild.ends, s.time) }),
    };
  }
  return null;
});

const formOf = (row: string) => (openForm.value?.row === row ? openForm.value.kind : null);
function setForm(row: string, kind: string | null): void {
  if (kind !== null) openForm.value = { row, kind };
  else if (openForm.value?.row === row) openForm.value = null;
}

/** The first row of each part kind marks its kind word as a term. */
const firstOfKind = computed(() => {
  const seen = new Set<string>();
  return new Set(
    boxParts.value.flatMap((p) => {
      if (seen.has(p.kind)) return [];
      seen.add(p.kind);
      return [p.id];
    }),
  );
});

// @spec-link [[rule_install_part_action]]
const freeBay = computed(() => {
  const s = siteId.value;
  const x = boxId.value;
  const e = installEntry.value;
  if (s === undefined || x === null || e === null) return null;
  return { place: { site: s, box: x }, entries: [e] };
});

const arraySummary = ref<HTMLElement | null>(null);
// "Rebuild array" leaving the re-read listing while it holds focus: focus
// moves to the array summary (a refusal's words take it instead).
watch(
  rebuildEntry,
  (now, was) => {
    if (now !== null || was === null) return;
    const button = actionButtons.get("rebuild_array");
    if (button === undefined || document.activeElement !== button) return;
    if (refusalShown.value?.kind === "rebuild_array") return;
    void nextTick(() => arraySummary.value?.focus());
  },
  { flush: "pre" },
);
</script>

<!-- @spec-link [[rule_rebuild_array_action]] -->
<!-- @spec-link [[specification_ui_v04_screen_slots]] -->
<template>
  <div v-if="site && box" class="panel stack-lg" data-part="hardware">
    <h3 class="panel-head">{{ b.hardware }}</h3>
    <div class="cluster" data-part="site-line">
      <p>
        {{ b.siteBefore }}{{ site.label
        }}<template v-if="site.kind !== null"
          >{{ b.siteBetween
          }}<TermTip v-if="site.kind.term !== undefined" :term="site.kind.term">{{
            site.kind.words
          }}</TermTip
          ><template v-else>{{ site.kind.words }}</template></template
        >
      </p>
      <button
        type="button"
        class="btn btn-quiet btn-sm"
        :aria-label="fill(b.openSiteLabel, { site: site.label })"
        @click="openSite"
      >
        {{ b.openSite }}
      </button>
    </div>

    <div v-if="array" ref="arraySummary" class="array-summary" tabindex="-1">
      <div class="spread">
        <span class="data"
          ><TermTip term="RAID, array">{{ array.level }}</TermTip> · {{ array.disks }}</span
        >
        <span class="chip" :class="array.chip.cls" data-part="array-state">{{
          array.chip.text
        }}</span>
      </div>
      <template v-if="rebuild">
        <ProgressLine
          :from="rebuild.from"
          :to="rebuild.to"
          :at="rebuild.at"
          :label="rebuild.label"
          :value-text="rebuild.valueText"
        />
        <p class="array-summary-end" data-part="rebuild-end">
          {{ rebuild.text
          }}<span v-if="rebuild.left !== null" class="wait-left">{{ rebuild.left }}</span>
        </p>
      </template>
    </div>

    <PartRow
      v-for="(part, i) in boxParts"
      :key="part.id"
      :part="part"
      :entries="partEntries(model.actions, part.id)"
      :mode="mode"
      :form="formOf(part.id)"
      :mark-kind="firstOfKind.has(part.id)"
      :mark-more="i === 0"
      @update:form="setForm(part.id, $event)"
      @sent="hardwareStatus = $event"
    />
    <PartRow
      v-if="freeBay"
      :place="freeBay.place"
      :entries="freeBay.entries"
      :mode="mode"
      :form="formOf('free-bay')"
      @update:form="setForm('free-bay', $event)"
      @sent="hardwareStatus = $event"
    />

    <div v-if="controls && rebuildEntry" class="stack" data-kind="rebuild_array">
      <button
        :ref="(el) => setButton('rebuild_array', el)"
        type="button"
        class="btn"
        :aria-busy="busy === 'rebuild_array' ? 'true' : undefined"
        :aria-disabled="reconnecting ? 'true' : undefined"
        :aria-label="fill(b.rebuildArrayLabel, { box: box.label })"
        :aria-describedby="describedBy(rebuildEntry, ids.ownHint('rebuild_array'))"
        @click="send(rebuildEntry)"
      >
        {{ b.rebuildArray }}
      </button>
      <p :id="ids.ownHint('rebuild_array')" class="field-hint">{{ b.rebuildHint }}</p>
      <p v-if="refusalFor(rebuildEntry)" :id="ids.refusal('rebuild_array')" class="field-error">
        {{ refusalFor(rebuildEntry)?.words.text }}
        <span v-if="refusalFor(rebuildEntry)?.words.codeText" class="data">{{
          refusalFor(rebuildEntry)?.words.codeText
        }}</span>
      </p>
    </div>
    <div class="visually-hidden" role="status">{{ hardwareStatus }}</div>
  </div>
</template>
