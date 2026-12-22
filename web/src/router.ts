// The UI's own router over the browser's History API, on Vue alone
// (ui_app_routes): every screen has its address, opened directly, reloaded
// and followed by Back and Forward. The server answers any path outside
// /v1/ that names none of the UI's files with the UI's page, so the path
// in the address bar is always the one to show.
import { readonly, shallowReactive, type Component } from "vue";
import BriefingView from "./views/BriefingView.vue";
import GameView from "./views/GameView.vue";
import HomeView from "./views/HomeView.vue";
import NotFoundView from "./views/NotFoundView.vue";
import ResultView from "./views/ResultView.vue";

export type Route =
  | { readonly name: "home" }
  | { readonly name: "briefing"; readonly scenario: string }
  | { readonly name: "game"; readonly game: string }
  | { readonly name: "result"; readonly game: string }
  | { readonly name: "not-found" };

export type RouteName = Route["name"];

/**
 * The router table, a shared list: each screen's view is registered here
 * by the work that builds that screen. A route with no view yet shows an
 * empty page. Each entry is a function so the table is read at render time.
 */
export const views: { readonly [K in RouteName]?: () => Component } = {
  home: () => HomeView,
  briefing: () => BriefingView,
  game: () => GameView,
  result: () => ResultView,
  "not-found": () => NotFoundView,
};

/** One path segment, decoded; null when it is empty or malformed. */
function segment(raw: string | undefined): string | null {
  if (raw === undefined || raw === "") {
    return null;
  }
  try {
    return decodeURIComponent(raw);
  } catch {
    // A malformed escape names no game or scenario.
    return null;
  }
}

/** The route a path names: /, /scenarios/{id}, /games/{id}, /games/{id}/result. */
// @spec-link [[ui_app_routes]]
export function matchPath(pathname: string): Route {
  if (pathname === "/") {
    return { name: "home" };
  }
  const parts = pathname.split("/").slice(1);
  const [first, id, last] = parts;
  const value = segment(id);
  if (value !== null && first === "scenarios" && parts.length === 2) {
    return { name: "briefing", scenario: value };
  }
  if (value !== null && first === "games" && parts.length === 2) {
    return { name: "game", game: value };
  }
  if (value !== null && first === "games" && parts.length === 3 && last === "result") {
    return { name: "result", game: value };
  }
  return { name: "not-found" };
}

/** The path of a route. */
export function pathOf(route: Route): string {
  switch (route.name) {
    case "home":
      return "/";
    case "briefing":
      return `/scenarios/${encodeURIComponent(route.scenario)}`;
    case "game":
      return `/games/${encodeURIComponent(route.game)}`;
    case "result":
      return `/games/${encodeURIComponent(route.game)}/result`;
    case "not-found":
      return window.location.pathname;
  }
}

interface ShellState {
  /** The route shown. */
  route: Route;
  /** Whether it was reached by a move inside the app, not by a load. */
  moved: boolean;
  /** Whether a forbidden_origin refusal has replaced the app. */
  wrongAddress: boolean;
}

const state = shallowReactive<ShellState>({
  route: matchPath(window.location.pathname),
  moved: false,
  wrongAddress: false,
});

/** The shell's state: the route shown, how it was reached, Wrong address. */
export const shell = readonly(state);

/** Shows the path the address bar now holds, after a move. */
function follow(): void {
  state.route = matchPath(window.location.pathname);
  state.moved = true;
}

/**
 * What runs before any move inside the app away from the page shown: the
 * game screen's leave while its tab plays the game (flows/leave-and-watch,
 * Leaving: In-app navigation). The move waits for it. A guard runs once:
 * it is removed before it runs.
 */
type Guard = () => Promise<void>;
let guard: Guard | null = null;

/** Sets the guard of the page shown; the function it returns removes it. */
export function setLeaveGuard(g: Guard): () => void {
  guard = g;
  return () => {
    if (guard === g) guard = null;
  };
}

/** Runs the guard, if any, then the move. */
function guarded(move: () => void): void {
  const g = guard;
  if (g === null) {
    move();
    return;
  }
  guard = null;
  void g().finally(move);
}

/** Moves to a path inside the app, with a history entry unless replace. */
export function navigate(path: string, options: { replace?: boolean } = {}): void {
  guarded(() => {
    if (options.replace === true) {
      window.history.replaceState(null, "", path);
    } else {
      window.history.pushState(null, "", path);
    }
    follow();
    window.scrollTo(0, 0);
  });
}

/** Back and Forward: the address bar has moved; the page follows once the guard ran. */
// @spec-link [[ui_app_routes]]
function popped(): void {
  guarded(follow);
}

/**
 * A link's click inside the app: a move without a page load. A click with
 * a modifier, or another button, is left to the browser (a new tab).
 */
export function followLink(event: MouseEvent, path: string): void {
  if (
    event.defaultPrevented ||
    event.button !== 0 ||
    event.metaKey ||
    event.ctrlKey ||
    event.shiftKey ||
    event.altKey
  ) {
    return;
  }
  event.preventDefault();
  navigate(path);
}

/** Follows the browser's Back and Forward; returns what stops it. */
export function startRouter(): () => void {
  state.route = matchPath(window.location.pathname);
  window.addEventListener("popstate", popped);
  return () => window.removeEventListener("popstate", popped);
}

/**
 * Replaces the whole app with the Wrong address page, on a forbidden_origin
 * refusal: every request from this address would be refused, so nothing
 * is tried again.
 */
// @spec-link [[ui_app_routes]]
export function showWrongAddress(): void {
  state.wrongAddress = true;
}
