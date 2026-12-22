// The condition composer (screens/alert-rules, Composing the Condition):
// v0.1's syntax for every form, the proposed rule id, the words, the
// default condition and the Watch options. The same table is sent to a
// real server's parser by tests/e2e/alerts.spec.ts.
// @test-link [[req_ui_alert_rules]]
import { describe, expect, it } from "vitest";
import {
  capitalised,
  compose,
  conditionWords,
  defaultOp,
  gameNames,
  observable,
  opAfterChoice,
  opsFor,
  proposedRuleId,
  unitOf,
  valueHint,
  valueWords,
  watchGroups,
  type GameNames,
  type Op,
} from "../src/condition";
import { conditionCases, names } from "./conditions";
import { uiHardware, uiHardwareBoxes } from "./ui-hardware";

describe("the composer", () => {
  // @test-link [[rule_alert_condition_forms]]
  // @test-link [[specification_alert_conditions]]
  it.each(conditionCases)("composes $condition", (c) => {
    expect(compose(c.observable, c.op, c.value)).toBe(c.condition);
    expect(proposedRuleId(c.observable, c.op, c.value)).toBe(c.rule);
    expect(conditionWords(observable(c.observable, names), c.op, c.value, names.currency)).toBe(
      c.words,
    );
  });

  it("proposes an id from what is chosen so far, cut to 40 characters", () => {
    expect(proposedRuleId("", "", "")).toBe("");
    expect(proposedRuleId("app.cpu", "", "")).toBe("app-cpu");
    expect(proposedRuleId("app.cpu", ">", "")).toBe("app-cpu-above");
    expect(proposedRuleId("cash", "<", "100.0")).toBe("cash-below-100");
    expect(proposedRuleId("App.CPU", ">", "80")).toBe("app-cpu-above-80");
    const long = proposedRuleId("a-very-long-segment-name.customers", "<=", "123456");
    expect(long).toBe("a-very-long-segment-name-customers-at-or");
    expect(long.length).toBeLessThanOrEqual(40);
    // Cut on a hyphen: the trailing one goes.
    expect(proposedRuleId("abcdefghijklmnopqrstuvwxyz.customers", ">", "1")).toBe(
      "abcdefghijklmnopqrstuvwxyz-customers-abo",
    );
    expect(proposedRuleId("abcdefghijklmnopqrstuvwxyzabc.customers", "<", "1")).toBe(
      "abcdefghijklmnopqrstuvwxyzabc-customers",
    );
  });

  it("words a listed rule only from parts it knows", () => {
    expect(conditionWords(observable("gone.cpu", names), ">", "80", "USD")).toBe(
      "gone.cpu is above 80",
    );
    expect(conditionWords(observable("app.cpu", names), "!=", "80", "USD")).toBeNull();
    expect(conditionWords(observable("cash", names), "=nodata", null, "USD")).toBeNull();
    expect(capitalised("there are fewer than 9 customers")).toBe(
      "There are fewer than 9 customers",
    );
    expect(capitalised("MRR is below $99.50")).toBe("MRR is below $99.50");
  });
});

describe("the observables", () => {
  it("are read against the game's boxes and segments", () => {
    expect(observable("app.cpu", names)).toMatchObject({ kind: "box-metric", metric: "cpu" });
    expect(observable("bakeries.customers", names)).toMatchObject({
      kind: "customers",
      segment: { label: "Bakeries" },
    });
    expect(observable("unbilled", names).kind).toBe("money");
    expect(observable("journey.apdex", names).kind).toBe("other");
    expect(observable("web.cpu", names).kind).toBe("other");
  });

  it("take their kind's default condition, and keep the player's", () => {
    const o = (n: string) => observable(n, names);
    expect(defaultOp(o("app.cpu"))).toBe(">");
    expect(defaultOp(o("unbilled"))).toBe(">");
    expect(defaultOp(o("journey.apdex"))).toBe(">");
    expect(defaultOp(o("customers"))).toBe("<");
    expect(defaultOp(o("bakeries.customers"))).toBe("<");
    expect(defaultOp(o("mrr"))).toBe("<");
    expect(defaultOp(o("cash"))).toBe("<");
    expect(opAfterChoice(o("cash"), "")).toBe("<");
    expect(opAfterChoice(o("cash"), ">=")).toBe(">=");
    expect(opAfterChoice(o("db.mem"), "=nodata")).toBe("=nodata");
    expect(opAfterChoice(o("cash"), "=nodata")).toBe("<");
    expect(opsFor(o("app.cpu"))).toContain("=nodata");
    expect(opsFor(o("customers"))).not.toContain("=nodata");
  });

  it("are grouped for Watch: boxes in the map's order, customers, money, other", () => {
    const groups = watchGroups(
      [
        "app.cpu",
        "app.mem",
        "db.cpu",
        "db.mem",
        "customers",
        "bakeries.customers",
        "mrr",
        "cash",
        "unbilled",
        "journey.apdex",
      ],
      names,
    );
    expect(groups.map((g) => [g.label, g.options.map((o) => o.text)])).toEqual([
      ["App server", ["App server: CPU", "App server: memory"]],
      ["Database", ["Database: CPU", "Database: memory"]],
      ["Customers", ["Customers, all segments", "Customers: Bakeries"]],
      ["Money", ["MRR", "Cash", "Unbilled hosting"]],
      ["Other", ["journey.apdex"]],
    ]);
  });

  it("write their values in their unit, no data never as a zero", () => {
    expect(valueWords("percent", 92.4, "USD")).toBe("92%");
    expect(valueWords("count", 7, "USD")).toBe("7");
    expect(valueWords("money", "84.2", "USD")).toBe("$84.20");
    expect(valueWords("percent", null, "USD")).toBe("⊘ no data");
    expect(valueWords("number", 0.85, "USD")).toBe("0.85");
  });
});

// v0.3's business observables (screens/alert-rules, Composing the
// Condition): signals and a segment's MRR, and a segment not yet active.
describe("the signals and a segment's MRR", () => {
  const two = {
    ...names,
    segments: [
      { id: "bakeries", label: "Bakeries" },
      { id: "firms", label: "Accounting firms" },
    ],
  };
  const o = (n: string) => observable(n, two);
  const words = (n: string, op: ">" | ">=" | "<" | "<=", v: string) =>
    conditionWords(o(n), op, v, "USD");

  // @test-link [[rule_alert_conditions_on_signals]]
  it("are read against the game's segments", () => {
    expect(o("bakeries.tickets")).toMatchObject({
      kind: "signal",
      signal: "tickets",
      segment: { label: "Bakeries" },
    });
    expect(o("social")).toMatchObject({ kind: "signal", signal: "mentions" });
    expect(o("firms.mrr")).toMatchObject({ kind: "money", segment: { label: "Accounting firms" } });
    // A segment the state does not hold yet: not offered, not worded.
    expect(o("cafes.tickets").kind).toBe("unheld");
    expect(o("cafes.customers").kind).toBe("unheld");
    expect(o("cafes.mrr").kind).toBe("unheld");
    expect(words("cafes.tickets", ">", "5")).toBeNull();
  });

  // @test-link [[rule_alert_conditions_on_signals]]
  it("word each operator, compose and propose their ids", () => {
    expect(words("bakeries.tickets", ">", "5")).toBe(
      "there are more than 5 support tickets in the last hour from Bakeries",
    );
    expect(words("bakeries.tickets", ">=", "5")).toBe(
      "there are at least 5 support tickets in the last hour from Bakeries",
    );
    expect(words("bakeries.tickets", "<", "5")).toBe(
      "there are fewer than 5 support tickets in the last hour from Bakeries",
    );
    expect(words("bakeries.tickets", "<=", "5")).toBe(
      "there are at most 5 support tickets in the last hour from Bakeries",
    );
    expect(words("social", ">", "3")).toBe(
      "there are more than 3 social mentions in the last hour",
    );
    expect(words("firms.mrr", "<", "500")).toBe("MRR in Accounting firms is below $500.00");
    expect(compose("bakeries.tickets", ">", "5")).toBe("bakeries.tickets>5");
    expect(proposedRuleId("bakeries.tickets", ">", "5")).toBe("bakeries-tickets-above-5");
    expect(proposedRuleId("social", ">", "3")).toBe("social-above-3");
    expect(proposedRuleId("firms.mrr", "<", "500.00")).toBe("firms-mrr-below-500");
  });

  it("take their kind's default: above for a signal, below for a segment's MRR", () => {
    expect(defaultOp(o("bakeries.tickets"))).toBe(">");
    expect(defaultOp(o("social"))).toBe(">");
    expect(defaultOp(o("firms.mrr"))).toBe("<");
    expect(opsFor(o("social"))).not.toContain("=nodata");
  });

  it("are grouped for Watch: Signals after Customers, segments' MRR after MRR", () => {
    const groups = watchGroups(
      [
        "app.cpu",
        "customers",
        "bakeries.customers",
        "firms.customers",
        "cafes.customers",
        "bakeries.tickets",
        "firms.tickets",
        "cafes.tickets",
        "social",
        "mrr",
        "bakeries.mrr",
        "firms.mrr",
        "cafes.mrr",
        "cash",
        "unbilled",
      ],
      two,
    );
    expect(groups.map((g) => [g.label, g.options.map((x) => x.text)])).toEqual([
      ["App server", ["App server: CPU"]],
      [
        "Customers",
        ["Customers, all segments", "Customers: Bakeries", "Customers: Accounting firms"],
      ],
      [
        "Signals",
        ["Support tickets: Bakeries", "Support tickets: Accounting firms", "Social mentions"],
      ],
      ["Money", ["MRR", "MRR: Bakeries", "MRR: Accounting firms", "Cash", "Unbilled hosting"]],
    ]);
    // Only an inactive segment's signals: no Signals group.
    expect(watchGroups(["cafes.tickets", "cash"], two).map((g) => g.label)).toEqual(["Money"]);
  });
});

// v0.4's hardware observables (screens/alert-rules, Composing the
// Condition: Hardware observables; Value words): a part's status, a box's
// array and a site's power, offered only for the parts, boxes and sites
// the state holds, worded with their values' words.
describe("the hardware observables", () => {
  const hw: GameNames = {
    ...names,
    parts: [
      { id: "d1", label: "Disk d1 of App server" },
      { id: "ups1", label: "UPS ups1 at The office" },
    ],
    sites: [{ id: "office", label: "The office" }],
  };
  const o = (n: string) => observable(n, hw);
  const words = (n: string, op: Op, v: string | null) => conditionWords(o(n), op, v, "USD");

  // @test-link [[rule_hardware_health_sensor]]
  it("are read against the state's parts, boxes and sites; any other is Other", () => {
    expect(o("d1.status")).toMatchObject({ kind: "hardware", hardware: "status" });
    expect(o("app.array")).toMatchObject({ kind: "hardware", hardware: "array" });
    expect(o("office.power")).toMatchObject({ kind: "hardware", hardware: "power" });
    expect(o("d9.status").kind).toBe("other");
    expect(o("web.array").kind).toBe("other");
    expect(o("colo.power").kind).toBe("other");
    // Without parts or sites in the state, a status or a power is Other.
    expect(observable("d1.status", names).kind).toBe("other");
    expect(observable("office.power", names).kind).toBe("other");
  });

  // @test-link [[rule_hardware_health_sensor]]
  it("word the comparison with the values it takes in, and no data", () => {
    expect(words("app.array", ">=", "1")).toBe(
      "App server array is at or above 1 (degraded, rebuilding or lost)",
    );
    expect(words("d1.status", ">=", "1")).toBe(
      "Disk d1 of App server status is at or above 1 (failed)",
    );
    expect(words("office.power", ">", "0")).toBe("The office power is above 0 (on battery or off)");
    expect(words("office.power", "<", "0")).toBe("The office power is below 0 (no value)");
    expect(words("app.array", "<=", " 1 ")).toBe(
      "App server array is at or below 1 (ok or degraded)",
    );
    expect(words("app.array", "=nodata", null)).toBe("App server array has no data");
    expect(words("office.power", "=nodata", null)).toBe("The office power has no data");
    expect(compose("app.array", ">=", "1")).toBe("app.array>=1");
    expect(compose("app.array", "=nodata", "")).toBe("app.array=nodata");
    expect(proposedRuleId("app.array", ">=", "1")).toBe("app-array-at-or-above-1");
    expect(proposedRuleId("office.power", "=nodata", "")).toBe("office-power-nodata");
  });

  it("take at or above by default, offer no data, and keep it across hardware", () => {
    expect(defaultOp(o("app.array"))).toBe(">=");
    expect(opsFor(o("d1.status"))).toContain("=nodata");
    expect(opAfterChoice(o("office.power"), "=nodata")).toBe("=nodata");
    expect(opAfterChoice(o("cash"), "=nodata")).toBe("<");
    expect(opAfterChoice(o("app.array"), "")).toBe(">=");
  });

  it("write a value with its word, a value with none alone, no data never as a zero", () => {
    expect(valueWords(unitOf(o("app.array")), 1, "USD")).toBe("1, degraded");
    expect(valueWords(unitOf(o("office.power")), 0, "USD")).toBe("0, on");
    expect(valueWords(unitOf(o("d1.status")), 1, "USD")).toBe("1, failed");
    expect(valueWords(unitOf(o("app.array")), 7, "USD")).toBe("7");
    expect(valueWords(unitOf(o("app.array")), 1.5, "USD")).toBe("1.5");
    expect(valueWords(unitOf(o("app.array")), null, "USD")).toBe("⊘ no data");
    expect(valueHint(o("d1.status"))).toBe("0 working, 1 failed.");
    expect(valueHint(o("app.array"))).toBe("0 ok, 1 degraded, 2 rebuilding, 3 lost.");
    expect(valueHint(o("office.power"))).toBe("0 on, 1 on battery, 2 off.");
    expect(valueHint(o("cash"))).toBeNull();
  });

  it("are grouped for Watch under Hardware, after the boxes, in hello order", () => {
    const groups = watchGroups(
      ["app.cpu", "office.power", "d1.status", "app.array", "d9.status", "customers", "cash"],
      hw,
    );
    expect(groups.map((g) => [g.label, g.options.map((x) => x.text)])).toEqual([
      ["App server", ["App server: CPU"]],
      ["Hardware", ["The office power", "Disk d1 of App server status", "App server array"]],
      ["Customers", ["Customers, all segments"]],
      ["Money", ["Cash"]],
      ["Other", ["d9.status"]],
    ]);
    expect(watchGroups(["app.cpu", "cash"], hw).map((g) => g.label)).toEqual([
      "App server",
      "Money",
    ]);
  });

  it("are named from the player view: a part by its label, whole", () => {
    const named = gameNames({
      ...uiHardware,
      boxes: uiHardwareBoxes,
      segments: [],
      lines: [],
      scenario: { currency: "USD" },
    });
    expect(named.sites).toEqual([
      { id: "office", label: "The office" },
      { id: "colo", label: "The colo" },
    ]);
    expect(named.parts?.find((p) => p.id === "d1")).toEqual({
      id: "d1",
      label: "Disk d1 of App server",
    });
    expect(named.parts?.find((p) => p.id === "ups1")).toEqual({
      id: "ups1",
      label: "UPS ups1 at The office",
    });
  });
});
