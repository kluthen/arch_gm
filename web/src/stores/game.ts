// The UI's model of one game: fed by the stream, and re-read on every
// connection (flows/connection, Connecting), so that it ends as if the
// stream had never been cut. It holds only what the server sent: it
// computes no game figure, availability or condition.
// @spec-link [[rule_hardware_rev_moves_on_known_change]]
// @spec-link [[req_player_view]]
// @spec-link [[specification_ui_v05_store_slices]]
import { reactive } from "vue";
import { boxOf } from "../boxes";
import { applyDurability, courierArrived } from "../durability";
import * as api from "../api/client";
import { requestError, type ApiError, type Unreachable } from "../api/client";
import { StreamFollower, forgetLease, readLease, type FollowOptions } from "../api/stream";
import type {
  Actions,
  AlertLog,
  AlertMessage,
  Alerts,
  EndMessage,
  FrameMessage,
  HelloMessage,
  Ledger,
  LedgerMessage,
  Listing,
  NoticeMessage,
  Notices,
  SpeedMessage,
  State,
  StreamMessage,
} from "../api/types.gen";

/** Where the store's connection to its game stands. */
export type ConnectionStatus =
  | "connecting"
  | "connected"
  | "reconnecting"
  | "unreachable"
  | "left"
  | "not_found"
  | "ended"
  | "wrong_address";

/**
 * The parts the store reads on every connection: its read parts, never
 * the hardware parts of the asset inventory (hardware.ts's HardwarePart).
 */
export type Part = "state" | "alerts" | "actions" | "notices" | "alertLog" | "ledger";
export const PARTS: readonly Part[] = [
  "state",
  "alerts",
  "actions",
  "notices",
  "alertLog",
  "ledger",
];

/** A part's read: never read yet, in flight, read, or failed with its error. */
export type PartStatus =
  | { status: "idle" }
  | { status: "loading" }
  | { status: "loaded" }
  | { status: "failed"; error: ApiError | Unreachable };

/**
 * A journal's row: an entry as its journal's read gave it (with its index
 * n), or as the stream sent it (n null until a read replaces it).
 */
type Row<E extends { n: number; time: string }> = Omit<E, "n" | "time"> & {
  n: number | null;
  time: string;
};
export type NoticeRow = Row<api.NoticeEntry>;
export type LedgerRow = Row<api.LedgerEntry>;
export type AlertLogRow = Row<api.AlertLogEntry>;

/** The game's status: the server's, from frames, speed messages and reads. */
export type GameStatus = FrameMessage["status"];

// @spec-link [[entity_ui_game_store]]
export interface GameModel {
  id: string;
  connection: ConnectionStatus;
  /** When the next attempt runs (as Date.now()), while unreachable. */
  nextAttemptAt: number | null;
  /** This tab's lease for the game, if it holds one. */
  lease: string | null;
  hello: HelloMessage | null;
  /** The player view as last read, updated by frames, speed and action messages since. */
  state: State | null;
  status: GameStatus | null;
  frame: FrameMessage | null;
  speed: SpeedMessage | null;
  notices: NoticeRow[];
  alertLog: AlertLogRow[];
  ledger: LedgerRow[];
  alerts: Alerts | null;
  actions: Actions | null;
  result: EndMessage["result"] | null;
  parts: Record<Part, PartStatus>;
  /** The selection, a box or a site, one at a time: at most one of the two is set. */
  selectedBox: string | null;
  selectedSite: string | null;
}

/** The reads the store makes; the API client's by default. */
export interface GameReads {
  getGame(id: string): Promise<State>;
  getAlerts(id: string): Promise<Alerts>;
  getActions(id: string): Promise<Actions>;
  getNotices(id: string, since?: number): Promise<Notices>;
  getAlertLog(id: string, since?: number): Promise<AlertLog>;
  getLedger(id: string, since?: number): Promise<Ledger>;
  /**
   * The games listing, read with the state for the game's status: the
   * state document says only running or ended, and a stopped game's
   * stream sends no frame to say it is stopped.
   */
  listGames?(): Promise<Listing>;
}

/** What a listener of the store hears: each stream message once applied, each read once done. */
export interface StoreListener {
  /** A message the store applied, with its game time. */
  message?(m: StreamMessage, time: string): void;
  /** A part's read was applied (the state, the alert rules…). */
  read?(part: Part): void;
}

export interface GameStoreOptions {
  reads?: GameReads;
  follow?: FollowOptions;
  lease?: (gameId: string) => string | null;
  forget?: (gameId: string) => void;
}

type Journal = "notices" | "alertLog" | "ledger";

/** A part's cut-off: which stream messages a read already holds. */
type Cutoff =
  | { kind: "none" } // no read holds them: every message applies
  | { kind: "tick"; from: number } // state: messages at or after the tick apply
  | { kind: "after"; tick: number } // journal: messages after the tick apply
  | { kind: "rules"; since: Map<string, number> }; // alert rules: per rule

interface PartRun {
  reading: number; // the read in flight's number, 0 when none
  again: boolean; // a message called for the part while it was read: read once more
  buffer: StreamMessage[];
  cutoff: Cutoff;
}

/** The notices that re-read the state and the actions listing: an offer's answers come and go with it. */
const LISTING_REREADS: ReadonlySet<string> = new Set([
  "offer_received",
  "offer_accepted",
  "offer_declined",
  "offer_lapsed",
  "segment_activated",
  "account_renewed",
  "account_lost",
]);

/**
 * The notices that re-read the state alone: a completion and a billing
 * batch (the costs block), an outlook, customers won or lost (a
 * segment's counts by source and the next 30 days' revenue), and a push's
 * announcement or start (its objective's dates, MS v0.4 §12.3 item 21).
 */
const STATE_REREADS: ReadonlySet<string> = new Set([
  "action_completed",
  "billing",
  "renewal_upcoming",
  "customers_won",
  "customers_lost",
  "marketing_push_announced",
  "marketing_push_started",
  // A continuous policy's shipping chip and its "Shipping stopped since" line come from the state.
  "shipping_stopped",
  "shipping_caught_up",
]);

/**
 * v0.5's durability notices that start or end a run, a test or a restore,
 * or change a box, its copies or its data (ux D518): the state and the
 * listing are read again, with what the listing offers. A restore's pause
 * and resumption are not here: the frames carry them.
 */
// @spec-link [[specification_ui_v05_durability_slices]]
export const DURABILITY_REREADS: ReadonlySet<string> = new Set([
  "backup_failed",
  "test_finished",
  "restore_started",
  "restore_finished",
  "restore_failed",
  "box_encrypted",
  "data_lost",
  "region_outage",
]);

/**
 * v0.4's hardware notices, outcomes of the player's actions: each changes
 * the inventory, the player's place or a repair ticket, and with them what
 * the listing offers, so the state and the listing are read again.
 */
export const HARDWARE_REREADS: ReadonlySet<string> = new Set([
  "arrived_on_site",
  "parts_delivered",
  "part_swapped",
  "part_installed",
  "line_installed",
  "rebuild_started",
  "rebuild_finished",
  "rebuild_failed",
  "reinstall_finished",
  "action_failed",
  "ticket_opened",
  "ticket_updated",
  "ticket_resolved",
]);

/** The game day of an instant, in UTC: frames that cross 00:00 UTC differ. */
function utcDay(instant: string): number {
  return Math.floor(Date.parse(instant) / 86_400_000);
}

/** The parts a stream message updates. */
function partsOf(m: StreamMessage): Part[] {
  switch (m.type) {
    case "frame":
    case "speed":
    case "action":
      return ["state"];
    case "notice":
      return ["notices"];
    case "ledger":
      return ["ledger"];
    case "alert":
      return ["alerts", "alertLog"];
    default:
      return [];
  }
}

/** The tick of an instant, at one tick per game second from the start. */
function tickOf(start: string, instant: string): number {
  return Math.round((Date.parse(instant) - Date.parse(start)) / 1000);
}

/** The instant of a tick, at one tick per game second from the start. */
function instantOf(start: string, tick: number): string {
  return new Date(Date.parse(start) + tick * 1000).toISOString().replace(".000Z", "Z");
}

/**
 * GameStore follows one game: start opens its stream and keeps it open,
 * every accepted connection re-reads the state, the alert rules, the
 * actions listing and the journals, and stop closes it.
 */
// @spec-link [[entity_ui_game_store]]
export class GameStore {
  readonly model: GameModel;
  private readonly reads: GameReads;
  private readonly follower: StreamFollower;
  private readonly forget: (gameId: string) => void;
  private readonly listeners = new Set<StoreListener>();

  private connection = 0; // the accepted connection being read
  private readSeq = 0;
  private runs = {} as Record<Part, PartRun>;
  /** The latest tick a message was received for, per connection. */
  private latestTick = new Map<number, number>();
  /** The connection on which each journal's read last succeeded. */
  private readOn: Partial<Record<Journal, number>> = {};
  /** The hardware_rev of the latest frame received on the connection, frames its cut-off drops included. */
  private latestRev: number | undefined = undefined;
  /** Whether a frame carrying a hardware_rev has passed the state's cut-off on the connection. */
  private revApplied = false;
  /** The frames received whose hardware_rev differs from the frame received before them. */
  private revMoved = new WeakSet<FrameMessage>();
  /** readListing's callers, each waiting for a listing read begun after its call (readSeq above from). */
  private listingWaiters: { from: number; done: (loaded: boolean) => void }[] = [];

  constructor(id: string, options: GameStoreOptions = {}) {
    this.reads = options.reads ?? api;
    this.forget = options.forget ?? forgetLease;
    const lease = options.lease ?? readLease;
    this.model = reactive<GameModel>({
      id,
      connection: "connecting",
      nextAttemptAt: null,
      lease: lease(id),
      hello: null,
      state: null,
      status: null,
      frame: null,
      speed: null,
      notices: [],
      alertLog: [],
      ledger: [],
      alerts: null,
      actions: null,
      result: null,
      parts: {
        state: { status: "idle" },
        alerts: { status: "idle" },
        actions: { status: "idle" },
        notices: { status: "idle" },
        alertLog: { status: "idle" },
        ledger: { status: "idle" },
      },
      selectedBox: null,
      selectedSite: null,
    }) as GameModel;
    this.resetRuns();
    this.follower = new StreamFollower(
      id,
      {
        attempting: () => {
          if (this.model.connection === "unreachable") this.model.nextAttemptAt = null;
        },
        connected: (c) => this.connected(c),
        message: (m, c) => this.receive(m, c),
        dropped: () => this.dropped(),
        failed: (kind, next) => {
          this.model.connection = kind === "unreachable" ? "unreachable" : "reconnecting";
          this.model.nextAttemptAt = kind === "unreachable" ? next : null;
        },
        refused: (error) => void this.refused(error),
        ended: () => {
          this.model.connection = "ended";
          this.model.lease = null;
        },
      },
      { lease: () => this.model.lease, forget: this.forget, ...options.follow },
    );
  }

  /** start opens the game's stream. */
  start(): void {
    this.follower.start();
  }

  /** stop closes the stream; the store keeps what it holds. */
  stop(): void {
    this.follower.stop();
    this.connection = 0;
  }

  /** retryNow runs a connection attempt at once (Retry now). */
  retryNow(): void {
    this.follower.retryNow();
  }

  /**
   * play follows the game again holding the lease a join with a lease
   * just answered (Join game, Join again): the stream is reopened with it.
   */
  play(lease: string): void {
    this.follower.stop();
    this.connection = 0;
    // A read made with no connection and still in flight is ignored: the
    // new connection reads its part.
    this.resetRuns();
    this.model.lease = lease;
    this.model.connection = "connecting";
    this.follower.start();
  }

  /** listen adds a listener; the function it returns removes it. */
  listen(listener: StoreListener): () => void {
    this.listeners.add(listener);
    return () => this.listeners.delete(listener);
  }

  /** selectBox selects a box of the map, or none: any site is deselected. */
  selectBox(id: string | null): void {
    this.model.selectedBox = id;
    this.model.selectedSite = null;
  }

  /** selectSite selects a site, or none: any box is deselected. */
  selectSite(id: string | null): void {
    this.model.selectedSite = id;
    this.model.selectedBox = null;
  }

  /**
   * reread reads a part again on the current connection (Try again, or a
   * re-read a message calls for): its messages wait while the read is in
   * flight, then apply or drop by the read's cut-off. With no connection,
   * it reads once with no stream when none comes (Game left, an ended
   * game), and nothing while one is on its way, since that one reads the
   * part (screens/game, A Failed Part's Try Again).
   */
  reread(part: Part): void {
    if (this.connection === 0 && !this.noConnectionComes()) return;
    // A read of the part in flight is not restarted: the part is read once
    // more when it lands, however many messages called for it meanwhile.
    const run = this.runs[part];
    if (run.reading !== 0) {
      run.again = true;
      return;
    }
    void this.read(part, this.connection);
  }

  /**
   * readListing reads the actions listing again for a form showing an
   * instant the listing computes from the time of asking (the repair
   * ticket form's expected-by): it answers once a read begun after its
   * call lands, true when it was read, false when it failed; never with a
   * read already in flight, whose answer may be minutes old. With no
   * connection, the next connection's read of the listing answers it.
   */
  readListing(): Promise<boolean> {
    const from = this.readSeq;
    const answered = new Promise<boolean>((done) => this.listingWaiters.push({ from, done }));
    this.reread("actions");
    return answered;
  }

  /** A listing read seq has landed: it answers every readListing call made before it began. */
  private listingRead(seq: number, loaded: boolean): void {
    const waiting = this.listingWaiters;
    this.listingWaiters = waiting.filter((w) => w.from >= seq);
    for (const w of waiting) if (w.from < seq) w.done(loaded);
  }

  /**
   * readOpening reads the state again after the opening read failed: no
   * connection waits for that read, whatever the connection's status.
   */
  readOpening(): void {
    void this.read("state", this.connection);
  }

  /** No connection comes: the game was left, or has ended. */
  private noConnectionComes(): boolean {
    const m = this.model;
    return (
      m.connection === "left" ||
      m.connection === "ended" ||
      m.status === "ended" ||
      m.state?.status === "ended"
    );
  }

  // --- Connections ----------------------------------------------------

  private resetRuns(): void {
    for (const p of PARTS) {
      this.runs[p] = { reading: 0, again: false, buffer: [], cutoff: { kind: "none" } };
    }
  }

  private connected(connection: number): void {
    this.connection = connection;
    this.latestTick.set(connection, -1);
    this.latestRev = undefined;
    this.revApplied = false;
    this.resetRuns();
    const reads = PARTS.map((p) => this.read(p, connection));
    void Promise.all(reads).then(() => {
      if (connection !== this.connection) return;
      if (this.model.connection === "ended" || this.model.connection === "left") return;
      if (this.model.state?.status === "ended") {
        this.ended();
        return;
      }
      this.model.connection = "connected";
      this.model.nextAttemptAt = null;
    });
  }

  // @spec-link [[rule_ui_shows_connection_loss]]
  private dropped(): void {
    this.connection = 0;
    this.model.connection = "reconnecting";
  }

  private ended(): void {
    this.stop();
    this.model.connection = "ended";
    this.forget(this.model.id);
    this.model.lease = null;
  }

  private async refused(error: ApiError): Promise<void> {
    this.connection = 0;
    switch (error.code) {
      case "no_such_game":
        this.model.connection = "not_found";
        return;
      case "forbidden_origin":
        this.model.connection = "wrong_address";
        return;
      case "no_such_lease":
        this.model.lease = null;
        await this.left();
        return;
    }
  }

  /**
   * left shows the game as left: the state is read once more first, and
   * if it finds the game ended the game ends instead; if another client
   * now plays it, the game is watched (flows/leave-and-watch, Opening a
   * Game: With a lease).
   */
  // @spec-link [[rule_ui_shows_connection_loss]]
  private async left(): Promise<void> {
    try {
      const [state, status] = await Promise.all([
        this.reads.getGame(this.model.id),
        this.liveStatus(),
      ]);
      this.model.state = state;
      this.notify({ read: "state" });
      if (state.status === "ended" || status === "ended") {
        this.ended();
        return;
      }
      if (status !== null) this.model.status = status;
      if (status === "running") {
        this.model.connection = "connecting";
        this.follower.start();
        return;
      }
    } catch {
      // a failed read shows Game left over the last state held
    }
    this.model.connection = "left";
  }

  /** The game's status in the games listing; null when it is not listed or not read. */
  private async liveStatus(): Promise<GameStatus | null> {
    if (this.reads.listGames === undefined) return null;
    try {
      const listing = await this.reads.listGames();
      const entry = listing.games.find((g) => g.id === this.model.id);
      const status = entry?.status;
      return status === "stopped" || status === "running" || status === "ended" ? status : null;
    } catch {
      // the state's read decides; the frames and speed messages give the status
      return null;
    }
  }

  private notify(event: { read: Part } | { message: StreamMessage; time: string }): void {
    for (const listener of this.listeners) {
      if ("read" in event) listener.read?.(event.read);
      else listener.message?.(event.message, event.time);
    }
  }

  // --- Reads ------------------------------------------------------------

  /** since is the tick a journal is read from, or undefined for all of it. */
  // @spec-link [[rule_ui_rereads_journals_on_connect]]
  private since(journal: Journal): number | undefined {
    const on = this.readOn[journal];
    if (on === undefined) return undefined;
    const tick = (this.latestTick.get(on) ?? 0) - 1;
    return tick > 0 ? tick : undefined;
  }

  // @spec-link [[specification_ui_connection_reads]]
  private async read(part: Part, connection: number): Promise<void> {
    const run = this.runs[part];
    const seq = ++this.readSeq;
    run.reading = seq;
    this.model.parts[part] = { status: "loading" };
    const id = this.model.id;
    const current = () => connection === this.connection && run === this.runs[part];
    try {
      let cutoff: Cutoff;
      switch (part) {
        case "state": {
          const [state, status] = await Promise.all([this.reads.getGame(id), this.liveStatus()]);
          if (!current()) return;
          this.model.state = state;
          if (status !== null && status !== "ended") this.model.status = status;
          cutoff = { kind: "tick", from: state.tick };
          break;
        }
        case "alerts": {
          const alerts = await this.reads.getAlerts(id);
          if (!current()) return;
          this.model.alerts = alerts;
          const start = this.startInstant();
          const since = new Map<string, number>();
          for (const rule of alerts.alerts) {
            since.set(rule.rule, start === null ? -1 : tickOf(start, rule.since));
          }
          cutoff = { kind: "rules", since };
          break;
        }
        case "actions": {
          const actions = await this.reads.getActions(id);
          if (!current()) return;
          this.model.actions = actions;
          cutoff = { kind: "none" };
          break;
        }
        default: {
          const since = this.since(part);
          const entries = await this.journal(part, since);
          if (!current()) return;
          this.replaceJournal(part, since, entries);
          this.readOn[part] = connection;
          const last = entries.at(-1);
          if (last !== undefined) cutoff = { kind: "after", tick: last.tick };
          else if (since !== undefined) cutoff = { kind: "after", tick: since };
          else cutoff = { kind: "none" };
        }
      }
      if (run.reading !== seq) return;
      run.cutoff = cutoff;
      this.model.parts[part] = { status: "loaded" };
      if (part === "actions") this.listingRead(seq, true);
      this.notify({ read: part });
      if (part === "state") this.statusChanged();
    } catch (err) {
      if (!current() || run.reading !== seq) return;
      // A failed read has no cut-off: its part's messages apply as they come.
      this.model.parts[part] = { status: "failed", error: requestError(err) };
      if (part === "actions") this.listingRead(seq, false);
    }
    run.reading = 0;
    const buffered = run.buffer;
    run.buffer = [];
    for (const m of buffered) this.applyTo(part, m);
    // Called for while in flight: read once more, unless a buffered
    // message has already started that read.
    if (run.again && current()) {
      run.again = false;
      if (run.reading === 0) void this.read(part, connection);
    }
  }

  private async journal(journal: Journal, since: number | undefined) {
    const id = this.model.id;
    switch (journal) {
      case "notices":
        return (await this.reads.getNotices(id, since)).notices;
      case "alertLog":
        return (await this.reads.getAlertLog(id, since)).alert_log;
      case "ledger":
        return (await this.reads.getLedger(id, since)).ledger;
    }
  }

  /** replaceJournal makes a journal's read the truth for every tick it covers. */
  // @spec-link [[rule_ui_rereads_journals_on_connect]]
  private replaceJournal(
    journal: Journal,
    since: number | undefined,
    entries: (api.NoticeEntry | api.AlertLogEntry | api.LedgerEntry)[],
  ): void {
    const keep = <R extends { tick: number }>(rows: R[]) =>
      since === undefined ? [] : rows.filter((r) => r.tick < since);
    const sorted = [...entries].sort((a, b) => a.n - b.n);
    switch (journal) {
      case "notices":
        this.model.notices = [...keep(this.model.notices), ...(sorted as api.NoticeEntry[])];
        return;
      case "alertLog":
        this.model.alertLog = [...keep(this.model.alertLog), ...(sorted as api.AlertLogEntry[])];
        return;
      case "ledger":
        this.model.ledger = [...keep(this.model.ledger), ...(sorted as api.LedgerEntry[])];
        return;
    }
  }

  // --- Stream messages --------------------------------------------------

  private startInstant(): string | null {
    return this.model.hello?.start ?? this.model.state?.start ?? null;
  }

  private receive(m: StreamMessage, connection: number): void {
    if (connection !== this.connection) return;
    const latest = this.latestTick.get(connection) ?? -1;
    if (m.tick > latest) this.latestTick.set(connection, m.tick);
    if (m.type === "hello") {
      this.model.hello = m;
      return;
    }
    if (m.type === "end") {
      this.model.result = m.result;
      this.model.status = "ended";
      this.ended();
      return;
    }
    if (m.type === "frame" && m.hardware_rev !== undefined) {
      // Compared on arrival, before the cut-off: a frame the state's read
      // already holds still sets the latest hardware_rev received.
      if (this.latestRev !== undefined && m.hardware_rev !== this.latestRev) this.revMoved.add(m);
      this.latestRev = m.hardware_rev;
    }
    for (const part of partsOf(m)) {
      const run = this.runs[part];
      if (run.reading !== 0) run.buffer.push(m);
      else this.applyTo(part, m);
    }
  }

  /** applyTo applies a message to one part when its cut-off lets it. */
  // @spec-link [[specification_ui_connection_reads]]
  private applyTo(part: Part, m: StreamMessage): void {
    const cutoff = this.runs[part].cutoff;
    switch (cutoff.kind) {
      case "tick":
        if (m.tick < cutoff.from) return;
        break;
      case "after":
        if (m.tick <= cutoff.tick) return;
        break;
      case "rules":
        if (m.type === "alert") {
          const since = cutoff.since.get(m.rule);
          if (since !== undefined && m.tick <= since) {
            // The read already holds the change, but it came live on this
            // connection: a listener still hears it (a firing's attention),
            // and a firing still re-reads the state for the rules holding x1.
            if (part === "alerts") {
              if (m.state === "firing") this.reread("state");
              this.notify({ message: m, time: this.time(m.tick) });
            }
            return;
          }
        }
        break;
    }
    switch (m.type) {
      case "frame":
        return this.applyFrame(m);
      case "speed":
        return this.applySpeed(m);
      case "action":
        return this.applyAction(m);
      case "notice":
        return this.applyNotice(m);
      case "ledger":
        return this.applyLedger(m);
      case "alert":
        if (part === "alerts") {
          this.applyRule(m);
          this.notify({ message: m, time: this.time(m.tick) });
          return;
        }
        return this.applyAlertLog(m);
    }
  }

  private applyFrame(m: FrameMessage): void {
    const before = this.model.state?.time ?? this.model.frame?.time ?? null;
    this.model.frame = m;
    this.model.status = m.status;
    if (this.model.state !== null) this.overlayFrame(this.model.state, m, before);
    this.notify({ message: m, time: m.time });
    this.statusChanged();
    // The daily batch may issue invoices and move the next 30 days without
    // booking anything: the state is read again once the clock passes 00:00 UTC.
    if (before !== null && utcDay(m.time) > utcDay(before)) this.reread("state");
    this.hardwareRev(m);
  }

  /** A frame's figures laid over the state the store holds, and the reads a durability change calls for. */
  // @spec-link [[specification_ui_v05_durability_slices]]
  private overlayFrame(state: State, m: FrameMessage, before: string | null): void {
    state.tick = m.tick;
    state.time = m.time;
    state.customers = m.customers;
    state.mrr = m.mrr;
    state.cash = m.cash;
    state.unbilled = m.unbilled;
    for (const segment of state.segments) {
      const customers = m.segments[segment.id];
      if (customers !== undefined) segment.customers = customers;
      // A segment's MRR is the business figure <segment>.mrr, once a frame carries it.
      const mrr = frameFigure(m, `${segment.id}.mrr`);
      if (typeof mrr === "string") segment.mrr = mrr;
    }
    for (const objective of m.objectives) {
      const held = state.objectives.find((o) => o.index === objective.index);
      if (held !== undefined) held.status = objective.status;
    }
    const moved = applyDurability(state.durability, m.durability);
    // A run or a restore began or ended since the last read, or a courier
    // brought a disk: the state and the listing are read again.
    if (moved || (before !== null && courierArrived(state.durability, before, m.time))) {
      this.reread("state");
      this.reread("actions");
    }
  }

  /**
   * hardwareRev reads the state and the listing again when the hardware
   * the player can know has changed: on the connection's first frame with
   * a hardware_rev past the opening read's cut-off, whatever its value (a
   * change between that read and the frame is never missed), then on each
   * frame whose hardware_rev differs from the one received before it.
   */
  // @spec-link [[specification_ui_v04_store_slices]]
  private hardwareRev(m: FrameMessage): void {
    if (m.hardware_rev === undefined) return;
    const first = !this.revApplied;
    this.revApplied = true;
    if (!first && !this.revMoved.has(m)) return;
    this.reread("state");
    this.reread("actions");
  }

  private applySpeed(m: SpeedMessage): void {
    this.model.speed = m;
    this.model.status = m.status;
    if (this.model.state !== null) {
      this.model.state.until = m.until;
      this.model.state.held_by = [...m.held_by];
    }
    this.notify({ message: m, time: this.time(m.tick) });
    this.statusChanged();
  }

  /** statusChanged routes a stopped game this tab played to Game left. */
  private statusChanged(): void {
    if (this.model.status !== "stopped" || this.model.lease === null) return;
    this.stop();
    this.forget(this.model.id);
    this.model.lease = null;
    void this.left();
  }

  private applyAction(m: StreamMessage & { type: "action" }): void {
    const box = m.target === undefined ? undefined : boxOf(this.model.state, m.target);
    if (box !== undefined && m.up_at !== undefined && m.started_tick !== undefined) {
      box.action = {
        kind: m.kind,
        up_at: m.up_at,
        started_tick: m.started_tick,
        done_tick: m.done_tick ?? m.started_tick,
        ...(m.size !== undefined ? { size: m.size } : {}),
      };
    }
    // A rule set is applied without an alert message unless it fires at
    // once: the rules are read again to list it (flows/alerts, Applied).
    if (m.kind === "alert_set") this.reread("alerts");
    this.reread("actions");
    // A resize changes the costs block; a trip says in the state where the
    // player is travelling and when they arrive.
    if (m.kind === "resize" || m.kind === "go_on_site") this.reread("state");
  }

  private time(tick: number): string {
    const start = this.startInstant();
    return start === null ? "" : instantOf(start, tick);
  }

  private applyNotice(m: NoticeMessage): void {
    const { type: _type, seq: _seq, ...entry } = m;
    void _type;
    void _seq;
    this.model.notices.push({ ...entry, n: null, time: this.time(m.tick) } as NoticeRow);
    // An action's start and completion change the listing (flows/act-on-a-box,
    // Progress and Completion); its completion removes its progress at once,
    // before the state's read confirms it.
    if (m.kind === "action_started" || m.kind === "action_completed") this.reread("actions");
    if (m.kind === "action_completed") this.completed(m);
    if (
      LISTING_REREADS.has(m.kind ?? "") ||
      HARDWARE_REREADS.has(m.kind ?? "") ||
      DURABILITY_REREADS.has(m.kind ?? "")
    ) {
      this.reread("state");
      this.reread("actions");
    }
    if (STATE_REREADS.has(m.kind ?? "")) this.reread("state");
  }

  /** completed removes the progress of the action a completion notice names. */
  private completed(m: NoticeMessage): void {
    const fields = (m as { fields?: { name?: string; value?: unknown }[] }).fields ?? [];
    const target = fields.find((f) => f.name === "target")?.value;
    const box = typeof target === "string" ? boxOf(this.model.state, target) : undefined;
    if (box !== undefined) box.action = null;
  }

  private applyLedger(m: LedgerMessage): void {
    const { type: _type, seq: _seq, ...entry } = m;
    void _type;
    void _seq;
    this.model.ledger.push({ ...entry, n: null, time: this.time(m.tick) });
    // A refund or an offer's payment is booked outside a billing batch.
    this.reread("state");
  }

  private applyAlertLog(m: AlertMessage): void {
    const { type: _type, seq: _seq, ...entry } = m;
    void _type;
    void _seq;
    this.model.alertLog.push({ ...entry, n: null, time: this.time(m.tick) });
  }

  private applyRule(m: AlertMessage): void {
    // An alert that fires at x1 changes no speed, so no speed message lists
    // the rules now holding it: the state, which does, is read again.
    if (m.state === "firing") this.reread("state");
    const alerts = this.model.alerts;
    if (alerts === null) return;
    const at = alerts.alerts.findIndex((r) => r.rule === m.rule);
    if (m.state === "deleted") {
      if (at >= 0) alerts.alerts.splice(at, 1);
      return;
    }
    const rule = alerts.alerts[at];
    if (rule === undefined) {
      this.reread("alerts"); // a rule set elsewhere: the read lists it
      return;
    }
    rule.state = m.state;
    rule.acknowledged = m.state === "acknowledged";
    rule.observed = m.value;
    rule.since = this.time(m.tick);
  }
}

// --- Reading v0.3's slices ------------------------------------------------------
// What every screen reads of the game the same way (specification_ui_v03_store_slices):
// the server's values, looked up, never derived.

/**
 * A business figure a frame carries as a top-level key named by its
 * observable ("bakeries.mrr", "bakeries.tickets", "social"); undefined
 * when that frame does not carry it.
 */
export function frameFigure(
  frame: FrameMessage | null,
  observable: string,
): string | number | undefined {
  if (frame === null) return undefined;
  const value = (frame as unknown as Readonly<Record<string, unknown>>)[observable];
  return typeof value === "string" || typeof value === "number" ? value : undefined;
}

/**
 * A signal's latest value (`<segment>.tickets`, `social`) from the latest
 * frame; null until a frame has carried it: not yet known, never 0.
 */
// @spec-link [[rule_ui_holds_no_rule]]
export function signalValue(model: Pick<GameModel, "frame">, observable: string): number | null {
  const value = frameFigure(model.frame, observable);
  return typeof value === "number" ? value : null;
}

/** A segment's MRR: the frames' `<segment>.mrr` once one carries it, the state's before. */
// @spec-link [[rule_ui_holds_no_rule]]
export function segmentMrr(
  model: Pick<GameModel, "frame" | "state">,
  segment: string,
): string | null {
  const value = frameFigure(model.frame, `${segment}.mrr`);
  if (typeof value === "string") return value;
  return model.state?.segments.find((s) => s.id === segment)?.mrr ?? null;
}

export type Segment = State["segments"][number];
export type Account = NonNullable<Segment["accounts"]>[number];

/**
 * The account a receivable, an objective or a notice names, by its
 * segment's and its own id, from its contract segment's accounts: a lost
 * one included; undefined when the state does not hold it.
 */
// @spec-link [[specification_ui_v03_store_slices]]
export function accountOf(
  state: Pick<State, "segments"> | null,
  segment: string,
  account: string,
): Account | undefined {
  return state?.segments.find((s) => s.id === segment)?.accounts?.find((a) => a.id === account);
}

export type Offer = State["offers"][number];

/** The offers open now, as sent: those whose status is open. */
export function openOffers(state: Pick<State, "offers"> | null): Offer[] {
  return (state?.offers ?? []).filter((o) => o.status === "open");
}

export type ActionEntry = Actions["actions"][number];

/**
 * The actions listing's entries of one target kind: box entries feed the
 * Box tab, offer entries (accept and decline) the Offers tab, site entries
 * the Site tab, part entries the part's row; an entry of another kind is
 * shown nowhere.
 */
export function listingEntries(
  actions: Actions | null,
  targetKind: "box" | "offer" | "site" | "part",
): ActionEntry[] {
  return (actions?.actions ?? []).filter((a) => a.target_kind === targetKind);
}
