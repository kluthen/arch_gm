// The game screen's one answer to whether this tab plays the game
// (specification_game_screen_modes), and what the screen gives every
// component it mounts (ui_game_screen_regions): the store, the mode, what
// a failed part's Try again waits with, the speed, and the requests a component makes of
// the screen (show a tab, open a drawer). The mode is derived here and
// nowhere else; a component reads it, never the store's statuses, to show
// or remove its controls.
import { inject, type ComputedRef, type InjectionKey, type Ref } from "vue";
import { messages } from "./messages";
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
// @spec-link [[specification_game_screen_modes]]
// @spec-link [[rule_watching_is_read_only]]
// @spec-link [[rule_tab_holds_its_game_by_lease]]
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

/**
 * What a failed part's Try again waits with (screens/game, A Failed Part's
 * Try Again), the same for every part, history charts included: the hint's
 * words while a connection is on its way, since that connection reads the
 * part ("Connecting…" until every read of the connection has answered,
 * "Reconnecting…" while reconnecting or the server is unreachable); null
 * when it reads: connected, in Game left, and in an ended game whatever
 * the connection's status.
 */
// @spec-link [[specification_game_screen_modes]]
export function tryAgainWait(m: ModeInputs): string | null {
  if (gameMode(m) === "ended") return null;
  switch (m.connection) {
    case "connecting":
      return messages.connecting;
    case "reconnecting":
    case "unreachable":
      return messages.reconnecting;
    default:
      return null;
  }
}

/** The map's two views: the boxes with their lines, or the lanes along them. */
export type MapViewName = "boxes" | "lanes";

/** Whether the controls that change the game are in the DOM (enabled or not). */
// @spec-link [[specification_game_screen_modes]]
// @spec-link [[rule_watching_is_read_only]]
export function controlsPresent(mode: Mode): boolean {
  return mode === "playing" || mode === "reconnecting";
}

/**
 * The rail's tabs, in order: present in every game, with or without an
 * offer. The first one is labelled "Site" and shows the Site tab while a
 * site is selected, "Box" otherwise: one tab, one stored value.
 */
// @spec-link [[ui_game_screen_regions]]
export const TABS = ["box", "costs", "customers", "offers", "alerts"] as const;
export type Tab = (typeof TABS)[number];

/**
 * What opened a tab: the screen passes a tab only this.
 * - box: the selected box (none: its empty state), or the selected site
 *   (the first tab is then the Site tab).
 * - customers: the segment to scroll to, and how the map activated it
 *   (a click moves focus to its heading; the map's keys leave it on the map).
 * - offers: the offer to show, from a notice's Read the offer link.
 * - alerts: the rule to show, the firing rules, or a new rule on a box.
 */
export type TabRequest =
  | { readonly tab: "box"; readonly box?: string | null; readonly site?: string | null }
  | { readonly tab: "costs" }
  | {
      readonly tab: "customers";
      readonly segment?: string;
      readonly activation?: "click" | "keys";
    }
  | { readonly tab: "offers"; readonly offer?: string }
  | {
      readonly tab: "alerts";
      readonly rule?: string;
      readonly firing?: boolean;
      readonly newRuleOn?: string;
    };

export type Drawer = "briefing" | "glossary" | "suppliers";

/**
 * Where the Suppliers drawer opens: its top (the Suppliers button); a
 * repair ticket, shown and scrolled into view (a repair ticket row, a
 * ticket notice's Open in Suppliers); or a new repair ticket on a
 * supplier with a part chosen, its form open (a part row's Open repair
 * ticket), which sends nothing.
 */
// @spec-link [[specification_ui_v04_screen_slots]]
export type SuppliersRequest =
  | { readonly at: "top" }
  | { readonly at: "ticket"; readonly ticket: string }
  | { readonly at: "new"; readonly supplier: string; readonly part: string };

export interface GameScreen {
  readonly store: GameStore;
  readonly model: GameModel;
  readonly mode: ComputedRef<Mode>;
  /** A failed part's Try again waits with these words; null: it reads (tryAgainWait). */
  readonly wait: ComputedRef<string | null>;
  /** Shown data is marked not current: --stale-after without a frame since the connection dropped. */
  readonly stale: Readonly<Ref<boolean>>;
  readonly speed: SpeedTracker;
  /** The drawer open, if any. */
  readonly drawer: Readonly<Ref<Drawer | null>>;
  /** Where the Suppliers drawer was last asked to open. */
  readonly suppliers: Readonly<Ref<SuppliersRequest>>;
  /** Shows a tab: what a component asks instead of switching it itself. */
  // @spec-link [[ui_game_screen_regions]]
  showTab(request: TabRequest): void;
  /**
   * Opens a drawer, or closes it when it is the open one; Escape or
   * Close gives focus back to the opener.
   */
  toggleDrawer(drawer: Drawer, opener: HTMLElement | null): void;
  /**
   * Opens the Suppliers drawer at a target, or moves it there when it is
   * open: only the Suppliers button closes it. A component asks; it never
   * opens a drawer itself.
   */
  // @spec-link [[specification_ui_v04_screen_slots]]
  openSuppliers(request: SuppliersRequest, opener: HTMLElement | null): void;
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
