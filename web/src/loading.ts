// A skeleton frame's late line (ui_common.css 2, .loading-line): "Loading…"
// once --skeleton-label-after has passed without data.
import { onBeforeUnmount, ref, watch, type Ref, type WatchSource } from "vue";
import { tokenMs } from "./tokens";

/** True while loading has lasted longer than --skeleton-label-after. */
export function useLateLoading(loading: WatchSource<boolean>): Ref<boolean> {
  const late = ref(false);
  let timer: ReturnType<typeof setTimeout> | undefined;
  watch(
    loading,
    (now) => {
      clearTimeout(timer);
      late.value = false;
      if (now) {
        timer = setTimeout(() => (late.value = true), tokenMs("--skeleton-label-after"));
      }
    },
    { immediate: true },
  );
  onBeforeUnmount(() => clearTimeout(timer));
  return late;
}
