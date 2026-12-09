// The ranges of ui_common.css 1.10 that code needs, for the few things CSS
// alone cannot fold: how many segments' local times the clock shows in
// Projection mode, and Leave game's size at compact.
import { onBeforeUnmount, readonly, ref, type Ref } from "vue";

/** True while the media query matches; follows resizes while mounted. */
function useMedia(media: string): Readonly<Ref<boolean>> {
  const query = window.matchMedia(media);
  const matches = ref(query.matches);
  const update = (event: MediaQueryListEvent) => (matches.value = event.matches);
  query.addEventListener("change", update);
  onBeforeUnmount(() => query.removeEventListener("change", update));
  return readonly(matches);
}

/** True at the wide range (bp-wide and over). */
export const useWide = () => useMedia("(min-width: 1920px)");

/** True at the compact range (under bp-standard). */
export const useCompact = () => useMedia("(max-width: 1439.98px)");
