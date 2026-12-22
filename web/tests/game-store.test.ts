// The game store on the golden streams (chunk 6b): recorded by archgm
// replay --stream from the short golden set's saves (make generate); and
// the store's rules: the game's status from the games listing beside each
// state read, a lost game followed without a lease while it runs, the
// state re-read on a firing alert, the actions re-read on an action's
// start and completion, its progress cleared at completion; v0.3's slices
// (business figures read by observable name, accounts, offers, the listing
// by target kind), the re-reads v0.3's notices, ledger messages and 00:00
// UTC call for, and a burst of them while a read is in flight coalesced;
// v0.4's (a selection of a box or a site, the listing's site and part
// entries, the re-reads of the hardware notices, of a trip and of
// hardware_rev).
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
  Listing,
  LedgerMessage,
  NoticeMessage,
  Notices,
  State,
  StreamMessage,
} from "../src/api/types.gen";
import {
  GameStore,
  DURABILITY_REREADS,
  HARDWARE_REREADS,
  accountOf,
  frameFigure,
  listingEntries,
  openOffers,
  segmentMrr,
  signalValue,
  type GameReads,
} from "../src/stores/game";
import { boxDiskReading, lanes, markedSizes, thirdParties } from "../src/lanes";
import { uiMoreBoxes, uiMoreBoxesListing } from "./ui-more-boxes";
import { copies, policies, policyOf, setPolicyEntry } from "../src/durability";
import { uiBackupsActions, uiBackupsState } from "./ui-backups";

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
        kind: "self_serve",
        active: true,
        mrr: String(frame === undefined ? "0.00" : (frameFigure(frame, `${id}.mrr`) ?? "0.00")),
        won: 0,
        won_acquisition: 0,
        won_push: 0,
        won_offer: 0,
        lost_unhappy: 0,
        lost_other: 0,
        customers_start: customers,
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
      offers: [],
      receivables: { total: "0.00", invoices: [] },
      upcoming: [],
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
// @test-link [[entity_ui_game_store]]
// @test-link [[rule_ui_rereads_journals_on_connect]]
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
  // v0.3's business figures: each a top-level key of the frame named by
  // its observable, as hello listed it, read under that name.
  const frame = of("frame").at(-1) as FrameMessage;
  const hello = messages[0] as HelloMessage;
  const figures = hello.observables
    .map((o) => o.name)
    .filter((name) => /\.(mrr|tickets)$/.test(name) || name === "social");
  expect(figures.length).toBeGreaterThan(0);
  for (const name of figures) {
    expect(frameFigure(m.frame, name), name).toEqual(
      (frame as unknown as Record<string, unknown>)[name],
    );
  }
  for (const segment of m.state?.segments ?? []) {
    expect(segmentMrr(m, segment.id)).toBe(frameFigure(frame, `${segment.id}.mrr`));
    expect(signalValue(m, `${segment.id}.tickets`)).toBe(
      frameFigure(frame, `${segment.id}.tickets`),
    );
  }
  expect(signalValue(m, "social")).toBe(frameFigure(frame, "social"));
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
      "anniversary-invoices",
      "arbitrary-ticks",
      "background-event",
      "backup-at-peak",
      "bankruptcy",
      "broken-backup",
      "gateway-cycle",
      "gateway-tree-gate",
      "gateway-workloads",
      "hw-doers",
      "hw-line-ticket",
      "hw-order",
      "hw-power-cut-ups",
      "hw-power-cut",
      "hw-rebuild-ure",
      "hw-rebuild",
      "hw-shortage",
      "hw-switch",
      "marketing-push",
      "offers",
      "out-of-memory",
      "ransomware-recovery",
      "renewals",
      "resize",
      "restore-full",
      "restore-partial",
      "restore-point-in-time",
      "saturation",
      "segments-journeys",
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
      // tick holds another entry, so the re-read must not double it; and
      // early enough that the next stream resumes before the last message.
      const journal = new Set(["notice", "ledger", "alert"]);
      const entries = messages
        .map((m, i) => i)
        .filter((i) => i > 1 && i < messages.length - 3 && journal.has(messages[i]!.type));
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

  // @test-link [[specification_ui_connection_reads]]
  // @test-link [[rule_ui_rereads_journals_on_connect]]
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

/** The games listing with this store's game g1 at a status. */
const listingOf = (status: Listing["games"][number]["status"]): Listing =>
  ({
    api: 1,
    games: [{ id: "g1", scenario: { id: "s", title: "S" }, status }],
  }) as unknown as Listing;

describe("the push's notices", () => {
  const over = { from: "2027-01-05T10:00:00Z", to: "2027-01-05T12:00:00Z" };

  it.each(["marketing_push_announced", "marketing_push_started"])(
    "reads the state alone on %s, after which the push objective carries the push's dates",
    async (kind) => {
      const server = new GoldenServer(golden("resize"));
      let announced = false;
      const { reads, calls } = counted(server, () => "running");
      const push = async (): Promise<State> => ({
        ...(await server.getGame()),
        objectives: [
          {
            index: 0,
            kind: "push_prospects_lost_at_most",
            params: { push: "launch", at_most: 10 },
            status: "pending",
            judged: "push",
            segment: "bakeries",
            ...(announced ? { over } : {}),
          },
        ],
      });
      const store = new GameStore("g1", {
        reads: { ...reads, getGame: () => (calls.getGame++, push()) },
        follow: { open: server.open },
        lease: () => null,
        forget: () => {},
      });
      store.start();
      await settle();
      expect(store.model.state?.objectives[0]?.over).toBeUndefined();
      announced = true;
      server.streams[0]!.push(notice(kind));
      await settle();
      expect(calls).toMatchObject({ getGame: 2, getActions: 1 });
      expect(store.model.state?.objectives[0]?.over).toEqual(over);
    },
  );
});

/** The golden server's reads, each call counted, the listing answering with status(). */
function counted(server: GoldenServer, status: () => Listing["games"][number]["status"]) {
  const calls = { getGame: 0, getActions: 0, listGames: 0 };
  const reads: GameReads = {
    getGame: () => (calls.getGame++, server.getGame()),
    getAlerts: () => server.getAlerts(),
    getActions: () => (calls.getActions++, server.getActions()),
    getNotices: (id, since) => server.getNotices(id, since),
    getAlertLog: (id, since) => server.getAlertLog(id, since),
    getLedger: (id, since) => server.getLedger(id, since),
    listGames: async () => (calls.listGames++, listingOf(status())),
  };
  return { reads, calls };
}

describe("the game store's rules", () => {
  it("reads the game's status from the games listing beside each state read", async () => {
    const server = new GoldenServer(golden("resize"));
    let listed: Listing["games"][number]["status"] = "stopped";
    const { reads, calls } = counted(server, () => listed);
    const store = new GameStore("g1", {
      reads,
      follow: { open: server.open },
      lease: () => null,
      forget: () => {},
    });
    store.start();
    await settle();
    expect(store.model.connection).toBe("connected");
    expect(calls).toMatchObject({ getGame: 1, listGames: 1 });
    // The state says only running: the listing's stopped is the status.
    expect(store.model.status).toBe("stopped");
    listed = "running";
    store.reread("state");
    await settle();
    expect(calls).toMatchObject({ getGame: 2, listGames: 2 });
    expect(store.model.status).toBe("running");
  });

  it("follows a game this tab lost without a lease when the listing shows it running", async () => {
    const server = new GoldenServer(golden("resize"));
    const { reads, calls } = counted(server, () => "running");
    const leases: (string | null)[] = [];
    const forgotten: string[] = [];
    const store = new GameStore("g1", {
      reads,
      follow: {
        open: async (_id, lease) => {
          leases.push(lease);
          if (lease !== null) {
            return { outcome: "refused", error: new ApiError(409, "no_such_lease", "") };
          }
          return server.open();
        },
      },
      lease: () => "00ff",
      forget: (id) => forgotten.push(id),
    });
    store.start();
    await settle();
    expect(leases).toEqual(["00ff", null]);
    expect(calls.listGames).toBeGreaterThanOrEqual(1);
    expect(forgotten).toContain("g1");
    expect(store.model.lease).toBeNull();
    expect(store.model.status).toBe("running");
    expect(store.model.connection).toBe("connected");
  });

  it("reads the state again on every firing alert message, and only then", async () => {
    const messages = golden("alert-lifecycle");
    const server = new GoldenServer(messages);
    const { reads, calls } = counted(server, () => "running");
    const store = new GameStore("g1", {
      reads,
      follow: { open: server.open },
      lease: () => null,
      forget: () => {},
    });
    store.start();
    await settle();
    expect(calls.getGame).toBe(1);
    const alerts = messages.filter((m): m is AlertMessage => m.type === "alert");
    const firing = alerts.filter((m) => m.state === "firing");
    const other = alerts.filter((m) => m.state !== "firing");
    expect(firing.length).toBeGreaterThan(0);
    expect(other.length).toBeGreaterThan(0);
    for (const m of other) server.streams[0]!.push(m);
    await settle();
    expect(calls.getGame).toBe(1);
    for (const m of firing) {
      server.streams[0]!.push(m);
      await settle();
    }
    expect(calls.getGame).toBe(1 + firing.length);
  });

  it("still announces a live firing the rules' read already holds, and reads the state", async () => {
    const messages = golden("alert-lifecycle");
    const server = new GoldenServer(messages);
    const { reads, calls } = counted(server, () => "running");
    const store = new GameStore("g1", {
      reads,
      follow: { open: server.open },
      lease: () => null,
      forget: () => {},
    });
    store.start();
    await settle();
    // A rule set at once firing: the rules' read (after alert_set) lists
    // it firing before its alert message arrives.
    const [first] = messages.filter((m): m is AlertMessage => m.type === "alert");
    expect(first).toBeDefined();
    const firing = { ...first!, state: "firing" } as AlertMessage;
    server.tick = firing.tick + 1;
    store.reread("alerts");
    await settle();
    const rule = store.model.alerts?.alerts.find((r) => r.rule === firing.rule);
    expect(rule).toBeDefined();
    const heard: string[] = [];
    store.listen({ message: (m) => m.type === "alert" && heard.push(m.rule) });
    const before = calls.getGame;
    server.streams[0]!.push(firing);
    await settle();
    expect(heard).toEqual([firing.rule]);
    expect(calls.getGame).toBe(before + 1);
  });

  it("re-reads the actions on an action's start and completion, its progress cleared at completion", async () => {
    const messages = golden("resize");
    const server = new GoldenServer(messages);
    const { reads, calls } = counted(server, () => "running");
    // The first state read shows the box acting; later reads never answer,
    // so only the completion notice can clear its progress.
    const getGame = reads.getGame;
    reads.getGame = async (id) => {
      if (calls.getGame > 0) {
        calls.getGame++;
        return new Promise<State>(() => {});
      }
      const state = await getGame(id);
      state.boxes = [
        {
          id: "app",
          kind: "server",
          label: "App server",
          size: { id: "vm-1" },
          action: {
            kind: "resize",
            up_at: "2027-01-04T10:01:00Z",
            started_tick: 35940,
            done_tick: 36060,
            size: "vm-2",
          },
        },
      ] as unknown as State["boxes"];
      return state;
    };
    const store = new GameStore("g1", {
      reads,
      follow: { open: server.open },
      lease: () => null,
      forget: () => {},
    });
    store.start();
    await settle();
    expect(calls.getActions).toBe(1);
    const notice = (kind: string) => {
      const m = messages.find((x): x is NoticeMessage => x.type === "notice" && x.kind === kind);
      if (m === undefined) throw new Error(`the resize stream has no ${kind} notice`);
      return m;
    };
    server.streams[0]!.push(notice("action_started"));
    await settle();
    expect(calls.getActions).toBe(2);
    expect(store.model.state?.boxes[0]?.action).not.toBeNull();
    server.streams[0]!.push(notice("action_completed"));
    await settle();
    expect(calls.getActions).toBe(3);
    expect(store.model.state?.boxes[0]?.action).toBeNull();
  });
});

// A failed part's Try again (screens/game, A Failed Part's Try Again): with
// no connection to come, the store reads the part once, with no stream; an
// answer still in flight when Join again opens a connection is ignored.
describe("a failed part's read with no connection", () => {
  /** A store refused its lease at opening, so the game shows as left (running) or ended. */
  function refusedStore(status: "running" | "ended") {
    const server = new GoldenServer(golden("resize"));
    const calls = { getActions: 0, getLedger: 0 };
    /** The answers the actions reads wait for, in order; none: answered at once. */
    const held: ((a: Actions) => void)[] = [];
    let holdActions = false;
    const reads: GameReads = {
      getGame: async () => ({ ...(await server.getGame()), status }),
      getAlerts: () => server.getAlerts(),
      getActions: async () => {
        calls.getActions++;
        if (!holdActions) return server.getActions();
        return new Promise<Actions>((done) => held.push(done));
      },
      getNotices: (id, since) => server.getNotices(id, since),
      getAlertLog: (id, since) => server.getAlertLog(id, since),
      getLedger: (id, since) => (calls.getLedger++, server.getLedger(id, since)),
    };
    const store = new GameStore("g1", {
      reads,
      follow: {
        open: async (_id, lease) =>
          lease === "00ff"
            ? { outcome: "refused", error: new ApiError(409, "no_such_lease", "") }
            : server.open(),
      },
      lease: () => "00ff",
      forget: () => {},
    });
    return { store, calls, held, hold: () => (holdActions = true) };
  }

  it("reads once in Game left", async () => {
    const { store, calls } = refusedStore("running");
    store.start();
    await settle();
    expect(store.model.connection).toBe("left");
    store.reread("ledger");
    await settle();
    expect(calls.getLedger).toBe(1);
    expect(store.model.parts.ledger.status).toBe("loaded");
  });

  it("reads once in an ended game", async () => {
    const { store, calls } = refusedStore("ended");
    store.start();
    await settle();
    expect(store.model.connection).toBe("ended");
    store.reread("actions");
    await settle();
    expect(calls.getActions).toBe(1);
    expect(store.model.parts.actions.status).toBe("loaded");
  });

  it("reads nothing while a connection is on its way", async () => {
    const server = new GoldenServer(golden("resize"));
    const { reads, calls } = counted(server, () => "running");
    const store = new GameStore("g1", {
      reads,
      follow: { open: () => new Promise<StreamAttempt>(() => {}) },
      lease: () => null,
      forget: () => {},
    });
    store.start();
    await settle();
    expect(store.model.connection).toBe("connecting");
    store.reread("actions");
    await settle();
    expect(calls.getActions).toBe(0);
  });

  it("ignores an answer still in flight when Join again opens a connection", async () => {
    const { store, calls, held, hold } = refusedStore("running");
    store.start();
    await settle();
    expect(store.model.connection).toBe("left");
    hold();
    store.reread("actions");
    await settle();
    expect(calls.getActions).toBe(1);
    store.play("ab12");
    await settle();
    expect(calls.getActions).toBe(2);
    const fresh: Actions = { api: 1, tick: 9, actions: [], more_locked: false };
    held[1]!(fresh);
    await settle();
    expect(store.model.connection).toBe("connected");
    expect(store.model.actions).toEqual(fresh);
    // The Game left read answers late: ignored.
    held[0]!({ api: 1, tick: 1, actions: [], more_locked: true });
    await settle();
    expect(store.model.actions).toEqual(fresh);
    expect(store.model.parts.actions.status).toBe("loaded");
  });

  it("reads the state again after a failed opening read, whatever the connection", async () => {
    const server = new GoldenServer(golden("resize"));
    const { reads, calls } = counted(server, () => "running");
    const store = new GameStore("g1", {
      reads,
      follow: { open: () => new Promise<StreamAttempt>(() => {}) },
      lease: () => null,
      forget: () => {},
    });
    store.start();
    await settle();
    expect(store.model.connection).toBe("connecting");
    store.readOpening();
    await settle();
    expect(calls.getGame).toBe(1);
    expect(store.model.state).not.toBeNull();
  });
});

describe("money", () => {
  // @test-link [[rule_ui_holds_no_rule]]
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

// v0.3 (specification_ui_v03_store_slices, specification_ui_connection_reads).
/** A store connected to the resize stream at tick 0, its reads counted. */
async function connected() {
  const server = new GoldenServer(golden("resize"));
  const { reads, calls } = counted(server, () => "running");
  const store = new GameStore("g1", {
    reads,
    follow: { open: server.open },
    lease: () => null,
    forget: () => {},
  });
  store.start();
  await settle();
  expect(store.model.connection).toBe("connected");
  expect(calls).toMatchObject({ getGame: 1, getActions: 1 });
  return { server, store, calls };
}

let seq = 1000;
const notice = (kind: string, tick = 10): NoticeMessage =>
  ({
    type: "notice",
    seq: seq++,
    tick,
    kind,
    severity: "info",
    text: kind,
    fields: [],
  }) as unknown as NoticeMessage;

describe("v0.3's re-reads", () => {
  it.each([
    "offer_received",
    "offer_accepted",
    "offer_declined",
    "offer_lapsed",
    "segment_activated",
    "account_renewed",
    "account_lost",
  ])("reads the state and the actions listing on %s", async (kind) => {
    const { server, calls } = await connected();
    server.streams[0]!.push(notice(kind));
    await settle();
    expect(calls).toMatchObject({ getGame: 2, getActions: 2 });
  });

  it.each(["renewal_upcoming", "customers_won", "customers_lost", "billing"])(
    "reads the state alone on %s",
    async (kind) => {
      const { server, calls } = await connected();
      server.streams[0]!.push(notice(kind));
      await settle();
      expect(calls).toMatchObject({ getGame: 2, getActions: 1 });
    },
  );

  it("reads nothing on a signal's notice", async () => {
    const { server, calls } = await connected();
    for (const kind of ["support_tickets", "social_spike"]) {
      server.streams[0]!.push(notice(kind));
    }
    await settle();
    expect(calls).toMatchObject({ getGame: 1, getActions: 1 });
  });

  it("reads the state on a ledger message: a refund or an offer's payment outside a batch", async () => {
    const { server, calls } = await connected();
    const entry = cases
      .flatMap((name) => golden(name))
      .find((m): m is LedgerMessage => m.type === "ledger");
    expect(entry).toBeDefined();
    server.streams[0]!.push(entry!);
    await settle();
    expect(calls.getGame).toBe(2);
  });

  it("reads the state when a frame's time passes 00:00 UTC, and not before", async () => {
    const { server, calls } = await connected();
    const frames = golden("resize").filter((m): m is FrameMessage => m.type === "frame");
    const sameDay = frames.filter((f) => f.time.startsWith("2027-01-04"));
    const nextDay = frames.find((f) => f.time.startsWith("2027-01-05"));
    expect(sameDay.length).toBeGreaterThan(1);
    expect(nextDay).toBeDefined();
    for (const f of sameDay) server.streams[0]!.push(f);
    await settle();
    expect(calls.getGame).toBe(1);
    server.streams[0]!.push(nextDay!);
    await settle();
    expect(calls.getGame).toBe(2);
  });

  // @test-link [[specification_ui_connection_reads]]
  it("coalesces: a burst while the state is read leads to exactly one more read once it lands", async () => {
    const server = new GoldenServer(golden("resize"));
    const answers: (() => void)[] = [];
    let getGame = 0;
    const reads: GameReads = {
      getGame: () => {
        getGame++;
        if (getGame === 1) return server.getGame();
        return new Promise<State>((done) => answers.push(() => void server.getGame().then(done)));
      },
      getAlerts: () => server.getAlerts(),
      getActions: () => server.getActions(),
      getNotices: (id, since) => server.getNotices(id, since),
      getAlertLog: (id, since) => server.getAlertLog(id, since),
      getLedger: (id, since) => server.getLedger(id, since),
    };
    const store = new GameStore("g1", {
      reads,
      follow: { open: server.open },
      lease: () => null,
      forget: () => {},
    });
    store.start();
    await settle();
    expect(getGame).toBe(1);
    // customers_won comes every game minute at high speed.
    for (let i = 0; i < 5; i++) server.streams[0]!.push(notice("customers_won", 10 + i));
    await settle();
    expect(getGame).toBe(2); // in flight, not restarted
    answers[0]!();
    await settle();
    expect(getGame).toBe(3); // once more, however many called for it
    expect(store.model.parts.state.status).toBe("loading");
    answers[1]!();
    await settle();
    expect(getGame).toBe(3);
    expect(store.model.parts.state.status).toBe("loaded");
  });
});

describe("v0.4's re-reads", () => {
  /** The resize stream's frames after tick 0, each carrying a hardware_rev. */
  const frames = (...revs: (number | undefined)[]): FrameMessage[] => {
    const all = golden("resize").filter((m): m is FrameMessage => m.type === "frame");
    const sameDay = all.filter((f) => f.tick > 0 && f.time.startsWith("2027-01-04"));
    expect(sameDay.length).toBeGreaterThanOrEqual(revs.length);
    return revs.map((rev, i) => {
      const f = { ...sameDay[i]! };
      if (rev === undefined) delete f.hardware_rev;
      else f.hardware_rev = rev;
      return f;
    });
  };

  it.each([0, 7])(
    "reads the state and the listing once on the connection's first frame with a hardware_rev, whatever its value (%i)",
    async (rev) => {
      const { server, calls } = await connected();
      for (const f of frames(rev)) server.streams[0]!.push(f);
      await settle();
      expect(calls).toMatchObject({ getGame: 2, getActions: 2 });
    },
  );

  // @test-link [[rule_hardware_rev_moves_on_known_change]]
  it("then reads them again when a frame's hardware_rev moves, and not while it stays", async () => {
    const { server, calls } = await connected();
    const [first, same, moved, still] = frames(3, 3, 4, 4);
    server.streams[0]!.push(first!);
    await settle();
    expect(calls).toMatchObject({ getGame: 2, getActions: 2 });
    server.streams[0]!.push(same!);
    await settle();
    expect(calls).toMatchObject({ getGame: 2, getActions: 2 });
    server.streams[0]!.push(moved!);
    await settle();
    expect(calls).toMatchObject({ getGame: 3, getActions: 3 });
    server.streams[0]!.push(still!);
    await settle();
    expect(calls).toMatchObject({ getGame: 3, getActions: 3 });
  });

  it("reads nothing for frames without a hardware_rev: a game without a hardware block", async () => {
    const { server, calls } = await connected();
    for (const f of frames(undefined, undefined, undefined)) server.streams[0]!.push(f);
    await settle();
    expect(calls).toMatchObject({ getGame: 1, getActions: 1 });
  });

  it("keeps the hardware_rev of a frame the opening read's cut-off drops, and reads on the first frame past it", async () => {
    const server = new GoldenServer(golden("resize"));
    const [dropped, past, same] = frames(5, 5, 5);
    server.tick = past!.tick; // the opening read holds the dropped frame's tick
    const { reads, calls } = counted(server, () => "running");
    const store = new GameStore("g1", {
      reads,
      follow: { open: server.open },
      lease: () => null,
      forget: () => {},
    });
    store.start();
    await settle();
    server.streams[0]!.push({ ...dropped!, tick: past!.tick - 1 });
    await settle();
    expect(calls).toMatchObject({ getGame: 1, getActions: 1 });
    server.streams[0]!.push(past!);
    await settle();
    expect(calls).toMatchObject({ getGame: 2, getActions: 2 });
    server.streams[0]!.push({ ...same!, tick: past!.tick + 60 });
    await settle();
    expect(calls).toMatchObject({ getGame: 2, getActions: 2 });
  });

  it("names the 13 hardware notices", () => {
    expect([...HARDWARE_REREADS]).toEqual([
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
  });

  it.each([...HARDWARE_REREADS])("reads the state and the actions listing on %s", async (kind) => {
    const { server, calls } = await connected();
    server.streams[0]!.push(notice(kind));
    await settle();
    expect(calls).toMatchObject({ getGame: 2, getActions: 2 });
  });

  it("reads the state and the listing on a trip's action message", async () => {
    const { server, calls } = await connected();
    server.streams[0]!.push({
      type: "action",
      seq: 2000,
      tick: 10,
      kind: "go_on_site",
      target: "office",
      params: {},
    } as unknown as StreamMessage);
    await settle();
    expect(calls).toMatchObject({ getGame: 2, getActions: 2 });
  });
});

describe("v0.4's slices", () => {
  // @test-link [[specification_ui_v04_store_slices]]
  it("selects a box or a site, one at a time", () => {
    const store = storeOn(new GoldenServer(golden("resize")));
    store.selectBox("app");
    store.selectSite("office");
    expect(store.model).toMatchObject({ selectedBox: null, selectedSite: "office" });
    store.selectBox("app");
    expect(store.model).toMatchObject({ selectedBox: "app", selectedSite: null });
    store.selectSite(null);
    expect(store.model).toMatchObject({ selectedBox: null, selectedSite: null });
  });

  // @test-link [[specification_ui_v04_store_slices]]
  it("routes the listing's site and part entries by their target kind", () => {
    const entry = (kind: string, target: string, target_kind: string) => ({
      kind,
      target,
      target_kind,
      label: kind,
      params: {},
    });
    const actions: Actions = {
      api: 1,
      tick: 0,
      more_locked: false,
      actions: [
        entry("restart", "app", "box"),
        entry("go_on_site", "office", "site"),
        entry("swap_part", "d1", "part"),
        entry("accept", "o1", "offer"),
        entry("mystery", "x", "region"),
      ],
    };
    expect(listingEntries(actions, "site").map((a) => a.target)).toEqual(["office"]);
    expect(listingEntries(actions, "part").map((a) => a.target)).toEqual(["d1"]);
    expect(listingEntries(actions, "box").map((a) => a.target)).toEqual(["app"]);
  });
});

describe("v0.3's slices", () => {
  const account = (id: string, status: "active" | "lost") => ({
    id,
    label: id === "acme" ? "Acme & Co" : "Hartley Group",
    users: 400,
    contract_value: "36000.00",
    term_months: 12,
    term_start: "2027-01-01T00:00:00Z",
    invoicing: "quarterly" as const,
    payment_terms_days: 60,
    status,
  });
  const segments = [
    { id: "bakeries", mrr: "2940.00" },
    {
      id: "firms",
      mrr: "3000.00",
      accounts: [account("acme", "active"), account("hartley", "lost")],
    },
  ] as unknown as State["segments"];

  // @test-link [[specification_ui_v03_store_slices]]
  it("finds an account by its segment and id, a lost one included", () => {
    expect(accountOf({ segments }, "firms", "hartley")?.label).toBe("Hartley Group");
    expect(accountOf({ segments }, "firms", "acme")?.status).toBe("active");
    expect(accountOf({ segments }, "bakeries", "acme")).toBeUndefined();
    expect(accountOf(null, "firms", "acme")).toBeUndefined();
  });

  // @test-link [[specification_ui_v03_store_slices]]
  it("reads a segment's MRR from the state until a frame carries it, a signal not yet known before", () => {
    const state = { segments } as unknown as State;
    expect(segmentMrr({ frame: null, state }, "firms")).toBe("3000.00");
    expect(signalValue({ frame: null }, "firms.tickets")).toBeNull();
    expect(signalValue({ frame: null }, "social")).toBeNull();
    const frame = {
      type: "frame",
      "firms.mrr": "3100.00",
      "firms.tickets": 0,
      social: 4,
    } as unknown as FrameMessage;
    expect(segmentMrr({ frame, state }, "firms")).toBe("3100.00");
    expect(segmentMrr({ frame, state }, "bakeries")).toBe("2940.00");
    // 0 is a value a frame carried: known, and zero.
    expect(signalValue({ frame }, "firms.tickets")).toBe(0);
    expect(signalValue({ frame }, "bakeries.tickets")).toBeNull();
    expect(signalValue({ frame }, "social")).toBe(4);
  });

  it("counts the offers open as sent", () => {
    const offers = ["open", "accepted", "open", "lapsed", "declined"].map((status, i) => ({
      id: `o${i}`,
      status,
    })) as unknown as State["offers"];
    expect(openOffers({ offers }).map((o) => o.id)).toEqual(["o0", "o2"]);
    expect(openOffers({ offers: [] })).toEqual([]);
    expect(openOffers(null)).toEqual([]);
  });

  // @test-link [[specification_ui_v03_store_slices]]
  it("splits the actions listing by target kind: an offer's answers never reach the Box tab", () => {
    const entry = (kind: string, target: string, target_kind: string) => ({
      kind,
      target,
      target_kind,
      label: kind,
      params: {},
    });
    const actions: Actions = {
      api: 1,
      tick: 0,
      more_locked: false,
      actions: [
        entry("restart", "app", "box"),
        entry("accept", "app", "offer"),
        entry("decline", "app", "offer"),
        entry("tune", "x", "segment"),
      ],
    };
    expect(listingEntries(actions, "box").map((a) => a.kind)).toEqual(["restart"]);
    expect(listingEntries(actions, "offer").map((a) => a.kind)).toEqual(["accept", "decline"]);
    expect(listingEntries(null, "box")).toEqual([]);
  });
});

describe("the repair ticket form's read of the listing", () => {
  /** A store whose listing reads wait for the test to answer them, in order. */
  async function held() {
    const server = new GoldenServer(golden("resize"));
    const answers: ((ok: boolean) => void)[] = [];
    let getActions = 0;
    const reads: GameReads = {
      getGame: () => server.getGame(),
      getAlerts: () => server.getAlerts(),
      getActions: () => {
        getActions++;
        if (getActions === 1) return server.getActions();
        return new Promise<Actions>((done, fail) =>
          answers.push((ok) =>
            ok
              ? void server.getActions().then((a) => done({ ...a, tick: 1000 + getActions }))
              : fail(new ApiError(500, "internal_error", "boom")),
          ),
        );
      },
      getNotices: (id, since) => server.getNotices(id, since),
      getAlertLog: (id, since) => server.getAlertLog(id, since),
      getLedger: (id, since) => server.getLedger(id, since),
    };
    const store = new GameStore("g1", {
      reads,
      follow: { open: server.open },
      lease: () => null,
      forget: () => {},
    });
    store.start();
    await settle();
    expect(store.model.connection).toBe("connected");
    return { server, store, answers, count: () => getActions };
  }

  it("reads the listing and answers once that read lands", async () => {
    const { store, answers, count } = await held();
    let read: boolean | undefined;
    void store.readListing().then((ok) => (read = ok));
    await settle();
    expect(count()).toBe(2);
    expect(read).toBeUndefined();
    answers[0]!(true);
    await settle();
    expect(read).toBe(true);
    expect(store.model.actions?.tick).toBe(1002);
  });

  it("never answers with a read begun before it: the one in flight is followed by its own", async () => {
    const { server, store, answers, count } = await held();
    server.streams[0]!.push(notice("offer_received"));
    await settle();
    expect(count()).toBe(2); // a read in flight, begun before the form opened
    let read: boolean | undefined;
    void store.readListing().then((ok) => (read = ok));
    await settle();
    answers[0]!(true);
    await settle();
    expect(read).toBeUndefined();
    expect(count()).toBe(3);
    answers[1]!(true);
    await settle();
    expect(read).toBe(true);
    expect(store.model.actions?.tick).toBe(1003);
  });

  it("answers false when its read fails", async () => {
    const { store, answers } = await held();
    let read: boolean | undefined;
    void store.readListing().then((ok) => (read = ok));
    await settle();
    answers[0]!(false);
    await settle();
    expect(read).toBe(false);
    expect(store.model.parts.actions.status).toBe("failed");
  });
});

describe("v0.5's slices", () => {
  /** A store whose state and listing are ui-more-boxes's, as the server sent them. */
  async function onMoreBoxes(withSlices: boolean) {
    const server = new GoldenServer(golden("resize"));
    const reads: GameReads = {
      getGame: async () => {
        const state = await server.getGame();
        return withSlices ? { ...state, ...uiMoreBoxes } : state;
      },
      getAlerts: () => server.getAlerts(),
      getActions: async () => (withSlices ? uiMoreBoxesListing : server.getActions()),
      getNotices: (id, since) => server.getNotices(id, since),
      getAlertLog: (id, since) => server.getAlertLog(id, since),
      getLedger: (id, since) => server.getLedger(id, since),
    };
    const store = new GameStore("g1", {
      reads,
      follow: { open: server.open },
      lease: () => null,
      forget: () => {},
    });
    store.start();
    await settle();
    expect(store.model.connection).toBe("connected");
    return store;
  }

  // @test-link [[specification_ui_v05_store_slices]]
  it("holds ui-more-boxes's lanes, third parties, data names and disk readings as sent", async () => {
    const store = await onMoreBoxes(true);
    const state = store.model.state;
    expect(state?.lanes).toEqual(uiMoreBoxes.lanes);
    expect(state?.third_parties).toEqual(uiMoreBoxes.third_parties);
    expect(state?.boxes).toEqual(uiMoreBoxes.boxes);
    expect(lanes(state).length).toBe(8);
    expect(thirdParties(state).map((t) => t.id)).toEqual(["payment-provider"]);
    expect(boxDiskReading(state, "db-main-1")).toBe(50);
  });

  // @test-link [[specification_ui_v05_store_slices]]
  it("holds the resize offer's marks as the listing sent them", async () => {
    const store = await onMoreBoxes(true);
    expect(store.model.actions).toEqual(uiMoreBoxesListing);
    expect(markedSizes(store.model.actions, "db-main-1").map((s) => s.id)).toEqual(["db-1"]);
  });

  // @test-link [[specification_ui_v05_store_slices]]
  it("holds none in a game without them, and reads as before", async () => {
    const store = await onMoreBoxes(false);
    expect(store.model.state?.lanes).toBeUndefined();
    expect(lanes(store.model.state)).toEqual([]);
    expect(thirdParties(store.model.state)).toEqual([]);
  });
});

// @test-link [[specification_ui_v05_durability_slices]]
describe("v0.5's durability slices", () => {
  /** A store whose state is ui-backups's, with a run in progress on ledger-incr. */
  async function onBackups(withBackups: boolean) {
    const server = new GoldenServer(golden("resize"));
    const reads: GameReads = {
      getGame: async () => {
        const state = await server.getGame();
        if (!withBackups) return state;
        const held = structuredClone(uiBackupsState);
        const incr = held.durability!.policies.find((x) => x.id === "ledger-incr")!;
        incr.running = { target: "backups", started: "2027-01-04T01:00:00Z", progress: 0.1 };
        return { ...state, boxes: held.boxes, durability: held.durability! };
      },
      getAlerts: () => server.getAlerts(),
      getActions: async () => (withBackups ? uiBackupsActions : server.getActions()),
      getNotices: (id, since) => server.getNotices(id, since),
      getAlertLog: (id, since) => server.getAlertLog(id, since),
      getLedger: (id, since) => server.getLedger(id, since),
    };
    const store = new GameStore("g1", {
      reads,
      follow: { open: server.open },
      lease: () => null,
      forget: () => {},
    });
    store.start();
    await settle();
    return { store, server };
  }

  it("holds the policies, copies, disks and the listing's entry as sent", async () => {
    const { store } = await onBackups(true);
    expect(store.model.state?.durability?.disks).toEqual(uiBackupsState.durability!.disks);
    expect(policies(store.model.state).map((p) => p.id)).toEqual([
      "ledger-full",
      "ledger-incr",
      "ledger-pitr",
      "app-img",
    ]);
    expect(copies(store.model.state)).toEqual(uiBackupsState.durability!.copies);
    expect(setPolicyEntry(store.model.actions)?.kind).toBe("set_policy");
    // The estimate is the server's: held, never derived.
    expect(policyOf(store.model.state, "ledger-full")?.estimate.worst_rpo_seconds).toBe(86400);
  });

  it("lays a frame's run progress and window over the policies, and nothing else", async () => {
    const { store, server } = await onBackups(true);
    const base = golden("resize").filter(
      (m): m is FrameMessage => m.type === "frame" && m.tick > 0,
    )[0]!;
    const frame = {
      ...base,
      durability: {
        runs: [{ policy: "ledger-incr", target: "backups", progress: 0.4 }],
        restores: [],
        windows: [
          { policy: "ledger-pitr", from: "2027-01-04T00:00:00Z", to: "2027-01-04T00:30:00Z" },
        ],
      },
    } as FrameMessage;
    server.tick = frame.tick + 1;
    server.streams[0]!.push(frame);
    await settle();
    const incr = policyOf(store.model.state, "ledger-incr")!;
    expect(incr.running?.progress).toBe(0.4);
    expect(policyOf(store.model.state, "ledger-pitr")?.window).toEqual({
      from: "2027-01-04T00:00:00Z",
      to: "2027-01-04T00:30:00Z",
    });
    // A policy with no run in the frame keeps its report as the state sent it.
    expect(policyOf(store.model.state, "ledger-full")?.reports).toEqual([]);
  });

  it("holds none in a game without durability, and reads as before", async () => {
    const { store } = await onBackups(false);
    expect(store.model.state?.durability).toBeUndefined();
    expect(policies(store.model.state)).toEqual([]);
    expect(copies(store.model.state)).toEqual([]);
    expect(setPolicyEntry(store.model.actions)).toBeUndefined();
  });
});

// ux D518's durability re-reads: which notices and frames call for the
// state and the listing, which for the state alone, and which for none.
describe("v0.5's durability re-reads", () => {
  /** A connected store whose state holds ui-backups's durability, a restore of Orders running on db. */
  async function backed() {
    const { server, store, calls } = await connected();
    const held = structuredClone(uiBackupsState.durability!);
    held.restores = [
      {
        box: "db",
        what: "data.ledger",
        mode: "full",
        phase: "copy",
        test: false,
        progress: 0.2,
        paused: false,
        expected_end: "2027-01-04T10:00:00Z",
      },
    ];
    store.model.state!.durability = held;
    const sameDay = golden("resize").filter(
      (m): m is FrameMessage => m.type === "frame" && m.tick > 0 && m.time.startsWith("2027-01-04"),
    );
    return { server, store, calls, frames: sameDay };
  }
  const frameWith = (
    base: FrameMessage,
    durability: NonNullable<FrameMessage["durability"]>,
  ): FrameMessage => ({ ...base, durability });
  const same = {
    runs: [],
    restores: [
      {
        box: "db",
        what: "data.ledger",
        phase: "copy",
        test: false,
        progress: 0.5,
        paused: false,
        expected_end: "2027-01-04T11:30:00Z",
      },
    ],
    windows: [],
  };

  it("reads the state and the listing on the notices that start or end a run, a test or a restore", async () => {
    expect([...DURABILITY_REREADS]).toEqual([
      "backup_failed",
      "test_finished",
      "restore_started",
      "restore_finished",
      "restore_failed",
      "box_encrypted",
      "data_lost",
      "region_outage",
    ]);
    for (const kind of DURABILITY_REREADS) {
      const { server, calls } = await connected();
      server.streams[0]!.push(notice(kind));
      await settle();
      expect(calls, kind).toMatchObject({ getGame: 2, getActions: 2 });
    }
  });

  it.each(["shipping_stopped", "shipping_caught_up"])(
    "reads the state alone on %s: the listing offers the same as before",
    async (kind) => {
      const { server, calls } = await connected();
      server.streams[0]!.push(notice(kind));
      await settle();
      expect(calls).toMatchObject({ getGame: 2, getActions: 1 });
    },
  );

  it.each(["restore_paused", "restore_resumed"])(
    "reads nothing on %s: the frames carry it",
    async (kind) => {
      const { server, calls } = await connected();
      server.streams[0]!.push(notice(kind));
      await settle();
      expect(calls).toMatchObject({ getGame: 1, getActions: 1 });
    },
  );

  it("lays a restore's phase, progress, pause and moving expected end over the state, reading nothing", async () => {
    const { server, store, calls, frames } = await backed();
    server.streams[0]!.push(frameWith(frames[0]!, same));
    await settle();
    const r = store.model.state!.durability!.restores[0]!;
    expect(r.progress).toBe(0.5);
    expect(r.expected_end).toBe("2027-01-04T11:30:00Z");
    // After a pause the end is later; paused, the frame still carries its figure.
    server.streams[0]!.push(
      frameWith(frames[1]!, {
        ...same,
        restores: [{ ...same.restores[0]!, paused: true, expected_end: "2027-01-04T12:00:00Z" }],
      }),
    );
    await settle();
    expect(store.model.state!.durability!.restores[0]).toMatchObject({
      paused: true,
      expected_end: "2027-01-04T12:00:00Z",
    });
    // A restore whose end is not known: the frame leaves the field out, and so does the state.
    const open = { ...same.restores[0]! } as Record<string, unknown>;
    delete open.expected_end;
    server.streams[0]!.push(
      frameWith(frames[2]!, { ...same, restores: [open as (typeof same.restores)[0]] }),
    );
    await settle();
    expect(store.model.state!.durability!.restores[0]!.expected_end).toBeUndefined();
    expect(calls).toMatchObject({ getGame: 1, getActions: 1 });
  });

  it("reads the state and the listing when a frame's restores or runs are not those the store holds", async () => {
    const { server, calls, frames } = await backed();
    server.streams[0]!.push(frameWith(frames[0]!, { ...same, restores: [] }));
    await settle();
    expect(calls).toMatchObject({ getGame: 2, getActions: 2 });
    const { server: other, calls: otherCalls, frames: more } = await backed();
    other.streams[0]!.push(
      frameWith(more[0]!, {
        ...same,
        runs: [{ policy: "ledger-incr", target: "backups", progress: 0.1 }],
      }),
    );
    await settle();
    expect(otherCalls).toMatchObject({ getGame: 2, getActions: 2 });
  });

  it("reads the state and the listing when a frame's time passes a courier's arrival", async () => {
    const { server, store, calls, frames } = await backed();
    store.model.state!.durability!.disks[0] = {
      part: "r1",
      box: "app",
      offline: true,
      carried_to: "vault",
      arrives: new Date(Date.parse(frames[0]!.time) + 30_000).toISOString().replace(".000Z", "Z"),
    };
    server.streams[0]!.push(frameWith(frames[0]!, same));
    await settle();
    expect(calls).toMatchObject({ getGame: 1, getActions: 1 });
    server.streams[0]!.push(frameWith(frames[1]!, same));
    await settle();
    expect(calls).toMatchObject({ getGame: 2, getActions: 2 });
  });
});
