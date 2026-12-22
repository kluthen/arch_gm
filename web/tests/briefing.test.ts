// The briefing's in-game drawer (screens/briefing, In-game Drawer), its
// customers part on the page and in the drawer (The Customers Part), and the
// pages' Server unreachable schedule (flows/connection, Server Unreachable).
import { flushPromises, mount } from "@vue/test-utils";
import { afterEach, describe, expect, it, vi } from "vitest";
import type { State } from "../src/api/types.gen";
import BriefingDrawer from "../src/components/BriefingDrawer.vue";
import { ServerWatch } from "../src/unreachable";
import BriefingView from "../src/views/BriefingView.vue";
import { uiHardware } from "./ui-hardware";

const state = {
  api: 1,
  start: "2027-01-04T00:00:00Z",
  end: "2027-02-15T00:00:00Z",
  status: "running",
  scenario: {
    id: "first-server",
    title: "Ten customers, one server",
    briefing: "Acme sells *widgets*.\nIt has one server.\n\n\nKeep its customers.",
    currency: "USD",
  },
  objectives: [
    { index: 0, kind: "survive", params: {}, status: "pending", judged: "whole_game" },
    {
      index: 1,
      kind: "keep_cash_above",
      params: { amount: "100.00" },
      status: "pending",
      during: { from: "2027-01-04T00:00:00Z", to: "2027-02-15T00:00:00Z" },
    },
    {
      index: 2,
      kind: "account_renews",
      params: { account: "hartley", segment: "firms" },
      status: "pending",
      judged: "renewal",
      account_label: "Hartley Group",
    },
  ],
  segments: [
    { id: "bakeries", label: "Bakeries", kind: "self_serve", utc_offset: "+01:00" },
    {
      id: "firms",
      label: "Accounting firms",
      kind: "contract",
      utc_offset: "+10:00",
      accounts: [{ id: "hartley", label: "Hartley Group" }],
    },
  ],
} as unknown as State;

afterEach(() => {
  document.body.innerHTML = "";
});

describe("the briefing drawer", () => {
  // @test-link [[rule_ui_reads_player_view_only]]
  // @test-link [[rule_ui_account_renews_words]]
  it("shows the game's scenario as the page does, the text as plain paragraphs", () => {
    const drawer = mount(BriefingDrawer, { props: { game: state, running: true } });
    expect(drawer.attributes()).toMatchObject({ role: "dialog", "aria-modal": "false" });
    expect(drawer.find("h3").text()).toBe("Ten customers, one server");
    expect(drawer.find(".data").text().replace(/\s+/g, " ")).toBe(
      "Mon 2027-01-04 → to Mon 2027-02-15",
    );
    expect(drawer.findAll(".prose p").map((p) => p.text())).toEqual([
      "Acme sells *widgets*. It has one server.",
      "Keep its customers.",
    ]);
    expect(drawer.findAll("ol li").map((li) => li.text())).toEqual([
      "Survive to the end without going bankrupt",
      "Keep cash above $100.00 throughout the game",
      "Keep Hartley Group (Accounting firms) at its renewal",
    ]);
    expect(drawer.text()).toContain("The game keeps running while you read.");
  });

  // @test-link [[rule_ui_reads_player_view_only]]
  // @test-link [[specification_ui_v04_store_slices]]
  it("shows the state's sites after the customers, with their local time, and the start place", () => {
    const game = {
      ...state,
      sites: uiHardware.sites,
      player: { ...uiHardware.player, site: "colo", started_at: "office" },
    } as State;
    const drawer = mount(BriefingDrawer, { props: { game, running: true } });
    expect(drawer.findAll("h3.caps").map((h) => h.text())).toEqual([
      "Customers",
      "Sites",
      "Objectives",
    ]);
    const list = drawer.get("ul[data-part='site-list']");
    expect(list.findAll(":scope > li > p").map((p) => p.text())).toEqual([
      "The office: office, local time UTC+01:00",
      "The colo: shared premises, local time UTC+01:00",
    ]);
    expect(
      list
        .findAll("li")[0]
        ?.findAll("dd")
        .map((d) => d.text()),
    ).toEqual(["40 min, $6.00", "$60.00 per intervention", "$90.00 per intervention"]);
    expect(
      list
        .findAll("li")[1]
        ?.findAll("dd")
        .map((d) => d.text()),
    ).toEqual(["2 h 0 min, $20.00", "None", "$120.00 per intervention"]);
    // The start place, never where the player is now.
    expect(drawer.get("p[data-part='start-place']").text()).toBe("You start at The office.");
    const elsewhere = mount(BriefingDrawer, {
      props: { game: { ...game, player: uiHardware.player } as State, running: true },
    });
    expect(elsewhere.get("p[data-part='start-place']").text()).toBe("You start elsewhere.");
    // No live figure: no power, no attendance.
    expect(drawer.text()).not.toContain("battery");
    expect(drawer.text()).not.toContain("attended");
  });

  it("shows no Sites part in a game without sites", () => {
    const drawer = mount(BriefingDrawer, {
      props: { game: { ...state, sites: [] }, running: true },
    });
    expect(drawer.findAll("h3.caps").map((h) => h.text())).toEqual(["Customers", "Objectives"]);
    expect(drawer.find("[data-part='site-list']").exists()).toBe(false);
  });

  it("shows the state's segments with their kind and local time under Customers", () => {
    const drawer = mount(BriefingDrawer, { props: { game: state, running: true } });
    expect(drawer.findAll("h3.caps").map((h) => h.text())).toEqual(["Customers", "Objectives"]);
    expect(drawer.text()).toContain("Each segment keeps its own local time.");
    expect(drawer.findAll("ul li").map((li) => li.text())).toEqual([
      "Bakeries: self-serve, local time UTC+01:00",
      "Accounting firms: contract, local time UTC+10:00",
    ]);
    const none = mount(BriefingDrawer, {
      props: { game: { ...state, segments: [] }, running: true },
    });
    expect(none.text()).not.toContain("Customers");
  });

  it("hides the running note unless the game runs, and shows skeletons until read", () => {
    expect(mount(BriefingDrawer, { props: { game: state, running: false } }).text()).not.toContain(
      "keeps running",
    );
    const loading = mount(BriefingDrawer, { props: { game: null, running: true } });
    expect(loading.findAll(".skeleton").length).toBeGreaterThan(0);
    expect(loading.text()).not.toContain("keeps running");
  });

  it("takes focus on its heading, and Close and Escape close it", async () => {
    const drawer = mount(BriefingDrawer, {
      props: { game: state, running: true },
      attachTo: document.body,
    });
    expect(document.activeElement).toBe(drawer.find("h2").element);
    const close = drawer.get("button[aria-label='Close the briefing']");
    await close.trigger("click");
    await drawer.trigger("keydown", { key: "Escape" });
    expect(drawer.emitted("close")).toHaveLength(2);
    drawer.unmount();
  });
});

describe("the pages' Server unreachable", () => {
  afterEach(() => {
    vi.useRealTimers();
  });

  // @test-link [[rule_ui_shows_connection_loss]]
  it("tries on the connection flow's schedule until the server answers", async () => {
    vi.useFakeTimers();
    let answers = false;
    const attempt = vi.fn(async () => answers);
    const back = vi.fn();
    const watch = new ServerWatch(attempt, back);
    watch.lost();
    expect(watch.state).toMatchObject({ down: true, secondsLeft: 1 });
    await vi.advanceTimersByTimeAsync(1000);
    expect(attempt).toHaveBeenCalledTimes(1);
    expect(watch.state.secondsLeft).toBe(2);
    await vi.advanceTimersByTimeAsync(2000);
    expect(attempt).toHaveBeenCalledTimes(2);
    expect(watch.state.secondsLeft).toBe(4);
    await vi.advanceTimersByTimeAsync(1000);
    expect(watch.state.secondsLeft).toBe(3);
    // Retry now: at once, and the countdown restarts at the same step.
    watch.retryNow();
    await vi.advanceTimersByTimeAsync(0);
    expect(attempt).toHaveBeenCalledTimes(3);
    expect(watch.state.secondsLeft).toBe(4);
    answers = true;
    await vi.advanceTimersByTimeAsync(4000);
    expect(watch.state.down).toBe(false);
    expect(back).toHaveBeenCalledOnce();
    await vi.advanceTimersByTimeAsync(30_000);
    expect(attempt).toHaveBeenCalledTimes(4);
  });
});

// A start refused because the scenario has gone: the page turns to Scenario
// not found, the start error's words opening it, apart from what follows
// (screens/briefing, States: Create refused, Scenario gone or broken).
describe("the briefing page's start, the scenario gone", () => {
  const scenario = {
    id: "first-server",
    title: "Ten customers, one server",
    start: "2027-01-04T00:00:00Z",
    end: "2027-02-15T00:00:00Z",
    currency: "USD",
    briefing: "First paragraph.",
    objectives: [],
    segments: [],
    accounts: [],
  };
  const json = (body: unknown, status = 200) =>
    new Response(JSON.stringify(body), {
      status,
      headers: { "Content-Type": "application/json" },
    });

  afterEach(() => vi.unstubAllGlobals());

  it("opens Scenario not found with the start error's words, a space before the rest", async () => {
    let listed = [scenario];
    vi.stubGlobal(
      "fetch",
      vi.fn(async (path: string, init?: RequestInit) => {
        if (path === "/v1/scenarios") return json({ api: 1, scenarios: listed });
        if (path === "/v1/games" && init?.method === "POST") {
          listed = [];
          return json(
            { api: 1, code: "invalid_params", path: "scenario", message: "no such scenario" },
            400,
          );
        }
        return json({ api: 1, games: [] });
      }),
    );
    const w = mount(BriefingView, { props: { scenario: "first-server" }, attachTo: document.body });
    await flushPromises();
    await w.get("button.btn-primary").trigger("click");
    await flushPromises();
    expect(w.get(".empty-state").element.textContent).toBe(
      "This scenario is no longer on the server. No scenario first-server here. It may have been removed, or it no longer loads.",
    );
  });
});

// The page's customers part and objectives, from the scenarios listing
// (screens/briefing, The Customers Part: Source on the page; Names).
describe("the briefing page's customers and objectives", () => {
  const scenario = {
    id: "ui-renewal",
    title: "Two segments",
    start: "2027-01-04T00:00:00Z",
    end: "2027-02-15T00:00:00Z",
    currency: "USD",
    briefing: "First paragraph.",
    objectives: [
      {
        index: 0,
        kind: "customer_count",
        params: { at_least: 2, segment: "firms" },
        during: { from: "2027-01-11T00:00:00Z", to: "2027-02-15T00:00:00Z" },
      },
      {
        index: 1,
        kind: "account_renews",
        params: { account: "oakwood", segment: "firms" },
        judged: "renewal",
        account_label: "Oakwood Partners",
      },
    ],
    segments: [
      { id: "bakeries", label: "Bakeries", kind: "self_serve", utc_offset: "+01:00" },
      { id: "firms", label: "Accounting firms", kind: "contract", utc_offset: "+10:00" },
      { id: "labs", label: "Labs", kind: "research", utc_offset: "+00:00" },
    ],
    accounts: [{ segment: "firms", id: "oakwood", label: "Oakwood Partners" }],
  };
  const json = (body: unknown) =>
    new Response(JSON.stringify(body), { headers: { "Content-Type": "application/json" } });

  afterEach(() => vi.unstubAllGlobals());

  async function page(listed: object) {
    vi.stubGlobal(
      "fetch",
      vi.fn(async (path: string) =>
        path === "/v1/scenarios"
          ? json({ api: 1, scenarios: [listed] })
          : json({ api: 1, games: [] }),
      ),
    );
    const w = mount(BriefingView, { props: { scenario: (listed as { id: string }).id } });
    await flushPromises();
    return w;
  }

  it("lists the active segments in the listing's order, an unknown kind in .data", async () => {
    const w = await page(scenario);
    const section = w.get("section[aria-labelledby='briefing-customers']");
    expect(section.get("h2").text()).toBe("Customers");
    expect(section.findAll("li").map((li) => li.text())).toEqual([
      "Bakeries: self-serve, local time UTC+01:00",
      "Accounting firms: contract, local time UTC+10:00",
      "Labs: research, local time UTC+00:00",
    ]);
    expect(section.findAll("li")[2]?.get(".data").text()).toBe("research");
  });

  // @test-link [[rule_objective_on_or_during]]
  it("words the objectives with their period, accounts named from the listing", async () => {
    const w = await page(scenario);
    expect(w.findAll("ol li").map((li) => li.text())).toEqual([
      "Keep at least 2 accounts in Accounting firms from Mon 2027-01-11 to Mon 2027-02-15",
      "Keep Oakwood Partners (Accounting firms) at its renewal",
    ]);
  });

  const sites = [
    {
      id: "office",
      label: "The office",
      kind: "office",
      travel: { time: 2400, cost: "6.00" },
      remote_hands: { cost: "30.00" },
      contractor: null,
    },
    {
      id: "hive",
      label: "Hive Coworking",
      kind: "shared",
      travel: { time: 9000, cost: "18.50" },
      remote_hands: null,
      contractor: { cost: "120.00" },
    },
    {
      id: "pod",
      label: "The pod",
      kind: "container",
      travel: { time: 100_800, cost: "1200.00" },
      remote_hands: null,
      contractor: null,
    },
  ];

  // @test-link [[specification_ui_v04_store_slices]]
  it("lists the sites after the customers, their facts, and where the player starts", async () => {
    const w = await page({ ...scenario, id: "ui-sites-a", sites, player_at: "office" });
    const headings = w.findAll("main h2").map((h) => h.text());
    expect(headings).toEqual(["Briefing", "Customers", "Sites", "Objectives"]);
    const section = w.get("section[aria-labelledby='briefing-sites']");
    expect(section.get("h2 .term").text()).toBe("Sites");
    const lead = section.get("p.ink-2");
    expect(lead.text()).toBe("Where your hardware stands. A repair needs someone on site.");
    expect(lead.get(".term").text()).toBe("on site");
    const items = section.findAll("ul[data-part='site-list'] > li");
    expect(items.map((li) => li.get("p").text())).toEqual([
      "The office: office",
      "Hive Coworking: shared premises",
      "The pod: container",
    ]);
    expect(items[0]?.get("p span.ink-1").text()).toBe("The office");
    expect(items[2]?.get("p .data").text()).toBe("container");
    const facts = items.map((li) => {
      const dd = li.findAll("dl.facts.data > dd");
      return li.findAll("dl.facts.data > dt").map((dt, i) => [dt.text(), dd[i]?.text()]);
    });
    expect(facts).toEqual([
      [
        ["Travel", "40 min, $6.00"],
        ["Remote hands", "$30.00 per intervention"],
        ["Contractor", "None"],
      ],
      [
        ["Travel", "2 h 30 min, $18.50"],
        ["Remote hands", "None"],
        ["Contractor", "$120.00 per intervention"],
      ],
      [
        ["Travel", "1 d 4 h 0 min, $1,200.00"],
        ["Remote hands", "None"],
        ["Contractor", "None"],
      ],
    ]);
    // The terms on the first site's facts only.
    expect(items[0]?.findAll("dt .term").map((t) => t.text())).toEqual([
      "Remote hands",
      "Contractor",
    ]);
    expect(items[1]?.find("dt .term").exists()).toBe(false);
    const start = section.get("p[data-part='start-place']");
    expect(start.text()).toBe("You start at The office.");
    expect(start.get("span.ink-1").text()).toBe("The office");
    // No local time on the page: the listing gives none.
    expect(section.text()).not.toContain("local time");
  });

  it("says the player starts elsewhere when they start on no site", async () => {
    const w = await page({ ...scenario, id: "ui-sites-b", sites, player_at: null });
    expect(w.get("p[data-part='start-place']").text()).toBe("You start elsewhere.");
  });

  it("leaves the sites part out when the listing gives no site", async () => {
    const w = await page({ ...scenario, id: "ui-sites-c" });
    expect(w.find("section[aria-labelledby='briefing-sites']").exists()).toBe(false);
    expect(w.text()).not.toContain("You start");
  });

  it("leaves the part out when the listing gives no segment", async () => {
    // Another id: the home store keeps the listing it read before.
    const w = await page({ ...scenario, id: "ui-quiet", segments: [], accounts: [] });
    expect(w.find("section[aria-labelledby='briefing-customers']").exists()).toBe(false);
  });
});
