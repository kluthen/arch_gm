// Each notice in words (screens/game, Notice Wording; v0.2 MS §7.3, spec
// D133, D177): every v0.1 kind worded from its fields in the screen's
// formats, over the golden streams' notices, and the server's text for a
// kind or a field set the messages file does not know.
// @test-link [[rule_alerts_and_notices_never_look_alike]]
// @test-link [[rule_ui_reads_player_view_only]]
import { readFileSync, readdirSync } from "node:fs";
import { resolve } from "node:path";
import { describe, expect, it } from "vitest";
import { noticeWords, severityChip, type NoticeContext, type NoticeLike } from "../src/notices";

// The golden scenarios' names, as their player view gives them.
const ctx: NoticeContext = {
  boxes: [
    { id: "app", label: "App server" },
    { id: "db", label: "Database" },
  ],
  segments: [{ id: "bakeries", label: "Bakeries" }],
  currency: "USD",
  clock: "2027-01-04T08:42:17Z",
  end: "2027-01-06T00:00:00Z",
  objectives: [
    { index: 0, kind: "survive", params: {} },
    { index: 1, kind: "customer_count", params: { at_least: 8 } },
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

  it("cover the v0.1 kinds the replays emit", () => {
    expect(new Set(goldenNotices.map((n) => n.kind))).toEqual(
      new Set([
        "game_started",
        "customers_lost",
        "billing",
        "action_started",
        "action_completed",
        "objective_failed",
        "game_ended",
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
    expect(fallback(notice("customers_won", { segment: "firms", count: "1" }, "b"))).toBe("b");
    expect(fallback(notice("action_completed", { kind: "migrate", target: "app" }, "c"))).toBe("c");
    expect(fallback(notice("game_ended", { outcome: "drawn", reason: "end" }, "d"))).toBe("d");
    expect(fallback(notice("game_ended", { outcome: "lost", reason: "meteor" }, "e"))).toBe("e");
    expect(fallback(notice("action_started", { kind: "resize", target: "app" }, "f"))).toBe("f");
    expect(
      fallback(notice("billing", { revenue: "x", charges: "1", expenses: "1", balance: "1" }, "g")),
    ).toBe("g");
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
