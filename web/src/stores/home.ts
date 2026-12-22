// The UI's home store: the server's games and scenarios as the server
// lists them, the games kept current every 5 seconds while the page is
// visible.
import { reactive } from "vue";
import * as api from "../api/client";
import {
  requestError,
  type ApiError,
  type GameSummary,
  type ScenarioSummary,
  type Unreachable,
} from "../api/client";
import { readLease } from "../api/stream";
import type { Listing, Scenarios } from "../api/types.gen";

/** A listing's read: in flight, read, or failed with its error. */
export type ListingStatus =
  | { status: "loading" }
  | { status: "loaded" }
  | { status: "failed"; error: ApiError | Unreachable };

export interface HomeModel {
  /** The games, being played first, then waiting for their player, then ended. */
  games: GameSummary[];
  gamesStatus: ListingStatus;
  /** Whether the games listing was read once: its list is the last one read. */
  gamesRead: boolean;
  scenarios: ScenarioSummary[];
  scenariosStatus: ListingStatus;
  /** Whether the scenarios listing was read once. */
  scenariosRead: boolean;
}

/** The reads the store makes; the API client's by default. */
export interface HomeReads {
  listGames(): Promise<Listing>;
  listScenarios(): Promise<Scenarios>;
}

export interface HomeStoreOptions {
  reads?: HomeReads;
  lease?: (gameId: string) => string | null;
  /** The page's document, for its visibility. */
  document?: Document;
}

/** The games listing's refresh period while the page is visible. */
export const GAMES_REFRESH_MS = 5_000;

const STATUS_ORDER: Record<GameSummary["status"], number> = { running: 0, stopped: 1, ended: 2 };

/** byHomeOrder orders games: by status, then latest created, then id. */
// @spec-link [[entity_ui_home_store]]
export function byHomeOrder(a: GameSummary, b: GameSummary): number {
  return (
    STATUS_ORDER[a.status] - STATUS_ORDER[b.status] ||
    (a.created < b.created ? 1 : a.created > b.created ? -1 : 0) ||
    (a.id < b.id ? -1 : a.id > b.id ? 1 : 0)
  );
}

/**
 * HomeStore reads the games on entering home, then every 5 seconds while
 * the page is visible and at once when it becomes visible again; the
 * scenarios once, and again only on demand.
 */
export class HomeStore {
  readonly model: HomeModel;
  private readonly reads: HomeReads;
  private readonly lease: (gameId: string) => string | null;
  private readonly document: Document;
  private timer: ReturnType<typeof setInterval> | null = null;
  private gamesSeq = 0;
  private scenariosSeq = 0;
  private readonly onVisibility = () => this.visibilityChanged();

  constructor(options: HomeStoreOptions = {}) {
    this.reads = options.reads ?? api;
    this.lease = options.lease ?? readLease;
    this.document = options.document ?? document;
    this.model = reactive<HomeModel>({
      games: [],
      gamesStatus: { status: "loading" },
      gamesRead: false,
      scenarios: [],
      scenariosStatus: { status: "loading" },
      scenariosRead: false,
    }) as HomeModel;
  }

  /** enter starts home's reads; leave stops them. */
  enter(): void {
    this.document.addEventListener("visibilitychange", this.onVisibility);
    void this.readScenarios();
    if (this.visible()) {
      void this.readGames();
      this.startTimer();
    }
  }

  leave(): void {
    this.document.removeEventListener("visibilitychange", this.onVisibility);
    this.stopTimer();
    this.gamesSeq++;
    this.scenariosSeq++;
  }

  /** isMine tells whether this tab holds the game's lease. */
  // @spec-link [[rule_tab_holds_its_game_by_lease]]
  isMine(gameId: string): boolean {
    return this.lease(gameId) !== null;
  }

  /** readGames reads the games listing, replacing games in place by id. */
  // @spec-link [[entity_ui_home_store]]
  async readGames(): Promise<void> {
    const seq = ++this.gamesSeq;
    try {
      const listing = await this.reads.listGames();
      if (seq !== this.gamesSeq) return;
      const held = new Map(this.model.games.map((g) => [g.id, g]));
      this.model.games = listing.games
        .map((g) => {
          const game = held.get(g.id);
          return game === undefined ? { ...g } : Object.assign(game, g);
        })
        .sort(byHomeOrder);
      this.model.gamesStatus = { status: "loaded" };
      this.model.gamesRead = true;
    } catch (err) {
      if (seq !== this.gamesSeq) return;
      this.model.gamesStatus = { status: "failed", error: requestError(err) };
    }
  }

  /** readScenarios reads the scenarios listing (on entering, or on demand). */
  async readScenarios(): Promise<void> {
    const seq = ++this.scenariosSeq;
    this.model.scenariosStatus = { status: "loading" };
    try {
      const listing = await this.reads.listScenarios();
      if (seq !== this.scenariosSeq) return;
      this.model.scenarios = listing.scenarios;
      this.model.scenariosStatus = { status: "loaded" };
      this.model.scenariosRead = true;
    } catch (err) {
      if (seq !== this.scenariosSeq) return;
      this.model.scenariosStatus = { status: "failed", error: requestError(err) };
    }
  }

  /** Stops the 5-second cycle while the page's attempts run, server unreachable. */
  pause(): void {
    this.document.removeEventListener("visibilitychange", this.onVisibility);
    this.stopTimer();
  }

  private visible(): boolean {
    return this.document.visibilityState === "visible";
  }

  private visibilityChanged(): void {
    if (this.visible()) {
      void this.readGames();
      this.startTimer();
    } else {
      this.stopTimer();
    }
  }

  private startTimer(): void {
    this.stopTimer();
    this.timer = setInterval(() => void this.readGames(), GAMES_REFRESH_MS);
  }

  private stopTimer(): void {
    if (this.timer !== null) clearInterval(this.timer);
    this.timer = null;
  }
}

let shared: HomeStore | undefined;

/**
 * The page's home store, one for the page's life: the briefing shows at
 * once a scenario home has already read.
 */
export function homeStore(): HomeStore {
  shared ??= new HomeStore();
  return shared;
}
