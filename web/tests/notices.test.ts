// Each notice in words (screens/game, Notice Wording; v0.2 MS §7.3, spec
// D133, D177): every v0.1 kind worded from its fields in the screen's
// formats, over the golden streams' notices, and the server's text for a
// kind or a field set the messages file does not know. v0.3's kinds
// (rule_notice_kinds) each worded from its fields, accounts by their labels
// in their contract segment's accounts, a lost one included. v0.4's
// hardware kinds (rule_hardware_notice_kinds) on ui-hardware's names: parts
// as their row names them, each row's link, and "support tickets".
// @test-link [[rule_ui_reads_player_view_only]]
import { readFileSync, readdirSync } from "node:fs";
import { resolve } from "node:path";
import { describe, expect, it } from "vitest";
import { noticeWords, WORDED_KINDS, type NoticeContext, type NoticeLike } from "../src/notices";
import { severityChip } from "../src/severity";
import { uiHardware } from "./ui-hardware";

// The golden scenarios' names, as their player view gives them.
const ctx: NoticeContext = {
  boxes: [
    { id: "app", label: "App server" },
    { id: "db", label: "Database" },
    // v0.5's golden cases' six boxes and their backups.
    { id: "api-gateway-1", label: "API gateway" },
    { id: "service-a-1", label: "Auth service" },
    { id: "service-b-1", label: "Invoices" },
    { id: "service-c-1", label: "Payments" },
    {
      id: "db-main-1",
      label: "Main database",
      data: [{ name: "data.main", label: "The main data" }],
    },
    {
      id: "db-auth-1",
      label: "Auth database",
      data: [{ name: "data.accounts", label: "The accounts" }],
    },
    { id: "backups-1", label: "Backups" },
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
    { id: "hotels", label: "Hotels" },
  ],
  offers: [{ id: "pilot" }, { id: "hartley" }, { id: "kiosk" }],
  // v0.4's golden cases' office and its parts, as the inventory names them.
  sites: [{ id: "office", label: "The office" }],
  inventory: [
    {
      site: "office",
      parts: [
        { id: "sw1", label: "Switch sw1 at The office" },
        { id: "line1", label: "Internet line line1 at The office" },
        { id: "d1", label: "Disk d1 of App server" },
        { id: "d2", label: "Disk d2 of App server" },
        { id: "p1", label: "Power supply p1 of App server" },
        { id: "p2", label: "Power supply p2 of App server" },
      ],
    },
  ],
  // v0.5's golden cases' policies.
  durability: {
    policies: [
      { id: "main-full", settings: { what: "data.main", where: ["backups-1"] } },
      { id: "main-peak", settings: { what: "data.main", where: ["backups-1"] } },
      { id: "main-nightly", settings: { what: "data.main", where: ["backups-1"] } },
      { id: "main-locked", settings: { what: "data.main", where: ["backups-1"] } },
      { id: "main-pitr", settings: { what: "data.main", where: ["backups-1"] } },
      { id: "main-img", settings: { what: "image.db-main-1", where: ["backups-1"] } },
    ],
  },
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
      // Worded from its fields: the server's text, replaced, never shows,
      // even where the UI's words happen to be the server's.
      const w = noticeWords({ ...n, text: "server text" }, ctx);
      expect(w.fallback, `${n.kind}: ${n.text}`).toBe(false);
      expect(w.text).not.toContain("server text");
      // Boxes and segments by their labels, never their ids.
      expect(w.text).not.toMatch(/\b(app|db|bakeries)\b/);
    }
  });

  // @test-link [[rule_notice_kinds]]
  it("cover the v0.1, v0.3, v0.4 and v0.5 kinds the replays emit", () => {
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
        // v0.4's golden cases (MS v0.4 §17.1).
        "arrived_on_site",
        "parts_delivered",
        "part_swapped",
        "rebuild_started",
        "rebuild_finished",
        "rebuild_failed",
        "reinstall_finished",
        "ticket_opened",
        "ticket_resolved",
        // v0.5's golden cases: a restore, a loss, an attack, a log's shipping.
        "restore_started",
        "restore_finished",
        "restore_failed",
        "data_lost",
        "box_encrypted",
        "shipping_caught_up",
        "shipping_stopped",
        "test_finished",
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
      "Objective 2 met: Keep at least 8 customers on Wed 2027-01-06.",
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
      "3 support tickets from Accounting firms since 08:12:00 UTC.",
    ],
    [
      "support_tickets",
      { segment: "bakeries", count: "1", since: "2027-01-03T22:40:00Z" },
      "warning",
      "1 support ticket from Bakeries since Sun 01-03 22:40:00 UTC.",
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

  // @test-link [[specification_ui_notice_wording]]
  it.each(cases)("%s: %j", (kind, fields, severity, expected) => {
    const n = notice(kind, fields);
    const w = noticeWords(n, ctx);
    expect(w.fallback).toBe(false);
    expect(w.text).toBe(expected);
    expect(w.briefing).toBe(false);
    // The chip is the notice's own severity: the UI decides none.
    expect(severityChip(severity).text).toContain(severity.toUpperCase());
  });

  // @test-link [[rule_notice_kinds]]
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

describe("each v0.4 hardware kind", () => {
  // ui-hardware's names: its boxes, sites and inventory.
  const hctx: NoticeContext = {
    ...ctx,
    sites: uiHardware.sites,
    inventory: uiHardware.inventory,
  };
  const hw = (kind: string, fields: Record<string, string>) =>
    noticeWords(notice(kind, fields), hctx);
  const site = (id: string, label: string) => ({ kind: "site", id, label });
  const box = (id: string, label: string) => ({ kind: "box", id, label });
  const ticket = (fields: Record<string, string>) => ({
    ticket: "ticket-1",
    supplier: "isp:isp-pro",
    supplier_kind: "isp",
    supplier_label: "Fibrelink",
    part: "line1",
    part_label: "Internet line line1 at The office",
    ...fields,
  });

  // @test-link [[rule_hardware_notice_kinds]]
  it("covers the 13 kinds of rule_hardware_notice_kinds, each in the wording table", () => {
    const kinds = [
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
    ];
    expect(kinds.filter((k) => !WORDED_KINDS.includes(k))).toEqual([]);
  });

  it("arrived_on_site: the site's label, Open site", () => {
    expect(hw("arrived_on_site", { site: "office" })).toMatchObject({
      text: "You are on site at The office.",
      link: site("office", "The office"),
      fallback: false,
    });
  });

  it("parts_delivered: the count of spares, the site and the model's label, Open site", () => {
    const fields = { site: "office", model: "hdd-4tb-nas", model_label: "4 TB NAS hard drive" };
    expect(hw("parts_delivered", { ...fields, count: "2" })).toMatchObject({
      text: "2 spares delivered to The office: 4 TB NAS hard drive.",
      link: site("office", "The office"),
    });
    expect(hw("parts_delivered", { ...fields, count: "1" }).text).toBe(
      "1 spare delivered to The office: 4 TB NAS hard drive.",
    );
  });

  it("part_swapped: the part as its row names it, the doer and the spare put in; Open box or Open site", () => {
    expect(
      hw("part_swapped", {
        part: "d1",
        part_label: "Disk d1 of App server",
        box: "app",
        model: "hdd-4tb-nas",
        model_label: "4 TB NAS hard drive",
        by: "contractor",
      }),
    ).toMatchObject({
      text: "Disk d1 of App server swapped by the contractor (4 TB NAS hard drive).",
      link: box("app", "App server"),
    });
    expect(
      hw("part_swapped", {
        part: "sw1",
        part_label: "Switch sw1 at The office",
        site: "office",
        model: "switch-8p",
        model_label: "8-port switch",
        by: "self",
      }),
    ).toMatchObject({
      text: "Switch sw1 at The office swapped by you (8-port switch).",
      link: site("office", "The office"),
    });
  });

  it("part_installed: a part the inventory does not hold yet by its part_label; each doer", () => {
    const fields = {
      part: "p9",
      part_label: "Power supply p9 of App server",
      box: "app",
      model: "psu-550w",
      model_label: "550 W power supply",
    };
    expect(hw("part_installed", { ...fields, by: "self" })).toMatchObject({
      text: "Power supply p9 of App server installed by you (550 W power supply).",
      link: box("app", "App server"),
    });
    expect(hw("part_installed", { ...fields, by: "remote_hands" }).text).toBe(
      "Power supply p9 of App server installed by remote hands (550 W power supply).",
    );
    expect(
      hw("part_installed", {
        part: "ups1",
        part_label: "UPS ups1 at The office",
        site: "office",
        model: "ups-1500va",
        model_label: "1,500 VA UPS",
        by: "contractor",
      }).text,
    ).toBe("UPS ups1 at The office installed by the contractor (1,500 VA UPS).");
  });

  it("line_installed: the new line at its site, Open site", () => {
    expect(
      hw("line_installed", {
        part: "line3",
        part_label: "Internet line line3 at The office",
        site: "office",
        model: "isp-pro",
        model_label: "Pro internet line",
      }),
    ).toMatchObject({
      text: "The ISP installed Internet line line3 at The office.",
      link: site("office", "The office"),
    });
  });

  it("rebuild_started, rebuild_finished, reinstall_finished: the box's label, Open box", () => {
    expect(hw("rebuild_started", { box: "app", ends: "2027-01-04T18:20:00Z" })).toMatchObject({
      text: "Rebuild of App server's array started; it ends at 18:20:00 UTC.",
      link: box("app", "App server"),
    });
    expect(hw("rebuild_started", { box: "app" }).text).toBe(
      "Rebuild of App server's array started.",
    );
    expect(hw("rebuild_finished", { box: "app" })).toMatchObject({
      text: "Rebuild of App server's array finished.",
      link: box("app", "App server"),
    });
    expect(hw("reinstall_finished", { box: "app" })).toMatchObject({
      text: "Reinstall of App server finished.",
      link: box("app", "App server"),
    });
  });

  it("rebuild_failed by the replacement: the array still degraded, not lost", () => {
    expect(hw("rebuild_failed", { box: "app", cause: "replacement_failed" })).toMatchObject({
      text: "Rebuild of App server's array failed: the replacement disk failed, and the array is still degraded.",
      link: box("app", "App server"),
    });
  });

  // @test-link [[rule_hardware_notice_kinds]]
  it("rebuild_failed: the array lost, then each cause; any other cause adds nothing", () => {
    const lost = "Rebuild of App server's array failed: the array is lost.";
    expect(hw("rebuild_failed", { box: "app", cause: "unreadable_sector" })).toMatchObject({
      text: `${lost} A disk could not read a sector back (an unrecoverable read error).`,
      link: box("app", "App server"),
    });
    expect(hw("rebuild_failed", { box: "app", cause: "member_failed" }).text).toBe(
      `${lost} Another disk of the array failed during the rebuild.`,
    );
    expect(hw("rebuild_failed", { box: "app", cause: "flood" }).text).toBe(lost);
  });

  it("action_failed: each reason, Open box; unreachable never says why, its lead the glossary's term", () => {
    const failed = (reason: string, kind = "rebuild_array") =>
      hw("action_failed", { kind, target: "app", reason });
    expect(failed("unreachable")).toMatchObject({
      text: "Could not reach App server.",
      term: { key: "unreachable", words: "Could not reach" },
      link: box("app", "App server"),
    });
    expect(failed("unreachable", "swap_part").text).toBe("Could not reach App server.");
    expect(failed("no_replacement")).toMatchObject({
      text: "Rebuild of App server's array did not start: no replacement disk is in place yet.",
      link: box("app", "App server"),
    });
    expect(failed("no_replacement").term).toBeUndefined();
    expect(failed("array_ok").text).toBe(
      "Rebuild of App server's array did not start: the array is ok.",
    );
  });

  it("action_started: a reinstall's start with its up-at time", () => {
    expect(
      hw("action_started", { kind: "reinstall", target: "app", up_at: "2027-01-04T22:40:00Z" }),
    ).toEqual({
      text: "Reinstall of App server started. It is due up at 22:40:00 UTC.",
      briefing: false,
      fallback: false,
    });
  });

  it("ticket_opened: the supplier's label, the part and the expected-by instant, Open in Suppliers", () => {
    expect(
      hw("ticket_opened", ticket({ status: "open", expected_by: "2027-01-13T11:00:00Z" })),
    ).toMatchObject({
      text: "Repair ticket opened with Fibrelink for Internet line line1 at The office; expected by Wed 2027-01-13 11:00 UTC.",
      link: { kind: "ticket", id: "ticket-1", part: "Internet line line1 at The office" },
    });
    expect(hw("ticket_opened", ticket({ status: "open" })).text).toBe(
      "Repair ticket opened with Fibrelink for Internet line line1 at The office.",
    );
  });

  it("ticket_updated: a known incident at the part's site; any other status as sent", () => {
    expect(hw("ticket_updated", ticket({ status: "known_incident" }))).toMatchObject({
      text: "Repair ticket for Internet line line1 at The office: known incident, a network outage at The office. It closes when the outage ends.",
      link: { kind: "ticket", id: "ticket-1" },
    });
    expect(hw("ticket_updated", ticket({ status: "parts_ordered" })).text).toBe(
      "Repair ticket for Internet line line1 at The office: parts ordered.",
    );
  });

  it("ticket_resolved: each final status, and any other as sent", () => {
    const closed = (status: string) => hw("ticket_resolved", ticket({ status })).text;
    const head = "Repair ticket for Internet line line1 at The office closed: ";
    expect(closed("resolved")).toBe(`${head}fixed by Fibrelink.`);
    expect(closed("no_fault_found")).toBe(`${head}no fault found. Fibrelink found it working.`);
    expect(closed("known_incident")).toBe(`${head}known incident, the outage is over.`);
    expect(closed("replaced_under_warranty")).toBe(`${head}replaced under warranty.`);
    expect(hw("ticket_resolved", ticket({ status: "resolved" })).link).toEqual({
      kind: "ticket",
      id: "ticket-1",
      part: "Internet line line1 at The office",
    });
  });

  it("has no site or box link when the state does not hold it", () => {
    const w = hw("part_swapped", {
      part: "d1",
      part_label: "Disk d1 of App server",
      box: "app",
      model: "hdd-4tb-nas",
      model_label: "4 TB NAS hard drive",
      by: "self",
    });
    expect(w.link).toEqual(box("app", "App server"));
    const noBox = noticeWords(
      notice("part_swapped", {
        part: "d1",
        part_label: "Disk d1 of App server",
        box: "app",
        model: "hdd-4tb-nas",
        model_label: "4 TB NAS hard drive",
        by: "self",
      }),
      { ...hctx, boxes: [] },
    );
    expect(noBox).toMatchObject({
      text: "Disk d1 of App server swapped by you (4 TB NAS hard drive).",
    });
    expect(noBox.link).toBeUndefined();
  });

  it("falls back to the text for a site, box, doer or reason the UI does not know", () => {
    const back = (kind: string, fields: Record<string, string>) => {
      const w = hw(kind, fields);
      expect(w.fallback, kind).toBe(true);
      expect(w.link).toBeUndefined();
      return w.text;
    };
    expect(back("arrived_on_site", { site: "moon" })).toBe("server text");
    expect(back("rebuild_finished", { box: "cache" })).toBe("server text");
    expect(back("action_failed", { kind: "rebuild_array", target: "app", reason: "tired" })).toBe(
      "server text",
    );
    expect(
      back("part_swapped", {
        part: "d1",
        part_label: "Disk d1 of App server",
        box: "app",
        model: "hdd-4tb-nas",
        model_label: "4 TB NAS hard drive",
        by: "robot",
      }),
    ).toBe("server text");
    // A part neither the inventory nor the notice's part_label names.
    expect(
      back("line_installed", { part: "line9", site: "office", model: "isp-pro", model_label: "x" }),
    ).toBe("server text");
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
  // @test-link [[rule_alerts_and_notices_never_look_alike]]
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

// v0.5's durability notices (screens/game, Notice Wording: Durability
// notices): every sentence is the backup tool's own report or the
// provider's, a policy by its id after what it copies, a destination never
// a "target", and a field the wording cannot use shows the server's text.
describe("the durability notices", () => {
  const dctx: NoticeContext = {
    ...ctx,
    boxes: [
      { id: "app", label: "App server" },
      {
        id: "db",
        label: "Main database",
        kind: "database",
        data: [{ name: "data.orders", label: "Orders" }],
      },
      { id: "test", label: "Test database", kind: "database" },
      { id: "backups", label: "Backups" },
    ],
    durability: {
      policies: [
        { id: "orders-nightly", settings: { what: "data.orders", where: ["backups"] } },
        { id: "orders-wal", settings: { what: "data.orders", where: ["backups"] } },
        { id: "db-image", settings: { what: "image.db", where: ["db", "removable.app"] } },
      ],
      restores: [{ box: "db", what: "data.orders", expected_end: "2027-01-04T15:05:00Z" }],
    },
  };
  const said = (n: NoticeLike) => noticeWords(n, dctx);
  const at = "2027-02-08T02:00:00Z";

  const cases: [string, Record<string, string>, string][] = [
    [
      "backup_failed",
      { policy: "orders-nightly", target: "backups", reason: "target_full" },
      "Backup of Orders (orders-nightly) failed: the destination Backups is full.",
    ],
    [
      "backup_failed",
      { policy: "orders-nightly", target: "backups", reason: "unreachable" },
      "Backup of Orders (orders-nightly) failed: the destination Backups could not be reached.",
    ],
    [
      "backup_failed",
      { policy: "orders-nightly", target: "backups", reason: "line_down" },
      "Backup of Orders (orders-nightly) failed: a line on the way to Backups is down.",
    ],
    [
      "backup_failed",
      { policy: "orders-nightly", target: "backups", reason: "source_down" },
      "Backup of Orders (orders-nightly) failed: its source, Main database, did not answer.",
    ],
    [
      "backup_failed",
      { policy: "db-image", target: "removable.app", reason: "target_full" },
      "Backup of Main database's image (db-image) failed: the destination the removable disks of App server is full.",
    ],
    [
      "shipping_stopped",
      { policy: "orders-wal", target: "backups" },
      "Continuous backup of Orders (orders-wal) stopped shipping log segments to Backups. What is written now is not protected until it catches up.",
    ],
    [
      "shipping_caught_up",
      { policy: "orders-wal" },
      "Continuous backup of Orders (orders-wal) caught up: every log segment is shipped.",
    ],
    [
      "test_finished",
      {
        policy: "orders-nightly",
        from: "backups",
        at,
        box: "test",
        usable: "true",
        duration: "4320",
      },
      "Restore test of Orders' copy of Mon 2027-02-08 02:00 UTC into Test database: usable, restored in 1 h 12 min. The copy is proved.",
    ],
    [
      "test_finished",
      { policy: "orders-nightly", from: "backups", at, box: "test", usable: "false" },
      "Restore test of Orders' copy of Mon 2027-02-08 02:00 UTC into Test database: the copy is unusable. The backup that made it is broken, though its runs reported success.",
    ],
    [
      "restore_started",
      {
        box: "db",
        what: "data.orders",
        mode: "full",
        policy: "orders-nightly",
        from: "backups",
        at,
        test: "false",
        expected_end: "2027-01-04T14:20:00Z",
      },
      "Full restore of Orders on Main database started from the copy of Mon 2027-02-08 02:00 UTC; what was written since is lost. It is expected to end about 14:20:00 UTC.",
    ],
    [
      "restore_started",
      {
        box: "db",
        what: "data.orders",
        mode: "partial",
        policy: "orders-nightly",
        from: "backups",
        at,
        test: "false",
        expected_end: "none",
      },
      "Partial restore of Orders on Main database started from the copy of Mon 2027-02-08 02:00 UTC: only what was lost.",
    ],
    [
      "restore_started",
      {
        box: "db",
        what: "data.orders",
        mode: "point_in_time",
        policy: "orders-wal",
        from: "backups",
        at: "2027-02-08T09:41:00Z",
        test: "false",
        expected_end: "2027-01-04T14:20:00Z",
      },
      "Restore of Orders on Main database to Mon 2027-02-08 09:41 UTC started. It is expected to end about 14:20:00 UTC.",
    ],
    [
      "restore_started",
      {
        box: "test",
        what: "data.orders",
        mode: "full",
        policy: "orders-nightly",
        from: "backups",
        at,
        test: "true",
        expected_end: "2027-01-04T10:00:00Z",
      },
      "Restore test of Orders from the copy of Mon 2027-02-08 02:00 UTC into Test database started. It is expected to end about 10:00:00 UTC.",
    ],
    [
      "restore_started",
      {
        box: "db",
        what: "image.db",
        mode: "full",
        policy: "db-image",
        from: "db",
        at,
        test: "false",
        expected_end: "2027-01-04T11:05:00Z",
      },
      "Image restore of Main database started from the copy of Mon 2027-02-08 02:00 UTC. It is expected to end about 11:05:00 UTC.",
    ],
    [
      "restore_paused",
      { box: "db", reason: "line_down" },
      "Restore of Orders on Main database paused: its copy cannot be reached. It carries on once it can.",
    ],
    [
      "restore_paused",
      { box: "db", reason: "unreachable" },
      "Restore of Orders on Main database paused: its copy cannot be reached. It carries on once it can.",
    ],
    [
      "restore_resumed",
      { box: "db" },
      "Restore of Orders on Main database resumed. It is expected to end about 15:05:00 UTC.",
    ],
    [
      "restore_finished",
      {
        box: "db",
        what: "data.orders",
        mode: "full",
        rpo_hours: "6.67",
        rpo_gb: "1.2",
        rto: "11100",
      },
      "Restore of Orders on Main database finished. Achieved RPO: 6 h 40 min of writes lost (1.2 GB). Achieved RTO: 3 h 5 min from the loss to service back.",
    ],
    [
      "restore_finished",
      { box: "db", what: "image.db", mode: "full", rpo_hours: "0", rpo_gb: "0", rto: "3600" },
      "Image restore of Main database finished; it boots. Its data is empty until restored.",
    ],
    [
      "restore_failed",
      {
        box: "db",
        what: "data.orders",
        reason: "copy_unusable",
        policy: "p",
        from: "backups",
        at: "2027-01-03T03:00:00Z",
      },
      "Restore of Orders on Main database failed. The copy of Sun 2027-01-03 03:00 UTC is unusable, found after the whole restore time. The backup that made it is broken, though its runs reported success.",
    ],
    [
      "restore_failed",
      { box: "db", what: "data.orders", reason: "copy_unusable" },
      "Restore of Orders on Main database failed. The copy is unusable, found after the whole restore time. The backup that made it is broken, though its runs reported success.",
    ],
    [
      "restore_failed",
      { box: "db", what: "data.orders", reason: "power_lost" },
      "Restore of Orders on Main database failed. Main database lost its power. The box is as it was before the restore; start it again once the power is back.",
    ],
    [
      "restore_failed",
      { box: "db", what: "data.orders", reason: "region_outage" },
      "Restore of Orders on Main database failed. Main database's cloud region went out. The box is as it was before the restore; start it again once the region is back.",
    ],
    [
      "restore_failed",
      { box: "db", what: "data.orders", reason: "array_lost" },
      "Restore of Orders on Main database failed. Main database's array was lost during the restore.",
    ],
    [
      "restore_failed",
      { box: "db", what: "data.orders", reason: "something_new" },
      "Restore of Orders on Main database failed.",
    ],
    [
      "box_encrypted",
      { box: "db" },
      "Main database is encrypted by ransomware. It is down until its image is restored or it is reinstalled; a restart does not bring it back.",
    ],
    [
      "data_lost",
      { data: "data.orders", cause: "data_deleted", share: "0.3" },
      "An operator's mistake deleted 30% of Orders on Main database. Its copies elsewhere are untouched.",
    ],
    [
      "data_lost",
      { data: "data.orders", cause: "data_deleted", share: "1" },
      "An operator's mistake deleted Orders on Main database. Its copies elsewhere are untouched.",
    ],
    [
      "data_lost",
      { data: "data.orders", cause: "ransomware", share: "1" },
      "Ransom note: ransomware deleted Orders on Main database, and every copy of it not under an object lock or on a carried disk.",
    ],
    [
      "data_lost",
      { data: "data.orders", cause: "region_outage", share: "1" },
      "Orders on Main database is lost in the region outage, and every copy of it stored in that region.",
    ],
    [
      "data_lost",
      { data: "data.orders", cause: "array_lost", share: "1" },
      "Orders on Main database is lost with its array.",
    ],
    [
      "region_outage",
      { until: "2027-01-05T18:00:00Z" },
      "The cloud provider reports a region outage: every cloud box is out of reach until Tue 01-05 18:00:00 UTC.",
    ],
    [
      "region_outage",
      {},
      "The cloud provider reports a region outage: every cloud box is out of reach until further notice.",
    ],
    [
      "action_failed",
      { kind: "restart", target: "db", reason: "restoring" },
      "Restart of Main database did not run: a restore is writing into it.",
    ],
    [
      "action_failed",
      { kind: "restart", target: "db", reason: "encrypted" },
      "Restart of Main database did not run: it is encrypted.",
    ],
  ];

  it.each(cases)("%s: %j", (kind, fields, expected) => {
    const w = said(notice(kind, fields));
    expect(w.fallback).toBe(false);
    expect(w.text).toBe(expected);
    expect(w.text).not.toMatch(/\btarget\b/i);
  });

  it("opens the box where the outcome is read, and none for a region outage", () => {
    const link = (kind: string, fields: Record<string, string>) => said(notice(kind, fields)).link;
    expect(
      link("backup_failed", { policy: "orders-nightly", target: "backups", reason: "target_full" }),
    ).toEqual({
      kind: "box",
      id: "db",
      label: "Main database",
    });
    expect(
      link("restore_finished", {
        box: "db",
        what: "data.orders",
        mode: "full",
        rpo_hours: "0",
        rpo_gb: "0",
        rto: "60",
      })?.id,
    ).toBe("db");
    expect(link("box_encrypted", { box: "db" })?.id).toBe("db");
    expect(link("data_lost", { data: "data.orders", cause: "array_lost", share: "1" })?.id).toBe(
      "db",
    );
    expect(link("region_outage", {})).toBeUndefined();
  });

  it("shows the server's text for a reason, a policy or a field it cannot use", () => {
    const fall = (kind: string, fields: Record<string, string>) => said(notice(kind, fields));
    expect(
      fall("backup_failed", { policy: "orders-nightly", target: "backups", reason: "weird" })
        .fallback,
    ).toBe(true);
    expect(
      fall("backup_failed", { policy: "gone", target: "backups", reason: "target_full" }).fallback,
    ).toBe(true);
    expect(fall("data_lost", { data: "data.orders", cause: "weird", share: "1" }).fallback).toBe(
      true,
    );
    expect(fall("restore_paused", { box: "app", reason: "line_down" }).fallback).toBe(true);
  });

  it("words a copy of copies by its policy, and a run whose source the state does not say", () => {
    const copies: NoticeContext = {
      ...dctx,
      durability: {
        ...dctx.durability!,
        policies: [
          ...dctx.durability!.policies,
          {
            id: "orders-copy",
            settings: { what: "copies.orders-nightly", where: ["removable.app"] },
          },
          { id: "stray", settings: { what: "stray", where: ["backups"] } },
        ],
      },
    };
    const w = noticeWords(
      notice("backup_failed", {
        policy: "orders-copy",
        target: "removable.app",
        reason: "source_down",
      }),
      copies,
    );
    expect(w.text).toBe(
      "Backup of orders-nightly's copies (orders-copy) failed: its source, Backups, did not answer.",
    );
    expect(w.link).toEqual({ kind: "box", id: "backups", label: "Backups" });
    const stray = noticeWords(
      notice("backup_failed", { policy: "stray", target: "backups", reason: "target_full" }),
      copies,
    );
    expect(stray.fallback).toBe(true);
  });

  it("words a test with no duration, and falls back on a bad end, a mode or a pause it cannot word", () => {
    const fall = (kind: string, fields: Record<string, string>) => said(notice(kind, fields));
    expect(
      fall("test_finished", {
        policy: "orders-nightly",
        from: "backups",
        at,
        box: "test",
        usable: "true",
      }).text,
    ).toBe(
      "Restore test of Orders' copy of Mon 2027-02-08 02:00 UTC into Test database: usable. The copy is proved.",
    );
    const started = {
      box: "db",
      what: "data.orders",
      mode: "full",
      policy: "orders-nightly",
      from: "backups",
      at,
      test: "false",
      expected_end: "2027-01-04T14:20:00Z",
    };
    expect(fall("restore_started", { ...started, expected_end: "soon" }).fallback).toBe(true);
    expect(fall("restore_started", { ...started, mode: "sideways" }).fallback).toBe(true);
    expect(fall("restore_paused", { box: "db", reason: "mystery" }).fallback).toBe(true);
    expect(
      fall("data_lost", { data: "data.nowhere", cause: "array_lost", share: "1" }).fallback,
    ).toBe(true);
    expect(
      fall("backup_failed", { policy: "db-image", target: "removable.app", reason: "source_down" })
        .text,
    ).toContain("its source, Main database");
  });
});
