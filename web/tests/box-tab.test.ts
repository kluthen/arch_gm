// The Box tab (screens/box-details; flows/act-on-a-box): exactly the
// listing's actions for the selected box, the locked entry only when the
// listing says so, restart sent in one click, the resize confirmation
// showing both sizes before anything is sent, a refusal shown in words and
// never resent (and focus following its words when the listing drops and
// returns its control), the controls absent while watching; unlocked
// actions and sizes appearing in place, and the locked entry following
// the re-read listing; and the store's part of an action's progress.
// @test-link [[rule_ui_offers_exactly_the_listing]]
// @test-link [[rule_availability_widened_by_offers]]
// @test-link [[rule_resize_price_shown_first]]
// @test-link [[rule_ui_shows_refusals_in_words]]
// @test-link [[rule_ui_holds_no_rule]]
// @test-link [[specification_game_screen_modes]]
import { flushPromises, mount } from "@vue/test-utils";
import { computed, defineComponent, h, ref } from "vue";
import { afterEach, describe, expect, it, vi } from "vitest";
import { actionsFor, controlOf, progressWords, sizeWords, type ActionEntry } from "../src/actions";
import { ApiError } from "../src/api/client";
import type { Actions, State } from "../src/api/types.gen";
import BoxTab from "../src/components/rail/BoxTab.vue";
import {
  tryAgainWait,
  gameMode,
  gameScreenKey,
  type GameScreen,
  type TabRequest,
} from "../src/gameScreen";
import { SpeedTracker } from "../src/speed";
import { GameStore, type GameModel } from "../src/stores/game";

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
