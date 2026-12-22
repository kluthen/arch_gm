// Objectives and outcomes in words (screens/briefing, Objective Wording;
// screens/result, Outcome Wording, short form): each kind with when it is
// judged, from its mode as the source gives it, segments, accounts and
// pushes named without an id.
// @test-link [[module_ui_words]]
// @test-link [[req_objective_wording]]
import { describe, expect, it } from "vitest";
import {
  listingSegments,
  objectiveWords,
  outcomeShort,
  type ObjectiveSpec,
} from "../src/objectives";

const START = "2027-01-04T00:00:00Z";
const END = "2027-02-15T00:00:00Z";
const scenario = {
  start: START,
  end: END,
  currency: "USD",
  segments: listingSegments([
    { id: "bakeries", label: "Bakeries", kind: "self_serve" },
    { id: "firms", label: "Accounting firms", kind: "contract" },
  ]),
};
const objective = (
  kind: string,
  params: object = {},
  mode: Partial<ObjectiveSpec> = { on: END },
  index = 0,
): ObjectiveSpec => ({ index, kind, params, ...mode });
const whole = { during: { from: START, to: END } };
const text = (o: ObjectiveSpec) => objectiveWords(o, scenario).text;

describe("an objective in words", () => {
  it("words survive, judged over the whole game", () => {
    expect(objectiveWords(objective("survive", {}, { judged: "whole_game" }), scenario)).toEqual({
      text: "Survive to the end without going bankrupt",
    });
  });

  // @test-link [[rule_objective_on_or_during]]
  it("words a customer count on a day, at a time of day, in a segment, over a period", () => {
    const words = (params: object, mode?: Partial<ObjectiveSpec>) =>
      text(objective("customer_count", params, mode));
    expect(words({ at_least: 8 })).toBe("Keep at least 8 customers on Mon 2027-02-15");
    expect(words({ at_least: 1 }, { on: "2027-01-20T00:00:00Z" })).toBe(
      "Keep at least 1 customer on Wed 2027-01-20",
    );
    expect(words({ at_least: 8 }, { on: "2027-01-20T12:00:00Z" })).toBe(
      "Keep at least 8 customers on Wed 2027-01-20 12:00 UTC",
    );
    expect(words({ at_least: 8, segment: "bakeries" })).toBe(
      "Keep at least 8 customers in Bakeries on Mon 2027-02-15",
    );
    expect(
      words(
        { at_least: 8, segment: "bakeries" },
        { during: { from: "2027-02-01T00:00:00Z", to: END } },
      ),
    ).toBe("Keep at least 8 customers in Bakeries from Mon 2027-02-01 to Mon 2027-02-15");
    expect(words({ at_least: 3, segment: "firms" })).toBe(
      "Keep at least 3 accounts in Accounting firms on Mon 2027-02-15",
    );
    expect(words({ at_least: 8 }, whole)).toBe("Keep at least 8 customers throughout the game");
  });

  // @test-link [[rule_ui_customer_count_words]]
  // @test-link [[rule_customer_count_objective_is_a_floor]]
  it("words a customer count as a floor of the start it counts against, from of and floor", () => {
    const words = (params: object, mode: Partial<ObjectiveSpec>) =>
      text(objective("customer_count", params, { on: END, ...mode }));
    expect(words({ at_least: 8, segment: "bakeries" }, { of: 10, floor: true })).toBe(
      "Keep at least 8 of your 10 customers in Bakeries on Mon 2027-02-15",
    );
    expect(words({ at_least: 3, segment: "firms" }, { of: 4, floor: true })).toBe(
      "Keep at least 3 of your 4 accounts in Accounting firms on Mon 2027-02-15",
    );
    expect(
      text(objective("customer_count", { at_least: 8 }, { of: 10, floor: true, ...whole })),
    ).toBe("Keep at least 8 of your 10 customers throughout the game");
    // floor absent with of: still a floor.
    expect(words({ at_least: 1 }, { of: 3 })).toBe(
      "Keep at least 1 of your 3 customers on Mon 2027-02-15",
    );
    // floor false: growth to reach, the start never named; the UI never compares.
    expect(words({ at_least: 12, segment: "bakeries" }, { of: 10, floor: false })).toBe(
      "Reach at least 12 customers in Bakeries on Mon 2027-02-15",
    );
    expect(words({ at_least: 5, segment: "firms" }, { of: 0, floor: false })).toBe(
      "Reach at least 5 accounts in Accounting firms on Mon 2027-02-15",
    );
    expect(words({ at_least: 1 }, { floor: false })).toBe(
      "Reach at least 1 customer on Mon 2027-02-15",
    );
    // floor false carries no start even when it would be smaller: the flag decides.
    expect(words({ at_least: 2 }, { of: 10, floor: false })).toBe(
      "Reach at least 2 customers on Mon 2027-02-15",
    );
  });

  it("words a cash floor in the scenario's currency, over its period or on an instant", () => {
    expect(text(objective("keep_cash_above", { amount: "100.00" }, whole))).toBe(
      "Keep cash above $100.00 throughout the game",
    );
    expect(
      text(objective("keep_cash_above", { amount: "100.00" }, { on: "2027-02-01T00:00:00Z" })),
    ).toBe("Keep cash above $100.00 on Mon 2027-02-01");
  });

  it("words an MRR floor, in a segment or for the whole company", () => {
    expect(text(objective("mrr_at_least", { amount: "1000.00" }))).toBe(
      "MRR of at least $1,000.00 on Mon 2027-02-15",
    );
    expect(text(objective("mrr_at_least", { amount: "1000.00", segment: "bakeries" }))).toBe(
      "MRR of at least $1,000.00 in Bakeries on Mon 2027-02-15",
    );
  });

  it("words a count of losses with its cause, its segment, singular, none, and by an instant", () => {
    const lost = (params: object, mode: Partial<ObjectiveSpec> = whole) =>
      text(objective("customers_lost_at_most", params, mode));
    expect(lost({ count: 2, cause: "unhappy" })).toBe(
      "At most 2 customers lost, unhappy with the service, throughout the game",
    );
    expect(lost({ count: 2 })).toBe(
      "At most 2 customers lost, unhappy with the service, throughout the game",
    );
    expect(lost({ count: 2, segment: "bakeries", cause: "unhappy" })).toBe(
      "At most 2 customers lost in Bakeries, unhappy with the service, throughout the game",
    );
    expect(lost({ count: 1, segment: "firms", cause: "unhappy" })).toBe(
      "At most 1 account lost in Accounting firms, unhappy with the service, throughout the game",
    );
    expect(lost({ count: 1, cause: "other" })).toBe(
      "At most 1 customer lost, for other reasons, throughout the game",
    );
    expect(lost({ count: 2, cause: "any" })).toBe("At most 2 customers lost throughout the game");
    expect(lost({ count: 0, cause: "unhappy" })).toBe(
      "No customer lost, unhappy with the service, throughout the game",
    );
    expect(lost({ count: 2, cause: "any" }, { on: END })).toBe(
      "At most 2 customers lost by Mon 2027-02-15",
    );
  });

  // @test-link [[rule_ui_account_renews_words]]
  it("words an account's renewal by its label from the source, held or not, never by its id", () => {
    const renews = (
      mode: Partial<ObjectiveSpec>,
      params: object = { segment: "firms", account: "northwind" },
    ) =>
      objectiveWords(objective("account_renews", params, { judged: "renewal", ...mode }), scenario);
    expect(renews({ account_label: "Hartley Group" })).toEqual({
      text: "Keep Hartley Group (Accounting firms) at its renewal",
    });
    expect(renews({ account_label: "Northwind Books" })).toEqual({
      text: "Keep Northwind Books (Accounting firms) at its renewal",
    });
    expect(
      renews({ account_label: "Northwind Books" }, { segment: "clinics", account: "northwind" }),
    ).toEqual({ text: "Keep Northwind Books (", data: "clinics", tail: ") at its renewal" });
  });

  it("reads an account's renewal as an unknown kind without its label, its segment or its mode", () => {
    const unknown = { text: "Objective: ", data: "account_renews" };
    const renews = (
      mode: Partial<ObjectiveSpec>,
      params: object = { segment: "firms", account: "hartley" },
    ) => objectiveWords(objective("account_renews", params, mode), scenario);
    expect(renews({ judged: "renewal" })).toEqual(unknown);
    expect(
      renews({ judged: "renewal", account_label: "Hartley Group" }, { account: "hartley" }),
    ).toEqual(unknown);
    expect(renews({ judged: "whole_game", account_label: "Hartley Group" })).toEqual(unknown);
  });

  describe("a push's prospects lost at most", () => {
    const push = (
      params: object,
      mode: Partial<ObjectiveSpec> = { judged: "push", segment: "bakeries" },
    ) => objectiveWords(objective("push_prospects_lost_at_most", params, mode), scenario);
    const announced = {
      judged: "push",
      segment: "bakeries",
      over: { from: "2027-01-20T14:00:00Z", to: "2027-01-23T14:00:00Z" },
    };

    // @test-link [[rule_objective_push_prospects_lost_at_most]]
    it("names the push by its segment, over the launch before the push is announced", () => {
      expect(push({ push: "launch", at_most: 10 })).toEqual({
        text: "Lose at most 10 of the Bakeries marketing push's prospects to poor service over the launch",
      });
    });

    // @test-link [[rule_objective_push_prospects_lost_at_most]]
    it("words it over the push's period once announced, never as the whole game", () => {
      expect(push({ push: "launch", at_most: 10 }, announced)).toEqual({
        text:
          "Lose at most 10 of the Bakeries marketing push's prospects to poor service " +
          "from Wed 2027-01-20 14:00 UTC to Sat 2027-01-23 14:00 UTC",
      });
      expect(
        push(
          { push: "launch", at_most: 10 },
          { judged: "push", segment: "bakeries", over: { from: START, to: END } },
        ).text,
      ).toBe(
        "Lose at most 10 of the Bakeries marketing push's prospects to poor service " +
          "from Mon 2027-01-04 to Mon 2027-02-15",
      );
    });

    it("words none for at most 0", () => {
      expect(push({ push: "launch", at_most: 0 })).toEqual({
        text: "Lose none of the Bakeries marketing push's prospects to poor service over the launch",
      });
      expect(push({ push: "launch", at_most: 0 }, announced).text).toMatch(
        /^Lose none of the Bakeries marketing push's prospects to poor service from /,
      );
    });

    it("keeps prospects plural for at most 1", () => {
      expect(push({ push: "launch", at_most: 1 }).text).toBe(
        "Lose at most 1 of the Bakeries marketing push's prospects to poor service over the launch",
      );
    });

    it("names a segment the source lacks by its id, in .data, never the push's id", () => {
      expect(push({ push: "launch", at_most: 10 }, { judged: "push", segment: "clinics" })).toEqual(
        {
          text: "Lose at most 10 of the ",
          data: "clinics",
          tail: " marketing push's prospects to poor service over the launch",
        },
      );
    });

    it("reads as an unknown kind with a parameter or its segment missing or judged other than over its push", () => {
      const unknown = { text: "Objective: ", data: "push_prospects_lost_at_most" };
      expect(push({ at_most: 10 })).toEqual(unknown);
      expect(push({ push: "launch" })).toEqual(unknown);
      expect(push({ push: "launch", at_most: "10" })).toEqual(unknown);
      expect(push({ push: "launch", at_most: 10 }, { judged: "push" })).toEqual(unknown);
      expect(
        push({ push: "launch", at_most: 10 }, { judged: "whole_game", segment: "bakeries" }),
      ).toEqual(unknown);
      expect(push({ push: "launch", at_most: 10 }, { on: END, segment: "bakeries" })).toEqual(
        unknown,
      );
      expect(push({ push: "launch", at_most: 10 }, {})).toEqual(unknown);
    });
  });

  it("names a segment the source lacks by its id, in .data", () => {
    expect(
      objectiveWords(objective("customer_count", { at_least: 8, segment: "clinics" }), scenario),
    ).toEqual({
      text: "Keep at least 8 customers in ",
      data: "clinics",
      tail: " on Mon 2027-02-15",
    });
  });

  it("names a kind it does not know, or one whose mode or parameters it cannot word", () => {
    const unknown = (kind: string) => ({ text: "Objective: ", data: kind });
    expect(objectiveWords(objective("uptime_above", { percent: 99 }), scenario)).toEqual(
      unknown("uptime_above"),
    );
    // No mode: the UI fills in no default.
    expect(objectiveWords(objective("customer_count", { at_least: 8 }, {}), scenario)).toEqual(
      unknown("customer_count"),
    );
    expect(objectiveWords(objective("survive", {}, {}), scenario)).toEqual(unknown("survive"));
    expect(objectiveWords(objective("mrr_at_least", {}), scenario)).toEqual(
      unknown("mrr_at_least"),
    );
  });
});

describe("an outcome in words, short form", () => {
  const list = [
    objective("survive", {}, { judged: "whole_game" }, 0),
    objective("customer_count", { at_least: 8 }, { on: END }, 1),
  ];

  it("words the end, won or lost, and bankruptcy", () => {
    expect(outcomeShort("won", "end").text).toBe("All objectives met.");
    expect(outcomeShort("lost", "end").text).toBe("Not every objective was met at the end.");
    expect(outcomeShort("lost", "bankrupt").text).toBe("Bankrupt: cash fell below the overdraft.");
  });

  it("names a failed objective by its number, with its words once known", () => {
    expect(outcomeShort("lost", "objective_failed:1", { list, scenario }).text).toBe(
      "Objective 2 failed: Keep at least 8 customers on Mon 2027-02-15.",
    );
    expect(outcomeShort("lost", "objective_failed:1").text).toBe("Objective 2 failed.");
    expect(outcomeShort("lost", "objective_failed:7", { list, scenario }).text).toBe(
      "Objective 8 failed.",
    );
  });

  it("keeps an unknown objective kind's name in .data", () => {
    const odd = [objective("uptime_above", {}, { on: END }, 0)];
    expect(outcomeShort("lost", "objective_failed:0", { list: odd, scenario })).toEqual({
      text: "Objective 1 failed: Objective: ",
      data: "uptime_above",
      tail: ".",
    });
  });

  it("gives an unknown reason's code after Won. or Lost.", () => {
    expect(outcomeShort("lost", "meteor")).toEqual({ text: "Lost. ", data: "meteor" });
    expect(outcomeShort("won", "meteor")).toEqual({ text: "Won. ", data: "meteor" });
  });
});
