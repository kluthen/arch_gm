// The game store on the golden streams (chunk 6b): recorded by archgm
// replay --stream from the short golden set's saves (make generate).
// @test-link [[entity_ui_game_store]]
// @test-link [[specification_ui_connection_reads]]
// @test-link [[rule_ui_rereads_journals_on_connect]]
// @test-link [[rule_ui_holds_no_rule]]
import { readFileSync, readdirSync } from "node:fs";
import { resolve } from "node:path";
import { ESLint } from "eslint";
import { describe, expect, it } from "vitest";
import { ApiError } from "../src/api/client";
import type { StreamAttempt } from "../src/api/stream";
import type {
  Actions,
  AlertLog,
  AlertMessage,
  Alerts,
  FrameMessage,
  HelloMessage,
  Ledger,
  LedgerMessage,
  NoticeMessage,
  Notices,
  State,
  StreamMessage,
} from "../src/api/types.gen";
import { GameStore, type GameReads } from "../src/stores/game";

// Vitest runs in web/ (its root), with happy-dom's page addresses.
const goldenDir = resolve(process.cwd(), "tests/golden") + "/";
const cases = readdirSync(goldenDir)
  .filter((f) => f.endsWith(".ndjson"))
  .map((f) => f.replace(/\.ndjson$/, ""));

function golden(name: string): StreamMessage[] {
  return readFileSync(goldenDir + name + ".ndjson", "utf8")
    .split("\n")
    .filter((l) => l !== "")
    .map((l) => JSON.parse(l) as StreamMessage);
}

const instantOf = (start: string, tick: number) =>
  new Date(Date.parse(start) + tick * 1000).toISOString().replace(".000Z", "Z");

/** A stream the test feeds message by message, then ends or breaks. */
class FedStream implements AsyncIterable<StreamMessage> {
  private queue: StreamMessage[] = [];
  private finish: "end" | "error" | null = null;
  private wake: (() => void) | null = null;

  push(...ms: StreamMessage[]) {
    this.queue.push(...ms);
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
      if (this.finish === "error") throw new Error("stream cut");
      await new Promise<void>((resolve) => (this.wake = resolve));
    }
  }
}

/** flush lets the pending promises and stream messages run. */
const flush = async () => {
  for (let i = 0; i < 40; i++) await Promise.resolve();
};

/** settle lets every pending promise, stream message and timer run. */
const settle = async () => {
  for (let i = 0; i < 10; i++) await new Promise<void>((r) => setTimeout(r, 0));
};

/**
 * A server playing back a golden stream: its reads answer as the server
 * would at its current tick (what ticks before it produced), and every
 * connection's stream starts afresh at hello.
 */
class GoldenServer implements GameReads {
  readonly hello: HelloMessage;
  /** Reads answer with what ticks before this one produced. */
  tick = 0;
  readonly streams: FedStream[] = [];
  readonly sinces: Record<string, (number | undefined)[]> = {
    notices: [],
    alertLog: [],
    ledger: [],
  };

  constructor(private readonly messages: StreamMessage[]) {
    const hello = messages[0];
    if (hello?.type !== "hello") throw new Error("a golden stream starts with hello");
    this.hello = hello;
  }

  open = async (): Promise<StreamAttempt> => {
    const s = new FedStream();
    this.streams.push(s);
    s.push({ ...this.hello, tick: this.tick });
    return { outcome: "accepted", messages: s };
  };

  private before = <M extends StreamMessage>(type: M["type"]) =>
    this.messages.filter((m): m is M => m.type === type && m.tick < this.tick);

  private journal<M extends StreamMessage>(type: M["type"], since: number | undefined) {
    return this.before<M>(type)
      .map((m, i) => {
        const { type: _t, seq: _s, ...entry } = m;
        void _t;
        void _s;
        return { ...entry, n: i + 1, time: instantOf(this.hello.start, m.tick) };
      })
      .filter((e) => since === undefined || e.tick >= since);
  }

  async getGame(): Promise<State> {
    const frame = this.before<FrameMessage>("frame").at(-1);
    return {
      api: 1,
      view: "player",
      tick: this.tick,
      time: instantOf(this.hello.start, this.tick),
      start: this.hello.start,
      end: this.hello.end,
      status: "running",
      until: null,
      held_by: [],
      scenario: {
        id: this.hello.scenario.id,
        title: this.hello.scenario.title,
        briefing: "",
        currency: "USD",
      },
      objectives: (frame?.objectives ?? []).map((o) => ({
        index: o.index,
        kind: "survive",
        params: {},
        status: o.status,
      })),
      boxes: [],
      lines: [],
      segments: Object.entries(frame?.segments ?? {}).map(([id, customers]) => ({
        id,
        label: id,
        price_per_month: "0.00",
        utc_offset: "+00:00",
        customers,
      })),
      catalogue: { sizes: [] },
      customers: frame?.customers ?? 0,
      mrr: frame?.mrr ?? "0.00",
      cash: frame?.cash ?? "0.00",
      unbilled: frame?.unbilled ?? "0.00",
      costs: {
        recurring_expenses: [],
        overdraft: "0.00",
        boxes: [],
        hosting_per_month: "0.00",
        expenses_per_month: "0.00",
        total_per_month: "0.00",
        unbilled: "0.00",
      },
      alerts: [],
      result: null,
    };
  }

  async getAlerts(): Promise<Alerts> {
    return {
      api: 1,
      tick: this.tick,
      alerts: rulesOf(this.before<AlertMessage>("alert"), this.hello.start),
      limit: 32,
    };
  }

  async getActions(): Promise<Actions> {
    return { api: 1, tick: this.tick, actions: [], more_locked: false };
  }

  async getNotices(_id: string, since?: number): Promise<Notices> {
    this.sinces.notices?.push(since);
    return {
      api: 1,
      tick: this.tick,
      notices: this.journal<NoticeMessage>("notice", since) as Notices["notices"],
    };
  }

  async getAlertLog(_id: string, since?: number): Promise<AlertLog> {
    this.sinces.alertLog?.push(since);
    return { api: 1, tick: this.tick, alert_log: this.journal<AlertMessage>("alert", since) };
  }

  async getLedger(_id: string, since?: number): Promise<Ledger> {
    this.sinces.ledger?.push(since);
    return { api: 1, tick: this.tick, ledger: this.journal<LedgerMessage>("ledger", since) };
  }
}

/** rulesOf is the alert rules the alert messages leave, as the listing gives them. */
function rulesOf(alerts: AlertMessage[], start: string): Alerts["alerts"] {
  const rules = new Map<string, Alerts["alerts"][number]>();
  for (const m of alerts) {
    if (m.state === "deleted") {
      rules.delete(m.rule);
      continue;
    }
    rules.set(m.rule, {
      rule: m.rule,
      condition: m.condition,
      state: m.state,
      observable: m.condition,
      op: ">",
      value: null,
      acknowledged: m.state === "acknowledged",
      observed: m.value,
      since: instantOf(start, m.tick),
    });
  }
  return [...rules.values()];
}

/** strip leaves a stream message's or a row's content: no type, seq, n or time. */
function strip(rows: object[]): object[] {
  return rows.map((r) => {
    const { type: _t, seq: _s, n: _n, time: _time, ...rest } = r as Record<string, unknown>;
    void [_t, _s, _n, _time];
    return rest;
  });
}

/** expectFinal checks the store against the stream's last frame and journals. */
function expectFinal(store: GameStore, messages: StreamMessage[]) {
  const m = store.model;
  const of = (type: string) => messages.filter((x) => x.type === type);
  expect(m.frame).toEqual(of("frame").at(-1));
  expect(strip(m.notices)).toEqual(strip(of("notice")));
  expect(strip(m.ledger)).toEqual(strip(of("ledger")));
  expect(strip(m.alertLog)).toEqual(strip(of("alert")));
  const rules = rulesOf(of("alert") as AlertMessage[], (messages[0] as HelloMessage).start);
  expect(m.alerts?.alerts.map((r) => [r.rule, r.state])).toEqual(
    rules.map((r) => [r.rule, r.state]),
  );
  const end = messages.at(-1);
  expect(end?.type).toBe("end");
  if (end?.type === "end") expect(m.result).toEqual(end.result);
  expect(m.connection).toBe("ended");
}

function storeOn(server: GoldenServer) {
  return new GameStore("g1", {
    reads: server,
    follow: { open: server.open },
    lease: () => null,
    forget: () => {},
  });
}

/** feed delivers messages one by one, the server's tick following them. */
async function feed(server: GoldenServer, stream: FedStream, messages: StreamMessage[]) {
  for (const m of messages) {
    server.tick = m.tick + 1;
    stream.push(m);
    await flush();
  }
}

describe("the game store on the golden streams", () => {
  it("has the golden streams", () => {
    expect(cases).toEqual([
      "alert-lifecycle",
      "arbitrary-ticks",
      "bankruptcy",
      "out-of-memory",
      "resize",
      "saturation",
    ]);
  });

  for (const name of cases) {
    it(`${name}: ends as the stream's last frame and journals`, async () => {
      const messages = golden(name);
      const server = new GoldenServer(messages);
      const store = storeOn(server);
      store.start();
      await settle();
      expect(store.model.connection).toBe("connected");
      await feed(server, server.streams[0]!, messages.slice(1));
      expectFinal(store, messages);
    });

    it(`${name}: cut after a journal entry and re-read, it ends identical`, async () => {
      const messages = golden(name);
      const server = new GoldenServer(messages);
      const store = storeOn(server);
      store.start();
      await settle();
      // The cut: right after a journal entry, inside its tick when that
      // tick holds another entry, so the re-read must not double it.
      const journal = new Set(["notice", "ledger", "alert"]);
      const entries = messages
        .map((m, i) => i)
        .filter((i) => i > 1 && i < messages.length - 2 && journal.has(messages[i]!.type));
      const later = entries.filter((i) => i > messages.length / 3);
      const cut =
        later.find(
          (i) => messages[i + 1]!.tick === messages[i]!.tick && journal.has(messages[i + 1]!.type),
        ) ??
        later[0] ??
        entries[0];
      if (cut === undefined) throw new Error(`${name} has no journal entry to cut after`);
      await feed(server, server.streams[0]!, messages.slice(1, cut + 1));
      const cutTick = messages[cut]!.tick;
      // The server runs on while the stream is down: the next stream starts
      // a few messages later, at the start of a tick.
      let resume = cut + 3;
      while (resume < messages.length - 1 && messages[resume]!.tick === messages[resume - 1]!.tick)
        resume++;
      server.tick = messages[resume]!.tick;
      server.streams[0]!.error();
      await settle();
      expect(store.model.connection).not.toBe("ended");
      const second = server.streams[1]!;
      expect(second).toBeDefined();
      // Each journal is re-read from one tick before the last one received.
      const since = cutTick - 1 > 0 ? cutTick - 1 : undefined;
      expect(server.sinces.notices?.at(-1)).toBe(since);
      expect(server.sinces.ledger?.at(-1)).toBe(since);
      expect(server.sinces.alertLog?.at(-1)).toBe(since);
      await feed(server, second, messages.slice(resume));
      expectFinal(store, messages);
    });
  }

  it("drops stream messages a read already holds, buffered while it was in flight", async () => {
    const messages = golden("out-of-memory");
    const server = new GoldenServer(messages);
    // Reads that wait until released, answering at the tick reached then.
    let release: () => void = () => {};
    const gate = new Promise<void>((r) => (release = r));
    const reads: GameReads = {
      getGame: async () => (await gate, server.getGame()),
      getAlerts: async () => (await gate, server.getAlerts()),
      getActions: async () => (await gate, server.getActions()),
      getNotices: async (id, since) => (await gate, server.getNotices(id, since)),
      getAlertLog: async (id, since) => (await gate, server.getAlertLog(id, since)),
      getLedger: async (id, since) => (await gate, server.getLedger(id, since)),
    };
    const store = new GameStore("g1", {
      reads,
      follow: { open: server.open },
      lease: () => null,
      forget: () => {},
    });
    store.start();
    await settle();
    const half = Math.floor(messages.length / 2);
    await feed(server, server.streams[0]!, messages.slice(1, half));
    expect(store.model.connection).toBe("connecting");
    expect(store.model.notices).toEqual([]); // buffered
    release();
    await settle();
    expect(store.model.notices.every((r) => r.n !== null)).toBe(true);
    await feed(server, server.streams[0]!, messages.slice(half));
    expectFinal(store, messages);
  });

  it("shows a refused lease as Game left, or the end when the game ended", async () => {
    for (const status of ["running", "ended"] as const) {
      const forgotten: string[] = [];
      const server = new GoldenServer(golden("resize"));
      const reads: GameReads = {
        getGame: async () => ({ ...(await server.getGame()), status }),
        getAlerts: () => server.getAlerts(),
        getActions: () => server.getActions(),
        getNotices: (id, since) => server.getNotices(id, since),
        getAlertLog: (id, since) => server.getAlertLog(id, since),
        getLedger: (id, since) => server.getLedger(id, since),
      };
      const store = new GameStore("g1", {
        reads,
        follow: {
          open: async () => ({ outcome: "refused", error: new ApiError(409, "no_such_lease", "") }),
        },
        lease: () => "00ff",
        forget: (id) => forgotten.push(id),
      });
      expect(store.model.lease).toBe("00ff");
      store.start();
      await settle();
      expect(store.model.connection).toBe(status === "running" ? "left" : "ended");
      expect(store.model.lease).toBeNull();
      expect(forgotten).toContain("g1");
    }
  });

  it("keeps the selected box", () => {
    const store = storeOn(new GoldenServer(golden("resize")));
    store.selectBox("app");
    expect(store.model.selectedBox).toBe("app");
  });
});

describe("money", () => {
  it("is never computed outside format.ts", async () => {
    const eslint = new ESLint({ cwd: process.cwd() });
    const lint = async (code: string, file: string) =>
      (await eslint.lintText(code, { filePath: file }))[0]?.messages.map((m) => m.ruleId) ?? [];
    for (const code of [
      "export const f = (s: { cash: string }) => parseFloat(s.cash);",
      "export const f = (s: { cash: string }) => Number(s.cash) * 2;",
      "export const f = (s: { cash: string }) => +s.cash;",
      "export const f = (s: { cash: string }) => Number.parseFloat(s.cash);",
      "export const f = (s: { cash: string }) => parseInt(s.cash, 10);",
    ]) {
      expect(await lint(code, "src/stores/example.ts")).toContain("no-restricted-syntax");
    }
    expect(await lint("export const f = (s: string) => Number(s);", "src/format.ts")).toEqual([]);
  });
});
