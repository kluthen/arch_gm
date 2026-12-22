<script setup lang="ts">
// The Copies and runs of one policy row (screens/box-details, Copies and
// Runs): the copies it made with the outcome of their last test, newest
// first, and its runs as the backup tool reported them. The "Reported"
// column never says more than the tool did: a broken backup's run reports
// success. Beyond --backup-rows-initial rows a table shows its rest on
// request. A deleted policy's row has the copies alone.
// @spec-link [[specification_v05_durability_view]]
// @spec-link [[rule_backup_policy]]
// @spec-link [[rule_ui_holds_no_rule]]
import { computed, nextTick, ref, useTemplateRef, watch } from "vue";
import { copies, type Policy } from "../../durability";
import { dataSize, reportedWords } from "../../durability/words";
import { provedTime, whereWords } from "../../durability/restores";
import { shortTime } from "../../format";
import { useGameScreen } from "../../gameScreen";
import { fill, messages } from "../../messages";
import { tokenNumber } from "../../tokens";
import CopyChip from "../CopyChip.vue";

const props = defineProps<{
  /** The policy; absent for a deleted policy's row. */
  policy?: Policy | undefined;
  /** The policy's id, live or deleted. */
  id: string;
  /** The box whose backups part shows them. */
  box: string;
}>();

const m = messages.backups;
const { model } = useGameScreen();
const state = computed(() => model.state);
const clock = computed(() => state.value?.time ?? "");

const initial = (() => {
  const n = tokenNumber("--backup-rows-initial");
  return n > 0 ? n : 7;
})();
const allCopies = ref(false);
const allRuns = ref(false);
const runsEl = useTemplateRef<HTMLElement>("runsEl");
const copiesEl = useTemplateRef<HTMLElement>("copiesEl");

/**
 * Shows the rest of a table and puts focus on its first new row: the button
 * that was pressed goes away, and focus must not fall to the page.
 */
function showAll(which: "copies" | "runs"): void {
  if (which === "copies") allCopies.value = true;
  else allRuns.value = true;
  void nextTick(() => {
    const root = which === "copies" ? copiesEl.value : runsEl.value;
    const selector =
      which === "copies"
        ? '[data-table="copies"] tbody tr'
        : '[data-table="runs"] tbody tr:not([data-run="running"])';
    root?.querySelectorAll<HTMLElement>(selector)[initial]?.focus();
  });
}
watch(
  () => props.box,
  () => {
    allCopies.value = false;
    allRuns.value = false;
  },
);

/** The copies this policy made, newest first; the order the state lists is oldest first. */
// @spec-link [[specification_ui_v05_durability_slices]]
const made = computed(() =>
  [...copies(state.value)].filter((c) => c.policy === props.id).reverse(),
);
const copyRows = computed(() => (allCopies.value ? made.value : made.value.slice(0, initial)));
const reports = computed(() => [...(props.policy?.reports ?? [])].reverse());
const running = computed(() => props.policy?.running);
const runRows = computed(() => (allRuns.value ? reports.value : reports.value.slice(0, initial)));

/** A copy's kind, "full", "incremental" or, for an image, "image". */
function kindOf(what: string): string {
  if (what.startsWith("image.")) return m.kindImage;
  const kind = props.policy?.settings.kind;
  return kind === "full" ? m.kindFull : kind === "incremental" ? m.kindIncremental : "";
}
</script>

<template>
  <div v-if="policy !== undefined" ref="runsEl" class="table-scroll">
    <table class="data-table backup-table" data-table="runs">
      <caption class="visually-hidden">
        {{
          fill(m.runsCaption, { policy: id })
        }}
      </caption>
      <thead>
        <tr>
          <th scope="col">{{ m.colStart }}</th>
          <th scope="col">{{ m.colEnd }}</th>
          <th scope="col" class="num">{{ m.colSize }}</th>
          <th scope="col">{{ m.colReported }}</th>
        </tr>
      </thead>
      <tbody>
        <tr v-if="running !== undefined" data-run="running">
          <th scope="row">{{ shortTime(running.started, clock) }}</th>
          <td>{{ m.runRunning }}</td>
          <td class="num">—</td>
          <td></td>
        </tr>
        <tr
          v-for="(r, i) in runRows"
          :key="r.start"
          :data-result="r.outcome"
          :tabindex="i === initial ? -1 : undefined"
        >
          <th scope="row">{{ shortTime(r.start, clock) }}</th>
          <td>
            {{ r.outcome === "skipped" || state === null ? "—" : shortTime(r.end, clock) }}
          </td>
          <td class="num">{{ r.outcome === "succeeded" ? dataSize(r.gb) : "—" }}</td>
          <td :data-result="r.outcome">
            <span v-if="r.outcome === 'failed'" class="glyph" aria-hidden="true">◆ </span
            >{{ state === null ? r.outcome : reportedWords(state, policy, r) }}
          </td>
        </tr>
      </tbody>
    </table>
    <button
      v-if="reports.length > initial && !allRuns"
      type="button"
      class="btn btn-quiet btn-sm"
      data-part="show-all-runs"
      @click="showAll('runs')"
    >
      {{ fill(m.showAllRuns, { n: reports.length }) }}
    </button>
    <p v-if="reports.length === 0 && running === undefined" class="ink-2" data-part="no-runs">
      {{ m.noRun }}
    </p>
  </div>
  <div ref="copiesEl" class="table-scroll">
    <table v-if="made.length > 0" class="data-table backup-table" data-table="copies">
      <caption class="visually-hidden">
        {{
          fill(m.copiesCaption, { policy: id })
        }}
      </caption>
      <thead>
        <tr>
          <th scope="col">{{ m.colPoint }}</th>
          <th scope="col" class="num">{{ m.colSize }}</th>
          <th scope="col">{{ m.colWhere }}</th>
          <th scope="col">{{ m.colState }}</th>
          <th scope="col">{{ m.colLocked }}</th>
        </tr>
      </thead>
      <tbody>
        <tr
          v-for="(c, i) in copyRows"
          :key="`${c.target}-${c.at}-${c.disk ?? ''}`"
          :data-test="c.test"
          :tabindex="i === initial ? -1 : undefined"
        >
          <th scope="row">
            {{ shortTime(c.at, clock) }}
            <span v-if="kindOf(c.what) !== ''" class="ink-2">{{ kindOf(c.what) }}</span>
          </th>
          <td class="num">{{ dataSize(c.gb) }}</td>
          <td>{{ state === null ? c.target : whereWords(state, c) }}</td>
          <td>
            <CopyChip :test="c.test" :proved="state === null ? null : provedTime(state, c)" />
          </td>
          <td>
            {{ c.locked_until === undefined ? m.notLocked : shortTime(c.locked_until, clock) }}
          </td>
        </tr>
      </tbody>
    </table>
    <button
      v-if="made.length > initial && !allCopies"
      type="button"
      class="btn btn-quiet btn-sm"
      data-part="show-all-copies"
      @click="showAll('copies')"
    >
      {{ fill(m.showAllCopies, { n: made.length }) }}
    </button>
    <p v-if="made.length === 0" class="ink-2" data-part="no-copies">{{ m.noCopies }}</p>
  </div>
</template>
