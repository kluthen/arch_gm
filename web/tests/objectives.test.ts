// Objectives and outcomes in words (screens/briefing, Objective Wording;
// screens/result, Outcome Wording, short form).
// @test-link [[module_ui_words]]
import { describe, expect, it } from "vitest";
import { objectiveWords, outcomeShort } from "../src/objectives";

const scenario = { end: "2027-02-15T00:00:00Z", currency: "USD" };
const objective = (kind: string, params: object = {}, index = 0) => ({ index, kind, params });

describe("an objective in words", () => {
  it("words survive", () => {
    expect(objectiveWords(objective("survive"), scenario)).toEqual({
      text: "Survive to the end without going bankrupt",
    });
  });

  it("words a customer count on the end, on a day, and at a time of day", () => {
    const words = (params: object) => objectiveWords(objective("customer_count", params), scenario);
    expect(words({ at_least: 8 }).text).toBe("At least 8 customers on Mon 2027-02-15");
    expect(words({ at_least: 8, on: "2027-02-15T00:00:00Z" }).text).toBe(
      "At least 8 customers on Mon 2027-02-15",
    );
    expect(words({ at_least: 1, on: "2027-01-20T00:00:00Z" }).text).toBe(
      "At least 1 customer on Wed 2027-01-20",
    );
    expect(words({ at_least: 8, on: "2027-01-20T12:00:00Z" }).text).toBe(
      "At least 8 customers on Wed 2027-01-20 12:00 UTC",
    );
  });

  it("words a cash floor in the scenario's currency", () => {
    expect(objectiveWords(objective("keep_cash_above", { amount: "100.00" }), scenario).text).toBe(
      "Keep cash above $100.00",
    );
  });

  it("names a kind it does not know", () => {
    expect(objectiveWords(objective("uptime_above", { percent: 99 }), scenario)).toEqual({
      text: "Objective: ",
      data: "uptime_above",
    });
  });
});

describe("an outcome in words, short form", () => {
  const list = [objective("survive", {}, 0), objective("customer_count", { at_least: 8 }, 1)];

  it("words the end, won or lost, and bankruptcy", () => {
    expect(outcomeShort("won", "end").text).toBe("All objectives met.");
    expect(outcomeShort("lost", "end").text).toBe("Not every objective was met at the end.");
    expect(outcomeShort("lost", "bankrupt").text).toBe("Bankrupt: cash fell below the overdraft.");
  });

  it("names a failed objective by its number, with its words once known", () => {
    expect(outcomeShort("lost", "objective_failed:1", { list, scenario }).text).toBe(
      "Objective 2 failed: At least 8 customers on Mon 2027-02-15.",
    );
    expect(outcomeShort("lost", "objective_failed:1").text).toBe("Objective 2 failed.");
    expect(outcomeShort("lost", "objective_failed:7", { list, scenario }).text).toBe(
      "Objective 8 failed.",
    );
  });

  it("keeps an unknown objective kind's name in .data", () => {
    const odd = [objective("uptime_above", {}, 0)];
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
