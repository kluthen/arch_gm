// The API client and the stream reader (chunk 6a).
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { ApiError, Unreachable, getGame, getNotices, joinGame } from "../src/api/client";
import {
  StreamFollower,
  forgetLease,
  keepLease,
  openStream,
  parseEvents,
  readLease,
  reconnectDelay,
  type FollowEvents,
  type StreamAttempt,
} from "../src/api/stream";
import type { StreamMessage } from "../src/api/types.gen";

const encoder = new TextEncoder();

/** body streams the chunks as a response body. */
function body(...chunks: string[]): ReadableStream<Uint8Array> {
  return new ReadableStream({
    start(controller) {
      for (const c of chunks) controller.enqueue(encoder.encode(c));
      controller.close();
    },
  });
}

const json = (status: number, document: unknown) =>
  new Response(JSON.stringify(document), {
    status,
    headers: { "Content-Type": "application/json" },
  });

const refusal = (status: number, code: string, path?: string) =>
  json(status, { api: 1, code, message: `refused ${code}`, ...(path ? { path } : {}) });

const hello = { type: "hello", seq: 1, tick: 0 };
const frame = (tick: number, status = "running") => ({ type: "frame", seq: 2, tick, status });

async function collect(stream: AsyncIterable<StreamMessage>): Promise<unknown[]> {
  const out: unknown[] = [];
  for await (const m of stream) out.push(m);
  return out;
}

afterEach(() => {
  vi.unstubAllGlobals();
  vi.useRealTimers();
  sessionStorage.clear();
});

describe("the client", () => {
  // @test-link [[module_ui_api_client]]
  it("reads a refusal's error document into an ApiError", async () => {
    const fetch = vi.fn(async () => refusal(400, "invalid_params", "scenario"));
    vi.stubGlobal("fetch", fetch);
    const err = await joinGame("g1").catch((e: unknown) => e);
    expect(err).toBeInstanceOf(ApiError);
    expect(err).toMatchObject({ status: 400, code: "invalid_params", path: "scenario" });
    expect((err as ApiError).message).toBe("refused invalid_params");
    expect(fetch).toHaveBeenCalledTimes(1); // never sent again by itself
  });

  it("gives an ApiError without a code when no error document comes", async () => {
    vi.stubGlobal("fetch", async () => new Response("bad gateway", { status: 502 }));
    const err = await getGame("g1").catch((e: unknown) => e);
    expect(err).toBeInstanceOf(ApiError);
    expect(err).toMatchObject({ status: 502, code: undefined, path: undefined });
  });

  // @test-link [[module_ui_api_client]]
  it("gives Unreachable when no answer comes", async () => {
    vi.stubGlobal("fetch", async () => {
      throw new TypeError("network error");
    });
    await expect(getGame("g1")).rejects.toBeInstanceOf(Unreachable);
  });

  // @test-link [[module_ui_api_client]]
  it("joins with a lease and reads the player view only", async () => {
    const fetch = vi.fn(async (...args: [string, RequestInit?]) => {
      void args;
      return json(200, { api: 1, lease: "ab" });
    });
    vi.stubGlobal("fetch", fetch);
    await joinGame("g 1");
    await getGame("g1");
    await getNotices("g1", 41);
    await getNotices("g1");
    expect(fetch.mock.calls.map((c) => c[0])).toEqual([
      "/v1/games/g%201/join",
      "/v1/games/g1",
      "/v1/games/g1/notices?since=41",
      "/v1/games/g1/notices",
    ]);
    expect(fetch.mock.calls[0]?.[1]).toMatchObject({ method: "POST", body: '{"lease":true}' });
    expect(fetch.mock.calls.some((c) => c[0].includes("view="))).toBe(false);
  });
});

describe("parseEvents", () => {
  it("yields each event's data, across chunks and line endings", async () => {
    const events = [
      "event: hello\nid: 1\ndata: ",
      '{"type":"hello","seq":1,"tick":0}\n',
      "\n: a comment\n\r\nevent: frame\r\nid: 2\r\ndata: ",
      '{"type":"frame","seq":2,"tick":5}\r',
      "\r",
      'data: {"type":"speed",\ndata: "seq":3,"tick":5}\n\n',
      'data: {"type":"unfinished"}\n',
    ];
    expect(await collect(parseEvents(body(...events)))).toEqual([
      { type: "hello", seq: 1, tick: 0 },
      { type: "frame", seq: 2, tick: 5 },
      { type: "speed", seq: 3, tick: 5 },
    ]);
  });
});

describe("openStream", () => {
  // @test-link [[rule_tab_holds_its_game_by_lease]]
  it("opens the stream with this tab's lease and reads its messages", async () => {
    const fetch = vi.fn(async (...args: [string, RequestInit?]) => {
      void args;
      return new Response(body(`data: ${JSON.stringify(hello)}\n\n`), { status: 200 });
    });
    vi.stubGlobal("fetch", fetch);
    const attempt = await openStream("g1", "00ff", new AbortController().signal);
    expect(fetch.mock.calls[0]?.[0]).toBe("/v1/games/g1/stream?lease=00ff");
    expect(attempt.outcome).toBe("accepted");
    if (attempt.outcome === "accepted") expect(await collect(attempt.messages)).toEqual([hello]);
  });

  it("reads a refused stream's code", async () => {
    vi.stubGlobal("fetch", async () => refusal(409, "no_such_lease"));
    const attempt = await openStream("g1", "00ff", new AbortController().signal);
    expect(attempt).toMatchObject({ outcome: "refused", error: { code: "no_such_lease" } });
  });

  it("tells an unreachable server", async () => {
    vi.stubGlobal("fetch", async () => {
      throw new TypeError("network error");
    });
    const attempt = await openStream("g1", null, new AbortController().signal);
    expect(attempt).toEqual({ outcome: "unreachable" });
  });
});

describe("this tab's lease", () => {
  // @test-link [[rule_tab_holds_its_game_by_lease]]
  it("is kept in session storage by game id, and forgotten", () => {
    expect(readLease("g1")).toBeNull();
    keepLease("g1", "00ff");
    expect(sessionStorage.getItem("archgm.lease.g1")).toBe("00ff");
    expect(readLease("g1")).toBe("00ff");
    expect(readLease("g2")).toBeNull();
    forgetLease("g1");
    expect(readLease("g1")).toBeNull();
  });
});

/** A stream the test feeds message by message, then ends or breaks. */
class FedStream implements AsyncIterable<StreamMessage> {
  private queue: StreamMessage[] = [];
  private finish: "end" | "error" | null = null;
  private wake: (() => void) | null = null;

  push(m: object) {
    this.queue.push(m as StreamMessage);
    this.wake?.();
  }
  end() {
    this.finish = "end";
    this.wake?.();
  }
  error() {
    this.finish = "error";
    this.wake?.();
  }
  async *[Symbol.asyncIterator]() {
    for (;;) {
      const m = this.queue.shift();
      if (m !== undefined) {
        yield m;
        continue;
      }
      if (this.finish === "end") return;
      if (this.finish === "error") throw new Error("stream broke");
      await new Promise<void>((resolve) => (this.wake = resolve));
    }
  }
}

/** A follower on a scripted server, with every event it reported. */
function follower(answers: (() => StreamAttempt)[], lease: string | null = null) {
  const log: string[] = [];
  const opened: { at: number; lease: string | null }[] = [];
  const events: FollowEvents = {
    attempting: () => log.push("attempting"),
    connected: (c) => log.push(`connected ${c}`),
    message: (m, c) => log.push(`message ${m.type} ${c}`),
    dropped: (c) => log.push(`dropped ${c}`),
    failed: (kind, next, error) =>
      log.push(`failed ${kind}${error ? ` ${error.code}` : ""} next +${next - Date.now()}`),
    refused: (error) => log.push(`refused ${error.code}`),
    ended: () => log.push("ended"),
  };
  const forget = vi.fn();
  const f = new StreamFollower("g1", events, {
    open: async (_id, l) => {
      opened.push({ at: Date.now(), lease: l });
      const next = answers.shift();
      if (next === undefined) return { outcome: "unreachable" };
      return next();
    },
    lease: () => lease,
    forget,
  });
  return { f, log, opened, forget };
}

const unreachable = (): StreamAttempt => ({ outcome: "unreachable" });
const refused =
  (code: string, status = 409) =>
  (): StreamAttempt => ({
    outcome: "refused",
    error: new ApiError(status, code as ApiError["code"], code),
  });
const accepted = (s: FedStream) => (): StreamAttempt => ({ outcome: "accepted", messages: s });

describe("the reconnection schedule", () => {
  beforeEach(() => {
    vi.useFakeTimers({ now: 0 });
  });

  it("waits 0, 1, 2, 4 and 8 seconds, then every 10 seconds", () => {
    expect([0, 1, 2, 3, 4, 5, 6, 50].map(reconnectDelay)).toEqual([
      0, 1000, 2000, 4000, 8000, 10000, 10000, 10000,
    ]);
  });

  // @test-link [[rule_ui_shows_connection_loss]]
  it("retries an unreachable server on the schedule, without end", async () => {
    const { f, opened, log } = follower([]);
    f.start();
    await vi.advanceTimersByTimeAsync(60_000);
    expect(opened.map((o) => o.at)).toEqual([
      0, 1000, 3000, 7000, 15000, 25000, 35000, 45000, 55000,
    ]);
    expect(log).toContain("failed unreachable next +1000");
    f.stop();
    await vi.advanceTimersByTimeAsync(60_000);
    expect(opened).toHaveLength(9);
  });

  it("goes on after a server error or shutting_down", async () => {
    const { f, opened, log } = follower([
      refused("internal_error", 500),
      refused("shutting_down", 503),
    ]);
    f.start();
    await vi.advanceTimersByTimeAsync(3500);
    expect(opened.map((o) => o.at)).toEqual([0, 1000, 3000]);
    expect(log.filter((l) => l.startsWith("failed"))).toEqual([
      "failed error internal_error next +1000",
      "failed error shutting_down next +2000",
      "failed unreachable next +4000",
    ]);
    f.stop();
  });

  it("keeps the schedule's step on a retry now", async () => {
    const { f, opened, log } = follower([]);
    f.start(); // fails at 0, next at 1000
    await vi.advanceTimersByTimeAsync(1000); // fails at 1000, next at 3000
    await vi.advanceTimersByTimeAsync(500);
    f.retryNow(); // fails at 1500: the countdown restarts at the same step
    await vi.advanceTimersByTimeAsync(0);
    expect(log.at(-1)).toBe("failed unreachable next +2000");
    await vi.advanceTimersByTimeAsync(2000);
    expect(opened.map((o) => o.at)).toEqual([0, 1000, 1500, 3500]);
    f.stop();
  });

  for (const code of ["no_such_lease", "no_such_game", "forbidden_origin"]) {
    it(`stops on ${code}`, async () => {
      const { f, opened, log, forget } = follower([refused(code)], "00ff");
      f.start();
      await vi.advanceTimersByTimeAsync(60_000);
      expect(opened).toEqual([{ at: 0, lease: "00ff" }]);
      expect(log.at(-1)).toBe(`refused ${code}`);
      expect(forget).toHaveBeenCalledTimes(code === "no_such_lease" ? 1 : 0);
    });
  }

  it("reconnects at once after a drop, then on the schedule", async () => {
    const first = new FedStream();
    const second = new FedStream();
    const { f, opened, log } = follower([accepted(first), unreachable, accepted(second)]);
    f.start();
    await vi.advanceTimersByTimeAsync(0);
    first.push(hello);
    await vi.advanceTimersByTimeAsync(2000);
    first.end(); // ended without its end message: a drop
    await vi.advanceTimersByTimeAsync(0);
    expect(log).toContain("dropped 1");
    await vi.advanceTimersByTimeAsync(1000);
    expect(opened.map((o) => o.at)).toEqual([0, 2000, 3000]);
    expect(log.at(-1)).toBe("connected 2");
    second.push(hello);
    second.push({ type: "end", seq: 2, tick: 9 });
    second.end();
    await vi.advanceTimersByTimeAsync(60_000);
    expect(log.slice(-2)).toEqual(["message end 2", "ended"]);
    expect(opened).toHaveLength(3);
  });

  // @test-link [[module_ui_stream_reader]]
  it("drops a running game's stream silent for 5 seconds", async () => {
    const s = new FedStream();
    const { f, log } = follower([accepted(s), accepted(new FedStream())]);
    f.start();
    await vi.advanceTimersByTimeAsync(0);
    s.push(frame(10));
    await vi.advanceTimersByTimeAsync(4900);
    s.push(frame(20)); // each message restarts the 5 seconds
    await vi.advanceTimersByTimeAsync(4900);
    expect(log).not.toContain("dropped 1");
    await vi.advanceTimersByTimeAsync(100);
    expect(log).toContain("dropped 1");
    await vi.advanceTimersByTimeAsync(1); // a timer set at 0 inside another runs 1 ms later
    expect(log.at(-1)).toBe("connected 2");
    f.stop();
  });

  it("does not drop a stopped game's silent stream", async () => {
    const s = new FedStream();
    const { f, log } = follower([accepted(s)]);
    f.start();
    await vi.advanceTimersByTimeAsync(0);
    f.setStatus("running");
    s.push(frame(10, "stopped"));
    await vi.advanceTimersByTimeAsync(60_000);
    expect(log).not.toContain("dropped 1");
    f.setStatus("running"); // a read says it runs again
    await vi.advanceTimersByTimeAsync(5000);
    expect(log).toContain("dropped 1");
    f.stop();
  });

  // @test-link [[rule_ui_shows_connection_loss]]
  it("drops a stream that errors", async () => {
    const s = new FedStream();
    const { f, log } = follower([accepted(s)]);
    f.start();
    await vi.advanceTimersByTimeAsync(0);
    s.error();
    await vi.advanceTimersByTimeAsync(0);
    expect(log).toContain("dropped 1");
    f.stop();
  });
});
