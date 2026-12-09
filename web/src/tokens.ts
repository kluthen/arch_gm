// Design tokens read at run time from ui_common.css's custom properties,
// for the few values code needs (a delay, a gap): never restated here, so
// Projection mode and the breakpoints apply to them too.

function token(name: string): string {
  return getComputedStyle(document.documentElement).getPropertyValue(name).trim();
}

/** A duration token ("300ms", "1.2s") in milliseconds; 0 when unset. */
export function tokenMs(name: string): number {
  const value = token(name);
  const amount = Number.parseFloat(value);
  if (Number.isNaN(amount)) {
    return 0;
  }
  return value.endsWith("ms") ? amount : value.endsWith("s") ? amount * 1000 : amount;
}

/** A length token in pixels ("4px"); 0 when unset. */
export function tokenPx(name: string): number {
  const amount = Number.parseFloat(token(name));
  return Number.isNaN(amount) ? 0 : amount;
}

/** A unitless token ("1.15", "40"); 0 when unset. */
export function tokenNumber(name: string): number {
  const amount = Number.parseFloat(token(name));
  return Number.isNaN(amount) ? 0 : amount;
}

/**
 * A length token in pixels, resolved by the browser: one written as a
 * calc() of other tokens (--map-head-h) included. Falls back to its
 * plain value where nothing is laid out.
 */
export function tokenLength(name: string): number {
  const probe = document.createElement("div");
  probe.style.position = "absolute";
  probe.style.visibility = "hidden";
  probe.style.width = "0";
  probe.style.height = `var(${name})`;
  document.body.appendChild(probe);
  const h = probe.getBoundingClientRect().height;
  probe.remove();
  return h > 0 ? h : tokenPx(name);
}
