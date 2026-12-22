// The result (screens/result): the outcome in words, long form (Outcome
// Wording), and the page in each of its states, read from the server or
// handed by a live end with no read.
import { flushPromises, mount } from "@vue/test-utils";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { GameResult } from "../src/api/client";
import { handResult, outcomeLong, type ResultGame } from "../src/outcome";
import ResultView from "../src/views/ResultView.vue";

const scenario = { start: "2027-01-04T00:00:00Z", end: "2027-02-15T00:00:00Z", currency: "USD" };
const objectives = {
  list: [
    { index: 0, kind: "survive", params: {}, judged: "whole_game" as const },
    { index: 1, kind: "customer_count", params: { at_least: 8 }, on: scenario.end },
    {
      index: 2,
      kind: "keep_cash_above",
      params: { amount: "100.00" },
      during: { from: scenario.start, to: scenario.end },
    },
  ],
  scenario,
};

const result = (over: Partial<GameResult> = {}): GameResult => ({
  outcome: "lost",
  reason: "objective_failed:1",
  failures: ["objective_failed:1"],
  end: "2027-02-15T00:00:00Z",
  cash: "512.40",
  lowest_balance: "-42.10",
  unbilled: "31.25",
  objectives: [
    { index: 0, kind: "survive", status: "met" },
    { index: 1, kind: "customer_count", status: "failed" },
    { index: 2, kind: "keep_cash_above", status: "unresolved" },
  ],
  segments: [
    {
      id: "bakeries",
      customers_start: 10,
      customers_end: 7,
      won: 1,
      lost_unhappy: 3,
      lost_other: 1,
      not_won: 2.4,
      mrr_start: "490.00",
      mrr_end: "343.00",
      kind: "self_serve",
      won_acquisition: 1,
      won_push: 0,
      won_offer: 0,
    },
  ],
  mrr: "343.00",
  ...over,
});

const text = (words: ReturnType<typeof outcomeLong>) =>
  words.map((w) => `${w.text}${w.data ?? ""}${w.tail ?? ""}`).join("");

describe("the outcome in words, long form", () => {
  it("words a win at the end", () => {
    const won = result({ outcome: "won", reason: "end", failures: [] });
    expect(text(outcomeLong(won, objectives))).toBe(
      "Every objective was met at the end of the scenario.",
    );
  });

  it("words a bankruptcy at its instant", () => {
    const bankrupt = result({
      reason: "bankrupt",
      failures: ["bankrupt"],
      end: "2027-01-27T14:05:00Z",
    });
    expect(text(outcomeLong(bankrupt, objectives))).toBe(
      "Bankrupt on Wed 2027-01-27 14:05 UTC: cash fell below the overdraft.",
    );
  });

  it("words a failed objective by its number and words, or its number alone", () => {
    expect(text(outcomeLong(result(), objectives))).toBe(
      "Objective 2 failed on Mon 2027-02-15 00:00 UTC: Keep at least 8 customers on Mon 2027-02-15.",
    );
    expect(text(outcomeLong(result()))).toBe("Objective 2 failed on Mon 2027-02-15 00:00 UTC.");
  });

  it("names every further failure of the final tick by its number", () => {
    const many = result({
      reason: "bankrupt",
      failures: ["bankrupt", "objective_failed:0", "objective_failed:2"],
    });
    expect(text(outcomeLong(many, objectives))).toBe(
      "Bankrupt on Mon 2027-02-15 00:00 UTC: cash fell below the overdraft." +
        " On the same tick: objective 1 failed; objective 3 failed.",
    );
  });

  it("words a loss at the end, and a reason it does not know with its code", () => {
    expect(text(outcomeLong(result({ reason: "end", failures: [] })))).toBe(
      "Not every objective was met at the end.",
    );
    expect(outcomeLong(result({ reason: "meteor", failures: ["meteor"] }))).toEqual([
      { text: "Lost. ", data: "meteor" },
    ]);
  });
});

const game: ResultGame = {
  start: scenario.start,
  end: scenario.end,
  scenario: {
    id: "first-server",
    title: "Ten customers, one server",
    briefing: "Bakeries.",
    currency: "USD",
  },
  objectives: objectives.list.map((o) => ({ ...o, status: "pending" as const })),
  segments: [
    {
      id: "bakeries",
      label: "Bakeries",
      price_per_month: "49.00",
      utc_offset: "+01:00",
      customers: 7,
      kind: "self_serve",
      active: true,
      mrr: "343.00",
      won: 1,
      won_acquisition: 1,
      won_push: 0,
      won_offer: 0,
      lost_unhappy: 3,
      lost_other: 1,
      customers_start: 10,
    },
  ],
};

const state = (status: "running" | "ended") => ({ api: 1, view: "player", status, ...game });

const json = (body: unknown, status = 200) =>
  new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } });

function serve(answer: (path: string) => Response) {
  const fetch = vi.fn(async (path: string) => answer(path));
  vi.stubGlobal("fetch", fetch);
  return fetch;
}

const ended = (path: string) => (path.endsWith("/result") ? json(result()) : json(state("ended")));

describe("the result page", () => {
  beforeEach(() => {
    document.body.innerHTML = "";
  });
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  // @test-link [[rule_ui_shows_result_at_end]]
  // @test-link [[rule_customers_not_won_tracked]]
  it("reads the state, then the result, and shows every part of it", async () => {
    const fetch = serve(ended);
    const wrapper = mount(ResultView, {
      props: { game: "first-server-2" },
      attachTo: document.body,
    });
    await flushPromises();
    expect(fetch.mock.calls.map((c) => c[0])).toEqual([
      "/v1/games/first-server-2",
      "/v1/games/first-server-2/result",
    ]);
    const h1 = wrapper.get("h1");
    expect(h1.text()).toBe("◆ Lost");
    expect(h1.classes()).toContain("text-crit");
    expect(document.activeElement).toBe(h1.element);
    expect(document.title).toBe("Lost · first-server-2 · arch_gm");
    expect(wrapper.get("[data-region=result-context] p.ink-2").text()).toBe(
      "Ten customers, one server · first-server-2 · ended Mon 2027-02-15 00:00 UTC",
    );
    expect(wrapper.get("section[data-region=outcome] p").text()).toBe(
      "Objective 2 failed on Mon 2027-02-15 00:00 UTC: Keep at least 8 customers on Mon 2027-02-15.",
    );

    const rows = wrapper.findAll("[data-region=result-objectives] li");
    expect(rows.map((li) => li.get(".chip").text())).toEqual(["● MET", "◆ FAILED", "– UNRESOLVED"]);
    expect(rows[2]!.text()).toContain("The game ended before this could be judged.");
    expect(rows[0]!.text()).not.toContain("judged");

    const table = wrapper.get("table.data-table");
    expect(table.get("caption").text()).toBe("Customers, accounts and MRR by segment");
    expect(table.findAll("thead th").map((th) => th.text())).toEqual(["Bakeries, self-serve"]);
    expect(
      table.findAll("tbody tr").map((tr) => [tr.get("th").text(), tr.get("td.num").text()]),
    ).toEqual([
      ["At the start", "10"],
      ["At the end", "7"],
      ["Won", "1"],
      ["Won by organic acquisition", "1"],
      ["Won from marketing pushes", "0"],
      ["Won through offers", "0"],
      ["Lost, unhappy with the service", "3"],
      ["Lost for other reasons", "1"],
      ["Not won", "2.4"],
      // A self-serve segment carries no accounts' counts: not applicable.
      ["Accounts renewed", "–not applicable"],
      ["Accounts lost", "–not applicable"],
      ["Accounts pending", "–not applicable"],
      ["MRR at the start", "$490.00"],
      ["MRR at the end", "$343.00"],
    ]);
    expect(wrapper.find("ul.account-list").exists()).toBe(false);

    const stats = wrapper.findAll("[data-region=result-money] .stat");
    expect(stats.map((s) => [s.get(".stat-label").text(), s.get(".stat-value").text()])).toEqual([
      ["Cash at the end", "$512.40"],
      ["Lowest cash reached", "−$42.10"],
      ["Unbilled hosting at the end", "$31.25"],
      ["MRR at the end", "$343.00"],
    ]);
    const actions = wrapper.findAll("[data-region=result-actions] a");
    expect(actions.map((a) => [a.text(), a.attributes("href")])).toEqual([
      ["See the final game screen", "/games/first-server-2"],
      ["Back to games", "/"],
    ]);
    wrapper.unmount();
  });

  // @test-link [[rule_ui_shows_result_at_end]]
  it("shows a live end's result with no read", async () => {
    const fetch = serve(ended);
    handResult("g1", {
      result: result({ outcome: "won", reason: "end", failures: [] }),
      state: game,
    });
    const wrapper = mount(ResultView, { props: { game: "g1" }, attachTo: document.body });
    await flushPromises();
    expect(fetch).not.toHaveBeenCalled();
    expect(wrapper.get("h1").text()).toBe("● Won");
    expect(wrapper.get("h1").classes()).toContain("text-ok");
    expect(document.activeElement).toBe(wrapper.get("h1").element);
    wrapper.unmount();
  });

  it("adds the owned hardware's four totals after the MRR in a game with a site", async () => {
    serve(ended);
    const site = { id: "office", label: "The office", kind: "office" };
    handResult("g-sites", {
      result: result({
        hardware_costs: {
          purchases: "220.00",
          travel: "12.00",
          interventions: "0.00",
          service_fees: "1045.50",
        },
      }),
      state: { ...game, sites: [site] as unknown as NonNullable<ResultGame["sites"]> },
    });
    const wrapper = mount(ResultView, { props: { game: "g-sites" }, attachTo: document.body });
    await flushPromises();
    const stats = wrapper.findAll("[data-region=result-money] .stat");
    expect(
      stats.slice(4).map((s) => [s.get(".stat-label").text(), s.get(".stat-value").text()]),
    ).toEqual([
      ["Hardware purchases", "$220.00"],
      ["Travel", "$12.00"],
      ["Remote hands and contractor fees", "$0.00"],
      ["Service fees", "$1,045.50"],
    ]);
    expect(stats[3]?.get(".stat-label").text()).toBe("MRR at the end");
    for (const s of stats.slice(4)) expect(s.classes()).toContain("stat-lg");
    expect(stats.slice(4).map((s) => s.findAll(".stat-label .term").map((t) => t.text()))).toEqual([
      ["Hardware purchases"],
      ["Travel"],
      ["Remote hands", "contractor"],
      ["Service fees"],
    ]);
    wrapper.unmount();
  });

  it("shows no owned hardware totals in a game with no site", async () => {
    serve(ended);
    handResult("g-no-sites", { result: result(), state: { ...game, sites: [] } });
    const wrapper = mount(ResultView, { props: { game: "g-no-sites" }, attachTo: document.body });
    await flushPromises();
    expect(wrapper.findAll("[data-region=result-money] .stat")).toHaveLength(4);
    expect(wrapper.text()).not.toContain("Hardware purchases");
    wrapper.unmount();
  });

  // @test-link [[rule_end_of_game_result]]
  it("says a game not ended has no result, and does not read it", async () => {
    const fetch = serve(() => json(state("running")));
    const wrapper = mount(ResultView, { props: { game: "g1" } });
    await flushPromises();
    expect(fetch).toHaveBeenCalledTimes(1);
    expect(wrapper.find("h1").exists()).toBe(false);
    expect(wrapper.get(".empty-state").text()).toBe(
      "This game has not ended yet, so it has no result.",
    );
    expect(wrapper.findAll("a").map((a) => [a.text(), a.attributes("href")])).toEqual([
      ["Open the game", "/games/g1"],
      ["Back to games", "/"],
    ]);
  });

  // @test-link [[module_ui_words]]
  it("says a game not found in the refusal's words", async () => {
    serve(() => json({ api: 1, code: "no_such_game", message: "no" }, 404));
    const wrapper = mount(ResultView, { props: { game: "g9" } });
    await flushPromises();
    expect(wrapper.get(".empty-state").text()).toBe(
      "There is no game g9 on this server. It may have been deleted.",
    );
    expect(wrapper.findAll("a").map((a) => a.text())).toEqual(["Back to games"]);
  });

  it("keeps the header when only the result fails, and Try again reads again", async () => {
    let fail = true;
    const fetch = serve((path) => {
      if (!path.endsWith("/result")) return json(state("ended"));
      return fail ? json({ api: 1, code: "internal_error", message: "x" }, 500) : json(result());
    });
    const wrapper = mount(ResultView, { props: { game: "g1" } });
    await flushPromises();
    expect(wrapper.get(".load-error").text()).toContain("Could not load the result.");
    expect(wrapper.get("[data-region=result-context] p.ink-2").text()).toBe(
      "Ten customers, one server · g1",
    );
    expect(wrapper.findAll("[data-region=result-actions] a").map((a) => a.text())).toEqual([
      "Back to games",
    ]);
    fail = false;
    await wrapper.get(".load-error button").trigger("click");
    await flushPromises();
    expect(fetch).toHaveBeenCalledTimes(4);
    expect(wrapper.get("h1").text()).toBe("◆ Lost");
  });

  it("drops the header when the state cannot be read", async () => {
    serve(() => json({ api: 1, code: "internal_error", message: "x" }, 500));
    const wrapper = mount(ResultView, { props: { game: "g1" } });
    await flushPromises();
    expect(wrapper.find("[data-region=result-context]").exists()).toBe(false);
    expect(wrapper.get(".load-error").text()).toContain("Could not load the result.");
  });
});

// v0.3's per-segment additions (screens/result, Customers): a contract
// segment's column in accounts, its accounts with their outcomes, and an
// objective naming an account lost during the game, named from the result.
describe("the result's segments and accounts", () => {
  beforeEach(() => {
    document.body.innerHTML = "";
  });

  const firms = {
    id: "firms",
    customers_start: 3,
    customers_end: 2,
    won: 0,
    lost_unhappy: 0,
    lost_other: 1,
    not_won: 0,
    mrr_start: "1650.00",
    mrr_end: "1150.00",
    kind: "contract",
    won_acquisition: 0,
    won_push: 0,
    won_offer: 0,
    accounts: [
      {
        id: "oakwood",
        label: "Oakwood Partners",
        outcome: "lost" as const,
        cause: "other" as const,
      },
      { id: "northwind", label: "Northwind Books", outcome: "pending" as const },
      { id: "brightbooks", label: "Brightbooks", outcome: "in_term" as const },
      { id: "acme", label: "Acme & Co", outcome: "renewed" as const },
    ],
    renewed: 1,
    lost_accounts: 1,
    pending: 1,
  };
  const withFirms: ResultGame = {
    ...game,
    objectives: [
      {
        index: 0,
        kind: "account_renews",
        params: { segment: "firms", account: "oakwood" },
        judged: "renewal",
        account_label: "Oakwood Partners",
        status: "pending",
      },
    ],
    segments: [
      ...game.segments,
      {
        id: "firms",
        label: "Accounting firms",
        utc_offset: "+10:00",
        customers: 2,
        kind: "contract",
        active: true,
        mrr: "1150.00",
        won: 0,
        won_acquisition: 0,
        won_push: 0,
        won_offer: 0,
        lost_unhappy: 0,
        lost_other: 1,
        // The state's accounts hold no oakwood: the result's name it.
        accounts: [],
      },
    ] as ResultGame["segments"],
  };

  function shown() {
    handResult("g2", {
      result: result({
        reason: "objective_failed:0",
        failures: ["objective_failed:0"],
        objectives: [{ index: 0, kind: "account_renews", status: "failed" }],
        segments: [...result().segments, firms],
      }),
      state: withFirms,
    });
    return mount(ResultView, { props: { game: "g2" }, attachTo: document.body });
  }

  it("heads each column with its kind, a contract segment's in accounts", async () => {
    const wrapper = shown();
    await flushPromises();
    const heads = wrapper.findAll("thead th");
    expect(heads.map((th) => th.text())).toEqual([
      "Bakeries, self-serve",
      "Accounting firms, contract, in accounts",
    ]);
    expect(heads[0]!.get("button.term").text()).toBe("self-serve");
    expect(heads[1]!.get("button.term").text()).toBe("contract");
    const firmsColumn = wrapper
      .findAll("tbody tr")
      .map((tr) => [tr.get("th").text(), tr.findAll("td.num")[1]!.text()]);
    expect(firmsColumn).toContainEqual(["Accounts renewed", "1"]);
    expect(firmsColumn).toContainEqual(["Accounts lost", "1"]);
    expect(firmsColumn).toContainEqual(["Accounts pending", "1"]);
    expect(firmsColumn).toContainEqual(["Won from marketing pushes", "0"]);
    expect(wrapper.get(".table-scroll").attributes("role")).toBe("region");
    wrapper.unmount();
  });

  // @test-link [[rule_end_of_game_result]]
  it("lists a contract segment's accounts with their outcomes, a lost one with its cause", async () => {
    const wrapper = shown();
    await flushPromises();
    expect(wrapper.get("[data-region=result-customers] h3").text()).toBe(
      "Accounts in Accounting firms",
    );
    const items = wrapper.findAll("li.account-item");
    expect(items.map((li) => li.text())).toEqual([
      "Oakwood Partners · for other reasons◆ Lost",
      "Northwind Books– Pending",
      "Brightbooks– In term",
      "Acme & Co● Renewed",
    ]);
    expect(items[0]!.get(".chip").classes()).toContain("chip-crit");
    expect(items[3]!.get(".chip").classes()).toContain("chip-ok");
    expect(items[0]!.get(".chip [aria-hidden=true]").text()).toBe("◆");
    wrapper.unmount();
  });

  it("names an account lost in the game from the result's accounts", async () => {
    const wrapper = shown();
    await flushPromises();
    expect(wrapper.get("section[data-region=outcome] p").text()).toBe(
      "Objective 1 failed on Mon 2027-02-15 00:00 UTC: Keep Oakwood Partners (Accounting firms) at its renewal.",
    );
    expect(wrapper.get("[data-region=result-objectives] li").text()).toContain(
      "Keep Oakwood Partners (Accounting firms) at its renewal",
    );
    wrapper.unmount();
  });
});
