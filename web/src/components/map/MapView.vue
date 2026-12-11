<script setup lang="ts">
// The map region (screens/game, Map): the architecture laid out along the
// journey (layout.ts), each box with its gauges, the player's rules firing
// on it and the player's own action in progress, the segments, the lines
// marked not monitored with their decorative dots, and the map key. A box
// is selected by pointer or keyboard; the selection is the store's, and
// selecting asks the screen for the Box tab (ui_game_screen_regions). In a
// game with sites, each site and the cloud is a frame around its boxes,
// its head band selecting the site and asking for the Site tab, and the
// location chip says where the player is (Map: Site frames; Location
// chip). Everything it shows is the player view's: a box's state is never
// shown.
// @spec-link [[ui_game_screen_regions]]
// @spec-link [[rule_map_laid_out_from_architecture]]
// @spec-link [[rule_dots_decorative_until_monitored]]
// @spec-link [[rule_no_data_never_looks_like_zero]]
// @spec-link [[rule_gauge_shows_last_and_band]]
// @spec-link [[rule_ui_reads_player_view_only]]
// @spec-link [[req_ui_performance_targets]]
// @spec-link [[req_ui_sites_and_hardware]]
// @spec-link [[rule_player_location]]
import { computed, onBeforeUnmount, onMounted, ref, useId, useTemplateRef, watch } from "vue";
import type { FrameMessage, StreamMessage } from "../../api/types.gen";
import { display } from "../../display";
import { countOf, localTime, utcOffset } from "../../format";
import { useGameScreen } from "../../gameScreen";
import {
  arrayOf,
  playerLocation,
  siteInventory,
  siteOf,
  siteOfBox,
  sites as sitesOf,
} from "../../hardware";
import { fill, messages } from "../../messages";
import { tokenLength as length, tokenMs, tokenNumber as number, tokenPx } from "../../tokens";
import { useCompact, useWide } from "../../viewport";
import type { GaugeReading } from "../Gauge.vue";
import MapBox, { type BoxAlerts, type BoxSite, type NodeGeometry } from "./Box.vue";
import MapLine from "./Line.vue";
import LocationChip from "./LocationChip.vue";
import MapKey from "./MapKey.vue";
import SiteFrame, { type SiteGeometry } from "./SiteFrame.vue";
import { dotPhase, fitScale, layOut, nextNode, type MapMetrics } from "./layout";

const m = messages.map;
const screen = useGameScreen();
const { model, store } = screen;
const id = useId();

// --- Tokens -------------------------------------------------------------------

interface Tokens {
  metrics: MapMetrics;
  geometry: NodeGeometry;
  site: SiteGeometry;
  grid: number;
  lift: number;
  dotGap: number;
  dotR: number;
  tempo: number;
  scaleMin: number;
}

function readTokens(): Tokens {
  return {
    metrics: {
      nodeW: tokenPx("--map-box-w"),
      colGap: tokenPx("--map-col-gap"),
      rowGap: tokenPx("--map-row-gap"),
      pad: tokenPx("--map-pad"),
      colGapFan: length("--map-col-gap-fan"),
      fanX: length("--map-fan-x"),
      sitePad: length("--map-site-pad"),
      siteHeadH: length("--map-site-head-h"),
      siteGap: length("--map-site-gap"),
    },
    geometry: {
      headH: length("--map-head-h"),
      nodePad: length("--map-node-pad"),
      s1: tokenPx("--space-1"),
      s2: tokenPx("--space-2"),
      md: tokenPx("--text-md"),
      xs: tokenPx("--text-xs"),
      lead: number("--leading-tight"),
      focusOff: length("--map-focus-offset"),
      attentionOff: length("--map-attention-offset"),
      selectOff: length("--map-select-offset"),
      selectArm: length("--map-select-arm"),
      radiusSm: tokenPx("--radius-sm"),
      radiusMd: tokenPx("--radius-md"),
    },
    site: {
      s1: tokenPx("--space-1"),
      s2: tokenPx("--space-2"),
      s3: tokenPx("--space-3"),
      md: tokenPx("--text-md"),
      xs: tokenPx("--text-xs"),
      lead: number("--leading-tight"),
      focusOff: length("--map-focus-offset"),
      selectOff: length("--map-select-offset"),
      selectArm: length("--map-select-arm"),
      radiusSm: tokenPx("--radius-sm"),
      radiusMd: tokenPx("--radius-md"),
      sitePad: length("--map-site-pad"),
      siteHeadH: length("--map-site-head-h"),
    },
    grid: tokenPx("--space-6"),
    lift: length("--map-tag-lift"),
    dotGap: tokenPx("--flow-dot-gap"),
    dotR: tokenPx("--flow-dot-r"),
    tempo: number("--flow-dot-speed"),
    scaleMin: number("--map-scale-min") || 1,
  };
}

const tokens = ref<Tokens>(readTokens());
const compact = useCompact();
const wide = useWide();
watch([() => display.value, compact, wide], () => {
  // The overrides apply once the attribute or the range has changed.
  requestAnimationFrame(() => (tokens.value = readTokens()));
});
const geo = computed(() => tokens.value.geometry);

// --- Layout -------------------------------------------------------------------

const state = computed(() => model.state);
const boxes = computed(() => state.value?.boxes ?? []);
const segments = computed(() => state.value?.segments ?? []);
/** The player view's sites: none in a game without sites, whose map is v0.3's. */
const sites = computed(() => sitesOf(state.value));
const player = computed(() => playerLocation(state.value));

/** The gauges' stack's height at rest, as each box measured it. */
const restStacks = ref<Record<string, number>>({});
function measured(box: string, h: number): void {
  if (Math.abs((restStacks.value[box] ?? -1) - h) > 0.5) {
    restStacks.value = { ...restStacks.value, [box]: h };
  }
}

const heights = computed(() => {
  const g = geo.value;
  const xsLine = g.xs * g.lead;
  const top = g.headH + g.s2 + g.md * g.lead + g.s1 + xsLine + g.s2;
  const stack = Math.max(xsLine, ...Object.values(restStacks.value));
  const segment = 2 * g.nodePad + 3 * xsLine + g.md * g.lead + 3 * g.s1;
  return { box: Math.round(top + stack + g.nodePad), segment: Math.round(segment) };
});

// The architecture alone: the layout never reads a figure, so it changes
// only with the architecture, the nodes' sizes and the tokens. A segment
// an offer activates joins the state's segments at the next read, and the
// map is laid out again at once, without motion (Map: Segment appearing).
// In a game with sites, which site each box is on joins it: the frames
// change only with the architecture and the sites.
const architecture = computed(() => ({
  segments: segments.value.map((s) => ({ id: s.id })),
  boxes: boxes.value.map((b) => ({ id: b.id, site: siteOfBox(state.value, b.id) ?? null })),
  lines: (state.value?.lines ?? []).map((l) => ({ from: l.from, to: l.to })),
  sites: sites.value.map((s) => ({ id: s.id })),
}));
const layout = computed(() => layOut(architecture.value, heights.value, tokens.value.metrics));
const placed = computed(
  () => new Map(layout.value.nodes.filter((n) => n.kind !== "site").map((n) => [n.id, n])),
);

/** Where each box stands, in a game with sites (Map: Site box accessible name). */
const boxSites = computed(() => {
  const out = new Map<string, BoxSite>();
  if (sites.value.length === 0) return out;
  for (const b of boxes.value) {
    const id = siteOfBox(state.value, b.id);
    const site = id === undefined ? undefined : siteOf(state.value, id);
    out.set(b.id, {
      where: site === undefined ? m.inTheCloud : fill(m.onSite, { site: site.label }),
      onSite: site !== undefined,
      array: arrayOf(state.value, b.id),
    });
  }
  return out;
});

// The location chip stands over the region's top left; the fit leaves the
// drawing clear of it.
const clearOfChip = computed(() =>
  player.value === undefined
    ? undefined
    : { paddingTop: "calc(var(--hit-min) + 2 * var(--map-overlay-inset))" },
);

const description = computed(() => {
  const labels = new Map<string, string>();
  for (const s of segments.value) labels.set(s.id, s.label);
  for (const b of boxes.value) labels.set(b.id, b.label);
  const lines = layout.value.lines.map((l) =>
    fill(m.line, { from: labels.get(l.from) ?? l.from, to: labels.get(l.to) ?? l.to }),
  );
  return [m.linesLead, ...lines].join(" ");
});

// --- Fit ----------------------------------------------------------------------

const region = useTemplateRef<HTMLElement>("region");
const room = ref({ width: 0, height: 0 });
let roomObserver: ResizeObserver | undefined;
const scale = computed(() =>
  room.value.width === 0 ? 1 : fitScale(layout.value, room.value, tokens.value.scaleMin),
);

// --- Readings -----------------------------------------------------------------

/** Each observable's reading as its gauge holds it (screens/game, Gauge Values: Held value). */
const held = ref<Record<string, GaugeReading>>({});

function hold(frame: FrameMessage | null): void {
  const next = { ...held.value };
  let changed = false;
  for (const box of boxes.value) {
    for (const metric of Object.keys(box.metrics)) {
      const name = `${box.id}.${metric}`;
      const r = frame?.observables[name];
      if (r === undefined) {
        // Before any frame: the state's last value.
        if (next[name] === undefined) {
          const v = box.metrics[metric] ?? null;
          next[name] = { last: v, min: v, max: v, samples: 1, nodata_minutes: 0 };
          changed = true;
        }
        continue;
      }
      // A frame with no new sample repeats the latest one: the gauge stays
      // as it was, unless the latest sample is no data.
      if (r.samples === 0 && r.last !== null && next[name] !== undefined) continue;
      next[name] = r;
      changed = true;
    }
  }
  if (changed) held.value = next;
}
watch(() => model.frame, hold);
watch(boxes, () => hold(model.frame), { immediate: true });

const readings = computed(() => {
  const out: Record<string, Record<string, GaugeReading | null>> = {};
  for (const box of boxes.value) {
    const r: Record<string, GaugeReading | null> = {};
    for (const metric of Object.keys(box.metrics)) {
      r[metric] = held.value[`${box.id}.${metric}`] ?? null;
    }
    out[box.id] = r;
  }
  return out;
});

// --- Alerts on boxes ----------------------------------------------------------

const noAlerts: BoxAlerts = { state: null, rules: [], metrics: {} };

/** The marks of the player's firing rules, per box (screens/game, Map: Alert glyph; Gauge Values: Alert). */
const alertsByBox = computed(() => {
  const out = new Map<string, BoxAlerts>();
  for (const box of boxes.value) {
    const firing: string[] = [];
    const acknowledged: string[] = [];
    const metrics: Record<string, { state: "firing" | "acknowledged"; nodata: boolean }> = {};
    for (const rule of model.alerts?.alerts ?? []) {
      const [target, metric] = rule.observable.split(".");
      if (target !== box.id || metric === undefined) continue;
      const unacked = rule.state === "firing" && !rule.acknowledged;
      const acked = rule.state === "acknowledged" || (rule.state === "firing" && rule.acknowledged);
      if (!unacked && !acked) continue;
      (unacked ? firing : acknowledged).push(rule.rule);
      const was = metrics[metric];
      metrics[metric] = {
        state: unacked || was?.state === "firing" ? "firing" : "acknowledged",
        nodata: rule.op === "=nodata" || was?.nodata === true,
      };
    }
    if (firing.length > 0) out.set(box.id, { state: "firing", rules: firing, metrics });
    else if (acknowledged.length > 0) {
      out.set(box.id, { state: "acknowledged", rules: acknowledged, metrics });
    }
  }
  return out;
});

// The attention pulse: set only by a live alert message, for the
// --attention-cycles cycles, in step with the strip's row.
const attention = ref<Record<string, boolean>>({});
const attentionTimers = new Map<string, ReturnType<typeof setTimeout>>();
function attend(message: StreamMessage): void {
  if (message.type !== "alert" || message.state !== "firing") return;
  const rule = model.alerts?.alerts.find((r) => r.rule === message.rule);
  const box = rule?.observable.split(".")[0];
  if (box === undefined) return;
  clearTimeout(attentionTimers.get(box));
  attention.value = { ...attention.value, [box]: true };
  const lasts = tokenMs("--attention-period") * (number("--attention-cycles") || 1);
  attentionTimers.set(
    box,
    setTimeout(() => (attention.value = { ...attention.value, [box]: false }), lasts),
  );
}
const unlisten = store.listen({ message: attend });

// --- Selection and keys -------------------------------------------------------

const selected = computed(() => model.selectedBox);
const selectedSite = computed(() => model.selectedSite);
const focusAt = ref<string | null>(null);
/** The map's one Tab stop: the node last focused, else the selected box or site, else the first node. */
const tabStop = computed(() => {
  const ids = layout.value.nodes.map((n) => n.id);
  for (const candidate of [focusAt.value, selected.value, selectedSite.value]) {
    if (candidate !== null && ids.includes(candidate)) return candidate;
  }
  return ids[0] ?? null;
});

function activateBox(box: string): void {
  if (selected.value === box) {
    store.selectBox(null);
    return;
  }
  store.selectBox(box);
  screen.showTab({ tab: "box", box });
}

/** A frame head: selects its site and asks for the Site tab; the selected one deselects. */
function activateSite(site: string): void {
  if (selectedSite.value === site) {
    store.selectSite(null);
    return;
  }
  openSite(site);
}

/** The location chip: opens its site, selected, in the Site tab. */
function openSite(site: string): void {
  store.selectSite(site);
  screen.showTab({ tab: "box", site });
}

function activateSegment(segment: string, activation: "click" | "keys"): void {
  screen.showTab({ tab: "customers", segment, activation });
}

const svg = useTemplateRef<SVGSVGElement>("svg");
function focusNode(node: string): void {
  focusAt.value = node;
  svg.value?.querySelector<SVGGElement>(`[data-node="${CSS.escape(node)}"]`)?.focus();
}

function onKey(event: KeyboardEvent, node: string, kind: "box" | "segment" | "site"): void {
  if (event.key === "Enter" || event.key === " ") {
    event.preventDefault();
    if (kind === "box") activateBox(node);
    else if (kind === "site") activateSite(node);
    else activateSegment(node, "keys");
    return;
  }
  if (event.key === "Escape") {
    if (selected.value !== null) {
      event.preventDefault();
      store.selectBox(null);
    } else if (selectedSite.value !== null) {
      event.preventDefault();
      store.selectSite(null);
    }
    return;
  }
  const next = nextNode(layout.value, node, event.key);
  if (next === null) return;
  event.preventDefault();
  focusNode(next);
}

// --- Dots ---------------------------------------------------------------------

const dotsKey = "archgm.dots";
function storedChoice(): boolean {
  try {
    return localStorage.getItem(dotsKey) !== "stopped";
  } catch {
    return true; // Storage refused: pressed, as with nothing stored.
  }
}
const choice = ref(storedChoice());
function toggleDots(): void {
  choice.value = !choice.value;
  try {
    localStorage.setItem(dotsKey, choice.value ? "moving" : "stopped");
  } catch {
    // Storage refused: the choice holds for this page.
  }
}

const reducedQuery = window.matchMedia("(prefers-reduced-motion: reduce)");
const reduced = ref(reducedQuery.matches);
const onReduced = (e: MediaQueryListEvent) => (reduced.value = e.matches);
const visible = ref(document.visibilityState !== "hidden");
const onVisibility = () => (visible.value = document.visibilityState !== "hidden");

/** The dots move only while the game runs, the tab is visible, motion is allowed and the player lets them. */
const moving = computed(
  () => model.status === "running" && visible.value && !reduced.value && choice.value,
);

// One animation-frame loop for every line, on real time alone; it stops
// entirely while the dots stand still.
const phase = ref(0);
let frameId: number | null = null;
let startedAt = 0;
let before = 0;
function step(now: number): void {
  phase.value = dotPhase(before + (now - startedAt), tokens.value.tempo, tokens.value.dotGap);
  frameId = requestAnimationFrame(step);
}
watch(
  moving,
  (now) => {
    if (now && frameId === null) {
      startedAt = performance.now();
      frameId = requestAnimationFrame(step);
    } else if (!now && frameId !== null) {
      cancelAnimationFrame(frameId);
      frameId = null;
      before += performance.now() - startedAt;
    }
  },
  { immediate: true },
);

// --- Segments -------------------------------------------------------------------

const segmentTops = computed(() => {
  const g = geo.value;
  const kind = g.nodePad;
  const name = kind + g.xs * g.lead + g.s1;
  const customers = name + g.md * g.lead + g.s1;
  const local = customers + g.xs * g.lead + g.s1;
  return { kind, name, customers, local };
});
const baseline = (top: number, size: number) => top + size * 0.85;

// A segment's words (Map: Segment): its kind, then its customers, or a
// contract segment's accounts, as the state holds them (each frame's
// count once a frame carries the segment), and its local time.
const segmentWords = computed(() => {
  const out = new Map<string, { kind: string; count: string; local: string; name: string }>();
  for (const s of segments.value) {
    const time = state.value === null ? "" : localTime(state.value.time, s.utc_offset);
    const counted = countOf(s.customers, s.kind === "contract" ? "account" : "customer");
    out.set(s.id, {
      kind: m.segmentKinds[s.kind] ?? s.kind.toUpperCase(),
      count: counted,
      local: fill(m.segmentLocal, { time, offset: utcOffset(s.utc_offset) }),
      name: fill(m.segmentName, {
        label: s.label,
        kind: m.segmentKindNames[s.kind] ?? s.kind,
        count: counted,
        time,
      }),
    });
  }
  return out;
});

// --- Lifecycle ------------------------------------------------------------------

onMounted(() => {
  tokens.value = readTokens();
  reducedQuery.addEventListener("change", onReduced);
  document.addEventListener("visibilitychange", onVisibility);
  const el = region.value;
  if (el !== null && typeof ResizeObserver !== "undefined") {
    roomObserver = new ResizeObserver(([entry]) => {
      if (entry === undefined) return;
      room.value = { width: entry.contentRect.width, height: entry.contentRect.height };
    });
    roomObserver.observe(el);
  }
});

onBeforeUnmount(() => {
  unlisten();
  for (const t of attentionTimers.values()) clearTimeout(t);
  reducedQuery.removeEventListener("change", onReduced);
  document.removeEventListener("visibilitychange", onVisibility);
  roomObserver?.disconnect();
  if (frameId !== null) cancelAnimationFrame(frameId);
});
</script>

<template>
  <section class="flex min-h-0 flex-col" data-region="map" aria-labelledby="map-heading">
    <h2 id="map-heading" class="visually-hidden">{{ messages.game.mapHeading }}</h2>
    <LocationChip
      v-if="player !== undefined"
      :player="player"
      :sites="sites"
      :clock="state?.time ?? ''"
      :stale="screen.stale.value"
      @open="openSite"
    />
    <div ref="region" class="flex min-h-0 flex-1 overflow-auto" :style="clearOfChip">
      <svg
        ref="svg"
        class="map-canvas m-auto shrink-0"
        role="group"
        :aria-label="m.label"
        :aria-describedby="`${id}-lines`"
        :viewBox="`0 0 ${layout.width} ${layout.height}`"
        :width="layout.width * scale"
        :height="layout.height * scale"
        :data-dots="moving ? 'moving' : 'still'"
      >
        <defs>
          <pattern
            :id="`${id}-grid`"
            patternUnits="userSpaceOnUse"
            :x="tokens.grid / 2"
            :y="tokens.grid / 2"
            :width="tokens.grid"
            :height="tokens.grid"
          >
            <circle class="map-grid-dot" :cx="tokens.grid / 2" :cy="tokens.grid / 2" r="1" />
          </pattern>
        </defs>
        <rect
          :width="layout.width"
          :height="layout.height"
          :fill="`url(#${id}-grid)`"
          aria-hidden="true"
        />
        <g>
          <SiteFrame
            v-for="f in layout.frames"
            :key="f.site ?? '(cloud)'"
            :data-node="f.site ?? undefined"
            :frame="f"
            :site="f.site === null ? null : (siteOf(state, f.site) ?? null)"
            :inventory="f.site === null ? undefined : siteInventory(state, f.site)"
            :here="f.site !== null && player?.site === f.site"
            :selected="f.site !== null && selectedSite === f.site"
            :stale="screen.stale.value"
            :clock="state?.time ?? ''"
            :geometry="tokens.site"
            :tabindex="tabStop === f.site ? 0 : -1"
            @click="f.site !== null && activateSite(f.site)"
            @keydown="f.site !== null && onKey($event, f.site, 'site')"
            @focus="focusAt = f.site"
          />
        </g>
        <g>
          <g
            v-for="s in segments"
            :key="s.id"
            class="map-segment-hit"
            role="button"
            :data-node="s.id"
            :tabindex="tabStop === s.id ? 0 : -1"
            :aria-label="segmentWords.get(s.id)?.name"
            :transform="`translate(${placed.get(s.id)?.x ?? 0} ${placed.get(s.id)?.y ?? 0})`"
            @click="activateSegment(s.id, 'click')"
            @keydown="onKey($event, s.id, 'segment')"
            @focus="focusAt = s.id"
          >
            <rect
              class="map-focus"
              :x="-geo.focusOff"
              :y="-geo.focusOff"
              :width="tokens.metrics.nodeW + 2 * geo.focusOff"
              :height="heights.segment + 2 * geo.focusOff"
              :rx="geo.radiusMd"
            />
            <rect
              class="map-segment"
              :width="tokens.metrics.nodeW"
              :height="heights.segment"
              :rx="geo.radiusSm"
            />
          </g>
          <g
            v-for="s in segments"
            :key="`${s.id}-words`"
            aria-hidden="true"
            pointer-events="none"
            :transform="`translate(${placed.get(s.id)?.x ?? 0} ${placed.get(s.id)?.y ?? 0})`"
          >
            <g>
              <text class="map-kind" :x="geo.nodePad" :y="baseline(segmentTops.kind, geo.xs)">
                {{ segmentWords.get(s.id)?.kind }}
              </text>
              <text class="map-name" :x="geo.nodePad" :y="baseline(segmentTops.name, geo.md)">
                {{ s.label }}
              </text>
              <text class="map-sub" :x="geo.nodePad" :y="baseline(segmentTops.customers, geo.xs)">
                {{ segmentWords.get(s.id)?.count }}
              </text>
              <text class="map-sub" :x="geo.nodePad" :y="baseline(segmentTops.local, geo.xs)">
                {{ segmentWords.get(s.id)?.local }}
              </text>
            </g>
          </g>
        </g>
        <g>
          <MapLine
            v-for="l in layout.lines"
            :key="`${l.from}>${l.to}`"
            :points="l.points"
            :fan="l.fan"
            :marked="l.marked"
            :tag-x="l.tagX"
            :arrow="geo.s2"
            :half="geo.s1"
            :lift="tokens.lift"
            :reach="geo.s1"
            :dot-gap="tokens.dotGap"
            :dot-r="tokens.dotR"
            :phase="phase"
          />
        </g>
        <g>
          <MapBox
            v-for="b in boxes"
            :key="b.id"
            :data-node="b.id"
            :box="b"
            :x="placed.get(b.id)?.x ?? 0"
            :y="placed.get(b.id)?.y ?? 0"
            :w="tokens.metrics.nodeW"
            :geometry="geo"
            :readings="readings[b.id] ?? {}"
            :alerts="alertsByBox.get(b.id) ?? noAlerts"
            :selected="selected === b.id"
            :attention="attention[b.id] === true"
            :stale="screen.stale.value"
            :clock="state?.time ?? ''"
            :tick="state?.tick ?? 0"
            :tabindex="tabStop === b.id ? 0 : -1"
            :site="boxSites.get(b.id) ?? null"
            @measured="measured(b.id, $event)"
            @click="activateBox(b.id)"
            @keydown="onKey($event, b.id, 'box')"
            @focus="focusAt = b.id"
          />
        </g>
      </svg>
    </div>
    <p :id="`${id}-lines`" class="visually-hidden">{{ description }}</p>
    <MapKey class="px-4 py-1" :moving="choice" :reduced="reduced" @toggle="toggleDots" />
  </section>
</template>
