// The Box tab's backups part (screens/box-details, Backups): on a game with
// backups, the tiers of the data here, the policies whose source is here
// with a summary composed from their settings, what the backup tool
// reported of their runs, the run in progress with the server's share, the
// next run or a continuous policy's window, the copies with the outcome of
// their last test and never a usability, and New policy… and Edit… only
// where the listing offers set_policy; nothing at all in a game without
// backups.
import { mount, type VueWrapper } from "@vue/test-utils";
import { computed, defineComponent, h, nextTick, ref } from "vue";
import { afterEach, describe, expect, it, vi } from "vitest";
import type { State } from "../src/api/types.gen";
import BackupsPart from "../src/components/rail/BackupsPart.vue";
import { duration, summary, dataSize, settingWords, everyWords } from "../src/durability/words";
import { gameMode, gameScreenKey, tryAgainWait, type GameScreen } from "../src/gameScreen";
import { SpeedTracker } from "../src/speed";
import { GameStore } from "../src/stores/game";
import { uiBackupsActions, uiBackupsState } from "./ui-backups";

function screenFor(change: (s: State) => void = () => {}, withListing = true, lease = "L") {
  const store = new GameStore("ui-backups-1", { lease: () => null });
  const state = structuredClone(uiBackupsState);
  change(state);
  Object.assign(store.model, {
    state,
    status: "running",
    connection: "connected",
    lease,
    actions: withListing
      ? structuredClone(uiBackupsActions)
      : { ...structuredClone(uiBackupsActions), actions: [] },
    alerts: { api: 1, tick: 0, limit: 32, alerts: [] },
  });
  const rereads: string[] = [];
  store.reread = (part) => void rereads.push(part);
  const model = store.model;
  const screen: GameScreen = {
    store,
    model,
    mode: computed(() => gameMode(model)),
    wait: computed(() => tryAgainWait(model)),
    stale: ref(false),
    speed: new SpeedTracker({ model, listen: () => () => {} }),
    drawer: ref(null),
    showTab: () => {},
    toggleDrawer: () => {},
    suppliers: ref({ at: "top" as const }),
    openSuppliers: () => {},
    leave: vi.fn(async () => {}),
  };
  return { screen, model, store, rereads };
}

function mountPart(screen: GameScreen, box: string, controls = true) {
  const Host = defineComponent({
    render: () => h(BackupsPart, { box, controls, reconnecting: false }),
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

const rows = (w: VueWrapper) => w.findAll(".policy-row").map((r) => r.attributes("data-policy"));
const line = (w: VueWrapper, policy: string, name: string) =>
  w.find(`[data-policy="${policy}"] [data-line="${name}"]`);

describe("the backups part's words", () => {
  // @test-link [[rule_ui_holds_no_rule]]
  it("words a duration as the server measured it, a data size as it sent it", () => {
    expect(duration(86400)).toBe("1 d");
    expect(duration(3900)).toBe("1 h 5 min");
    expect(duration(14400)).toBe("4 h");
    expect(duration(266_400)).toBe("3 d 2 h");
    expect(duration(30)).toBe("under 1 min");
    expect(dataSize(1.2)).toBe("1.2 GB");
    expect(dataSize(1450)).toBe("1,450 GB");
  });

  it("words a setting in the editor's words", () => {
    expect(settingWords("7d")).toBe("7 days");
    expect(settingWords("1d")).toBe("1 day");
    expect(settingWords("6h")).toBe("6 h");
    expect(everyWords("1d")).toBe("every day");
    expect(everyWords("1h")).toBe("every hour");
    expect(everyWords("6h")).toBe("every 6 h");
    expect(everyWords("7d")).toBe("every 7 days");
  });
});

describe("the backups part", () => {
  // @test-link [[rule_backup_policy]]
  it("shows a box's own policies, in the state's order, and the policies of no other box", () => {
    const { screen } = screenFor();
    expect(rows(mountPart(screen, "db"))).toEqual(["ledger-full", "ledger-incr", "ledger-pitr"]);
    document.body.innerHTML = "";
    expect(rows(mountPart(screen, "app"))).toEqual(["app-img"]);
  });

  // @test-link [[rule_backup_policy]]
  it("composes each summary from the policy's settings", () => {
    const { screen, model } = screenFor();
    const w = mountPart(screen, "db");
    const text = (id: string) => w.find(`[data-policy="${id}"] .policy-summary`).text();
    expect(text("ledger-incr")).toBe(
      "Incremental, every day at 01:00 UTC, a full copy every 7 days → Database itself (a local copy), then Backups · kept 14 days",
    );
    expect(text("ledger-full")).toBe(
      "Full, every day at 01:00 UTC → Backups, then Office NAS · kept 14 days · tested every 7 days into Spare database",
    );
    expect(text("ledger-pitr")).toBe(
      "Continuous, log segments shipped every minute → Backups · kept 7 days",
    );
    const incr = model.state!.durability!.policies.find((p) => p.id === "ledger-incr")!;
    expect(summary(model.state!, incr)).toBe(text("ledger-incr"));
    document.body.innerHTML = "";
    expect(mountPart(screen, "app").find('[data-policy="app-img"] .policy-summary').text()).toBe(
      "Full, every day at 01:00 UTC → the removable disks of App server · kept 14 days · carried to The vault",
    );
  });

  // @test-link [[rule_on_screen_definitions_from_lexicon]]
  it("shows the tier lines of the data here, with the tier's definition once", () => {
    const { screen } = screenFor();
    const w = mountPart(screen, "db");
    expect(w.findAll(".tier-line > span").map((s) => s.text())).toEqual([
      "The ledger",
      "RPO target 4 h · RTO target 2 h",
    ]);
    expect(w.findAll('[data-part="tier-hint"]').length).toBe(1);
    document.body.innerHTML = "";
    expect(mountPart(screen, "app").find(".tier-line").exists()).toBe(false);
  });

  it("says no run yet, the next run, and a continuous policy's window in place of both", () => {
    const { screen } = screenFor();
    const w = mountPart(screen, "db");
    expect(line(w, "ledger-full", "last-run").text()).toBe("No run yet.");
    expect(line(w, "ledger-full", "next-run").text()).toBe("Next run 01:00:00 UTC");
    expect(line(w, "ledger-pitr", "last-run").exists()).toBe(false);
    expect(line(w, "ledger-pitr", "next-run").exists()).toBe(false);
    expect(line(w, "ledger-pitr", "window").text()).toBe(
      "Restorable window: from Sun 01-03 01:00:00 UTC to 00:00:00 UTC",
    );
  });

  // @test-link [[rule_ui_holds_no_rule]]
  it("says a continuous policy's window has not started when the state sends none", () => {
    const { screen } = screenFor((s) => {
      delete s.durability!.policies.find((p) => p.id === "ledger-pitr")!.window;
    });
    expect(line(mountPart(screen, "db"), "ledger-pitr", "window").text()).toBe(
      "Restorable window: none yet: it starts with a full copy of The ledger.",
    );
  });

  // @test-link [[specification_v05_durability_view]]
  // @test-link [[rule_ui_holds_no_rule]]
  it("shows a window as sent, a failed run in words, and a run in progress with the server's share", () => {
    const { screen } = screenFor((s) => {
      const d = s.durability!;
      d.policies.find((p) => p.id === "ledger-pitr")!.window = {
        from: "2027-01-04T00:00:00Z",
        to: "2027-01-04T00:41:00Z",
      };
      const full = d.policies.find((p) => p.id === "ledger-full")!;
      full.reports = [
        {
          start: "2027-01-03T01:00:00Z",
          end: "2027-01-03T01:02:00Z",
          gb: 10,
          outcome: "failed",
          reason: "target_full",
          target: "backups",
        },
      ];
      const incr = d.policies.find((p) => p.id === "ledger-incr")!;
      incr.running = { target: "backups", started: "2027-01-04T00:00:00Z", progress: 0.4 };
    });
    const w = mountPart(screen, "db");
    expect(line(w, "ledger-pitr", "window").text()).toBe(
      "Restorable window: from 00:00:00 UTC to 00:41:00 UTC",
    );
    const failed = line(w, "ledger-full", "last-run");
    expect(failed.attributes("data-result")).toBe("failed");
    expect(failed.text()).toBe(
      "◆ Last run Sun 01-03 01:00:00 UTC · reported failed: Backups is full",
    );
    expect(line(w, "ledger-incr", "running").text()).toBe(
      "Running since 00:00:00 UTC · copying to Backups",
    );
    const bar = w.find('[data-policy="ledger-incr"] [role="progressbar"]');
    expect(bar.attributes("aria-valuetext")).toBe("ledger-incr running, 40%");
    expect(bar.find(".progress-fill").attributes("style")).toContain("width: 40%");
  });

  it("words a skipped and a stopped run without the failure glyph", () => {
    const { screen } = screenFor((s) => {
      const full = s.durability!.policies.find((p) => p.id === "ledger-full")!;
      full.reports = [
        { start: "2027-01-04T01:00:00Z", end: "2027-01-04T01:00:00Z", gb: 0, outcome: "skipped" },
      ];
      const incr = s.durability!.policies.find((p) => p.id === "ledger-incr")!;
      incr.reports = [
        { start: "2027-01-04T01:00:00Z", end: "2027-01-04T01:00:30Z", gb: 0, outcome: "stopped" },
      ];
    });
    const w = mountPart(screen, "db");
    expect(line(w, "ledger-full", "last-run").text()).toBe(
      "Last run 01:00:00 UTC · reported skipped: the previous run still ran",
    );
    expect(line(w, "ledger-incr", "last-run").text()).toBe(
      "Last run 01:00:00 UTC · reported stopped: the policy was changed",
    );
    expect(w.find(".glyph").exists()).toBe(false);
  });

  // @test-link [[specification_v05_durability_view]]
  it("lists a policy's copies with the outcome of their last test, never a usability", async () => {
    const { screen } = screenFor();
    const w = mountPart(screen, "db");
    const row = '[data-policy="ledger-full"]';
    expect(w.find(`${row} [data-part="copies-toggle"]`).attributes("aria-expanded")).toBe("false");
    await w.find(`${row} [data-part="copies-toggle"]`).trigger("click");
    expect(w.find(`${row} [data-part="copies-toggle"]`).attributes("aria-expanded")).toBe("true");
    const copies = w
      .findAll(`${row} [data-table="copies"] tbody tr`)
      .map((r) => r.findAll("th, td").map((c) => c.text().replace(/\s+/g, " ")));
    expect(copies).toEqual([
      ["Sun 01-03 01:00:00 UTC full", "10 GB", "Office NAS", "○ UNTESTED", "not locked"],
      ["Sun 01-03 01:00:00 UTC full", "10 GB", "Backups", "○ UNTESTED", "not locked"],
    ]);
    expect(w.text()).not.toMatch(/usable|unusable|corrupt|OK/);
  });

  // @test-link [[specification_ui_v05_durability_slices]]
  // @test-link [[rule_ui_offers_exactly_the_listing]]
  // @test-link [[rule_unavailable_actions_absent]]
  it("offers New policy… and Edit… exactly when the listing offers set_policy", async () => {
    const { screen } = screenFor();
    const w = mountPart(screen, "db");
    expect(w.find('[data-part="new-policy"]').text()).toBe("New policy…");
    expect(w.findAll('[data-part="edit-policy"]').map((b) => b.attributes("aria-label"))).toEqual([
      "Edit policy ledger-full",
      "Edit policy ledger-incr",
      "Edit policy ledger-pitr",
    ]);
    document.body.innerHTML = "";
    const none = mountPart(screenFor(() => {}, false).screen, "db");
    expect(none.find('[data-part="new-policy"]').exists()).toBe(false);
    expect(none.find('[data-part="edit-policy"]').exists()).toBe(false);
    document.body.innerHTML = "";
    // Watching: no editor.
    const watching = mountPart(screen, "db", false);
    expect(watching.find('[data-part="new-policy"]').exists()).toBe(false);
    expect(watching.find('[data-part="edit-policy"]').exists()).toBe(false);
  });

  it("says no policy protects a box with none, and where one is set", () => {
    const { screen } = screenFor();
    const w = mountPart(screen, "backups");
    expect(w.find('[data-part="no-policy"]').text()).toBe(
      "No backup policy protects this box. New policy… sets one.",
    );
    document.body.innerHTML = "";
    const plain = mountPart(screenFor(() => {}, false).screen, "backups");
    expect(plain.find('[data-part="no-policy"]').text()).toBe(
      "No backup policy protects this box.",
    );
  });

  // @test-link [[rule_backup_policy]]
  it("keeps a deleted policy's copies in a row of its own, with no buttons", () => {
    const { screen } = screenFor((s) => {
      s.durability!.policies = s.durability!.policies.filter((p) => p.id !== "ledger-full");
    });
    const w = mountPart(screen, "db");
    const gone = w.find('[data-policy="ledger-full"]');
    expect(gone.attributes("data-deleted")).toBe("true");
    expect(gone.text()).toContain("deleted");
    expect(gone.text()).toContain("Runs stopped · its copies are kept until they expire");
    expect(gone.find(".btn").exists()).toBe(false);
    expect(rows(w)).toEqual(["ledger-incr", "ledger-pitr", "ledger-full"]);
    // No live policy of this box has its source here: still a policy on it.
    expect(w.find('[data-part="no-policy"]').exists()).toBe(false);
  });

  it("shows nothing in a game without backups", () => {
    const { screen } = screenFor((s) => {
      delete s.durability;
    });
    const w = mountPart(screen, "db");
    expect(w.find('[data-part="box-backups"]').exists()).toBe(false);
    expect(w.html()).toBe("<!--v-if-->");
  });

  it("opens the editor from New policy… and from Edit…", async () => {
    const { screen } = screenFor();
    vi.stubGlobal(
      "fetch",
      vi.fn(async () => new Response("{}", { status: 500 })),
    );
    HTMLDialogElement.prototype.showModal = function () {
      this.setAttribute("open", "");
    };
    const w = mountPart(screen, "db");
    await w.find('[data-part="new-policy"]').trigger("click");
    expect(w.find("dialog").attributes("data-dialog")).toBe("backup-policy");
    expect(w.find(".dialog-head").text()).toBe("New backup policy for Database");
    await w.find('[data-part="cancel"]').trigger("click");
    expect(w.find("dialog").exists()).toBe(false);
    await w.find('[data-policy="ledger-incr"] [data-part="edit-policy"]').trigger("click");
    expect(w.find(".dialog-head").text()).toBe("Edit policy ledger-incr");
  });
});

// The rows' marks and New policy…'s limit come from the state and the offer
// (chunk 24): the shipping chip, the broken mark, Limit reached.
describe("the rows' marks and the policy limit", () => {
  const pitr = (state: State) => state.durability!.policies.find((x) => x.id === "ledger-pitr")!;

  // @test-link [[specification_ui_v05_durability_slices]]
  it("shows the continuous row's chip from the state's shipping, stopped to caught up", async () => {
    const { screen, model } = screenFor((s) => void (pitr(s).shipping = "shipping"));
    const w = mountPart(screen, "db");
    const chip = () => w.find('[data-policy="ledger-pitr"] [data-part="shipping-chip"]');
    expect(chip().text()).toBe("● SHIPPING");
    expect(chip().classes()).toContain("chip-ok");
    expect(line(w, "ledger-pitr", "shipping-stopped").exists()).toBe(false);
    pitr(model.state!).shipping = "stopped";
    await nextTick();
    expect(chip().text()).toBe("△ STOPPED");
    expect(chip().classes()).toContain("chip-warn");
    expect(line(w, "ledger-pitr", "shipping-stopped").text()).toBe(
      "Shipping stopped: log segments wait on Database's disk.",
    );
    pitr(model.state!).shipping = "shipping";
    await nextTick();
    expect(chip().text()).toBe("● SHIPPING");
    expect(line(w, "ledger-pitr", "shipping-stopped").exists()).toBe(false);
  });

  // @test-link [[specification_v05_durability_view]]
  it("marks every policy the state marks broken, and none else", async () => {
    const { screen, model } = screenFor((s) => {
      for (const x of s.durability!.policies)
        if (x.settings.what === "data.ledger") x.broken = true;
    });
    const w = mountPart(screen, "db");
    const marked = () =>
      w.findAll('.policy-row[data-broken="true"]').map((r) => r.attributes("data-policy"));
    expect(marked()).toEqual(["ledger-full", "ledger-incr", "ledger-pitr"]);
    const note = w.find('[data-policy="ledger-full"] .policy-broken');
    expect(note.text()).toBe(
      "◆ A copy of The ledger was found unusable: save this policy again to fix its runs",
    );
    expect(
      w
        .find('[data-policy="ledger-full"] [data-part="edit-policy"]')
        .attributes("aria-describedby"),
    ).toBe(note.attributes("id"));
    for (const x of model.state!.durability!.policies) delete x.broken;
    await nextTick();
    expect(marked()).toEqual([]);
    expect(w.find(".policy-broken").exists()).toBe(false);
  });

  // @test-link [[specification_ui_v05_durability_slices]]
  // @test-link [[rule_ui_offers_exactly_the_listing]]
  it("makes New policy… inert with its reason at the cap, Edit… staying", async () => {
    const { screen, model } = screenFor();
    const w = mountPart(screen, "db");
    const button = () => w.find('[data-part="new-policy"]');
    expect(button().attributes("aria-disabled")).toBeUndefined();
    expect(w.find('[data-part="limit-reached"]').exists()).toBe(false);
    const entry = model.actions!.actions.find((a) => a.kind === "set_policy")!;
    entry.policy!.limit_reached = true;
    entry.policy!.max_policies = 4;
    await nextTick();
    const hint = w.find('[data-part="limit-reached"]');
    expect(hint.text()).toBe(
      "This game holds 4 policies, the most it can. Delete one to set another.",
    );
    expect(button().attributes("aria-disabled")).toBe("true");
    expect(button().attributes("aria-describedby")).toBe(hint.attributes("id"));
    await button().trigger("click");
    expect(w.find("dialog").exists()).toBe(false);
    expect(w.find('[data-policy="ledger-incr"] [data-part="edit-policy"]').exists()).toBe(true);
  });
});
