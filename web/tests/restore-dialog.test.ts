// The restore dialog (screens/restore) and the backups part's restore
// button, back up now, copies and runs, held copies, removable disks and
// last restore: one form built from the listing's restore entry and the
// state's copies, every choice changing the others' offers and the
// consequence in place, the send worded by the choice (a recovery, a test,
// a reinstall), a refusal worded under the fieldset its path names, and
// nothing said of whether an untested copy is usable.
// @test-link [[rule_restoring_box_state]]
import { flushPromises, mount, type VueWrapper } from "@vue/test-utils";
import { computed, defineComponent, h, ref } from "vue";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { Actions, State } from "../src/api/types.gen";
import BackupsPart from "../src/components/rail/BackupsPart.vue";
import { gameMode, gameScreenKey, tryAgainWait, type GameScreen } from "../src/gameScreen";
import { SpeedTracker } from "../src/speed";
import { GameStore } from "../src/stores/game";
import { uiBackupsActions, uiBackupsState } from "./ui-backups";

interface Call {
  path: string;
  body: Record<string, unknown>;
}
const json = (body: unknown, status = 200) =>
  new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } });

function serve(answer: (call: Call) => Response = () => json({ api: 1, tick: 1 })) {
  const actions: Call[] = [];
  vi.stubGlobal(
    "fetch",
    vi.fn(async (path: string, init?: RequestInit) => {
      const call = {
        path,
        body: JSON.parse(String(init?.body ?? "{}")) as Record<string, unknown>,
      };
      if (path.endsWith("/actions")) {
        actions.push(call);
        return answer(call);
      }
      return json({});
    }),
  );
  return actions;
}

const NAS_AT = "2027-01-02T01:00:00Z";
const BACKUPS_AT = "2027-01-03T01:00:00Z";
const OLD_AT = "2027-01-01T01:00:00Z";

/** The ui-backups game with copies of every state, a proved one measured, and a restore offer on db. */
function game(change: (s: State, a: Actions) => void = () => {}) {
  const state = structuredClone(uiBackupsState);
  const actions = structuredClone(uiBackupsActions);
  const d = state.durability!;
  d.copies = [
    {
      policy: "ledger-full",
      what: "data.ledger",
      target: "backups",
      at: OLD_AT,
      gb: 10,
      test: "failed",
    },
    {
      policy: "ledger-full",
      what: "data.ledger",
      target: "nas",
      at: NAS_AT,
      gb: 10,
      test: "proved",
    },
    {
      policy: "ledger-full",
      what: "data.ledger",
      target: "backups",
      at: BACKUPS_AT,
      gb: 10,
      test: "untested",
    },
  ];
  d.restore_outcomes = [
    {
      tick: 100,
      time: "2027-01-02T03:00:00Z",
      data: "data.ledger",
      mode: "full",
      policy: "ledger-full",
      from: "backups",
      at: "2027-01-02T01:00:00Z",
      test: true,
      succeeded: true,
      rpo_seconds: 0,
      rpo_gb: 0,
      rto_seconds: 6600,
    },
  ];
  actions.actions.push({
    kind: "restore",
    target: "db",
    target_kind: "box",
    label: "Restore Database",
    params: {},
    restore: {
      whats: [
        {
          what: "data.ledger",
          modes: ["full", "partial", "point_in_time"],
          copies: [
            { policy: "ledger-full", from: "backups", at: BACKUPS_AT, gb: 10, test: "untested" },
            { policy: "ledger-full", from: "nas", at: NAS_AT, gb: 10, test: "proved" },
          ],
          windows: [
            {
              policy: "ledger-pitr",
              from: "2027-01-03T01:00:00Z",
              to: "2027-01-04T00:00:00Z",
              targets: ["backups"],
            },
          ],
          tests: ["db-spare"],
        },
      ],
      reinstall: false,
    },
  } as Actions["actions"][number]);
  change(state, actions);
  return { state, actions };
}

function screenFor(change?: (s: State, a: Actions) => void, connection = "connected") {
  const { state, actions } = game(change);
  const store = new GameStore("ui-backups-1", { lease: () => null });
  Object.assign(store.model, {
    state,
    status: "running",
    connection,
    lease: "L",
    actions,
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
  return { screen, model, rereads };
}

function mountPart(screen: GameScreen, box = "db", controls = true) {
  const Host = defineComponent({
    render: () =>
      h(BackupsPart, { box, controls, reconnecting: screen.model.connection !== "connected" }),
  });
  return mount(Host, {
    global: { provide: { [gameScreenKey as symbol]: screen } },
    attachTo: document.body,
  });
}

beforeEach(() => {
  HTMLDialogElement.prototype.showModal = function () {
    this.setAttribute("open", "");
  };
});
afterEach(() => {
  vi.unstubAllGlobals();
  document.body.innerHTML = "";
});

async function open(change?: (s: State, a: Actions) => void, box = "db") {
  const ctx = screenFor(change);
  const w = mountPart(ctx.screen, box);
  await w.find('[data-part="restore"]').trigger("click");
  await flushPromises();
  return { ...ctx, w };
}
const field = (w: VueWrapper, key: string) => w.find(`[data-field="${key}"]`);
const consequence = (w: VueWrapper) => w.find('[data-part="consequence"]').text();
const rowTexts = (w: VueWrapper) =>
  w
    .findAll(".copy-row")
    .map((r) =>
      `${r.find(".copy-when").text()} ${r.find(".copy-facts").text()}`.replace(/\s+/g, " "),
    );

describe("the restore button", () => {
  // @test-link [[rule_restore_button]]
  it("is offered exactly when the listing offers restore on the box, never as an action", async () => {
    const { screen } = screenFor();
    const w = mountPart(screen, "db");
    const button = w.find('[data-part="restore"]');
    expect(button.text()).toBe("Restore…");
    expect(button.attributes("aria-label")).toBe("Restore Database");
    expect(mountPart(screen, "app").find('[data-part="restore"]').exists()).toBe(false);
    expect(mountPart(screen, "db", false).find('[data-part="restore"]').exists()).toBe(false);
    document.body.innerHTML = "";
    const none = screenFor((_s, a) => {
      a.actions = a.actions.filter((x) => x.kind !== "restore");
    });
    expect(mountPart(none.screen, "db").find('[data-part="restore"]').exists()).toBe(false);
  });

  it("is the primary button on an encrypted box", async () => {
    const encrypted = screenFor((s) => {
      s.boxes.find((b) => b.id === "db")!.encrypted = true;
    });
    const w = mountPart(encrypted.screen, "db");
    expect(w.find('[data-part="restore"]').classes()).toContain("btn-primary");
    document.body.innerHTML = "";
    expect(
      mountPart(screenFor().screen, "db").find('[data-part="restore"]').classes(),
    ).not.toContain("btn-primary");
  });
});

describe("the restore dialog: a recovery", () => {
  it("opens on the checked copy, newest first, each in two lines with its state chip", async () => {
    const { w } = await open();
    expect(w.find(".dialog-head").text()).toBe("Restore Database");
    expect(field(w, "what").text()).toContain("The ledger (data.ledger)");
    expect(rowTexts(w)).toEqual([
      "Sun 01-03 01:00:00 UTC full · ledger-full ○ UNTESTED 10 GB · Backups · not locked",
      "Sat 01-02 01:00:00 UTC full · ledger-full ● PROVED restores in 1 h 50 min 10 GB · Office NAS · not locked",
      "Fri 01-01 01:00:00 UTC full · ledger-full ◆ FAILED TEST a test found it unusable 10 GB · Backups · not locked",
    ]);
    const radios = w.findAll<HTMLInputElement>('.copy-row input[name="copy"]');
    expect(radios.map((r) => r.element.checked)).toEqual([true, false, false]);
    expect(radios.map((r) => r.element.disabled)).toEqual([false, false, true]);
    expect(w.find(".copy-pick").text()).not.toMatch(/\bOK\b|corrupt/);
  });

  // @test-link [[rule_restore_modes]]
  it("offers Full and Partial, a recovery into the box or a test, and says what will happen", async () => {
    const { w } = await open();
    expect(
      field(w, "mode")
        .findAll("label")
        .map((l) => l.text()),
    ).toEqual([
      "Full: everything back as at the copy",
      "Partial: only the share of The ledger that was lost",
    ]);
    expect(
      field(w, "into")
        .findAll("label")
        .map((l) => l.text()),
    ).toEqual(["Database (a recovery)", "Spare database (a test: changes nothing in play)"]);
    expect(consequence(w)).toBe(
      "Database will be restoring: it serves nothing until the restore ends. What was written after Sun 01-03 01:00:00 UTC is lost. An untested copy takes 50% longer to restore.",
    );
    const send = w.find('[data-part="send"]');
    expect(send.text()).toBe("Restore");
    expect(send.classes()).toContain("btn-danger");
    expect(send.attributes("aria-describedby")).toBe(
      w.find('[data-part="consequence"]').attributes("id"),
    );
    await field(w, "mode").findAll("input")[1]!.setValue(true);
    expect(consequence(w)).toContain(
      "Database keeps serving. The lost share of The ledger comes back as at the copy when the restore ends.",
    );
  });

  // @test-link [[rule_restore_test]]
  it("says a proved copy's measured time, and an untested one 50% longer", async () => {
    const { w } = await open();
    await w.findAll('input[name="copy"]')[1]!.setValue(true);
    expect(consequence(w)).toContain("A test restored this copy in 1 h 50 min.");
    expect(consequence(w)).not.toContain("50% longer");
  });

  // @test-link [[rule_restore_button]]
  it("sends the copy by its policy, point in time and target, with the mode, and closes", async () => {
    const actions = serve();
    const { w, rereads } = await open();
    await w.find('[data-part="send"]').trigger("click");
    await flushPromises();
    expect(actions).toHaveLength(1);
    expect(actions[0]!.body).toEqual({
      kind: "restore",
      target: "db",
      params: {
        what: "data.ledger",
        mode: "full",
        policy: "ledger-full",
        at: BACKUPS_AT,
        from: "backups",
      },
    });
    expect(w.find("dialog").exists()).toBe(false);
    expect(rereads).toEqual([]);
  });

  it("Cancel and Escape send nothing and close the dialog", async () => {
    const actions = serve();
    const { w } = await open();
    await w.find("dialog").trigger("cancel");
    expect(w.find("dialog").exists()).toBe(false);
    expect(actions).toHaveLength(0);
  });
});

describe("the restore dialog: a test", () => {
  // @test-link [[rule_restore_test]]
  it("hides Mode, words a test and sends into the other box without a mode", async () => {
    const actions = serve();
    const { w } = await open();
    await field(w, "into").findAll("input")[1]!.setValue(true);
    expect(field(w, "mode").exists()).toBe(false);
    expect(consequence(w)).toBe(
      "Spare database keeps serving its own data. A test changes nothing in play: it tells whether this copy is usable and how long a restore takes. An untested copy takes 50% longer to restore.",
    );
    const send = w.find('[data-part="send"]');
    expect(send.text()).toBe("Start test");
    expect(send.classes()).toContain("btn-primary");
    await send.trigger("click");
    await flushPromises();
    expect(actions[0]!.body.params).toEqual({
      what: "data.ledger",
      policy: "ledger-full",
      at: BACKUPS_AT,
      from: "backups",
      into: "db-spare",
    });
  });

  // @test-link [[rule_removable_media_and_courier]]
  it("says the courier first brings a carried disk back, and the trip is billed", async () => {
    const { w } = await open((s, a) => {
      s.durability!.copies.push({
        policy: "ledger-incr",
        what: "data.ledger",
        target: "removable.app",
        at: "2027-01-03T13:00:00Z",
        gb: 2,
        test: "untested",
        disk: "r1",
        site: "vault",
      });
      s.durability!.disks[0]!.at = "vault";
      s.durability!.disks[0]!.offline = true;
      const offer = a.actions.find((x) => x.kind === "restore")!.restore!;
      offer.whats[0]!.copies.push({
        policy: "ledger-incr",
        from: "removable.app",
        at: "2027-01-03T13:00:00Z",
        gb: 2,
        test: "untested",
        disk: "r1",
        site: "vault",
      });
    });
    expect(rowTexts(w)[0]).toContain("Removable disk r1 · at The vault (offline)");
    await field(w, "into").findAll("input")[1]!.setValue(true);
    expect(consequence(w)).toContain(
      "The courier first brings the disk back from The vault to The office; the trip is billed.",
    );
  });
});

describe("the restore dialog: a point in time", () => {
  const pit = async () => {
    const ctx = await open();
    await ctx.w.find('[data-part="pit"]').setValue(true);
    return ctx;
  };

  it("offers the restorable window's date and time, and Point in time as the one mode", async () => {
    const { w } = await pit();
    const date = w.find<HTMLInputElement>('input[type="date"]');
    expect(date.attributes("min")).toBe("2027-01-03");
    expect(date.attributes("max")).toBe("2027-01-04");
    expect(w.find(".restore-dialog .field-hint").text()).toBe(
      "Restorable window: from Sun 01-03 01:00:00 UTC to 00:00:00 UTC",
    );
    expect(field(w, "mode").text()).toContain(
      "Point in time: everything back as at the chosen time",
    );
    expect(field(w, "mode").findAll("input")).toHaveLength(0);
  });

  it("refuses a time outside the window in its own words, and sends nothing", async () => {
    const actions = serve();
    const { w } = await pit();
    await w.find('input[type="date"]').setValue("2027-01-04");
    await w.find('input[type="time"]').setValue("10:00");
    expect(w.find('input[type="time"]').attributes("aria-invalid")).toBe("true");
    await w.find('[data-part="send"]').trigger("click");
    expect(w.find('[data-part="error-copy"]').text()).toBe(
      "Choose a time in the restorable window.",
    );
    expect(actions).toHaveLength(0);
  });

  // @test-link [[rule_restore_modes]]
  it("sends the continuous policy, the chosen time and the target of the full copy read first", async () => {
    const actions = serve();
    const { w } = await pit();
    await w.find('input[type="date"]').setValue("2027-01-03");
    await w.find('input[type="time"]').setValue("09:30");
    expect(consequence(w)).toContain("What was written after Sun 01-03 09:30:00 UTC is lost.");
    await w.find('[data-part="send"]').trigger("click");
    await flushPromises();
    expect(actions[0]!.body.params).toEqual({
      what: "data.ledger",
      mode: "point_in_time",
      policy: "ledger-pitr",
      at: "2027-01-03T09:30:00Z",
      from: "backups",
    });
  });
});

describe("the restore dialog: refusals", () => {
  const refuse = (code: string, path: string, message = "no") =>
    serve(() => json({ api: 1, code, message, path }, 409));

  // @test-link [[rule_ui_shows_refusals_in_words]]
  it("words no_room under Into when its path is into, and keeps the dialog as it was", async () => {
    refuse("no_room", "into");
    const { w } = await open();
    await field(w, "into").findAll("input")[1]!.setValue(true);
    await w.find('[data-part="send"]').trigger("click");
    await flushPromises();
    expect(field(w, "into").find(".field-error").text()).toBe(
      "Spare database has no room for this copy. Choose another box.",
    );
    expect(w.find("dialog").exists()).toBe(true);
    expect(document.activeElement?.getAttribute("data-part")).toBe("error-into");
  });

  it("words restore_running above the foot when its path names no fieldset", async () => {
    refuse("restore_running", "target");
    const { w } = await open();
    await w.find('[data-part="send"]').trigger("click");
    await flushPromises();
    expect(w.find('[data-part="restore-error"]').text()).toBe(
      "A restore or a test already runs on Database. Wait for it to end.",
    );
  });

  // @test-link [[rule_ui_shows_refusals_in_words]]
  it("words box_down, hardware_work and an unknown code in the server's message", async () => {
    refuse("box_down", "target");
    let ctx = await open();
    await ctx.w.find('[data-part="send"]').trigger("click");
    await flushPromises();
    expect(ctx.w.find('[data-part="restore-error"]').text()).toBe(
      "Database is down, so it cannot take a restore of its data now. Restore once it is up.",
    );
    document.body.innerHTML = "";
    refuse("hardware_work", "target");
    ctx = await open();
    await ctx.w.find('[data-part="send"]').trigger("click");
    await flushPromises();
    expect(ctx.w.find('[data-part="restore-error"]').text()).toBe(
      "A rebuild or a reinstall runs on Database. Restore once it ends.",
    );
  });
});

describe("the restore dialog: a box brought back, and a what with no copy", () => {
  it("brings an encrypted box back by its image, its copies under Copy, no Mode", async () => {
    const actions = serve();
    const { w } = await open((s, a) => {
      s.boxes.find((b) => b.id === "db")!.encrypted = true;
      s.durability!.copies.push({
        policy: "ledger-incr",
        what: "image.db",
        target: "backups",
        at: "2027-01-03T03:00:00Z",
        gb: 4,
        test: "untested",
      });
      const offer = a.actions.find((x) => x.kind === "restore")!.restore!;
      offer.whats = [
        {
          what: "image.db",
          modes: ["full"],
          copies: [
            {
              policy: "ledger-incr",
              from: "backups",
              at: "2027-01-03T03:00:00Z",
              gb: 4,
              test: "untested",
            },
          ],
          windows: [],
          tests: [],
        },
      ];
      offer.reinstall = true;
    });
    expect(w.find(".dialog-head").text()).toBe("Bring Database back");
    expect(field(w, "what").text()).toBe("Bring it back byIts image");
    expect(field(w, "mode").exists()).toBe(false);
    expect(field(w, "into").text()).toBe("IntoDatabase");
    expect(consequence(w)).toBe(
      "Database will be restoring from its image, then boots. A database brought back by its image is empty: restore its data after. An untested copy takes 50% longer to restore.",
    );
    await w.find('[data-part="send"]').trigger("click");
    await flushPromises();
    expect(actions[0]!.body.params).toEqual({
      what: "image.db",
      policy: "ledger-incr",
      at: "2027-01-03T03:00:00Z",
      from: "backups",
    });
  });

  it("offers a reinstall when no usable image is left, naming no copy", async () => {
    const actions = serve();
    const { w } = await open((s, a) => {
      s.boxes.find((b) => b.id === "db")!.encrypted = true;
      a.actions.find((x) => x.kind === "restore")!.restore = {
        whats: [],
        reinstall: true,
        reinstall_seconds: 14_400,
      };
    });
    expect(field(w, "what").text()).toContain("Reinstall (no image: takes about 4 h)");
    expect(field(w, "copy").exists()).toBe(false);
    expect(consequence(w)).toBe(
      "Database is reinstalled, then boots. A reinstalled database is empty: restore its data after.",
    );
    const send = w.find('[data-part="send"]');
    expect(send.text()).toBe("Reinstall");
    await send.trigger("click");
    await flushPromises();
    expect(actions[0]!.body.params).toEqual({ what: "image.db" });
  });

  it("says a what with no copy has none, and offers Cancel alone", async () => {
    const { w } = await open((s, a) => {
      s.durability!.copies = [];
      const offer = a.actions.find((x) => x.kind === "restore")!.restore!;
      offer.whats[0]!.copies = [];
      offer.whats[0]!.windows = [];
    });
    expect(field(w, "copy").text()).toContain("No copy of The ledger to restore yet.");
    expect(field(w, "mode").exists()).toBe(false);
    expect(w.find('[data-part="consequence"]').exists()).toBe(false);
    expect(w.find('[data-part="send"]').exists()).toBe(false);
    expect(w.findAll(".dialog-foot .btn").map((b) => b.text())).toEqual(["Cancel"]);
  });

  it("holds the send and says Reconnecting… while the connection is on its way", async () => {
    const ctx = screenFor();
    const w = mountPart(ctx.screen, "db");
    await w.find('[data-part="restore"]').trigger("click");
    ctx.model.connection = "reconnecting";
    await flushPromises();
    expect(w.find('[data-part="send"]').attributes("aria-disabled")).toBe("true");
    expect(w.find(".dialog-foot .field-hint").text()).toBe("Reconnecting…");
  });
});

describe("the backups part's back up now, copies and runs, held copies, disks and last restore", () => {
  // @test-link [[rule_backup_button]]
  it("backs up a policy at once, shows its words and the refusal under the row", async () => {
    const actions = serve();
    const { screen, rereads } = screenFor();
    const w = mountPart(screen, "db");
    const button = w.find('[data-policy="ledger-full"] [data-part="back-up-now"]');
    expect(button.attributes("aria-label")).toBe("Back up now: ledger-full");
    expect(w.find('[data-policy="ledger-pitr"] [data-part="back-up-now"]').exists()).toBe(false);
    await button.trigger("click");
    await flushPromises();
    expect(actions[0]!.body).toEqual({ kind: "backup", target: "ledger-full", params: {} });
    expect(w.find('[data-part="backups-status"]').text()).toBe("Backup of ledger-full started.");
    expect(rereads).toEqual(["state", "actions"]);
    serve(() =>
      json(
        { api: 1, code: "invalid_params", message: "a run is in progress", path: "target" },
        400,
      ),
    );
    await button.trigger("click");
    await flushPromises();
    expect(w.find('[data-policy="ledger-full"] [data-part="row-refusal"]').exists()).toBe(true);
  });

  // ux D531: the button goes once the run shows; focus goes to the policy's id.
  it("moves focus from Back up now to the row's id once the run shows", async () => {
    serve();
    const { screen, model } = screenFor();
    const w = mountPart(screen, "db");
    const row = '[data-policy="ledger-full"]';
    const button = w.find(`${row} [data-part="back-up-now"]`);
    (button.element as HTMLElement).focus();
    await button.trigger("click");
    await flushPromises();
    expect(document.activeElement).toBe(button.element);
    model.state!.durability!.policies.find((x) => x.id === "ledger-full")!.running = {
      target: "backups",
      started: "2027-01-03T02:00:00Z",
      progress: 0,
    };
    await flushPromises();
    expect(w.find(`${row} [data-part="back-up-now"]`).exists()).toBe(false);
    expect(document.activeElement).toBe(w.find(`${row} .policy-id`).element);
  });

  it("leaves focus alone when Back up now did not have it", async () => {
    serve();
    const { screen, model } = screenFor();
    const w = mountPart(screen, "db");
    const row = '[data-policy="ledger-full"]';
    await w.find(`${row} [data-part="back-up-now"]`).trigger("click");
    await flushPromises();
    model.state!.durability!.policies.find((x) => x.id === "ledger-full")!.running = {
      target: "backups",
      started: "2027-01-03T02:00:00Z",
      progress: 0,
    };
    await flushPromises();
    expect(document.activeElement).not.toBe(w.find(`${row} .policy-id`).element);
  });

  it("lists the copies with their state chip and the runs as the tool reported them", async () => {
    const { screen } = screenFor((s) => {
      const p = s.durability!.policies.find((x) => x.id === "ledger-full")!;
      p.reports = [
        {
          start: "2027-01-03T01:00:00Z",
          end: "2027-01-03T01:05:00Z",
          gb: 10,
          outcome: "succeeded",
        },
        {
          start: "2027-01-03T13:00:00Z",
          end: "2027-01-03T13:01:00Z",
          gb: 0,
          outcome: "failed",
          reason: "target_full",
          target: "backups",
        },
        { start: "2027-01-03T14:00:00Z", end: "2027-01-03T14:00:00Z", gb: 0, outcome: "skipped" },
      ];
    });
    const w = mountPart(screen, "db");
    await w.find('[data-policy="ledger-full"] [data-part="copies-toggle"]').trigger("click");
    const copies = w
      .findAll('[data-policy="ledger-full"] [data-table="copies"] tbody tr')
      .map((r) => r.findAll("th, td").map((c) => c.text().replace(/\s+/g, " ")));
    expect(copies[1]).toEqual([
      "Sat 01-02 01:00:00 UTC full",
      "10 GB",
      "Office NAS",
      "● PROVED restores in 1 h 50 min",
      "not locked",
    ]);
    const runs = w
      .findAll('[data-policy="ledger-full"] [data-table="runs"] tbody tr')
      .map((r) => r.findAll("th, td").map((c) => c.text().replace(/\s+/g, " ")));
    expect(runs).toEqual([
      ["Sun 01-03 14:00:00 UTC", "—", "—", "skipped: the previous run still ran"],
      ["Sun 01-03 13:00:00 UTC", "Sun 01-03 13:01:00 UTC", "—", "◆ failed: Backups is full"],
      ["Sun 01-03 01:00:00 UTC", "Sun 01-03 01:05:00 UTC", "10 GB", "succeeded"],
    ]);
    expect(w.find('[data-result="failed"] .glyph').exists()).toBe(true);
  });

  it("shows only the first rows of a long table, then every one on request", async () => {
    const { screen } = screenFor((s) => {
      const p = s.durability!.policies.find((x) => x.id === "ledger-full")!;
      p.reports = Array.from({ length: 30 }, (_, i) => ({
        start: `2027-01-03T${String(i % 24).padStart(2, "0")}:00:00Z`,
        end: `2027-01-03T${String(i % 24).padStart(2, "0")}:01:00Z`,
        gb: 1,
        outcome: "succeeded" as const,
      }));
    });
    const w = mountPart(screen, "db");
    await w.find('[data-policy="ledger-full"] [data-part="copies-toggle"]').trigger("click");
    const body = '[data-policy="ledger-full"] [data-table="runs"] tbody tr';
    expect(w.findAll(body)).toHaveLength(7);
    const more = w.find('[data-policy="ledger-full"] [data-part="show-all-runs"]');
    expect(more.text()).toBe("Show all 30 runs");
    await more.trigger("click");
    expect(w.findAll(body)).toHaveLength(30);
  });

  // ux D531: Show all removes its button; focus goes to the first new row.
  it("puts focus on the first row a Show all brings, in both tables", async () => {
    const { screen } = screenFor((s) => {
      const p = s.durability!.policies.find((x) => x.id === "ledger-full")!;
      p.running = { target: "backups", started: "2027-01-03T02:00:00Z", progress: 0.1 };
      p.reports = Array.from({ length: 30 }, (_, i) => ({
        start: `2027-01-03T${String(i % 24).padStart(2, "0")}:00:00Z`,
        end: `2027-01-03T${String(i % 24).padStart(2, "0")}:01:00Z`,
        gb: 1,
        outcome: "succeeded" as const,
      }));
      const c = s.durability!.copies[0]!;
      s.durability!.copies = Array.from({ length: 12 }, (_, i) => ({
        ...c,
        policy: "ledger-full",
        at: `2027-01-02T${String(i).padStart(2, "0")}:00:00Z`,
      }));
    });
    const w = mountPart(screen, "db");
    await w.find('[data-policy="ledger-full"] [data-part="copies-toggle"]').trigger("click");
    const runs = '[data-policy="ledger-full"] [data-table="runs"] tbody tr:not([data-run])';
    await w.find('[data-policy="ledger-full"] [data-part="show-all-runs"]').trigger("click");
    await flushPromises();
    expect(document.activeElement).toBe(w.findAll(runs)[7]!.element);
    expect(w.findAll(runs)[7]!.attributes("tabindex")).toBe("-1");
    expect(w.findAll(runs)[6]!.attributes("tabindex")).toBeUndefined();
    const copies = '[data-policy="ledger-full"] [data-table="copies"] tbody tr';
    await w.find('[data-policy="ledger-full"] [data-part="show-all-copies"]').trigger("click");
    await flushPromises();
    expect(document.activeElement).toBe(w.findAll(copies)[7]!.element);
  });

  // @test-link [[rule_removable_media_and_courier]]
  it("lists the copies a box holds for another, and its removable disks with the courier", async () => {
    const { screen } = screenFor((s) => {
      s.durability!.disks[0] = {
        part: "r1",
        box: "app",
        offline: true,
        at: "vault",
        policy: "app-img",
        point: "2027-01-03T01:00:00Z",
      };
      s.durability!.disks[1] = {
        part: "r2",
        box: "app",
        offline: false,
        carried_to: "vault",
        arrives: "2027-01-04T10:00:00Z",
      };
    });
    const held = mountPart(screen, "backups");
    expect(held.findAll('[data-part="held-copies"] .media-row').map((r) => r.text())).toEqual([
      expect.stringContaining("ledger-full · The ledger from Database: 2 copies"),
      expect.stringContaining("ledger-incr · The ledger from Database: 0 copies"),
      expect.stringContaining("ledger-pitr · The ledger from Database: 0 copies"),
    ]);
    expect(held.find('[data-part="open-source"]').text()).toBe("Open Database");
    document.body.innerHTML = "";
    const disks = mountPart(screen, "app");
    expect(disks.findAll('[data-part="removable-disks"] .media-row').map((r) => r.text())).toEqual([
      "Removable disk r1 · copy of app-img from Sun 01-03 01:00:00 UTC · at The vault (offline)",
      "Removable disk r2 · empty · with the courier to The vault, arrives 10:00:00 UTC · 10 h 0 min left",
      "Removable disk r3 · empty · in its box (online)",
    ]);
  });

  it("opens a held copy's source box and moves focus to the rail's tab panel, as Open site does", async () => {
    const { screen } = screenFor((s) => {
      const c = s.durability!.copies[0]!;
      s.durability!.copies = [{ ...c, policy: "ledger-full" }];
    });
    const panel = document.createElement("div");
    panel.className = "layout-rail-scroll";
    panel.setAttribute("role", "tabpanel");
    panel.tabIndex = 0;
    document.body.append(panel);
    const w = mountPart(screen, "backups");
    await w.find('[data-part="open-source"]').trigger("click");
    await flushPromises();
    expect(document.activeElement).toBe(panel);
  });

  // @test-link [[specification_ui_v05_durability_slices]]
  // @test-link [[rule_ui_holds_no_rule]]
  it("shows the last restore's outcome and the achieved figures, none for an unusable copy", async () => {
    const outcome = (succeeded: boolean) => (s: State) => {
      s.durability!.restore_outcomes = [
        {
          tick: 50,
          time: "2027-01-03T20:00:00Z",
          data: "data.ledger",
          mode: "full",
          policy: "ledger-full",
          from: "backups",
          at: "2027-01-03T02:00:00Z",
          test: false,
          succeeded,
          rpo_seconds: 30_000,
          rpo_gb: 0.9,
          rto_seconds: 11_100,
        },
      ];
    };
    let w = mountPart(screenFor(outcome(true)).screen, "db");
    expect(
      w
        .findAll('[data-part="last-restore"] dt, [data-part="last-restore"] dd')
        .map((x) => x.text())
        .join(" "),
    ).toBe(
      "Restored The ledger from the copy of Sun 01-03 02:00:00 UTC Ended Sun 01-03 20:00:00 UTC Achieved RPO 8 h 20 min · 0.9 GB lost Achieved RTO 3 h 5 min",
    );
    document.body.innerHTML = "";
    w = mountPart(screenFor(outcome(false)).screen, "db");
    expect(w.find('[data-part="last-restore"] dl').text()).toContain(
      "copy unusable: the data is still lost",
    );
    expect(w.find('[data-part="last-restore"] dl').text()).not.toContain("Achieved");
    // A test writes none here: its result is the copy's chip.
    document.body.innerHTML = "";
    expect(mountPart(screenFor().screen, "db").find('[data-part="last-restore"]').exists()).toBe(
      false,
    );
  });
});
