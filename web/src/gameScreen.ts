// The game screen's one answer to whether this tab plays the game
// (specification_game_screen_modes), and what the screen gives every
// component it mounts (ui_game_screen_regions): the store, the mode, the
// connection's liveness, the speed, and the requests a component makes of
// the screen (show a tab, open a drawer). The mode is derived here and
// nowhere else; a component reads it, never the store's statuses, to show
// or remove its controls.
// @spec-link [[specification_game_screen_modes]]
// @spec-link [[ui_game_screen_regions]]
// @spec-link [[rule_watching_is_read_only]]
// @spec-link [[rule_tab_holds_its_game_by_lease]]
import { inject, type ComputedRef, type InjectionKey, type Ref } from "vue";
import type { SpeedTracker } from "./speed";
import type { GameModel, GameStore } from "./stores/game";

/** The game screen's mode: one at a time. */
export type Mode = "playing" | "watching" | "ended" | "reconnecting";

/** What the mode is derived from: the store's game status, connection status and lease. */
export type ModeInputs = Pick<GameModel, "status" | "connection" | "lease" | "state">;

/**
 * The screen's mode.
 * - ended: the game's status is ended.
 * - playing: this tab holds a lease the server accepted on the stream,
 *   the connection is live and the state has been read.
 * - reconnecting: this tab holds the lease and its connection is
 *   reconnecting or the server unreachable.
 * - watching: every other case (another client plays the game, it waits
 *   for its player, this tab has left or lost it, the screen loads).
 */
export function gameMode(m: ModeInputs): Mode {
  if (m.connection === "ended" || m.status === "ended" || m.state?.status === "ended") {
    return "ended";
  }
  if (m.lease !== null) {
    if (m.connection === "connected" && m.state !== null) return "playing";
    if (m.connection === "reconnecting" || m.connection === "unreachable") return "reconnecting";
  }
  return "watching";
}

/** Whether the connection is live: while it is not, a failed part's Try again is disabled. */
export function connectionLive(m: Pick<GameModel, "connection">): boolean {
  return m.connection === "connected";
}

/**
 * Whether a history chart waits for the connection (no reads, Try again
 * disabled): while it is not live, except in an ended game, whose history
 * stays readable with no connection to come.
 */
export function chartWaits(mode: Mode, live: boolean): boolean {
  return !live && mode !== "ended";
}

/** Whether the controls that change the game are in the DOM (enabled or not). */
export function controlsPresent(mode: Mode): boolean {
  return mode === "playing" || mode === "reconnecting";
}

/** The rail's tabs, in order. */
export const TABS = ["box", "costs", "customers", "alerts"] as const;
export type Tab = (typeof TABS)[number];

/**
 * What opened a tab: the screen passes a tab only this.
 * - box: the selected box (none: its empty state).
 * - customers: the segment to scroll to, and how the map activated it
 *   (a click moves focus to its heading; the map's keys leave it on the map).
 * - alerts: the rule to show, the firing rules, or a new rule on a box.
 */
export type TabRequest =
  | { readonly tab: "box"; readonly box?: string | null }
  | { readonly tab: "costs" }
  | {
      readonly tab: "customers";
      readonly segment?: string;
      readonly activation?: "click" | "keys";
    }
  | {
      readonly tab: "alerts";
      readonly rule?: string;
      readonly firing?: boolean;
      readonly newRuleOn?: string;
    };

export type Drawer = "briefing" | "glossary";

export interface GameScreen {
  readonly store: GameStore;
  readonly model: GameModel;
  readonly mode: ComputedRef<Mode>;
  readonly live: ComputedRef<boolean>;
  /** Shown data is marked not current: --stale-after without a frame since the connection dropped. */
  readonly stale: Readonly<Ref<boolean>>;
  readonly speed: SpeedTracker;
  /** The drawer open, if any. */
  readonly drawer: Readonly<Ref<Drawer | null>>;
  /** Shows a tab: what a component asks instead of switching it itself. */
  showTab(request: TabRequest): void;
  /**
   * Opens a drawer, or closes it when it is the open one; Escape or
   * Close gives focus back to the opener.
   */
  toggleDrawer(drawer: Drawer, opener: HTMLElement | null): void;
  /** Leave game: sends leave once, then goes to the games list (or the result). */
  leave(): Promise<void>;
}

export const gameScreenKey: InjectionKey<GameScreen> = Symbol("game screen");

/** The game screen a component is mounted in. */
export function useGameScreen(): GameScreen {
  const screen = inject(gameScreenKey);
  if (screen === undefined) throw new Error("not inside the game screen");
  return screen;
}
