<script setup lang="ts">
// The Box tab's gauges (screens/box-details): the box's cpu, mem and disk
// readings with their ranges and the alert state of the rules on them, from
// the server's frame, or the state's value before any frame.
// @spec-link [[rule_object_storage_kind]]
// @spec-link [[specification_ui_v04_screen_slots]]
import { computed } from "vue";
import { percentRange } from "../../../format";
import { isAcknowledged, isUnacknowledged } from "../../../acknowledge";
import { useGameScreen } from "../../../gameScreen";
import { fill, messages } from "../../../messages";
import MetricGauge, { type GaugeReading } from "../../Gauge.vue";
import TermTip from "../../TermTip.vue";
import { capacityText } from "../../map/Box.vue";
import { useBoxContext, type Metric } from "./context";

const b = messages.box;
const { model, stale } = useGameScreen();
const { box, cloudStorage, metricsOf, ids, rules } = useBoxContext();

const METRIC_WORDS: Readonly<Record<Metric, string>> = {
  cpu: b.cpu,
  mem: b.mem,
  disk: b.diskGauge,
};

/** The metric's reading: the last frame's, or the state's value before any frame. */
// @spec-link [[rule_ui_holds_no_rule]]
function reading(metric: Metric): GaugeReading | null {
  const x = box.value;
  if (x === null) return null;
  const frame = model.frame?.observables[`${x.id}.${metric}`];
  if (frame !== undefined) return frame;
  const last = x.metrics[metric] ?? null;
  return { last, min: null, max: null, samples: 1, nodata_minutes: last === null ? 1 : 0 };
}

// @spec-link [[rule_disk_gauge_host_metric]]
// @spec-link [[rule_no_data_never_looks_like_zero]]
function rangeLine(r: GaugeReading | null, capacityGb?: number): string | null {
  let line: string;
  if (r === null || r.last === null) line = b.rangeNoData;
  else if (r.min === null || r.max === null) return null;
  else line = fill(b.range, { range: percentRange(r.min, r.max) });
  // The DISK gauge's range line names the capacity: "Range 61 to 62% · of 50 GB".
  return capacityGb === undefined
    ? line
    : fill(b.rangeOf, { range: line, capacity: capacityText(capacityGb) });
}

function gaugeAlert(metric: Metric): { alert: "firing" | "acknowledged" | null; nodata: boolean } {
  const on = rules.value.filter((r) => r.observable.endsWith(`.${metric}`));
  const firing = on.filter(isUnacknowledged);
  const acked = on.filter(isAcknowledged);
  const active = firing.length > 0 ? firing : acked;
  return {
    alert: firing.length > 0 ? "firing" : acked.length > 0 ? "acknowledged" : null,
    nodata: active.some((r) => r.op === "=nodata"),
  };
}

const gauges = computed(() => {
  const x = box.value;
  if (x === null) return [];
  return metricsOf(x).map((metric) => {
    const r = reading(metric);
    return {
      metric,
      label: METRIC_WORDS[metric],
      reading: r,
      range: rangeLine(r, metric === "disk" ? x.capacity_gb : undefined),
      ...gaugeAlert(metric),
    };
  });
});
</script>

<template>
  <div class="panel stack" data-part="gauges">
    <h3 class="panel-head">
      <TermTip term="utilisation">{{ b.utilisation }}</TermTip>
    </h3>
    <p v-if="cloudStorage" class="ink-2" data-part="not-monitored">
      {{ b.notMonitoredBefore }}<TermTip term="not monitored">{{ b.notMonitoredTerm }}</TermTip
      >{{ b.notMonitoredAfter }}
    </p>
    <div v-for="gauge in gauges" :key="gauge.metric" class="stack" :data-metric="gauge.metric">
      <MetricGauge
        :label="gauge.label"
        :reading="gauge.reading"
        :alert="gauge.alert"
        :nodata-alert="gauge.nodata"
        :stale="stale"
        :aria-describedby="gauge.range === null ? undefined : ids.range(gauge.metric)"
      />
      <p v-if="gauge.range !== null" :id="ids.range(gauge.metric)" class="stat-sub">
        {{ gauge.range }}
      </p>
    </div>
  </div>
</template>
