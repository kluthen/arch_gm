<script lang="ts">
// A site's frame on the map (screens/game, Map: Site frames, Cloud frame,
// Site with no box, Frame head; ui_common.css 5.4): the frame around its
// boxes' columns, and its head band, the frame's one pointer target, with
// the site's kind, "◉ YOU ARE HERE" while the player is on it, its name,
// its local time and power when known, and its network gear as words, a
// known failure the only state they show. The cloud's frame holds its kind
// tag alone and is no button. Everything is the player view's: a null
// power or status says nothing on the map (the Site tab says not known).
// @spec-link [[req_ui_sites_and_hardware]]
// @spec-link [[rule_player_location]]
import type { HardwarePart, Site, SiteInventory } from "../../hardware";
import { clockTime, localTime } from "../../format";
import { fill, messages } from "../../messages";
import type { PlacedFrame } from "./layout";

const m = messages.map;

/** The head's geometry, in the drawing's units (ui_common.css 1.9, 5.4). */
export interface SiteGeometry {
  readonly s1: number;
  readonly s2: number;
  readonly s3: number;
  readonly md: number;
  readonly xs: number;
  readonly lead: number;
  readonly focusOff: number;
  readonly selectOff: number;
  readonly selectArm: number;
  readonly radiusSm: number;
  readonly radiusMd: number;
  readonly sitePad: number;
  readonly siteHeadH: number;
}

/** The part kinds a frame head shows as network gear, in their order. */
const GEAR_KINDS = ["switch", "isp_line", "ups"] as const;

/** A gear chip: its word, its status as data-status reads it, and its words in the head's name. */
export interface GearChip {
  readonly part: string;
  readonly word: string;
  readonly status: string;
  readonly name: string;
}

/**
 * The site's gear chips: each switch, internet line and UPS of the site
 * (the landlord's included), in that order, then the inventory's; the
 * part's id follows the word when the site has two of its kind.
 */
// @spec-link [[rule_hardware_status_known_only_where_someone_looks]]
export function gearChips(parts: readonly HardwarePart[]): GearChip[] {
  const chips: GearChip[] = [];
  for (const kind of GEAR_KINDS) {
    const ofKind = parts.filter((p) => p.kind === kind && p.box === null);
    for (const p of ofKind) {
      const named = ofKind.length > 1;
      const word = named ? `${m.gear[kind]} ${p.id}` : (m.gear[kind] ?? kind);
      const status = p.status ?? "unknown";
      const said = p.status === null ? m.gearUnknown : (m.gearStatus[p.status] ?? p.status);
      const nameWord = named ? `${m.gearNames[kind]} ${p.id}` : (m.gearNames[kind] ?? kind);
      chips.push({ part: p.id, word, status, name: `${nameWord} ${said}` });
    }
  }
  return chips;
}

/** The site's kind on the head: "OFFICE", "SHARED PREMISES", any other kind its id upper-cased. */
export const siteKindTag = (kind: string) => m.siteKinds[kind] ?? kind.toUpperCase();

/** The site head's accessible name (screens/game, Map: Head accessible name). */
// @spec-link [[rule_battery_ends_shown]]
export function siteHeadName(
  site: Site,
  inventory: SiteInventory | undefined,
  here: boolean,
  clock: string,
  stale: boolean,
): string {
  const words = [site.label, m.siteKindNames[site.kind] ?? site.kind];
  words.push(fill(m.siteLocal, { time: localTime(clock, site.utc_offset) }));
  const power = inventory?.power ?? null;
  if (power !== null) {
    let said = m.powerNames[power] ?? power;
    if (power === "battery" && inventory?.battery_ends) {
      said += `, ${fill(m.runsOutName, { time: clockTime(inventory.battery_ends, clock) })}`;
    }
    words.push(said);
  }
  if (here) words.push(m.youAreHereName);
  for (const chip of gearChips(inventory?.parts ?? [])) words.push(chip.name);
  const name = fill(m.siteHeadName, { words: words.join(", ") });
  return stale ? `${m.staleLead}${name}` : name;
}
</script>

<script setup lang="ts">
import { computed, onMounted, ref, useTemplateRef } from "vue";

// The listeners and attributes the map gives (click, keys, focus, the
// node's id) go to the head's button, not to the frame's group.
defineOptions({ name: "SiteFrame", inheritAttrs: false });

const props = defineProps<{
  frame: PlacedFrame;
  /** The site; null for the cloud's frame. */
  site: Site | null;
  /** The site's asset inventory: its power and its parts. */
  inventory: SiteInventory | undefined;
  /** The player is on this site. */
  here: boolean;
  selected: boolean;
  stale: boolean;
  /** The game's instant: the local time and the battery's end follow it. */
  clock: string;
  geometry: SiteGeometry;
  /** The roving tabindex: 0 on the map's one Tab stop, -1 elsewhere. */
  tabindex: number;
}>();

const g = computed(() => props.geometry);
const f = computed(() => props.frame);

// --- Fitting the words --------------------------------------------------------

// A hidden text measures the words in the head's own type; before it is
// drawn (and where nothing is laid out) every word fits.
const ruler = useTemplateRef<SVGTextElement>("ruler");
const fonts = ref(0);
onMounted(() => {
  fonts.value++;
  void document.fonts?.ready.then(() => fonts.value++);
});

function widthOf(text: string, cls: string): number {
  void fonts.value;
  const el = ruler.value;
  if (el === null || typeof el.getComputedTextLength !== "function") return 0;
  el.setAttribute("class", cls);
  el.textContent = text;
  const width = el.getComputedTextLength();
  // Emptied again: the ruler is never one of the head's words.
  el.removeAttribute("class");
  el.textContent = "";
  return width;
}

/** The text cut with an ellipsis to fit its room. */
function cut(text: string, cls: string, room: number): string {
  if (widthOf(text, cls) <= room) return text;
  let kept = text;
  while (kept.length > 1) {
    kept = kept.slice(0, -1);
    const tried = `${kept.trimEnd()}…`;
    if (widthOf(tried, cls) <= room) return tried;
  }
  return `${kept}…`;
}

const baseline = (top: number, size: number) => top + size * 0.85;

const tops = computed(() => {
  const kind = f.value.y + g.value.s2;
  const name = kind + g.value.xs * g.value.lead + g.value.s1;
  const sub = name + g.value.md * g.value.lead + g.value.s1;
  const gear = sub + g.value.xs * g.value.lead + g.value.s1;
  return { kind, name, sub, gear };
});

const left = computed(() => f.value.x + g.value.sitePad);
const room = computed(() => Math.max(0, f.value.w - 2 * g.value.sitePad));

const power = computed(() => props.inventory?.power ?? null);

const words = computed(() => {
  const site = props.site;
  if (site === null) return null;
  const P = room.value;
  // Line 1: the kind, cut first; "◉ YOU ARE HERE" is never cut.
  const hereW = props.here ? widthOf(m.youAreHere, "map-site-here") : 0;
  const kind = cut(
    siteKindTag(site.kind),
    "map-site-kind",
    P - (props.here ? hereW + g.value.s2 : 0),
  );
  // Line 2: the name.
  const name = cut(site.label, "map-site-name", P);
  // Line 3: the local time, then " · " and the power when known; the
  // battery's end is left out whole before the local time is cut.
  const local = fill(m.siteLocal, { time: localTime(props.clock, site.utc_offset) });
  const powerText = powerWords(local, P);
  const powerW = powerText === "" ? 0 : widthOf(powerText, "map-power") + g.value.s1;
  const subFull = power.value === null ? local : `${local}${m.separator.trimEnd()}`;
  const sub = cut(subFull, "map-site-sub", P - powerW);
  const powerX = left.value + widthOf(sub, "map-site-sub") + g.value.s1;
  // Line 4: the gear chips, --space-3 apart; where they do not fit, the
  // known failed ones first, then as many others as fit, then "+n".
  const chips = gearChips(props.inventory?.parts ?? []).map((c) => {
    const text = c.status === "failed" ? fill(m.gearFailed, { word: c.word }) : c.word;
    return { ...c, text, w: widthOf(text, "map-gear") };
  });
  const gap = g.value.s3;
  const { shown, more } = fitChips(chips, P, gap);
  let x = left.value;
  const placed = shown.map((c) => {
    const at = x;
    x += c.w + gap;
    return { part: c.part, status: c.status, text: c.text, x: at };
  });
  return { kind, name, sub, powerText, powerX, chips: placed, more };
});

/**
 * Line 3's power words, when known: the battery's end follows on battery
 * only when the local time and both fit whole in the room P.
 */
// @spec-link [[rule_battery_ends_shown]]
function powerWords(local: string, P: number): string {
  if (power.value === null) return "";
  const text = m.power[power.value] ?? power.value;
  const ends = props.inventory?.battery_ends ?? null;
  if (power.value !== "battery" || ends === null) return text;
  const full = `${text}${m.separator}${fill(m.runsOut, { time: clockTime(ends, props.clock) })}`;
  const subW = widthOf(`${local}${m.separator.trimEnd()}`, "map-site-sub");
  return subW + g.value.s1 + widthOf(full, "map-power") <= P ? full : text;
}

/**
 * Line 4's chips that fit in the room P, gap apart: all when they fit;
 * else the known failed ones first, then as many others as fit, then "+n".
 */
function fitChips<C extends { readonly status: string; readonly w: number }>(
  chips: C[],
  P: number,
  gap: number,
): { shown: C[]; more: { text: string; x: number } | null } {
  const total = chips.reduce((sum, c) => sum + c.w, 0) + Math.max(0, chips.length - 1) * gap;
  if (total <= P) return { shown: chips, more: null };
  const order = [
    ...chips.filter((c) => c.status === "failed"),
    ...chips.filter((c) => c.status !== "failed"),
  ];
  const plusW = widthOf(fill(m.gearMore, { count: chips.length }), "map-site-sub");
  let used = 0;
  const shown: C[] = [];
  for (const c of order) {
    if (c.status === "failed" || used + c.w + gap + plusW <= P) {
      shown.push(c);
      used += c.w + gap;
    }
  }
  if (shown.length === chips.length) return { shown, more: null };
  return {
    shown,
    more: { text: fill(m.gearMore, { count: chips.length - shown.length }), x: left.value + used },
  };
}

const name = computed(() =>
  props.site === null
    ? ""
    : siteHeadName(props.site, props.inventory, props.here, props.clock, props.stale),
);

const selectPath = computed(() => {
  const o = g.value.selectOff;
  const L = g.value.selectArm;
  const x0 = f.value.x - o;
  const y0 = f.value.y - o;
  const x1 = f.value.x + f.value.w + o;
  const y1 = f.value.y + f.value.h + o;
  return (
    `M${x0} ${y0 + L}V${y0}H${x0 + L}M${x1 - L} ${y0}H${x1}V${y0 + L}` +
    `M${x1} ${y1 - L}V${y1}H${x1 - L}M${x0 + L} ${y1}H${x0}V${y1 - L}`
  );
});
</script>

<!-- The head's button holds the shapes only; its words follow it, hidden
     from assistive technology and from the pointer, so a pointer on them
     reaches the band and the button's hooks reach them as a sibling. -->
<template>
  <g v-if="site === null" class="map-site" data-kind="cloud">
    <rect
      class="map-site"
      :x="frame.x"
      :y="frame.y"
      :width="frame.w"
      :height="frame.h"
      :rx="geometry.radiusSm"
    />
    <g aria-hidden="true">
      <text class="map-site-kind" :x="left" :y="baseline(tops.kind, geometry.xs)">{{
        m.cloud
      }}</text>
    </g>
  </g>
  <g v-else class="map-site" :data-site="site.id">
    <rect
      class="map-site"
      :x="frame.x"
      :y="frame.y"
      :width="frame.w"
      :height="frame.h"
      :rx="geometry.radiusSm"
    />
    <g
      v-bind="$attrs"
      class="map-site-hit"
      role="button"
      :tabindex="tabindex"
      :aria-label="name"
      :aria-pressed="selected ? 'true' : 'false'"
      :data-selected="selected ? 'true' : undefined"
      :data-stale="stale ? 'true' : undefined"
    >
      <rect
        class="map-focus"
        :x="frame.x - geometry.focusOff"
        :y="frame.y - geometry.focusOff"
        :width="frame.w + 2 * geometry.focusOff"
        :height="frame.h + 2 * geometry.focusOff"
        :rx="geometry.radiusMd"
      />
      <path class="map-select" :d="selectPath" />
      <rect
        class="map-site-head"
        :x="frame.x"
        :y="frame.y"
        :width="frame.w"
        :height="geometry.siteHeadH"
      />
    </g>
    <g v-if="words !== null" aria-hidden="true" pointer-events="none">
      <text ref="ruler" visibility="hidden" x="0" y="0"></text>
      <text class="map-site-kind" :x="left" :y="baseline(tops.kind, geometry.xs)">{{
        words.kind
      }}</text>
      <text
        v-if="here"
        class="map-site-here"
        :x="frame.x + frame.w - geometry.sitePad"
        :y="baseline(tops.kind, geometry.xs)"
        text-anchor="end"
      >
        {{ m.youAreHere }}
      </text>
      <text class="map-site-name" :x="left" :y="baseline(tops.name, geometry.md)">{{
        words.name
      }}</text>
      <text class="map-site-sub" :x="left" :y="baseline(tops.sub, geometry.xs)">{{
        words.sub
      }}</text>
      <text
        class="map-power"
        :data-power="power ?? 'unknown'"
        :x="words.powerX"
        :y="baseline(tops.sub, geometry.xs)"
      >
        {{ words.powerText }}
      </text>
      <text
        v-for="c in words.chips"
        :key="c.part"
        class="map-gear"
        :data-status="c.status"
        :x="c.x"
        :y="baseline(tops.gear, geometry.xs)"
      >
        {{ c.text }}
      </text>
      <text
        v-if="words.more !== null"
        class="map-site-sub"
        :x="words.more.x"
        :y="baseline(tops.gear, geometry.xs)"
      >
        {{ words.more.text }}
      </text>
    </g>
  </g>
</template>
