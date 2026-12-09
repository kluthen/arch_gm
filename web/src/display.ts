// Projection mode and its memory (screens/game, Top Bar: Projection
// toggle; ui_common.css 1.13): data-display="projection" on <html> while
// it is on, remembered per browser in localStorage under archgm.display.
// main.ts applies the stored value before the app mounts; the toggle on
// the game screen's top bar sets it.
// @spec-link [[rule_ui_legible_when_projected]]
import { readonly, ref } from "vue";

export type Display = "projection" | "default";

export const displayKey = "archgm.display";

/** The stored choice; the default when none is stored or storage is closed. */
export function storedDisplay(): Display {
  let stored: string | null;
  try {
    stored = window.localStorage.getItem(displayKey);
  } catch {
    // Storage refused (a private window's policy): the default display.
    stored = null;
  }
  return stored === "projection" ? "projection" : "default";
}

const current = ref<Display>("default");

/** The display in force. */
export const display = readonly(current);

/** Puts a display in force on the page, without storing it. */
export function applyDisplay(mode: Display): void {
  current.value = mode;
  if (mode === "projection") {
    document.documentElement.dataset.display = "projection";
  } else {
    delete document.documentElement.dataset.display;
  }
}

/**
 * Puts a display in force and remembers it for this browser. Returns
 * whether it was stored: when storage is refused, it holds for this page.
 */
export function setDisplay(mode: Display): boolean {
  applyDisplay(mode);
  try {
    window.localStorage.setItem(displayKey, mode);
    return true;
  } catch {
    return false;
  }
}
