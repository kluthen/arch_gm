// The Box tab (screens/box-details; flows/act-on-a-box): exactly the
// listing's actions for the selected box, the locked entry only when the
// listing says so, restart sent in one click, the resize confirmation
// showing both sizes before anything is sent, a refusal shown in words and
// never resent (and focus following its words when the listing drops and
// returns its control), the controls absent while watching; unlocked
// actions and sizes appearing in place, and the locked entry following
// the re-read listing; and the store's part of an action's progress. On
// ui-hardware's state, a site box's Hardware part: its site line and Open
// site, its array's level, disks and state chip (null as not known), the
// rebuild's bar and end from the box's action or the array's own, gone
// under a known loss; its part rows in order with their listing entries,
// the free bay's row, and "Rebuild array" sent once with no parameters,
// none of them under Actions; a reinstall's and a boot's progress line;
// owned hardware's size and share; and nothing on a cloud box.
// @test-link [[req_ui_sites_and_hardware]]
// @test-link [[rule_swap_part_action]]
// @test-link [[rule_install_part_action]]
// v0.5: the DISK gauge and its capacity, a NAS's DISK alone, cloud object
// storage "not monitored", the Data part, the resize offer's disk in use and
// its too-small marks with the refusal behind them, object storage's bill.
import { flushPromises, mount } from "@vue/test-utils";
import { computed, defineComponent, h, ref } from "vue";
import { afterEach, describe, expect, it, vi } from "vitest";
import {
  actionWord,
  actionsFor,
  controlOf,
  progressWords,
  sizeWords,
  type ActionEntry,
} from "../src/actions";
import { ApiError } from "../src/api/client";
import type { Actions, State } from "../src/api/types.gen";
import BoxTab from "../src/components/rail/BoxTab.vue";
import CostsTab from "../src/components/rail/CostsTab.vue";
import {
  tryAgainWait,
  gameMode,
  gameScreenKey,
  type GameScreen,
  type TabRequest,
} from "../src/gameScreen";
import { SpeedTracker } from "../src/speed";
import { GameStore, type GameModel } from "../src/stores/game";
import { uiHardware } from "./ui-hardware";

const vm1 = { id: "vm-1", vcpu: 1, ram_mb: 2048, disk_gb: 40, price_per_month: "15.00" };
const vm2 = { id: "vm-2", vcpu: 2, ram_mb: 4096, disk_gb: 80, price_per_month: "30.00" };
const db1 = { id: "db-1", vcpu: 1, ram_mb: 2048, disk_gb: 20, price_per_month: "25.00" };
const db2 = { id: "db-2", vcpu: 2, ram_mb: 4096, disk_gb: 40, price_per_month: "50.00" };

const state = {
  api: 1,
  view: "player",
  tick: 60,
  time: "2027-01-04T00:01:00Z",
  start: "2027-01-04T00:00:00Z",
  end: "2027-02-15T00:00:00Z",
  status: "running",
  until: null,
  held_by: [],
  scenario: { id: "ui-quiet", title: "A quiet month", briefing: "", currency: "USD" },
  objectives: [],
  boxes: [
    {
      id: "app",
      kind: "server",
      label: "App server",
      size: vm1,
      action: null,
      metrics: { cpu: 23, mem: 41 },
    },
    {
      id: "db",
      kind: "database",
      label: "Database",
      size: db1,
      action: null,
      metrics: { cpu: 5, mem: null },
    },
  ],
  lines: [],
  segments: [],
  costs: {
    boxes: [
      { id: "app", price_per_month: "15.00" },
      { id: "db", price_per_month: "25.00" },
    ],
    hosting_per_month: "40.00",
    expenses_per_month: "40.00",
    total_per_month: "80.00",
  },
} as unknown as State;

const restartApp: ActionEntry = {
  kind: "restart",
  target: "app",
  target_kind: "box",
  label: "Restart App server",
  params: {},
};
const resizeApp: ActionEntry = {
  kind: "resize",
  target: "app",
  target_kind: "box",
  label: "Resize App server",
  params: { size: { type: "enum", values: [vm2] } },
};
const restartDb: ActionEntry = {
  kind: "restart",
  target: "db",
  target_kind: "box",
  label: "Restart Database",
  params: {},
};
const resizeDb: ActionEntry = {
  kind: "resize",
  target: "db",
  target_kind: "box",
  label: "Resize Database",
  params: { size: { type: "enum", values: [db2] } },
};

const listing = (actions: ActionEntry[], more_locked = false): Actions => ({
  api: 1,
  tick: 60,
  actions,
  more_locked,
});

const json = (body: unknown, status = 200) =>
  new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } });

interface Sent {
  method: string;
  path: string;
  body: unknown;
}

/** A fetch that answers history reads with no samples and actions with answer. */
function serve(answer: () => Response = () => json({ api: 1, tick: 61 })) {
  const sent: Sent[] = [];
  const fetch = vi.fn(async (path: string, init?: RequestInit) => {
    const method = init?.method ?? "GET";
    sent.push({
      method,
      path,
      body: init?.body === undefined ? undefined : JSON.parse(String(init.body)),
    });
    if (path.includes("/history/")) return json({ api: 1, observable: "x", samples: [] });
    if (method === "POST" && path.endsWith("/actions")) return answer();
    return json({});
  });
  vi.stubGlobal("fetch", fetch);
  return { posts: () => sent.filter((s) => s.method === "POST") };
}

function screenFor(over: Partial<GameModel>) {
  const store = new GameStore("ui-quiet-1", { lease: () => null });
  Object.assign(
    store.model,
    {
      state: structuredClone(state),
      status: "running",
      connection: "connected",
      lease: "L",
      actions: listing([restartApp, resizeApp, restartDb, resizeDb]),
      alerts: { api: 1, tick: 60, limit: 32, alerts: [] },
    },
    over,
  );
  const rereads: string[] = [];
  store.reread = (part) => void rereads.push(part);
  const speed = new SpeedTracker({ model: store.model, listen: () => () => {} });
  const model = store.model;
  const shown: TabRequest[] = [];
  const screen: GameScreen = {
    store,
    model,
    mode: computed(() => gameMode(model)),
    wait: computed(() => tryAgainWait(model)),
    stale: ref(false),
    speed,
    drawer: ref(null),
    showTab: (r) => void shown.push(r),
    toggleDrawer: () => {},
    suppliers: ref({ at: "top" as const }),
    openSuppliers: () => {},
    leave: vi.fn(async () => {}),
  };
  return { screen, model, store, rereads, shown };
}

function mountTab(screen: GameScreen, box: string | null) {
  screen.store.selectBox(box);
  const Host = defineComponent({
    render: () => h(BoxTab, { request: { tab: "box", box } }),
  });
  return mount(Host, {
    global: { provide: { [gameScreenKey as symbol]: screen } },
    attachTo: document.body,
  });
}

afterEach(() => {
  vi.unstubAllGlobals();
  document.body.innerHTML = "";
});

describe("the actions module", () => {
  it("keeps the listing's entries for the box, in its order", () => {
    const l = listing([restartApp, restartDb, resizeApp]);
    expect(actionsFor(l, "app")).toEqual([restartApp, resizeApp]);
    expect(actionsFor(l, "nope")).toEqual([]);
    expect(actionsFor(null, "app")).toBeNull();
  });

  it("gives each entry its control by kind and parameters", () => {
    expect(controlOf(restartApp)).toMatchObject({ kind: "send", restart: true });
    expect(controlOf(resizeApp)).toMatchObject({ kind: "resize", sizes: [vm2] });
    const bare = {
      kind: "flush",
      target: "app",
      target_kind: "box",
      label: "Flush caches",
      params: {},
    };
    expect(controlOf(bare)).toMatchObject({ kind: "send", restart: false });
    const withParams: ActionEntry = { ...bare, params: { ttl: { type: "duration" } } };
    expect(controlOf(withParams).kind).toBe("unsettable");
  });

  it("words a size and an action in progress", () => {
    expect(sizeWords(vm2, "USD")).toBe("vm-2 · 2 vCPU · 4 GB · $30.00/mo");
    const restart = {
      kind: "restart",
      up_at: "2027-01-04T10:42:30Z",
      started_tick: 1,
      done_tick: 2,
    };
    expect(progressWords(restart, "2027-01-04T10:42:00Z")).toBe("Restarting · up at 10:42:30 UTC");
    const resize = { ...restart, kind: "resize", size: vm2, up_at: "2027-01-06T00:12:00Z" };
    expect(progressWords(resize, "2027-01-04T10:42:00Z")).toBe(
      "Resizing to vm-2 · up at Wed 01-06 00:12:00 UTC",
    );
  });

  it("words a site box's hardware work: a reinstall ends, a boot comes up", () => {
    const at = { up_at: "2027-01-04T22:40:00Z", started_tick: 1, done_tick: 2 };
    expect(progressWords({ ...at, kind: "reinstall" }, "2027-01-04T10:42:00Z")).toBe(
      "Reinstalling · ends 22:40:00 UTC · 11 h 58 min left",
    );
    expect(progressWords({ ...at, kind: "boot" }, "2027-01-04T10:42:00Z")).toBe(
      "Booting · up at 22:40:00 UTC",
    );
    expect(actionWord({ kind: "rebuild" })).toBe("Rebuilding");
  });
});

/** The actions the tab offers, as kind and label (and sizes for a resize). */
function offered(w: ReturnType<typeof mountTab>) {
  return w.findAll("[data-action]").map((a) => ({
    kind: a.attributes("data-kind"),
    label:
      a.attributes("data-kind") === "resize"
        ? a.find(".field-label").text()
        : a.find("button").text(),
    sizes: a.findAll("option").map((o) => o.attributes("value")),
  }));
}

describe("the Box tab", () => {
  it("says no box is selected when none is", () => {
    serve();
    const { screen } = screenFor({});
    const w = mountTab(screen, null);
    expect(w.text()).toContain(
      "No box selected. Select a box on the map to see its gauges, its actions and its history.",
    );
  });

  // @test-link [[rule_ui_holds_no_rule]]
  it("shows the box's header, specs, price and share from the server's figures", async () => {
    serve();
    const { screen } = screenFor({});
    const w = mountTab(screen, "app");
    await flushPromises();
    expect(w.find(".kind-tag").text()).toBe("server");
    expect(w.find("h2").text()).toBe("App server");
    expect(w.find('[data-part="size"] .panel-figure').text()).toBe("$15.00/mo");
    expect(w.find("dl.facts").text()).toBe("Sizevm-1vCPU1Memory2 GBDisk40 GB");
    expect(w.find('[data-part="share"] p').text()).toBe("$15.00 of $80.00 a month");
    expect(w.findAll(".share-bar i").map((i) => i.attributes("data-selected"))).toEqual([
      "true",
      undefined,
      undefined,
    ]);
    expect(w.text()).toContain("No alert rules on this box.");
  });

  // @test-link [[rule_ui_offers_exactly_the_listing]]
  it("offers exactly the listing's actions for the box, in its order", async () => {
    serve();
    const { screen, model } = screenFor({});
    const w = mountTab(screen, "app");
    await flushPromises();
    expect(offered(w)).toEqual([
      { kind: "restart", label: "Restart App server", sizes: [] },
      { kind: "resize", label: "Resize App server", sizes: ["vm-2"] },
    ]);
    expect(w.find('[data-part="locked"]').exists()).toBe(false);
    expect(w.find("option").text()).toBe("vm-2 · 2 vCPU · 4 GB · $30.00/mo");

    // The listing drops the app's actions (its restart in progress): none offered.
    model.actions = listing([restartDb, resizeDb], true);
    model.state!.boxes[0]!.action = {
      kind: "restart",
      up_at: "2027-01-04T00:01:30Z",
      started_tick: 60,
      done_tick: 90,
    };
    await flushPromises();
    expect(offered(w)).toEqual([]);
    expect(w.find('[data-part="actions-none"]').text()).toBe("Actions return when the box is up.");
    expect(w.find('[data-part="progress"] p').text()).toBe("Restarting · up at 00:01:30 UTC");
    expect(w.find('[data-part="locked"]').text()).toBe("⋯ More actions locked");
  });

  // @test-link [[rule_ui_offers_exactly_the_listing]]
  // @test-link [[rule_availability_widened_by_offers]]
  it("shows unlocked actions and sizes in place, keeps the chosen size, and drops the locked entry", async () => {
    // screens/box-details, Components and Content: Unlocked in place; Locked entry.
    serve();
    const { screen, model } = screenFor({
      actions: listing([restartApp, resizeApp, restartDb, resizeDb], true),
    });
    const w = mountTab(screen, "app");
    await flushPromises();
    expect(offered(w)).toEqual([
      { kind: "restart", label: "Restart App server", sizes: [] },
      { kind: "resize", label: "Resize App server", sizes: ["vm-2"] },
    ]);
    expect(w.find('[data-part="locked"]').text()).toBe("⋯ More actions locked");
    const select = w.find("select");
    (select.element as HTMLSelectElement).focus();

    // An accepted offer unlocks a size and an action: the re-read listing
    // brings them, in its order, and says nothing is locked any more.
    const vm3 = { id: "vm-3", vcpu: 4, ram_mb: 8192, disk_gb: 160, price_per_month: "60.00" };
    const grown: ActionEntry = {
      ...resizeApp,
      params: { size: { type: "enum", values: [vm2, vm3] } },
    };
    const flush: ActionEntry = {
      kind: "flush",
      target: "app",
      target_kind: "box",
      label: "Flush caches",
      params: {},
    };
    model.actions = listing([restartApp, grown, flush, restartDb, resizeDb], false);
    await flushPromises();
    expect(offered(w)).toEqual([
      { kind: "restart", label: "Restart App server", sizes: [] },
      { kind: "resize", label: "Resize App server", sizes: ["vm-2", "vm-3"] },
      { kind: "flush", label: "Flush caches", sizes: [] },
    ]);
    // Nothing marks them as new; the chosen size and the focus stay.
    expect(w.findAll("option").map((o) => o.text())).toEqual([
      "vm-2 · 2 vCPU · 4 GB · $30.00/mo",
      "vm-3 · 4 vCPU · 8 GB · $60.00/mo",
    ]);
    expect((w.find("select").element as HTMLSelectElement).value).toBe("vm-2");
    expect(document.activeElement).toBe(w.find("select").element);
    expect(w.find('[data-part="locked"]').exists()).toBe(false);

    // A size chosen among the unlocked stays chosen across a re-read that still offers it.
    await w.find("select").setValue("vm-3");
    model.actions = listing([restartApp, grown, flush, restartDb, resizeDb], false);
    await flushPromises();
    expect((w.find("select").element as HTMLSelectElement).value).toBe("vm-3");
  });

  it("deselects on Escape in the panel and moves focus to the box on the map, as Deselect", async () => {
    // screens/box-details, Focus and Keyboard: Escape (ux D210).
    serve();
    const map = document.createElement("div");
    map.dataset.region = "map";
    map.innerHTML = '<div data-box="app"><button class="map-box-hit">App server</button></div>';
    document.body.append(map);
    const { screen, model, shown } = screenFor({});
    const w = mountTab(screen, "app");
    await flushPromises();
    const title = w.get('[data-part="panel-title"]');
    (title.element as HTMLElement).focus();
    await title.trigger("keydown", { key: "Escape" });
    await flushPromises();
    expect(model.selectedBox).toBeNull();
    expect(shown).toContainEqual({ tab: "box", box: null });
    expect(document.activeElement).toBe(map.querySelector(".map-box-hit"));
  });

  it("opens the Alerts tab from the rules line and from the new-rule button", async () => {
    serve();
    const { screen, model, shown } = screenFor({});
    model.alerts = {
      api: 1,
      tick: 60,
      limit: 32,
      alerts: [
        {
          rule: "app-cpu-high",
          condition: "app.cpu>80",
          state: "firing",
          observable: "app.cpu",
          op: ">",
          value: "80",
          acknowledged: false,
          observed: 92,
          since: "2027-01-04T00:00:30Z",
        },
      ],
    };
    const w = mountTab(screen, "app");
    await flushPromises();
    await w.get('[data-part="rules"] .link').trigger("click");
    expect(shown).toContainEqual({ tab: "alerts" });
    await w.get('[data-part="new-rule"]').trigger("click");
    expect(shown).toContainEqual({ tab: "alerts", newRuleOn: "app" });
  });

  // @test-link [[specification_game_screen_modes]]
  it("shows no actions panel while watching, and the progress still", async () => {
    serve();
    const { screen, model } = screenFor({ lease: null });
    model.state!.boxes[0]!.action = {
      kind: "restart",
      up_at: "2027-01-04T00:01:30Z",
      started_tick: 60,
      done_tick: 90,
    };
    const w = mountTab(screen, "app");
    await flushPromises();
    expect(w.find('[data-part="actions"]').exists()).toBe(false);
    expect(w.find('[data-part="progress"]').exists()).toBe(true);
  });

  it("sends restart on one click, once, and re-reads the state and the listing", async () => {
    const { posts } = serve();
    const { screen, rereads } = screenFor({});
    const w = mountTab(screen, "app");
    await flushPromises();
    await w.find('[data-kind="restart"] button').trigger("click");
    await flushPromises();
    expect(posts()).toEqual([
      {
        method: "POST",
        path: "/v1/games/ui-quiet-1/actions",
        body: { kind: "restart", target: "app", params: {} },
      },
    ]);
    expect(rereads).toEqual(expect.arrayContaining(["state", "actions"]));
  });

  // @test-link [[rule_ui_shows_refusals_in_words]]
  it("shows a refused action's words under its control and never resends it", async () => {
    const { posts } = serve(() =>
      json({ api: 1, code: "already_pending", message: "an action is pending on app" }, 409),
    );
    const { screen, rereads } = screenFor({});
    const w = mountTab(screen, "app");
    await flushPromises();
    const button = w.find('[data-kind="restart"] button');
    await button.trigger("click");
    await flushPromises();
    await new Promise((r) => setTimeout(r, 50));
    const error = w.find('[data-kind="restart"] .field-error');
    expect(error.text()).toBe(
      "Another action on App server was accepted in this same game second. Wait for it to show, then try again if you still need to.",
    );
    expect(button.attributes("aria-describedby")).toContain(error.attributes("id"));
    expect(posts()).toHaveLength(1);
    expect(rereads).toContain("actions");
    expect(rereads).not.toContain("state");
  });

  describe("a refusal whose control leaves the listing", () => {
    const unavailable = () =>
      json({ api: 1, code: "action_unavailable", message: "restart is not offered on app" }, 409);
    const liveText = (w: ReturnType<typeof mountTab>) =>
      w.find('[data-part="actions"] [aria-live="polite"]').text();

    async function refuseRestart() {
      serve(unavailable);
      const { screen, model } = screenFor({});
      const w = mountTab(screen, "app");
      await flushPromises();
      const button = w.find('[data-kind="restart"] button');
      (button.element as HTMLElement).focus();
      await button.trigger("click");
      await flushPromises();
      expect(document.activeElement).toBe(button.element);
      return { w, model };
    }

    it("moves focus from the control that left to its words under the actions' head", async () => {
      const { w, model } = await refuseRestart();
      const announced = liveText(w);
      expect(announced).not.toBe("");

      model.actions = listing([resizeApp, restartDb, resizeDb]);
      await flushPromises();
      expect(w.find('[data-kind="restart"]').exists()).toBe(false);
      const words = w.find('[data-part="actions"] > .field-error[data-refusal="restart"]');
      expect(words.exists()).toBe(true);
      expect(words.attributes("tabindex")).toBe("-1");
      expect(document.activeElement).toBe(words.element);
      // The polite region keeps its words: moving them announces nothing more.
      expect(liveText(w)).toBe(announced);
    });

    it("leaves focus where the player moved it meanwhile", async () => {
      const { w, model } = await refuseRestart();
      const deselect = w.find("section > .panel button").element as HTMLElement;
      deselect.focus();

      model.actions = listing([resizeApp, restartDb, resizeDb]);
      await flushPromises();
      expect(w.find('.field-error[data-refusal="restart"]').exists()).toBe(true);
      expect(document.activeElement).toBe(deselect);
    });

    it("moves focus to the control a later listing returns, with the words under it", async () => {
      const { w, model } = await refuseRestart();
      model.actions = listing([resizeApp, restartDb, resizeDb]);
      await flushPromises();
      expect(document.activeElement).toBe(w.find("[data-refusal]").element);

      model.actions = listing([restartApp, resizeApp, restartDb, resizeDb]);
      await flushPromises();
      expect(w.find("[data-refusal]").exists()).toBe(false);
      const button = w.find('[data-kind="restart"] button');
      const error = w.find('[data-kind="restart"] .field-error');
      expect(error.exists()).toBe(true);
      expect(button.attributes("aria-describedby")).toContain(error.attributes("id"));
      expect(document.activeElement).toBe(button.element);
    });

    it("leaves focus alone when a returned control finds it off the words", async () => {
      const { w, model } = await refuseRestart();
      model.actions = listing([resizeApp, restartDb, resizeDb]);
      await flushPromises();
      const deselect = w.find("section > .panel button").element as HTMLElement;
      deselect.focus();

      model.actions = listing([restartApp, resizeApp, restartDb, resizeDb]);
      await flushPromises();
      expect(document.activeElement).toBe(deselect);
    });

    it("moves focus to the words after a refused resize whose control left", async () => {
      serve(() =>
        json({ api: 1, code: "action_unavailable", message: "resize is not offered on app" }, 409),
      );
      const { screen, model } = screenFor({});
      const w = mountTab(screen, "app");
      await flushPromises();
      await w.find('[data-kind="resize"] button').trigger("click");
      await flushPromises();
      [...document.querySelectorAll<HTMLButtonElement>('[data-dialog="resize"] button')]
        .find((x) => x.textContent?.trim() === "Resize")!
        .click();
      await flushPromises();
      expect(document.activeElement).toBe(w.find('[data-kind="resize"] button').element);

      model.actions = listing([restartApp, restartDb, resizeDb]);
      await flushPromises();
      expect(document.activeElement).toBe(w.find('.field-error[data-refusal="resize"]').element);
    });

    it("gives focus to the words when the listing removed the control before focus got back", async () => {
      serve(unavailable);
      const { screen, model } = screenFor({});
      const w = mountTab(screen, "app");
      await flushPromises();
      const button = w.find('[data-kind="restart"] button');
      (button.element as HTMLElement).focus();
      // The re-read listing arrives with the answer, before the next tick.
      screen.store.reread = (part) => {
        if (part === "actions") model.actions = listing([resizeApp, restartDb, resizeDb]);
      };
      await button.trigger("click");
      await flushPromises();
      expect(document.activeElement).toBe(w.find('.field-error[data-refusal="restart"]').element);
    });
  });

  it("keeps the resize confirmation open when the listing fails to re-read, the Actions panel being replaced", async () => {
    serve();
    const { screen, model } = screenFor({});
    const w = mountTab(screen, "app");
    await flushPromises();
    await w.find('[data-kind="resize"] button').trigger("click");
    await flushPromises();
    const dialog = () => document.querySelector<HTMLDialogElement>('[data-dialog="resize"]');
    expect(dialog()).not.toBeNull();

    model.parts.actions = {
      status: "failed",
      error: new ApiError(500, "internal_error", "boom"),
    };
    await flushPromises();
    expect(w.find('[data-part="actions"] .load-error').exists()).toBe(true);
    expect(w.find('[data-kind="resize"]').exists()).toBe(false);
    expect(dialog()?.querySelector(".dialog-head")?.textContent).toBe("Resize App server");
  });

  // @test-link [[rule_resize_price_shown_first]]
  it("opens the resize confirmation with both sizes, sends nothing on Cancel, the size on Resize", async () => {
    const { posts } = serve();
    const { screen } = screenFor({});
    const w = mountTab(screen, "app");
    await flushPromises();
    await w.find('[data-kind="resize"] button').trigger("click");
    await flushPromises();
    const dialog = () => document.querySelector<HTMLDialogElement>('[data-dialog="resize"]');
    expect(dialog()?.querySelector(".dialog-head")?.textContent).toBe("Resize App server");
    const rows = [...(dialog()?.querySelectorAll("tbody tr") ?? [])].map((tr) =>
      [...tr.children].map((c) => c.textContent?.trim()),
    );
    expect(rows).toEqual([
      ["Size", "vm-1", "vm-2"],
      ["vCPU", "1", "2"],
      ["Memory", "2 GB", "4 GB"],
      ["Disk", "40 GB", "80 GB"],
      ["Monthly price", "$15.00", "$30.00"],
    ]);
    expect(dialog()?.textContent).toContain(
      "The box will be down while it restarts at its new size. It is billed at the new size from now.",
    );
    expect(document.activeElement?.textContent?.trim()).toBe("Cancel");

    [...dialog()!.querySelectorAll("button")]
      .find((x) => x.textContent?.trim() === "Cancel")!
      .click();
    await flushPromises();
    expect(dialog()).toBeNull();
    expect(posts()).toEqual([]);

    await w.find('[data-kind="resize"] button').trigger("click");
    await flushPromises();
    [...dialog()!.querySelectorAll("button")]
      .find((x) => x.textContent?.trim() === "Resize")!
      .click();
    await flushPromises();
    expect(posts().map((p) => p.body)).toEqual([
      { kind: "resize", target: "app", params: { size: "vm-2" } },
    ]);
    expect(dialog()).toBeNull();
  });

  it("carries the firing, unacknowledged alerts in the resize confirmation", async () => {
    serve();
    const { screen, model } = screenFor({});
    model.state!.held_by = ["app-cpu-high"];
    model.alerts = {
      api: 1,
      tick: 60,
      limit: 32,
      alerts: [
        {
          rule: "app-cpu-high",
          condition: "app.cpu>80",
          state: "firing",
          observable: "app.cpu",
          op: ">",
          value: "80",
          acknowledged: false,
          observed: 92,
          since: "2027-01-04T00:00:30Z",
        },
      ],
    };
    const w = mountTab(screen, "app");
    await flushPromises();
    expect(w.find('[data-part="rules"] button').text()).toBe(
      "Alert rules on this box: 1 · ▲ 1 firing",
    );
    await w.find('[data-kind="resize"] button').trigger("click");
    await flushPromises();
    const row = document.querySelector('[data-dialog="resize"] .dialog-alert-slot .alert-row');
    expect(row?.textContent).toContain("app-cpu-high");
    expect(row?.textContent).toContain("observed 92%");
    expect(row?.textContent).toContain("fired 00:00:30 UTC");
    expect(row?.textContent).toContain("‖ Holds speed at x1");
    expect(row?.querySelector("button")?.getAttribute("aria-label")).toBe(
      "Acknowledge app-cpu-high",
    );
  });

  describe("an Acknowledge in the resize confirmation that gets no answer", () => {
    const notify = (store: GameStore, event: object) =>
      (store as unknown as { notify(e: object): void }).notify(event);

    async function openLost() {
      const fetch = vi.fn(async (path: string) => {
        if (path.endsWith("/ack")) throw new TypeError("Failed to fetch");
        if (path.includes("/history/")) return json({ api: 1, observable: "x", samples: [] });
        return json({});
      });
      vi.stubGlobal("fetch", fetch);
      const { screen, model } = screenFor({});
      model.alerts = {
        api: 1,
        tick: 60,
        limit: 32,
        alerts: ["low", "other"].map((rule) => ({
          rule,
          condition: "app.cpu>80",
          state: "firing" as const,
          observable: "app.cpu",
          op: ">" as const,
          value: "80",
          acknowledged: false,
          observed: 92,
          since: "2027-01-04T00:00:30Z",
        })),
      };
      const w = mountTab(screen, "app");
      await flushPromises();
      await w.find('[data-kind="resize"] button').trigger("click");
      await flushPromises();
      const dialog = () => document.querySelector<HTMLDialogElement>('[data-dialog="resize"]')!;
      dialog().querySelector<HTMLButtonElement>('[aria-label="Acknowledge low"]')!.click();
      await flushPromises();
      return { screen, model, dialog };
    }

    it("shows nothing at once, and says it was not sent once the rules are read again", async () => {
      const { screen, dialog } = await openLost();
      const ack = dialog().querySelector('[aria-label="Acknowledge low"]')!;
      expect(ack.getAttribute("aria-busy")).toBeNull();
      expect(dialog().querySelector(".field-error")).toBeNull();
      // The reconnection reads the rules: still firing, unacknowledged.
      notify(screen.store, { read: "alerts" });
      await flushPromises();
      expect(dialog().querySelector('[data-rule="low"] .field-error')?.textContent?.trim()).toBe(
        "Not sent: the connection dropped. Try again.",
      );
    });

    it("says nothing when the read finds it happened", async () => {
      const { screen, model, dialog } = await openLost();
      model.alerts!.alerts[0]!.acknowledged = true;
      model.alerts!.alerts[0]!.state = "acknowledged";
      notify(screen.store, { read: "alerts" });
      await flushPromises();
      expect(dialog().querySelector(".field-error")).toBeNull();
    });
  });

  // @test-link [[specification_game_screen_modes]]
  it("disables the controls while reconnecting, with the hint", async () => {
    serve();
    const { screen, model } = screenFor({});
    const w = mountTab(screen, "app");
    await flushPromises();
    model.connection = "reconnecting";
    await flushPromises();
    const restart = w.find('[data-kind="restart"] button');
    expect(restart.attributes("aria-disabled")).toBe("true");
    expect(w.find('[data-part="actions"] .field-hint').text()).toBe("Reconnecting…");
  });

  it.each([
    ["connected", { connection: "connected" }, null],
    ["reconnecting", { connection: "reconnecting" }, "Reconnecting…"],
    ["unreachable", { connection: "unreachable" }, "Reconnecting…"],
  ] as const)(
    "words a failed actions listing's Try again by status: %s",
    async (_, over, words) => {
      serve();
      const { screen, model, rereads } = screenFor({});
      model.parts.actions = {
        status: "failed",
        error: new ApiError(500, "internal_error", "boom"),
      };
      Object.assign(model, over);
      const w = mountTab(screen, "app");
      await flushPromises();
      const retry = w.get('[data-part="actions"] .load-error button');
      const hints = w.findAll('[data-part="actions"] > .field-hint');
      if (words === null) {
        expect(retry.attributes("aria-disabled")).toBeUndefined();
        expect(retry.attributes("aria-describedby")).toBeUndefined();
        expect(hints.length).toBe(0);
      } else {
        expect(retry.attributes("aria-disabled")).toBe("true");
        // The shared reconnect hint under the Actions head describes it.
        expect(hints.map((h) => h.text())).toEqual([words]);
        expect(retry.attributes("aria-describedby")).toBe(hints[0]!.attributes("id"));
      }
      await retry.trigger("click");
      expect(rereads.includes("actions")).toBe(words === null);
    },
  );

  it.each([
    ["connecting", "Connecting…"],
    ["reconnecting", "Reconnecting…"],
    ["unreachable", "Reconnecting…"],
  ] as const)(
    "disables a failed chart's Try again while %s, saying %s",
    async (connection, words) => {
      const fetch = vi.fn(async () =>
        json({ api: 1, error: { code: "internal_error", message: "boom" } }, 500),
      );
      vi.stubGlobal("fetch", fetch);
      const { screen, model } = screenFor({});
      const w = mountTab(screen, "app");
      await flushPromises();
      const retries = () => w.findAll('[data-part="history"] .chart-message button');
      expect(retries().length).toBe(2);
      for (const b of retries()) expect(b.attributes("aria-disabled")).toBeUndefined();
      model.connection = connection;
      await flushPromises();
      for (const b of retries()) expect(b.attributes("aria-disabled")).toBe("true");
      expect(
        w.findAll('[data-part="history"] .chart-message .field-hint').map((h) => h.text()),
      ).toEqual([words, words]);
      const reads = fetch.mock.calls.length;
      await retries()[0]!.trigger("click");
      await flushPromises();
      expect(fetch.mock.calls.length).toBe(reads);
    },
  );

  // @test-link [[specification_game_screen_modes]]
  it("reads a failed chart again in Game left, with no hint", async () => {
    const fetch = vi.fn(async () =>
      json({ api: 1, error: { code: "internal_error", message: "boom" } }, 500),
    );
    vi.stubGlobal("fetch", fetch);
    const { screen } = screenFor({ connection: "left", lease: null });
    const w = mountTab(screen, "app");
    await flushPromises();
    const retries = () => w.findAll('[data-part="history"] .chart-message button');
    expect(retries().length).toBe(2);
    for (const b of retries()) expect(b.attributes("aria-disabled")).toBeUndefined();
    expect(w.find('[data-part="history"] .field-hint').exists()).toBe(false);
    const reads = fetch.mock.calls.length;
    await retries()[0]!.trigger("click");
    await flushPromises();
    expect(fetch.mock.calls.length).toBe(reads + 1);
  });
});

describe("the store's progress", () => {
  it("removes an action's progress on its completion notice and re-reads the listing", () => {
    const store = new GameStore("ui-quiet-1", { lease: () => null });
    store.model.state = structuredClone(state);
    store.model.state.boxes[0]!.action = {
      kind: "restart",
      up_at: "2027-01-04T00:01:30Z",
      started_tick: 60,
      done_tick: 90,
    };
    const rereads: string[] = [];
    store.reread = (part) => void rereads.push(part);
    (store as unknown as { applyNotice(m: unknown): void }).applyNotice({
      type: "notice",
      seq: 9,
      tick: 90,
      kind: "action_completed",
      severity: "info",
      text: "Restart of app completed; app is up.",
      fields: [
        { name: "kind", value: "restart" },
        { name: "target", value: "app" },
      ],
    });
    expect(store.model.state.boxes[0]!.action).toBeNull();
    expect(rereads).toEqual(["actions", "state"]);
  });
});

// ui-hardware's state an hour in: the app server in the office (watched,
// attended), the database in the colo (nobody looks: its statuses and its
// array's state null).
const tower1 = { id: "tower-1", vcpu: 4, ram_mb: 16384, disk_gb: 4000, price_per_month: "0.00" };
const rack1 = { id: "rack-1", vcpu: 2, ram_mb: 8192, disk_gb: 1000, price_per_month: "0.00" };
const hardwareState = {
  ...state,
  tick: 3600,
  time: "2027-01-04T01:00:00Z",
  scenario: { id: "ui-hardware", title: "", briefing: "", currency: "USD" },
  boxes: [
    {
      id: "app",
      kind: "server",
      label: "App server",
      size: tower1,
      action: null,
      metrics: { cpu: 3, mem: 20 },
    },
    {
      id: "db",
      kind: "database",
      label: "Database",
      size: rack1,
      action: null,
      metrics: { cpu: null, mem: null },
    },
  ],
  costs: {
    boxes: [
      { id: "app", price_per_month: "0.00", owned: true },
      { id: "db", price_per_month: "0.00", owned: true },
    ],
    hosting_per_month: "0.00",
    expenses_per_month: "40.00",
    total_per_month: "80.00",
  },
  ...structuredClone(uiHardware),
} as unknown as State;

const by = {
  type: "enum" as const,
  values: [
    { id: "self", delay: 2400, cost: "6.00" },
    { id: "remote_hands", delay: 0, cost: "60.00" },
    { id: "contractor", delay: 0, cost: "90.00" },
  ],
  optional: true,
};
const rebuildApp: ActionEntry = {
  kind: "rebuild_array",
  target: "app",
  target_kind: "box",
  label: "Rebuild array of App server",
  params: {},
};
const installApp: ActionEntry = {
  kind: "install_part",
  target: "app",
  target_kind: "box",
  label: "Install a part in App server",
  params: {
    by,
    model: {
      type: "enum",
      values: [{ id: "psu-550w", label: "550 W power supply", price: "80.00", lead_time: 259200 }],
    },
  },
};
const swapD1: ActionEntry = {
  kind: "swap_part",
  target: "d1",
  target_kind: "part",
  label: "Swap Disk d1 of App server",
  params: {
    by,
    model: {
      type: "enum",
      values: [
        { id: "hdd-4tb-nas", label: "4 TB NAS hard drive", price: "110.00", lead_time: 259200 },
      ],
    },
  },
};
const restartSiteApp: ActionEntry = { ...restartApp };

function hardwareScreen(over: Partial<GameModel> = {}) {
  return screenFor({
    state: structuredClone(hardwareState),
    actions: listing([restartSiteApp, installApp, rebuildApp, swapD1]),
    ...over,
  });
}

const hw = (w: ReturnType<typeof mountTab>) => w.find('[data-part="hardware"]');

describe("the Box tab's hardware", () => {
  it("shows nothing of it on a box with no site", async () => {
    serve();
    const { screen } = screenFor({});
    const w = mountTab(screen, "app");
    await flushPromises();
    expect(w.find('[data-part="hardware"]').exists()).toBe(false);
  });

  // @test-link [[rule_site_box_never_resized]]
  // @test-link [[specification_ui_v04_screen_slots]]
  it("shows the site, the array and the parts in order, between the gauges and the actions", async () => {
    serve();
    const { screen } = hardwareScreen();
    const w = mountTab(screen, "app");
    await flushPromises();
    const parts = w.findAll("[data-part]").map((p) => p.attributes("data-part"));
    expect(parts.indexOf("gauges")).toBeLessThan(parts.indexOf("hardware"));
    expect(parts.indexOf("hardware")).toBeLessThan(parts.indexOf("actions"));
    expect(hw(w).find(".panel-head").text()).toBe("Hardware");
    expect(hw(w).find('[data-part="site-line"] p').text()).toBe("Site: The office · office");
    expect(hw(w).find('[data-part="site-line"] .term').text()).toBe("office");
    const summary = hw(w).find(".array-summary");
    expect(summary.find(".data").text()).toBe("RAID 1 · 2 disks");
    expect(summary.find(".term").text()).toBe("RAID 1");
    expect(summary.find('[data-part="array-state"]').text()).toBe("● OK");
    expect(summary.find('[data-part="array-state"]').classes()).toContain("chip-ok");
    expect(summary.find(".progress").exists()).toBe(false);
    // The disks, then the power supply, then the free bay; then Rebuild array.
    const rows = hw(w)
      .findAll(".part-row")
      .map((r) => r.attributes("data-part-id") ?? `place:${r.attributes("data-place")}`);
    expect(rows).toEqual(["d1", "d2", "p1", "place:app"]);
    expect(hw(w).findAll(".part-row")[3]!.find('[data-part="name"]').text()).toBe(
      "Free power supply bay in App server",
    );
    const children = hw(w).element.children;
    const rebuildIndex = [...children].findIndex(
      (c) => c.getAttribute("data-kind") === "rebuild_array",
    );
    const bayIndex = [...children].findIndex((c) => c.getAttribute("data-place") === "app");
    expect(bayIndex).toBeLessThan(rebuildIndex);
    // The part's entries on its row; the box's hardware entries not under Actions.
    expect(hw(w).find('[data-part-id="d1"] [data-kind="swap_part"]').exists()).toBe(true);
    expect(hw(w).find('[data-part-id="d2"] [data-part="actions"]').exists()).toBe(false);
    expect(offered(w)).toEqual([{ kind: "restart", label: "Restart App server", sizes: [] }]);
  });

  it("opens the site from its line", async () => {
    serve();
    const { screen, model, shown } = hardwareScreen();
    const w = mountTab(screen, "app");
    await flushPromises();
    const open = hw(w).find('[data-part="site-line"] > .btn');
    expect(open.text()).toBe("Open site");
    expect(open.attributes("aria-label")).toBe("Open site The office");
    await open.trigger("click");
    expect(model.selectedSite).toBe("office");
    expect(model.selectedBox).toBeNull();
    expect(shown).toContainEqual({ tab: "box", site: "office" });
  });

  it("moves focus to the rail's tab panel once the site is open", async () => {
    serve();
    const { screen } = hardwareScreen();
    const panel = document.createElement("div");
    panel.className = "layout-rail-scroll";
    panel.tabIndex = 0;
    document.body.append(panel);
    const w = mountTab(screen, "app");
    await flushPromises();
    const open = hw(w).find('[data-part="site-line"] > .btn');
    (open.element as HTMLElement).focus();
    await open.trigger("click");
    await flushPromises();
    expect(document.activeElement).toBe(panel);
  });

  // @test-link [[specification_ui_v04_screen_slots]]
  it("words a site on shared premises, and a state nobody can see as not known", async () => {
    serve();
    const { screen } = hardwareScreen();
    const w = mountTab(screen, "db");
    await flushPromises();
    expect(hw(w).find('[data-part="site-line"] p').text()).toBe("Site: The colo · shared premises");
    expect(hw(w).find(".array-summary .data").text()).toBe("Single disk · 1 disk");
    const chip = hw(w).find('[data-part="array-state"]');
    expect(chip.text()).toBe("? NOT KNOWN");
    expect(chip.classes()).toContain("chip-unknown");
    for (const row of hw(w).findAll(".part-row")) {
      expect(row.find('[data-part="status"]').text()).toBe("? NOT KNOWN");
    }
  });

  // @test-link [[rule_array_levels_and_states]]
  it("words each array state with its chip", async () => {
    serve();
    const cases = [
      ["degraded", "△ DEGRADED", "chip-warn"],
      ["rebuilding", "○ REBUILDING", "chip-info"],
      ["lost", "◆ LOST", "chip-crit"],
    ] as const;
    for (const [value, text, cls] of cases) {
      const { screen, model } = hardwareScreen();
      model.state!.inventory![0]!.arrays[0]!.state = value;
      const w = mountTab(screen, "app");
      await flushPromises();
      const chip = hw(w).find('[data-part="array-state"]');
      expect(chip.text()).toBe(text);
      expect(chip.classes()).toContain(cls);
      w.unmount();
    }
  });

  // @test-link [[rule_hardware_work_shown_on_box]]
  it("shows the box's rebuild with its bar and end, even when not known, and no progress line", async () => {
    serve();
    const { screen, model } = hardwareScreen();
    model.state!.boxes[1]!.action = {
      kind: "rebuild",
      up_at: "2027-01-04T08:38:00Z",
      started_tick: 0,
      done_tick: 27480,
    };
    const w = mountTab(screen, "db");
    await flushPromises();
    expect(w.find('[data-part="progress"]').exists()).toBe(false);
    expect(hw(w).find('[data-part="array-state"]').text()).toBe("? NOT KNOWN");
    const bar = hw(w).find(".array-summary .progress");
    expect(bar.attributes("aria-valuetext")).toBe("Rebuild ends 08:38:00 UTC");
    expect(bar.attributes("aria-valuenow")).toBe(String(Math.round((3600 / 27480) * 100)));
    expect(hw(w).find('[data-part="rebuild-end"]').text()).toBe(
      "Rebuilding · ends 08:38:00 UTC · 7 h 38 min left",
    );
  });

  it("shows the array's own rebuild where the inventory gives it, and drops it under a known loss", async () => {
    serve();
    const { screen, model } = hardwareScreen();
    const arr = model.state!.inventory![0]!.arrays[0]!;
    arr.state = "rebuilding";
    arr.rebuild = { progress: 40, ends: "2027-01-04T05:00:00Z" };
    const w = mountTab(screen, "app");
    await flushPromises();
    expect(hw(w).find(".array-summary .progress").attributes("aria-valuenow")).toBe("40");
    expect(hw(w).find('[data-part="rebuild-end"]').text()).toBe(
      "Rebuilding · ends 05:00:00 UTC · 4 h 0 min left",
    );
    model.state!.boxes[0]!.action = {
      kind: "rebuild",
      up_at: "2027-01-04T05:00:00Z",
      started_tick: 0,
      done_tick: 18000,
    };
    model.state!.inventory![0]!.arrays[0]!.state = "lost";
    await flushPromises();
    expect(hw(w).find(".array-summary .progress").exists()).toBe(false);
    expect(hw(w).find('[data-part="rebuild-end"]').exists()).toBe(false);
  });

  // @test-link [[rule_hardware_work_shown_on_box]]
  it("shows a reinstall and a boot in the progress line at the top", async () => {
    serve();
    const { screen, model } = hardwareScreen();
    model.state!.boxes[0]!.action = {
      kind: "reinstall",
      up_at: "2027-01-04T12:58:00Z",
      started_tick: 0,
      done_tick: 46680,
    };
    const w = mountTab(screen, "app");
    await flushPromises();
    const line = w.find('[data-part="progress"]');
    expect(line.find("p").text()).toBe("Reinstalling · ends 12:58:00 UTC · 11 h 58 min left");
    expect(line.find(".progress").attributes("aria-valuetext")).toBe("Reinstall ends 12:58:00 UTC");
    expect(hw(w).find(".array-summary .progress").exists()).toBe(false);
    model.state!.boxes[0]!.action = {
      kind: "boot",
      up_at: "2027-01-04T01:02:00Z",
      started_tick: 3600,
      done_tick: 3720,
    };
    await flushPromises();
    expect(w.find('[data-part="progress"] p').text()).toBe("Booting · up at 01:02:00 UTC");
  });

  // @test-link [[rule_rebuild_array_action]]
  it("sends Rebuild array at once with no parameters, with its hint, and keeps focus on it", async () => {
    const { posts } = serve();
    const { screen, rereads } = hardwareScreen();
    const w = mountTab(screen, "app");
    await flushPromises();
    const block = hw(w).find('[data-kind="rebuild_array"]');
    const button = block.find("button");
    expect(button.text()).toBe("Rebuild array");
    expect(button.attributes("aria-label")).toBe("Rebuild array of App server");
    const hint = block.find(".field-hint");
    expect(hint.text()).toBe(
      "A rebuild takes hours and reads every other disk: a failure or an unreadable sector during it can lose the array.",
    );
    expect(button.attributes("aria-describedby")).toBe(hint.attributes("id"));
    (button.element as HTMLElement).focus();
    await button.trigger("click");
    await flushPromises();
    expect(posts().map((p) => p.body)).toEqual([
      { kind: "rebuild_array", target: "app", params: {} },
    ]);
    expect(rereads).toEqual(expect.arrayContaining(["state", "actions"]));
    expect(document.activeElement).toBe(button.element);
  });

  it("moves focus to the array summary when the listing takes Rebuild array away", async () => {
    serve();
    const { screen, model } = hardwareScreen();
    const w = mountTab(screen, "app");
    await flushPromises();
    const button = hw(w).find('[data-kind="rebuild_array"] button');
    (button.element as HTMLElement).focus();
    model.actions = listing([restartSiteApp, swapD1]);
    await flushPromises();
    expect(hw(w).find('[data-kind="rebuild_array"]').exists()).toBe(false);
    expect(document.activeElement).toBe(hw(w).find(".array-summary").element);
  });

  it("shows a refused rebuild's words under its button", async () => {
    serve(() =>
      json({ api: 1, code: "action_unavailable", message: "rebuild_array is not available" }, 409),
    );
    const { screen } = hardwareScreen();
    const w = mountTab(screen, "app");
    await flushPromises();
    await hw(w).find('[data-kind="rebuild_array"] button').trigger("click");
    await flushPromises();
    const error = hw(w).find('[data-kind="rebuild_array"] .field-error');
    expect(error.exists()).toBe(true);
    expect(
      hw(w).find('[data-kind="rebuild_array"] button').attributes("aria-describedby"),
    ).toContain(error.attributes("id"));
  });

  it("keeps the Hardware part read-only while watching", async () => {
    serve();
    const { screen } = hardwareScreen({ lease: null });
    const w = mountTab(screen, "app");
    await flushPromises();
    expect(hw(w).exists()).toBe(true);
    expect(hw(w).find('[data-kind="rebuild_array"]').exists()).toBe(false);
    expect(hw(w).find('[data-part="actions"]').exists()).toBe(false);
    expect(hw(w).find('[data-part="site-line"] > .btn').exists()).toBe(true);
    expect(hw(w).find('[data-part="more-toggle"]').exists()).toBe(true);
  });

  // @test-link [[specification_ui_v04_screen_slots]]
  it("opens one repair form at a time in the Hardware part", async () => {
    serve();
    const { screen } = hardwareScreen();
    const w = mountTab(screen, "app");
    await flushPromises();
    await hw(w).find('[data-part-id="d1"] [data-kind="swap_part"]').trigger("click");

    expect(hw(w).find('[data-part-id="d1"] [data-part="doers"]').exists()).toBe(true);
    await hw(w).find('[data-place="app"] [data-kind="install_part"]').trigger("click");
    expect(hw(w).find('[data-part-id="d1"] [data-part="doers"]').exists()).toBe(false);
    expect(hw(w).find('[data-place="app"] [data-part="doers"]').exists()).toBe(true);
  });

  // @test-link [[rule_player_view_costs_block]]
  it("words owned hardware's size and share without a hosting charge", async () => {
    serve();
    const { screen } = hardwareScreen();
    const w = mountTab(screen, "app");
    await flushPromises();
    expect(w.find('[data-part="size"] .panel-figure').text()).toBe("Owned, no hosting charge");
    expect(w.find('[data-part="share"] p').text()).toBe("No hosting charge, of $80.00 a month");
    expect(w.find('[data-part="size"] dl').text()).toContain("tower-1");
  });
});

describe("an object storage's gauges", () => {
  const storage = (id: string) => ({
    id,
    kind: "object_storage",
    label: "Storage",
    size: { id: "s3-std", vcpu: 0, ram_mb: 0, disk_gb: 0, price_per_month: "0.00" },
    action: null,
    metrics: { cpu: 0, mem: 0, disk: 0 },
  });

  // @test-link [[rule_object_storage_kind]]
  it("holds no cpu or mem gauge nor history, even when the state carries them", async () => {
    serve();
    const { screen } = screenFor({
      state: { ...structuredClone(state), boxes: [storage("nas-1")] } as unknown as State,
    });
    const w = mountTab(screen, "nas-1");
    await flushPromises();
    expect(w.find('[data-part="gauges"]').exists()).toBe(true);
    expect(w.find('[data-metric="cpu"]').exists()).toBe(false);
    expect(w.find('[data-metric="mem"]').exists()).toBe(false);
    expect(w.findAll(".gauge-label").map((x) => x.text())).toEqual([]);
  });

  it("keeps a server's cpu and mem gauges", async () => {
    serve();
    const { screen } = screenFor({});
    const w = mountTab(screen, "app");
    await flushPromises();
    expect(w.find('[data-metric="cpu"]').exists()).toBe(true);
    expect(w.find('[data-metric="mem"]').exists()).toBe(true);
  });
});

// --- v0.5: the disk, the data, the resize offer's marks, object storage's bill ----------

const dbDisk = {
  id: "db-2",
  vcpu: 2,
  ram_mb: 4096,
  disk_gb: 50,
  price_per_month: "50.00",
};
const bigDb = { id: "db-3", vcpu: 4, ram_mb: 8192, disk_gb: 100, price_per_month: "90.00" };
const smallDb = { id: "db-1", vcpu: 1, ram_mb: 2048, disk_gb: 20, price_per_month: "25.00" };

/** A database holding data, and a cloud object storage and a NAS beside it. */
function v05State(): State {
  const s = structuredClone(state) as unknown as State;
  s.boxes = [
    {
      id: "db",
      kind: "database",
      label: "Database",
      size: dbDisk,
      action: null,
      metrics: { cpu: 5, mem: 30, disk: 62 },
      capacity_gb: 50,
      data: [{ id: "orders", name: "data.orders", label: "Orders" }],
    },
    {
      id: "bucket",
      kind: "object_storage",
      label: "Backups",
      size: { id: "s3-std", vcpu: 0, ram_mb: 0, disk_gb: 0, price_per_month: "0.00" },
      action: null,
      metrics: {},
    },
    {
      id: "nas",
      kind: "object_storage",
      label: "Office NAS",
      size: { id: "nas-1", vcpu: 0, ram_mb: 0, disk_gb: 0, price_per_month: "0.00" },
      action: null,
      metrics: { cpu: 0, mem: 0, disk: 12 },
      capacity_gb: 8000,
    },
  ] as unknown as State["boxes"];
  s.costs = {
    ...s.costs,
    recurring_expenses: [],
    overdraft: "500.00",
    boxes: [
      { id: "db", price_per_month: "50.00" },
      {
        id: "bucket",
        price_per_month: "0.00",
        price_gb_month: "0.023",
        month_to_date: "9.48",
        estimate: true,
      },
      { id: "nas", price_per_month: "0.00", owned: true },
    ],
  } as State["costs"];
  (s as unknown as { inventory: unknown }).inventory = [
    {
      site: "office",
      arrays: [{ box: "nas", level: "raid5", state: "ok", rebuild: null }],
      parts: [
        ...["n1", "n2", "n3"].map((id) => ({
          id,
          model: "hdd-4tb-nas",
          model_label: "4 TB NAS hard drive",
          label: `Disk ${id} at The office`,
          kind: "disk",
          box: "nas",
          installed: "2025-09-01T00:00:00Z",
          retires: "2033-08-30T00:00:00Z",
          status: "working",
          pending: null,
        })),
      ],
    },
  ];
  Object.assign(s, { sites: uiHardware.sites, unbilled: "0.00" });
  return s;
}

const resizeOffer = (
  disk: { percent: number | null; used_gb: number | null; disk_gb: number },
  sizes: object[],
): ActionEntry =>
  ({
    kind: "resize",
    target: "db",
    target_kind: "box",
    label: "Resize Database",
    params: { size: { type: "enum", values: sizes } },
    disk_in_use: disk,
  }) as unknown as ActionEntry;

const dbOffer = (disk = { percent: 62, used_gb: 31, disk_gb: 50 }) =>
  resizeOffer(disk, [{ ...smallDb, too_small: true }, { ...bigDb }]);

function v05Screen(over: Partial<GameModel> = {}) {
  return screenFor({ state: v05State(), actions: listing([dbOffer()]), ...over });
}

describe("the Box tab's disk and data", () => {
  // @test-link [[rule_disk_gauge_host_metric]]
  it("shows a database's CPU, MEM and DISK, DISK's range line naming the capacity", async () => {
    serve();
    const { screen } = v05Screen({
      frame: {
        type: "frame",
        segments: {},
        observables: {
          "db.disk": { last: 62, min: 61, max: 62, samples: 1, nodata_minutes: 0 },
        },
      } as unknown as GameModel["frame"],
    });
    const w = mountTab(screen, "db");
    await flushPromises();
    expect(w.findAll(".gauge-label").map((x) => x.text())).toEqual(["CPU", "MEM", "DISK"]);
    expect(w.find('[data-metric="disk"] .stat-sub').text()).toBe("Range 61 to 62% · of 50 GB");
    expect(w.find('[data-metric="disk"] .gauge-value').text()).toBe("62%");
    expect(w.find('[data-metric="disk"] .gauge').attributes("data-state")).toBeUndefined();
    expect(w.findAll('[data-part="history"] [data-part="caption"]').map((c) => c.text())).toEqual([
      "CPU utilisation",
      "Memory utilisation",
      "Disk usage",
    ]);
    // The "disk usage" term mark sits on the disk chart's caption (D504), not
    // on the DISK gauge; the CPU and MEM captions carry none.
    const captions = w.findAll('[data-part="history"] [data-part="caption"]');
    expect(
      captions.map((c) => c.findAll("button.term").map((t) => t.attributes("data-term"))),
    ).toEqual([[], [], ["disk usage"]]);
    expect(w.find('[data-metric="disk"] .gauge-label').find("button.term").exists()).toBe(false);
  });

  // @test-link [[rule_disk_gauge_host_metric]]
  // @test-link [[specification_ui_v05_store_slices]]
  it("reads DISK as no data, the capacity kept, while its box is down", async () => {
    serve();
    const s = v05State();
    s.boxes[0]!.metrics = { cpu: null, mem: null, disk: null };
    const { screen } = v05Screen({ state: s });
    const w = mountTab(screen, "db");
    await flushPromises();
    expect(w.find('[data-metric="disk"] .gauge').attributes("data-state")).toBe("nodata");
    expect(w.find('[data-metric="disk"] .gauge-value').text()).toBe("⊘ no data");
    expect(w.find('[data-metric="disk"] .stat-sub').text()).toBe("No data · of 50 GB");
  });

  it("marks a firing rule on the disk as it does cpu's", async () => {
    serve();
    const { screen } = v05Screen({
      alerts: {
        api: 1,
        tick: 60,
        limit: 32,
        alerts: [
          {
            rule: "db-disk-high",
            condition: "db.disk>90",
            observable: "db.disk",
            op: ">",
            value: 90,
            state: "firing",
            acknowledged: false,
            since: "2027-01-04T00:00:00Z",
            observed: 95,
          },
        ],
      } as unknown as GameModel["alerts"],
    });
    const w = mountTab(screen, "db");
    await flushPromises();
    expect(w.find('[data-metric="disk"] .gauge').attributes("data-state")).toBe("alert");
    expect(w.find('[data-part="rules"]').text()).toContain("Alert rules on this box: 1");
  });

  // @test-link [[rule_object_storage_kind]]
  it("shows a NAS's DISK alone, never an empty gauges panel, with its owned specs", async () => {
    serve();
    const { screen } = v05Screen({
      frame: {
        type: "frame",
        segments: {},
        observables: { "nas.disk": { last: 12, min: 12, max: 13, samples: 1, nodata_minutes: 0 } },
      } as unknown as GameModel["frame"],
    });
    const w = mountTab(screen, "nas");
    await flushPromises();
    expect(w.findAll(".gauge-label").map((x) => x.text())).toEqual(["DISK"]);
    expect(w.find('[data-metric="disk"] .stat-sub').text()).toContain("of 8 TB");
    expect(w.find(".kind-tag").text()).toBe("NAS");
    expect(w.find('[data-part="history"]').findAll("figure").length).toBe(1);
    expect(
      w.find('[data-part="history"] [data-part="caption"] button.term').attributes("data-term"),
    ).toBe("disk usage");
    expect(w.find('[data-part="size"] .panel-figure').text()).toBe("Owned, no hosting charge");
    const facts = w.findAll('[data-part="size"] dl dt').map((x) => x.text());
    expect(facts).toEqual(["Size", "Array", "Capacity"]);
    expect(w.find('[data-part="size"] dl').text()).toContain("RAID 5 · 3 disks");
    expect(w.find('[data-part="data"] .panel-figure').text()).toBe("8 TB");
    expect(w.find('[data-part="data"]').text()).toContain("No data stored yet.");
  });

  // @test-link [[rule_object_storage_kind]]
  it("says cloud object storage is not monitored, with no gauge and no history", async () => {
    serve();
    const { screen } = v05Screen();
    const w = mountTab(screen, "bucket");
    await flushPromises();
    expect(w.find(".kind-tag").text()).toBe("object storage");
    expect(w.find('[data-part="gauges"] [data-part="not-monitored"]').text()).toBe(
      "⊘ not monitored: no basic sensor reads object storage.",
    );
    expect(w.find('[data-part="not-monitored"] .term').text()).toBe("not monitored");
    expect(w.findAll(".gauge").length).toBe(0);
    expect(w.find('[data-part="history"]').exists()).toBe(false);
    // Billed per GB: the price, then the server's month-to-date estimate.
    expect(w.find('[data-part="size"] .panel-figure').text()).toBe("$0.023 per GB-month");
    expect(w.find('[data-part="so-far"]').text()).toBe("$9.48 so far this month estimate");
    expect(w.find('[data-part="so-far"] .estimate').exists()).toBe(true);
    const facts = w.findAll('[data-part="size"] dl dt').map((x) => x.text());
    expect(facts).toEqual(["Kind", "Capacity"]);
    expect(w.find('[data-part="data"] .panel-figure').text()).toBe("No limit");
    expect(w.find('[data-part="data"] .field-hint').text()).toBe(
      "Billed per GB stored, on the 1st.",
    );
  });

  // @test-link [[specification_ui_v05_store_slices]]
  it("lists the data a database holds by name, never by size", async () => {
    serve();
    const { screen } = v05Screen();
    const w = mountTab(screen, "db");
    await flushPromises();
    const data = w.find('[data-part="data"]');
    expect(data.find(".panel-head").text()).toContain("Data");
    expect(data.find(".panel-figure").text()).toBe("50 GB");
    expect(data.findAll("li").map((x) => x.text())).toEqual(["Orders · data.orders"]);
    expect(data.find(".field-hint").text()).toBe(
      "Each data grows with every write. When the disk is full, writes fail and reads go on.",
    );
    const parts = w.findAll("[data-part]").map((p) => p.attributes("data-part"));
    expect(parts.indexOf("size")).toBeLessThan(parts.indexOf("data"));
  });
});

describe("the resize offer's disk in use", () => {
  // @test-link [[rule_resize_offer_shows_disk_usage]]
  it("shows the disk in use and marks a size too small, disabled and never hidden", async () => {
    serve();
    const { screen } = v05Screen();
    const w = mountTab(screen, "db");
    await flushPromises();
    const hint = w.find('[data-part="disk-in-use"]');
    expect(hint.text()).toBe("Disk in use: 31 GB of 50 GB (62%)");
    const select = w.find("select");
    expect(select.attributes("aria-describedby")).toContain(hint.attributes("id"));
    const options = select.findAll("option");
    expect(options.map((o) => o.text())).toEqual([
      "db-1 · too small for 31 GB in use · 1 vCPU · 2 GB · 20 GB disk · $25.00/mo",
      "db-3 · 4 vCPU · 8 GB · 100 GB disk · $90.00/mo",
    ]);
    expect(options[0]!.attributes("disabled")).toBeDefined();
    expect(options[1]!.attributes("disabled")).toBeUndefined();
    // The default is the first size not marked.
    expect((select.element as HTMLSelectElement).value).toBe("db-3");
  });

  // @test-link [[rule_resize_offer_shows_disk_usage]]
  it("marks nothing and says no data when the gauge has none", async () => {
    serve();
    const { screen } = v05Screen({
      actions: listing([
        resizeOffer({ percent: null, used_gb: null, disk_gb: 50 }, [{ ...smallDb }, { ...bigDb }]),
      ]),
    });
    const w = mountTab(screen, "db");
    await flushPromises();
    expect(w.find('[data-part="disk-in-use"]').text()).toBe("Disk in use: no data");
    expect(w.findAll("option").map((o) => o.attributes("disabled"))).toEqual([
      undefined,
      undefined,
    ]);
    expect(w.findAll("option")[0]!.text()).toBe("db-1 · 1 vCPU · 2 GB · 20 GB disk · $25.00/mo");
  });

  it("disables the select and drops Review when every size is marked", async () => {
    serve();
    const { screen } = v05Screen({
      actions: listing([
        resizeOffer({ percent: 62, used_gb: 31, disk_gb: 50 }, [
          { ...smallDb, too_small: true },
          { ...bigDb, too_small: true },
        ]),
      ]),
    });
    const w = mountTab(screen, "db");
    await flushPromises();
    expect(w.find("select").attributes("disabled")).toBeDefined();
    expect(w.find('[data-kind="resize"] .btn').exists()).toBe(false);
    expect(w.find('[data-part="no-size-holds"]').text()).toBe(
      "No size offered has a disk that holds the data in use.",
    );
  });

  it("adds a disk-in-use row to the confirmation beside each size's disk", async () => {
    serve();
    const { screen } = v05Screen();
    const w = mountTab(screen, "db");
    await flushPromises();
    await w.find('[data-kind="resize"] .btn').trigger("click");
    await flushPromises();
    const rows = [...document.querySelectorAll('[data-dialog="resize"] tbody tr')].map((r) =>
      [...r.children].map((c) => c.textContent),
    );
    expect(rows.map((r) => r[0])).toEqual([
      "Size",
      "vCPU",
      "Memory",
      "Disk",
      "Disk in use",
      "Monthly price",
    ]);
    expect(rows[3]).toEqual(["Disk", "50 GB", "100 GB"]);
    expect(rows[4]).toEqual(["Disk in use", "31 GB of 50 GB", "31 GB of 100 GB"]);
  });

  // @test-link [[rule_ui_shows_refusals_in_words]]
  // @test-link [[rule_resize_offer_shows_disk_usage]]
  it("words a refused resize, the server's backstop, in words", async () => {
    serve(() =>
      json({ api: 1, code: "disk_too_small", message: "too small", path: "params.size" }, 409),
    );
    const { screen } = v05Screen();
    const w = mountTab(screen, "db");
    await flushPromises();
    await w.find('[data-kind="resize"] .btn').trigger("click");
    await flushPromises();
    document.querySelector<HTMLButtonElement>('[data-dialog="resize"] .btn-primary')!.click();
    await flushPromises();
    expect(w.find('[data-kind="resize"] .field-error').text()).toContain(
      "The data on Database does not fit on db-3's 100 GB disk.",
    );
  });
});

describe("the Costs tab's object storage row", () => {
  const costsScreen = (box: Record<string, unknown>) => {
    const s = v05State();
    s.costs.boxes = [
      { id: "db", price_per_month: "50.00" },
      { id: "bucket", price_per_month: "0.00", price_gb_month: "0.023", ...box },
      { id: "nas", price_per_month: "0.00", owned: true },
    ] as State["costs"]["boxes"];
    return screenFor({ state: s });
  };
  const row = (w: ReturnType<typeof mount>) =>
    w.findAll('table[data-table="hosting"] tbody tr').find((r) => r.text().startsWith("Backups"))!;

  // @test-link [[rule_player_view_costs_block]]
  it("shows the month-to-date estimate with its mark before the 1st", async () => {
    serve();
    const { screen } = costsScreen({ month_to_date: "9.48", estimate: true });
    const w = mount(CostsTab, {
      props: { request: { tab: "costs" } },
      global: { provide: { [gameScreenKey as symbol]: screen } },
    });
    await flushPromises();
    const cells = row(w).findAll("td");
    expect(cells[1]!.text()).toBe("per GB-month · $0.023");
    expect(cells[2]!.text()).toBe("$9.48 so far estimate");
    expect(cells[2]!.findAll(".estimate").length).toBe(1);
  });

  it("says it is billed per GB stored while the block gives no estimate", async () => {
    serve();
    const { screen } = costsScreen({});
    const w = mount(CostsTab, {
      props: { request: { tab: "costs" } },
      global: { provide: { [gameScreenKey as symbol]: screen } },
    });
    await flushPromises();
    expect(row(w).findAll("td")[2]!.text()).toBe("Billed per GB stored");
    expect(row(w).find(".estimate").exists()).toBe(false);
  });
});

// A restore, a test or a partial restore writing into the box (screens/box-details,
// Restore Progress): the line's words from the restore's phase, progress,
// `test` and expected end as the latest state read or frame gives them; a
// paused restore says what it waits for and no end; the restore button is
// the backups part's, never an action of the list.
describe("the Box tab's restore progress line", () => {
  const restoreScreen = (
    over: Partial<NonNullable<State["durability"]>["restores"][number]>,
    test = false,
    noEnd = false,
  ) => {
    const s = v05State();
    const restore: NonNullable<State["durability"]>["restores"][number] = {
      box: "db",
      what: "data.orders",
      mode: "full",
      phase: "copy",
      test,
      progress: 0.45,
      paused: false,
      policy: "orders-nightly",
      from: "bucket",
      at: "2027-01-04T02:00:00Z",
      expected_end: "2027-01-04T14:20:00Z",
      ...over,
    };
    if (noEnd) delete restore.expected_end;
    s.durability = {
      policies: [],
      copies: [],
      restores: [restore],
      restore_outcomes: [],
      disks: [],
      egress: { used_gb: 0, free_gb: 100, per_gb: "0.09", charged: false },
    };
    return screenFor({
      state: s,
      actions: listing([
        dbOffer(),
        {
          kind: "restore",
          target: "db",
          target_kind: "box",
          label: "Restore Database",
          params: {},
          restore: { whats: [], reinstall: false },
        },
      ]),
    });
  };
  const line = (w: ReturnType<typeof mountTab>) =>
    w.find('[data-part="restore-progress"] [data-part="progress-text"]').text();

  it("words the phase, the progress and the end the server gave, and names the copy", async () => {
    serve();
    const w = mountTab(restoreScreen({}).screen, "db");
    await flushPromises();
    expect(line(w)).toBe(
      "Restoring Orders from the copy of 02:00:00 UTC · copying · 45% · expected end ≈ 14:20:00 UTC",
    );
    expect(
      w.find('[data-part="restore-progress"] [role="progressbar"]').attributes("aria-valuenow"),
    ).toBe("45");
    expect(w.find('[data-action][data-kind="restore"]').exists()).toBe(false);
  });

  it("stops after the percentage when the read gives no end, and names a point in time", async () => {
    serve();
    const none = mountTab(restoreScreen({ phase: "fetch" }, false, true).screen, "db");
    await flushPromises();
    expect(line(none)).toBe(
      "Restoring Orders from the copy of 02:00:00 UTC · the courier is bringing the disk back · 45%",
    );
    document.body.innerHTML = "";
    const pit = mountTab(restoreScreen({ mode: "point_in_time", phase: "log" }).screen, "db");
    await flushPromises();
    expect(line(pit)).toBe(
      "Restoring Orders to 02:00:00 UTC · replaying the log · 45% · expected end ≈ 14:20:00 UTC",
    );
  });

  it("says a paused restore waits for its copy's destination or a line, and gives no end", async () => {
    serve();
    const w = mountTab(restoreScreen({ paused: true }).screen, "db");
    await flushPromises();
    expect(line(w)).toBe("Restore paused: waiting for Backups or a line · copying · 45%");
    expect(w.find('[data-part="restore-progress"] .progress').attributes("data-paused")).toBe(
      "true",
    );
  });

  it("words a partial restore and a test", async () => {
    serve();
    const partial = mountTab(restoreScreen({ mode: "partial" }).screen, "db");
    await flushPromises();
    expect(line(partial)).toBe(
      "Partial restore of Orders from the copy of 02:00:00 UTC · copying · 45% · expected end ≈ 14:20:00 UTC",
    );
    document.body.innerHTML = "";
    const test = mountTab(restoreScreen({}, true).screen, "db");
    await flushPromises();
    expect(line(test)).toBe(
      "Testing a copy of Orders from Database · copying · 45% · expected end ≈ 14:20:00 UTC",
    );
  });
});

// ux D531-D535: the encrypted line, and the actions' words by state.
describe("an encrypted box on the Box tab", () => {
  const encrypted = (listed: ActionEntry[] = []) => {
    const s = v05State();
    s.boxes.find((x) => x.id === "db")!.encrypted = true;
    return screenFor({ state: s, actions: listing(listed) });
  };

  it("says it is encrypted, names ransomware, and describes the panel by that line", async () => {
    serve();
    const w = mountTab(encrypted().screen, "db");
    await flushPromises();
    const line = w.get('[data-part="encrypted-line"]');
    expect(line.get(".chip").text()).toBe("◆ ENCRYPTED");
    expect(line.get("p").text()).toBe(
      "Ransomware encrypted this box. A restart does not undo it: restore its image or reinstall it.",
    );
    expect(line.find('[data-term="ransomware"]').exists()).toBe(true);
    expect(w.get("section").attributes("aria-describedby")).toBe(line.attributes("id"));
  });

  it("has no encrypted line on a box that is not", async () => {
    serve();
    const w = mountTab(screenFor({ state: v05State() }).screen, "db");
    await flushPromises();
    expect(w.find('[data-part="encrypted-line"]').exists()).toBe(false);
    expect(w.get("section").attributes("aria-describedby")).toBeUndefined();
  });

  it("says restart cannot undo it where no action is offered", async () => {
    serve();
    const w = mountTab(encrypted().screen, "db");
    await flushPromises();
    expect(w.get('[data-part="actions-none"]').text()).toBe(
      "Restart cannot undo the encryption. Bring the box back with Restore… under Backups.",
    );
  });

  it("says actions return when the restore ends while a restore writes into the box", async () => {
    serve();
    const { screen, model } = encrypted();
    model.state!.durability = {
      policies: [],
      copies: [],
      restores: [
        {
          box: "db",
          what: "data.orders",
          mode: "full",
          phase: "copy",
          test: false,
          progress: 0.1,
          paused: false,
        },
      ],
      restore_outcomes: [],
      disks: [],
      egress: { used_gb: 0, free_gb: 100, per_gb: "0.09", charged: false },
    };
    const w = mountTab(screen, "db");
    await flushPromises();
    expect(w.get('[data-part="actions-none"]').text()).toBe(
      "Actions return when the restore ends.",
    );
  });
});
