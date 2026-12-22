// The UI's stream reader: a game's player stream read through fetch (so a
// refused stream's error document can be read), its drop detection, the
// reconnection schedule, and this tab's lease.
// @spec-link [[rule_closing_the_browser_leaves_the_game]]
import { ApiError, apiError } from "./client";
import type { StreamMessage } from "./types.gen";

// --- This tab's lease -------------------------------------------------

const leaseKey = (gameId: string) => `archgm.lease.${gameId}`;

/** readLease is this tab's lease for the game, if it holds one. */
// @spec-link [[rule_tab_holds_its_game_by_lease]]
export function readLease(gameId: string): string | null {
  return sessionStorage.getItem(leaseKey(gameId));
}

/** keepLease stores the lease a join with a lease answered. */
// @spec-link [[rule_tab_holds_its_game_by_lease]]
export function keepLease(gameId: string, lease: string): void {
  sessionStorage.setItem(leaseKey(gameId), lease);
}

/** forgetLease removes this tab's lease for the game. */
export function forgetLease(gameId: string): void {
  sessionStorage.removeItem(leaseKey(gameId));
}

// --- Reading the stream -----------------------------------------------

/**
 * parseEvents reads a body of server-sent events and yields each event's
 * data as a stream message, in order. Comments, ids and event names are
 * skipped: the message's own type says what it is.
 */
export async function* parseEvents(
  body: ReadableStream<Uint8Array>,
): AsyncGenerator<StreamMessage, void, undefined> {
  const reader = body.getReader();
  const decoder = new TextDecoder();
  let pending = "";
  let data: string[] = [];
  let lastWasCR = false;
  try {
    for (;;) {
      const { value, done } = await reader.read();
      if (done) return; // an event not ended by its blank line is dropped
      let chunk = decoder.decode(value, { stream: true });
      if (lastWasCR && chunk.startsWith("\n")) chunk = chunk.slice(1);
      lastWasCR = chunk.endsWith("\r");
      const lines = (pending + chunk).split(/\r\n|\r|\n/);
      pending = lines.pop() ?? "";
      for (const line of lines) {
        if (line === "") {
          if (data.length > 0) {
            yield JSON.parse(data.join("\n")) as StreamMessage;
            data = [];
          }
          continue;
        }
        if (line.startsWith(":")) continue;
        const colon = line.indexOf(":");
        const field = colon < 0 ? line : line.slice(0, colon);
        let text = colon < 0 ? "" : line.slice(colon + 1);
        if (text.startsWith(" ")) text = text.slice(1);
        if (field === "data") data.push(text);
      }
    }
  } finally {
    reader.releaseLock();
  }
}

/** What an attempt to open a stream ended with. */
export type StreamAttempt =
  | { outcome: "accepted"; messages: AsyncIterable<StreamMessage> }
  | { outcome: "refused"; error: ApiError }
  | { outcome: "unreachable" };

/**
 * openStream opens the game's player stream, holding this tab's lease
 * when it has one.
 */
// @spec-link [[module_ui_stream_reader]]
export async function openStream(
  gameId: string,
  lease: string | null,
  signal: AbortSignal,
): Promise<StreamAttempt> {
  let url = `/v1/games/${encodeURIComponent(gameId)}/stream`;
  if (lease !== null) url += `?lease=${encodeURIComponent(lease)}`;
  let response: Response;
  try {
    response = await fetch(url, {
      headers: { Accept: "text/event-stream" },
      cache: "no-store",
      signal,
    });
  } catch (err) {
    if (signal.aborted) throw err;
    return { outcome: "unreachable" };
  }
  if (!response.ok) return { outcome: "refused", error: await apiError(response) };
  if (response.body === null) {
    return { outcome: "refused", error: new ApiError(response.status, undefined, "empty stream") };
  }
  return { outcome: "accepted", messages: parseEvents(response.body) };
}

// --- Following a game -------------------------------------------------

/** The waits before each attempt after a drop, in milliseconds. */
export const RECONNECT_DELAYS_MS = [0, 1000, 2000, 4000, 8000] as const;
/** The wait between attempts once the schedule has grown. */
export const RECONNECT_CEILING_MS = 10_000;
/** A running game's stream silent this long has dropped. */
export const STALL_MS = 5_000;

/** reconnectDelay is the wait before the attempt after `failures` failed ones. */
// @spec-link [[rule_ui_shows_connection_loss]]
export function reconnectDelay(failures: number): number {
  return RECONNECT_DELAYS_MS[failures] ?? RECONNECT_CEILING_MS;
}

/** The refusals after which no attempt is made again. */
export const STOPPING_CODES = ["no_such_lease", "no_such_game", "forbidden_origin"] as const;

/** What a follower tells its consumer. */
export interface FollowEvents {
  /** An attempt is running. */
  attempting(): void;
  /** A connection's stream was accepted; its messages follow. */
  connected(connection: number): void;
  /** A message of the connection, in order. */
  message(message: StreamMessage, connection: number): void;
  /** The connection's stream ended or errored before the game's end. */
  dropped(connection: number): void;
  /**
   * An attempt failed: no answer at all (unreachable) or an answer the
   * schedule goes on after (error). The next attempt runs at nextAttemptAt
   * (milliseconds, as Date.now()).
   */
  failed(kind: "unreachable" | "error", nextAttemptAt: number, error?: ApiError): void;
  /** An attempt was refused with a stopping code; attempts stop. */
  refused(error: ApiError): void;
  /** The stream ended after its end message; attempts stop. */
  ended(): void;
}

/** What a follower needs besides its game: overridable for tests. */
export interface FollowOptions {
  open?: typeof openStream;
  lease?: (gameId: string) => string | null;
  forget?: (gameId: string) => void;
  now?: () => number;
}

/**
 * StreamFollower keeps a game's stream open: it opens it, detects its
 * drop (its end, an error, or 5 s without a message while the game runs),
 * and reconnects on the schedule until stopped, refused with a stopping
 * code, or the game's end.
 */
export class StreamFollower {
  private readonly open: typeof openStream;
  private readonly lease: (gameId: string) => string | null;
  private readonly forget: (gameId: string) => void;
  private readonly now: () => number;

  private generation = 0; // bumped by each attempt and by stop
  private connection = 0;
  private failures = 0; // failed attempts since the last accepted one or drop
  private manual = false; // the running attempt is a retry-now
  private controller: AbortController | null = null;
  private retryTimer: ReturnType<typeof setTimeout> | null = null;
  private stallTimer: ReturnType<typeof setTimeout> | null = null;
  private running = false;
  private live = false; // a connection is accepted and being read
  private stopped = true;

  constructor(
    private readonly gameId: string,
    private readonly events: FollowEvents,
    options: FollowOptions = {},
  ) {
    this.open = options.open ?? openStream;
    this.lease = options.lease ?? readLease;
    this.forget = options.forget ?? forgetLease;
    this.now = options.now ?? Date.now;
  }

  /** start makes the first attempt at once. */
  start(): void {
    this.stopped = false;
    this.failures = 0;
    void this.attempt();
  }

  /** retryNow runs an attempt at once, keeping the schedule's step. */
  retryNow(): void {
    if (this.stopped || this.live) return;
    void this.attempt(true);
  }

  /** stop closes the stream and makes no further attempt. */
  stop(): void {
    this.stopped = true;
    this.generation++;
    this.close();
    this.clearRetry();
  }

  /**
   * setStatus tells the follower the game's status as a read gave it, so
   * a running game's silent stream counts as dropped.
   */
  setStatus(status: string): void {
    this.running = status === "running";
    this.armStall();
  }

  private close(): void {
    this.live = false;
    this.controller?.abort();
    this.controller = null;
    this.clearStall();
  }

  private clearRetry(): void {
    if (this.retryTimer !== null) clearTimeout(this.retryTimer);
    this.retryTimer = null;
  }

  private clearStall(): void {
    if (this.stallTimer !== null) clearTimeout(this.stallTimer);
    this.stallTimer = null;
  }

  private armStall(): void {
    this.clearStall();
    if (!this.live || !this.running) return;
    const generation = this.generation;
    this.stallTimer = setTimeout(() => {
      if (generation === this.generation && this.live) this.drop(generation);
    }, STALL_MS);
  }

  private schedule(delay: number): void {
    this.clearRetry();
    this.retryTimer = setTimeout(() => {
      this.retryTimer = null;
      void this.attempt();
    }, delay);
  }

  private fail(kind: "unreachable" | "error", error?: ApiError): void {
    // A retry-now's failure keeps the schedule's step; any other moves it on.
    if (!this.manual) this.failures++;
    const delay = reconnectDelay(this.failures);
    this.schedule(delay);
    this.events.failed(kind, this.now() + delay, error);
  }

  // @spec-link [[rule_ui_shows_connection_loss]]
  private drop(generation: number): void {
    if (generation !== this.generation || this.stopped) return;
    const connection = this.connection;
    this.generation++;
    this.close();
    this.failures = 0;
    this.events.dropped(connection);
    this.schedule(reconnectDelay(0));
  }

  private async attempt(manual = false): Promise<void> {
    this.clearRetry();
    this.close();
    this.manual = manual;
    const generation = ++this.generation;
    const controller = new AbortController();
    this.controller = controller;
    this.events.attempting();
    let attempt: StreamAttempt;
    try {
      attempt = await this.open(this.gameId, this.lease(this.gameId), controller.signal);
    } catch {
      return; // aborted by stop or by a newer attempt
    }
    if (generation !== this.generation) return;
    if (attempt.outcome === "unreachable") {
      this.fail("unreachable");
      return;
    }
    if (attempt.outcome === "refused") {
      const code = attempt.error.code;
      if (code !== undefined && (STOPPING_CODES as readonly string[]).includes(code)) {
        if (code === "no_such_lease") this.forget(this.gameId);
        this.stop();
        this.events.refused(attempt.error);
        return;
      }
      this.fail("error", attempt.error);
      return;
    }
    this.failures = 0;
    this.live = true;
    this.running = false; // until this connection's frames or a read say so
    const connection = ++this.connection;
    this.events.connected(connection);
    this.armStall();
    let ended = false;
    try {
      for await (const message of attempt.messages) {
        if (generation !== this.generation) return;
        if (message.type === "frame" || message.type === "speed") {
          this.running = message.status === "running";
        }
        if (message.type === "end") ended = true;
        this.armStall();
        this.events.message(message, connection);
      }
    } catch {
      // a stream that errors has dropped, as one that ends
    }
    if (generation !== this.generation) return;
    if (ended) {
      this.forget(this.gameId);
      this.stop();
      this.events.ended();
      return;
    }
    this.drop(generation);
  }
}
