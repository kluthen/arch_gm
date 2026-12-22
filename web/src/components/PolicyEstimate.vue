<script setup lang="ts">
// The policy editor's estimate (screens/backup-policy, Estimate): the
// server's lines for the draft, each labelled "≈ estimate", with the data's
// tier checks above them and the status line the screen reader hears. It
// shows what the server answered and compares two server durations for the
// verdicts; nothing here computes a figure, and nothing hidden is shown (no
// write rate, no copy's usability, no other transfer's share of a line).
import { computed, useId } from "vue";
import {
  checks,
  estimateLines,
  reading,
  type Check,
  type EstimateState,
} from "../durability/estimate";
import { duration } from "../durability/words";
import { type Tier, type View } from "../durability";

import { useLateLoading } from "../loading";
import { fill, messages } from "../messages";
import TermTip from "./TermTip.vue";

const props = defineProps<{
  estimate: EstimateState;
  view: View;
  /** The tier of the data the draft protects; undefined for none. */
  tier: Tier | undefined;
  /** What the draft protects: for the "No tier set for this …" line. */
  whatKind: "data" | "image" | "copies";
  continuous: boolean;
  currency: string;
}>();
const emit = defineEmits<{ retry: [] }>();

const p = messages.policy;
const headId = useId();

/** The answer the lines show: the latest, or the last kept while a newer one is awaited. */
// @spec-link [[specification_ui_v05_durability_slices]]
const lines = computed(() => {
  const e = props.estimate;
  return e.kind === "ready" || e.kind === "loading" ? e.lines : null;
});
const pending = computed(() => props.estimate.kind === "loading");
const opening = computed(() => props.estimate.kind === "loading" && lines.value === null);
const late = useLateLoading(pending);

// @spec-link [[rule_policy_estimate]]
// @spec-link [[rule_estimate_reveals_nothing_hidden]]
const shown = computed(() =>
  lines.value === null
    ? []
    : estimateLines(props.view, lines.value, props.continuous, props.currency),
);
const read = computed(() =>
  lines.value === null ? null : reading(lines.value, props.tier, props.currency),
);

interface TierLine {
  readonly key: "rpo" | "rto";
  readonly check: Check;
}
// @spec-link [[rule_policy_estimate]]
// @spec-link [[rule_ui_holds_no_rule]]
const tierChecks = computed<TierLine[]>(() => {
  if (lines.value === null) return [];
  const c = checks(lines.value, props.tier);
  return [
    { key: "rpo", check: c.rpo },
    { key: "rto", check: c.rto },
  ];
});
const hasTier = computed(
  () =>
    props.tier !== undefined &&
    (props.tier.rpo_seconds !== undefined || props.tier.rto_seconds !== undefined),
);
/** The targets alone, for an estimate that failed: no attribute and no verdict. */
const targetsAlone = computed(() => {
  const t = props.tier;
  if (t === undefined) return [];
  return [
    ...(t.rpo_seconds === undefined ? [] : [{ key: "rpo", target: duration(t.rpo_seconds) }]),
    ...(t.rto_seconds === undefined ? [] : [{ key: "rto", target: duration(t.rto_seconds) }]),
  ];
});

/** "Worst-case RPO 1 d · target 4 h": the figure, then its target when there is one. */
function tierText(t: TierLine): string {
  const head = `${t.key === "rpo" ? p.worstRpo : p.restoreTime} ${t.check.figure}`;
  return t.check.target === null
    ? head
    : `${head}${p.targetSep}${fill(p.targetIs, { target: t.check.target })}`;
}

const status = computed(() => {
  switch (props.estimate.kind) {
    case "none":
    case "refused":
      return p.notEstimated;
    case "loading":
      return late.value ? p.estimating : "";
    case "ready":
      return read.value?.announce ?? "";
    case "error":
      return "";
  }
  return "";
});

const noTier = computed(() => fill(p.noTier, { what: p.noTierWhat[props.whatKind] }));
const hasChecks = computed(() => hasTier.value && tierChecks.value.length > 0);
</script>

<template>
  <aside
    class="policy-estimate"
    data-part="policy-estimate"
    :aria-labelledby="headId"
    :data-pending="pending ? 'true' : undefined"
  >
    <h3 :id="headId" class="block-head">
      {{ p.estimateHead }} <span class="estimate">{{ messages.formats.estimate }}</span>
    </h3>

    <template v-if="estimate.kind === 'error'">
      <div v-if="targetsAlone.length > 0" class="stack" data-part="tier-checks">
        <p v-for="t in targetsAlone" :key="t.key" class="tier-check" :data-check="t.key">
          <TermTip :term="t.key === 'rpo' ? 'RPO' : 'RTO'">{{
            t.key === "rpo" ? "RPO" : "RTO"
          }}</TermTip>{{ fill(p.targetAlone, { target: t.target }) }}
        </p>
      </div>
      <p class="load-error" data-part="estimate-error">
        {{ p.estimateError }}
        <button type="button" class="btn btn-sm" @click="emit('retry')">{{ p.tryAgain }}</button>
      </p>
    </template>
    <div v-else-if="opening" class="stack" data-part="estimate-skeleton">
      <div v-for="n in 5" :key="n" class="skeleton"></div>
    </div>
    <template v-else-if="lines !== null && estimate.kind !== 'none' && estimate.kind !== 'refused'">
      <div class="stack" data-part="tier-checks">
        <template v-if="hasChecks">
          <p
            v-for="t in tierChecks"
            :key="t.key"
            class="tier-check"
            :data-check="t.key"
            :data-meets="t.check.meets === null ? undefined : String(t.check.meets)"
          >
            {{ tierText(t)
            }}<template v-if="t.check.meets !== null"
              >{{ p.targetSep
              }}<span class="tier-verdict">{{
                t.check.meets ? p.verdictWithin : p.verdictOver
              }}</span></template
            >
          </p>
        </template>
        <p v-else class="tier-check" data-part="no-tier">{{ noTier }}</p>
      </div>
      <dl class="facts data" data-part="estimate-lines">
        <template v-for="l in shown" :key="l.key">
          <dt :data-line="l.key">
            <TermTip v-if="l.term !== undefined" :term="l.term">{{ l.label }}</TermTip><template
              v-else
              >{{ l.label }}</template
            >
          </dt>
          <dd :data-line="l.key">
            {{ l.figure }} <span class="estimate">{{ messages.formats.estimate }}</span>
            <template v-if="l.over"
              >{{ " "
              }}<span class="estimate-over" data-part="over-free">{{ p.overFree }}</span></template
            >
          </dd>
        </template>
      </dl>
    </template>

    <p class="estimate-status" data-part="estimate-status" aria-live="polite">{{ status }}</p>
  </aside>
</template>
