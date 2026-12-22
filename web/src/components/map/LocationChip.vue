<script lang="ts">
// The location chip (screens/game, Map: Location chip; ui_common.css
// 4.25's .location-chip): where the player is, from the player view, over
// the map region's top left. On a site or travelling to one it is a button
// opening that site; elsewhere, only before the first trip, a plain span.
// A trip shows its arrival as the map writes a wait, the server's instant.
// @spec-link [[req_ui_sites_and_hardware]]
import { clockTime } from "../../format";
import type { PlayerLocation, Site } from "../../hardware";
import { fill, messages } from "../../messages";

const c = messages.map.chip;

/** Where the chip says the player is: its data-where, its words, its name and the site it opens. */
export interface ChipWords {
  // @spec-link [[rule_player_location]]
  readonly where: "elsewhere" | "site" | "travelling";
  readonly text: string;
  readonly name: string;
  readonly site: string | null;
}

/**
 * The chip's words from the player view (a site's label looked up by its
 * id). A button's name starts with its visible words; ", last known"
 * follows them while the data is not current. The span has no name.
 */
// @spec-link [[rule_player_location]]
export function chipWords(
  player: PlayerLocation,
  sites: readonly Site[],
  clock: string,
  stale: boolean,
): ChipWords {
  const label = (id: string) => sites.find((s) => s.id === id)?.label ?? id;
  const named = (words: string) =>
    fill(c.opens, { words: stale ? `${words}${c.lastKnown}` : words });
  if (player.travelling !== null) {
    const site = label(player.travelling);
    const time = player.arriving === null ? "" : clockTime(player.arriving, clock);
    return {
      where: "travelling",
      text: fill(c.travelling, { site, time }),
      name: named(fill(c.travellingName, { site, time })),
      site: player.travelling,
    };
  }
  if (player.site !== null) {
    const site = label(player.site);
    return {
      where: "site",
      text: fill(c.at, { site }),
      name: named(fill(c.at, { site })),
      site: player.site,
    };
  }
  return { where: "elsewhere", text: c.elsewhere, name: c.elsewhere, site: null };
}
</script>

<script setup lang="ts">
import { computed } from "vue";

defineOptions({ name: "LocationChip" });

const props = defineProps<{
  player: PlayerLocation;
  sites: readonly Site[];
  /** The game's instant: the arrival is on its day or another. */
  clock: string;
  stale: boolean;
}>();

const emit = defineEmits<{ open: [site: string] }>();

const words = computed(() => chipWords(props.player, props.sites, props.clock, props.stale));

function open(): void {
  if (words.value.site !== null) emit("open", words.value.site);
}
</script>

<template>
  <span
    v-if="words.site === null"
    class="location-chip"
    data-where="elsewhere"
    :data-stale="stale ? 'true' : undefined"
  >
    {{ words.text }}
  </span>
  <button
    v-else
    type="button"
    class="location-chip"
    :data-where="words.where"
    :data-stale="stale ? 'true' : undefined"
    :aria-label="words.name"
    @click="open"
  >
    {{ words.text }}
  </button>
</template>
