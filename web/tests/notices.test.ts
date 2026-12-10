// Each notice in words (screens/game, Notice Wording; v0.2 MS §7.3, spec
// D133, D177): every v0.1 kind worded from its fields in the screen's
// formats, over the golden streams' notices, and the server's text for a
// kind or a field set the messages file does not know. v0.3's kinds
// (rule_notice_kinds) each worded from its fields, accounts by their labels
// in their contract segment's accounts, a lost one included.
// @test-link [[rule_alerts_and_notices_never_look_alike]]
// @test-link [[rule_ui_reads_player_view_only]]
// @test-link [[specification_ui_notice_wording]]
// @test-link [[rule_notice_kinds]]
import { readFileSync, readdirSync } from "node:fs";
import { resolve } from "node:path";
import { describe, expect, it } from "vitest";
import {
  noticeWords,
  severityChip,
  WORDED_KINDS,
  type NoticeContext,
  type NoticeLike,
} from "../src/notices";

// The golden scenarios' names, as their player view gives them.
const ctx: NoticeContext = {
  boxes: [
    { id: "app", label: "App server" },
    { id: "db", label: "Database" },
  ],
  segments: [
    { id: "bakeries", label: "Bakeries" },
    {
      id: "firms",
      label: "Accounting firms",
      accounts: [
        { id: "acme", label: "Acme & Co" },
        // Lost at its renewal: still listed, so still named.
        { id: "hartley", label: "Hartley Group" },
        { id: "brightbooks", label: "Brightbooks" },
        { id: "ledger-lane", label: "Ledger Lane" },
        { id: "tallyhouse", label: "Tallyhouse" },
      ],
    },
    { id: "cafes", label: "Cafes" },
  ],
  offers: [{ id: "pilot" }, { id: "hartley" }, { id: "kiosk" }],
  currency: "USD",
  clock: "2027-01-04T08:42:17Z",
  start: "2027-01-04T00:00:00Z",
  end: "2027-01-06T00:00:00Z",
  objectives: [
    { index: 0, kind: "survive", params: {}, judged: "whole_game" },
    { index: 1, kind: "customer_count", params: { at_least: 8 }, on: "2027-01-06T00:00:00Z" },
  ],
};

const notice = (
  kind: string,
  fields: Record<string, string>,
  text = "server text",
): NoticeLike => ({
  kind,
  text,
  fields: Object.entries(fields).map(([name, value]) => ({ name, value })),
});

const words = (n: NoticeLike) => noticeWords(n, ctx).text;

const goldenDir = resolve(process.cwd(), "tests/golden") + "/";
const goldenNotices: NoticeLike[] = readdirSync(goldenDir)
  .filter((f) => f.endsWith(".ndjson"))
  .flatMap((f) =>
    readFileSync(goldenDir + f, "utf8")
      .split("\n")
      .filter((line) => line !== "")
      .map((line) => JSON.parse(line) as { type: string } & NoticeLike)
      .filter((m) => m.type === "notice"),
  );

describe("the golden streams' notices", () => {
  it("are every one worded by the UI, never by the server's text", () => {
    expect(goldenNotices.length).toBeGreaterThan(0);
    for (const n of goldenNotices) {
      const w = noticeWords(n, ctx);
      expect(w.fallback, `${n.kind}: ${n.text}`).toBe(false);
      expect(w.text).not.toBe(n.text);
      // Boxes and segments by their labels, never their ids.
      expect(w.text).not.toMatch(/\b(app|db|bakeries)\b/);
    }
  });

  it("cover the v0.1 and v0.3 kinds the replays emit", () => {
    expect(new Set(goldenNotices.map((n) => n.kind))).toEqual(
      new Set([
        "game_started",
        "customers_lost",
        "billing",
        "action_started",
        "action_completed",
        "objective_failed",
        "game_ended",
        // v0.3's golden cases (v0.3 MS §15.1).
        "customers_won",
        "support_tickets",
        "renewal_upcoming",
        "account_renewed",
        "account_lost",
        "marketing_push_announced",
        "offer_received",
        "offer_accepted",
        "offer_lapsed",
      ]),
    );
  });
});

describe("each v0.1 kind", () => {
  it("game_started: the words, then the briefing link; the briefing itself is not shown", () => {
    const w = noticeWords(notice("game_started", { briefing: "You run Ledgerly." }), ctx);
    expect(w).toEqual({ text: "The game has started.", briefing: true, fallback: false });
  });

  it("customers_lost: the count, the segment's label and the reasons", () => {
    expect(words(notice("customers_lost", { segment: "bakeries", unhappy: "1", other: "1" }))).toBe(
      "2 customers in Bakeries cancelled their subscription: 1 unhappy with the service, 1 for other reasons.",
    );
    expect(words(notice("customers_lost", { segment: "bakeries", unhappy: "1", other: "0" }))).toBe(
      "1 customer in Bakeries cancelled their subscription, unhappy with the service.",
    );
    expect(words(notice("customers_lost", { segment: "bakeries", unhappy: "0", other: "3" }))).toBe(
      "3 customers in Bakeries cancelled their subscription, for other reasons.",
    );
  });

  it("customers_won", () => {
    expect(words(notice("customers_won", { segment: "bakeries", count: "1" }))).toBe(
      "1 customer in Bakeries subscribed.",
    );
    expect(words(notice("customers_won", { segment: "bakeries", count: "12" }))).toBe(
      "12 customers in Bakeries subscribed.",
    );
  });

  it("billing: amounts with the scenario's currency", () => {
    expect(
      words(
        notice("billing", {
          revenue: "490.00",
          charges: "60.00",
          expenses: "1030.00",
          balance: "-400.00",
        }),
      ),
    ).toBe("Billing: revenue $490.00, hosting $60.00, expenses $1,030.00; cash now −$400.00.");
  });

  it("action_started: the action, the box's label, the size, and the up-at time as the clock shows it", () => {
    expect(
      words(
        notice("action_started", {
          kind: "resize",
          target: "app",
          size: "vm-2",
          up_at: "2027-01-04T08:43:17Z",
        }),
      ),
    ).toBe("Resize of App server to vm-2 started. It is due up at 08:43:17 UTC.");
    expect(
      words(
        notice("action_started", { kind: "restart", target: "db", up_at: "2027-01-05T00:01:00Z" }),
      ),
    ).toBe("Restart of Database started. It is due up at Tue 01-05 00:01:00 UTC.");
    expect(words(notice("action_started", { kind: "restart", target: "db" }))).toBe(
      "Restart of Database started.",
    );
  });

  it("action_completed", () => {
    expect(words(notice("action_completed", { kind: "restart", target: "app" }))).toBe(
      "Restart of App server completed; it is up.",
    );
    expect(words(notice("action_completed", { kind: "resize", target: "app" }))).toBe(
      "Resize of App server completed; it is up.",
    );
  });

  it("objective_met and objective_failed: numbered from 1, worded as the briefing words them", () => {
    expect(words(notice("objective_met", { index: "1", kind: "customer_count" }))).toBe(
      "Objective 2 met: At least 8 customers on Wed 2027-01-06.",
    );
    expect(words(notice("objective_failed", { index: "0", kind: "survive" }))).toBe(
      "Objective 1 failed: Survive to the end without going bankrupt.",
    );
    // An objective the game does not list: its number alone.
    expect(words(notice("objective_failed", { index: "5", kind: "survive" }))).toBe(
      "Objective 6 failed.",
    );
  });

  it("game_ended: the outcome, then the reason in words", () => {
    expect(words(notice("game_ended", { outcome: "won", reason: "end" }))).toBe(
      "The game has ended: won. All objectives met.",
    );
    expect(words(notice("game_ended", { outcome: "lost", reason: "bankrupt" }))).toBe(
      "The game has ended: lost. Bankrupt: cash fell below the overdraft.",
    );
    expect(words(notice("game_ended", { outcome: "lost", reason: "objective_failed:0" }))).toBe(
      "The game has ended: lost. Objective 1 failed: Survive to the end without going bankrupt.",
    );
  });
});

describe("each v0.3 kind", () => {
  // Every v0.3 kind of rule_notice_kinds, worded from its fields; the
  // severity chip is the notice's own, as sent.
  const cases: [string, Record<string, string>, string, string][] = [
    [
      "offer_received",
      { offer: "pilot", title: "Hartley Group wants a pilot", deadline: "2027-02-04T09:00:59Z" },
      "info",
      "Offer: “Hartley Group wants a pilot”. Answer by Thu 2027-02-04 09:00 UTC.",
    ],
    [
      "offer_accepted",
      { offer: "pilot", title: "Hartley Group wants a pilot" },
      "info",
      "You accepted the offer “Hartley Group wants a pilot”.",
    ],
    [
      "offer_declined",
      { offer: "pilot", title: "Hartley Group wants a pilot" },
      "info",
      "You declined the offer “Hartley Group wants a pilot”.",
    ],
    [
      "offer_lapsed",
      { offer: "pilot", title: "Hartley Group wants a pilot" },
      "warning",
      "The offer “Hartley Group wants a pilot” lapsed: it was not answered in time.",
    ],
    [
      "marketing_push_announced",
      { segment: "bakeries", starts: "2027-01-20T14:32:00Z" },
      "info",
      "A marketing push for Bakeries starts Wed 2027-01-20 14:32 UTC.",
    ],
    [
      "marketing_push_started",
      { segment: "bakeries", ends: "2027-01-23T14:32:00Z" },
      "info",
      "A marketing push for Bakeries has started; it runs until Sat 2027-01-23 14:32 UTC.",
    ],
    [
      "support_tickets",
      { segment: "firms", count: "3", since: "2027-01-04T08:12:00Z" },
      "warning",
      "3 tickets from Accounting firms since 08:12:00 UTC.",
    ],
    [
      "support_tickets",
      { segment: "bakeries", count: "1", since: "2027-01-03T22:40:00Z" },
      "warning",
      "1 ticket from Bakeries since Sun 01-03 22:40:00 UTC.",
    ],
    [
      "social_spike",
      { mentions: "9" },
      "warning",
      "A spike of social mentions: 9 mentions in 15 minutes.",
    ],
    [
      "refund_requested",
      { segment: "bakeries", count: "2", amount: "98.00" },
      "warning",
      "2 refunds requested in Bakeries: $98.00.",
    ],
    [
      "refund_requested",
      { segment: "bakeries", count: "1", amount: "49.00" },
      "warning",
      "1 refund requested in Bakeries: $49.00.",
    ],
    [
      "renewal_upcoming",
      { segment: "firms", account: "acme", renewal: "2027-03-01T00:00:00Z", outlook: "on_track" },
      "info",
      "Acme & Co in Accounting firms renews on Mon 2027-03-01. The account manager expects it to renew.",
    ],
    [
      "renewal_upcoming",
      { segment: "firms", account: "acme", renewal: "2027-03-01T00:00:00Z", outlook: "at_risk" },
      "warning",
      "Acme & Co in Accounting firms renews on Mon 2027-03-01. The account manager thinks it is at risk.",
    ],
    [
      "account_renewed",
      { segment: "firms", account: "acme", next_renewal: "2028-03-01T00:00:00Z" },
      "info",
      "Acme & Co in Accounting firms renewed its contract. Next renewal Wed 2028-03-01.",
    ],
    [
      "account_lost",
      { segment: "firms", account: "hartley", cause: "unhappy" },
      "critical",
      "Hartley Group in Accounting firms did not renew, unhappy with the service. It leaves; invoices already sent will still be paid.",
    ],
    [
      "account_lost",
      { segment: "firms", account: "hartley", cause: "other" },
      "critical",
      "Hartley Group in Accounting firms did not renew, for other reasons. It leaves; invoices already sent will still be paid.",
    ],
    [
      "segment_activated",
      { segment: "firms" },
      "info",
      "Accounting firms is now a customer segment.",
    ],
  ];

  it.each(cases)("%s: %j", (kind, fields, severity, expected) => {
    const n = notice(kind, fields);
    const w = noticeWords(n, ctx);
    expect(w.fallback).toBe(false);
    expect(w.text).toBe(expected);
    expect(w.briefing).toBe(false);
    // The chip is the notice's own severity: the UI decides none.
    expect(severityChip(severity).text).toContain(severity.toUpperCase());
  });

  it("covers every v0.3 kind of rule_notice_kinds, each in the wording table", () => {
    const v03 = [
      "offer_received",
      "offer_accepted",
      "offer_declined",
      "offer_lapsed",
      "marketing_push_announced",
      "marketing_push_started",
      "support_tickets",
      "social_spike",
      "refund_requested",
      "renewal_upcoming",
      "account_renewed",
      "account_lost",
      "segment_activated",
    ];
    expect(new Set(cases.map(([kind]) => kind))).toEqual(new Set(v03));
    for (const kind of v03) expect(WORDED_KINDS).toContain(kind);
  });

  it("offer_received: the Read the offer link opens its offer; no other row has one", () => {
    const received = noticeWords(
      notice("offer_received", {
        offer: "pilot",
        title: "Hartley Group wants a pilot",
        deadline: "2027-02-04T09:00:00Z",
      }),
      ctx,
    );
    expect(received.offer).toBe("pilot");
    const accepted = noticeWords(notice("offer_accepted", { offer: "pilot", title: "T" }), ctx);
    expect(accepted.offer).toBeUndefined();
  });

  it("customers_won: its source when the field is present, v0.1's words without it", () => {
    expect(
      words(notice("customers_won", { segment: "bakeries", count: "12", source: "push" })),
    ).toBe("12 customers in Bakeries subscribed, from the marketing push.");
    expect(
      words(notice("customers_won", { segment: "bakeries", count: "2", source: "acquisition" })),
    ).toBe("2 customers in Bakeries subscribed.");
  });

  it("billing: the parts that are not zero, in order, then the balance", () => {
    const billing = (f: Record<string, string>) =>
      words(notice("billing", { revenue: "0.00", charges: "0.00", expenses: "0.00", ...f }));
    expect(
      billing({
        revenue: "490.00",
        invoice_payments: "0.00",
        charges: "60.00",
        expenses: "30.00",
        balance: "400.00",
      }),
    ).toBe("Billing: revenue $490.00, hosting $60.00, expenses $30.00; cash now $400.00.");
    expect(billing({ invoice_payments: "3000.00", balance: "3400.00" })).toBe(
      "Billing: invoice payments $3,000.00; cash now $3,400.00.",
    );
    expect(billing({ expenses: "4000.00", balance: "-600.00" })).toBe(
      "Billing: expenses $4,000.00; cash now −$600.00.",
    );
    expect(billing({ revenue: "1.00", invoice_payments: "2.00", balance: "3.00" })).toBe(
      "Billing: revenue $1.00, invoice payments $2.00; cash now $3.00.",
    );
    // invoice_payments absent (a game without day-level cash) reads as zero.
    expect(billing({ balance: "400.00" })).toBe("Billing: nothing due; cash now $400.00.");
    expect(billing({ invoice_payments: "0.00", balance: "400.00" })).toBe(
      "Billing: nothing due; cash now $400.00.",
    );
  });
});

describe("the server's text", () => {
  const fallback = (n: NoticeLike) => {
    const w = noticeWords(n, ctx);
    expect(w.fallback).toBe(true);
    expect(w.briefing).toBe(false);
    return w.text;
  };

  it("shows for a kind the messages file does not know", () => {
    expect(fallback(notice("incident_opened", { box: "app" }, "An incident opened."))).toBe(
      "An incident opened.",
    );
  });

  it("shows for a field set the wording cannot use", () => {
    // A needed field missing, a field it does not know, a duplicate.
    expect(fallback(notice("customers_won", { segment: "bakeries" }, "t1"))).toBe("t1");
    expect(
      fallback(notice("customers_won", { segment: "bakeries", count: "1", why: "x" }, "t2")),
    ).toBe("t2");
    expect(
      fallback({
        kind: "customers_won",
        text: "t3",
        fields: [
          { name: "segment", value: "bakeries" },
          { name: "count", value: "1" },
          { name: "count", value: "2" },
        ],
      }),
    ).toBe("t3");
    expect(fallback({ kind: "billing", text: "t4" })).toBe("t4");
  });

  it("shows for an id, an action kind, an outcome or a reason the UI does not know", () => {
    expect(fallback(notice("action_completed", { kind: "restart", target: "cache" }, "a"))).toBe(
      "a",
    );
    expect(fallback(notice("customers_won", { segment: "shops", count: "1" }, "b"))).toBe("b");
    expect(fallback(notice("action_completed", { kind: "migrate", target: "app" }, "c"))).toBe("c");
    expect(fallback(notice("game_ended", { outcome: "drawn", reason: "end" }, "d"))).toBe("d");
    expect(fallback(notice("game_ended", { outcome: "lost", reason: "meteor" }, "e"))).toBe("e");
    expect(fallback(notice("action_started", { kind: "resize", target: "app" }, "f"))).toBe("f");
    expect(
      fallback(notice("billing", { revenue: "x", charges: "1", expenses: "1", balance: "1" }, "g")),
    ).toBe("g");
  });

  it("shows for a v0.3 notice naming what the state does not hold, or a value it does not know", () => {
    const t = "server text";
    // An offer, a segment, an account the state does not hold.
    expect(fallback(notice("offer_accepted", { offer: "other", title: "T" }))).toBe(t);
    expect(
      fallback(
        notice("offer_received", { offer: "other", title: "T", deadline: "2027-02-04T09:00:00Z" }),
      ),
    ).toBe(t);
    expect(fallback(notice("segment_activated", { segment: "shops" }))).toBe(t);
    expect(
      fallback(notice("account_lost", { segment: "firms", account: "zeta", cause: "other" })),
    ).toBe(t);
    expect(
      fallback(notice("account_lost", { segment: "bakeries", account: "acme", cause: "other" })),
    ).toBe(t);
    // An outlook, a source, a cause it does not know.
    expect(
      fallback(
        notice("renewal_upcoming", {
          segment: "firms",
          account: "acme",
          renewal: "2027-03-01T00:00:00Z",
          outlook: "doubtful",
        }),
      ),
    ).toBe(t);
    expect(
      fallback(notice("customers_won", { segment: "bakeries", count: "1", source: "referral" })),
    ).toBe(t);
    expect(
      fallback(notice("account_lost", { segment: "firms", account: "acme", cause: "merger" })),
    ).toBe(t);
    // A field missing, a field it does not know, a value not in its form.
    expect(fallback(notice("social_spike", {}))).toBe(t);
    expect(fallback(notice("social_spike", { mentions: "9", window: "15" }))).toBe(t);
    expect(fallback(notice("social_spike", { mentions: "many" }))).toBe(t);
    expect(fallback(notice("marketing_push_started", { segment: "bakeries", ends: "soon" }))).toBe(
      t,
    );
    expect(
      fallback(notice("refund_requested", { segment: "bakeries", count: "1", amount: "x" })),
    ).toBe(t);
  });

  it("shows segment_activated's text until the state read it triggers lands, then its words", () => {
    const activated = notice(
      "segment_activated",
      { segment: "schools" },
      "The segment schools is open.",
    );
    expect(noticeWords(activated, ctx)).toMatchObject({
      text: "The segment schools is open.",
      fallback: true,
    });
    const read = { ...ctx, segments: [...ctx.segments, { id: "schools", label: "Schools" }] };
    expect(noticeWords(activated, read)).toMatchObject({
      text: "Schools is now a customer segment.",
      fallback: false,
    });
  });
});

describe("severityChip", () => {
  it("is an outline chip with its glyph and word, never the alert's tag", () => {
    expect(severityChip("info")).toEqual({ className: "chip chip-info", text: "○ INFO" });
    expect(severityChip("warning")).toEqual({ className: "chip chip-warn", text: "△ WARNING" });
    expect(severityChip("critical")).toEqual({ className: "chip chip-crit", text: "◆ CRITICAL" });
    for (const s of ["info", "warning", "critical"]) {
      expect(severityChip(s).className).not.toContain("chip-alert");
      expect(severityChip(s).text).not.toContain("▲");
    }
  });
});
