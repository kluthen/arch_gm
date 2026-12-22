// The backup policy editor (screens/backup-policy): its settings in the
// spec's order with every setting that cannot apply absent, its live
// estimate (the latest draft's answer shown, a failed one retried, a
// refused field marking itself), the tier verdicts compared from the
// server's two durations, Save and Delete sent once with the settings
// present, and a refusal worded under the field its path names.
import { enableAutoUnmount, flushPromises, mount, type VueWrapper } from "@vue/test-utils";
import { computed, defineComponent, h, ref } from "vue";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { PolicyEstimate } from "../src/api/types.gen";
import BackupsPart from "../src/components/rail/BackupsPart.vue";
import { gameMode, gameScreenKey, tryAgainWait, type GameScreen } from "../src/gameScreen";
import { SpeedTracker } from "../src/speed";
import { messages } from "../src/messages";
import { GameStore } from "../src/stores/game";
import { uiBackupsActions, uiBackupsState } from "./ui-backups";

const estimateOf = (over: Partial<PolicyEstimate> = {}): PolicyEstimate => ({
  projection: true,
  run_gb: 10,
  source_mb_s: 125,
  asked_mb_s: 125,
  disk_seconds: 120,
  restore_seconds: 3900,
  worst_rpo_seconds: 86400,
  targets: [
    {
      target: "backups",
      copies: 14,
      gb: 14.2,
      free_gb: null,
      storage_monthly: "0.33",
      egress_gb: 0,
      egress_per_run: "0.00",
      line_mb_s: 125,
      line_seconds: 82,
    },
  ],
  ...over,
});

interface Call {
  path: string;
  body: Record<string, unknown>;
}
const json = (body: unknown, status = 200) =>
  new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } });

/** A server that answers the estimate with `estimate` and the actions with `action`. */
function serve(
  estimate: (call: Call) => Promise<Response> | Response = () => json(estimateOf()),
  action: (call: Call) => Response = () => json({ api: 1, tick: 1 }),
) {
  const estimates: Call[] = [];
  const actions: Call[] = [];
  vi.stubGlobal(
    "fetch",
    vi.fn(async (path: string, init?: RequestInit) => {
      const call = {
        path,
        body: JSON.parse(String(init?.body ?? "{}")) as Record<string, unknown>,
      };
      if (path.endsWith("/policies/estimate")) {
        estimates.push(call);
        return estimate(call);
      }
      if (path.endsWith("/actions")) {
        actions.push(call);
        return action(call);
      }
      return json({});
    }),
  );
  return { estimates, actions };
}

function screenFor(lease = "L", connection: "connected" | "reconnecting" = "connected") {
  const store = new GameStore("ui-backups-1", { lease: () => null });
  Object.assign(store.model, {
    state: structuredClone(uiBackupsState),
    status: "running",
    connection,
    lease,
    actions: structuredClone(uiBackupsActions),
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
  return { screen, rereads };
}

function mountPart(screen: GameScreen, box: string, reconnecting = ref(false)) {
  const Host = defineComponent({
    render: () => h(BackupsPart, { box, controls: true, reconnecting: reconnecting.value }),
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
  vi.useRealTimers();
  vi.unstubAllGlobals();
  document.body.innerHTML = "";
});
// Runs before the hook above: an editor left mounted keeps its 600 ms rest
// running, and on a loaded machine asks in the middle of the next test.
enableAutoUnmount(afterEach);

const field = (w: VueWrapper, key: string) => w.find(`[data-field="${key}"]`);
async function openNew(box = "db") {
  const { screen, rereads } = screenFor();
  const reconnecting = ref(false);
  const w = mountPart(screen, box, reconnecting);
  await w.find('[data-part="new-policy"]').trigger("click");
  await flushPromises();
  return { w, rereads, screen, reconnecting };
}
async function openEdit(policy: string) {
  const { screen, rereads } = screenFor();
  const w = mountPart(screen, "db");
  await w.find(`[data-policy="${policy}"] [data-part="edit-policy"]`).trigger("click");
  await flushPromises();
  return { w, rereads, screen };
}
const settle = async (ms = 700) => {
  await vi.advanceTimersByTimeAsync(ms);
  await flushPromises();
};

describe("the editor's settings", () => {
  it("opens on a new policy with the box's first data preset and the defaults", async () => {
    serve();
    const { w } = await openNew();
    expect(w.find(".dialog-head").text()).toBe("New backup policy for Database");
    expect((w.find("input.input[type=text]").element as HTMLInputElement).value).toBe(
      "ledger-incremental",
    );
    expect((field(w, "what").find("select").element as HTMLSelectElement).value).toBe(
      "data.ledger",
    );
    expect(
      field(w, "what")
        .findAll("optgroup")
        .map((g) => g.attributes("label")),
    ).toEqual(["Data", "Box images", "Copies of another policy"]);
    expect(
      field(w, "what")
        .findAll("option")
        .map((o) => o.text())[0],
    ).toBe("The ledger (data.ledger) on Database");
    expect(
      field(w, "kind")
        .findAll('[role="radio"]')
        .map((r) => [r.text(), r.attributes("aria-checked")]),
    ).toEqual([
      ["Full", "false"],
      ["Incremental", "true"],
      ["Continuous", "false"],
    ]);
    expect(field(w, "fullEvery").exists()).toBe(true);
    expect(field(w, "method").exists()).toBe(true);
    expect((field(w, "retention").find("input").element as HTMLInputElement).value).toBe("14");
  });

  it("keeps the settings in the spec's order", async () => {
    serve();
    const { w } = await openNew();
    const order = w
      .findAll("[data-field]")
      .map((f) => f.attributes("data-field"))
      .filter((k) =>
        [
          "name",
          "what",
          "kind",
          "fullEvery",
          "method",
          "every",
          "where",
          "retention",
          "throttle",
          "testInto",
        ].includes(k ?? ""),
      );
    expect(order).toEqual([
      "name",
      "what",
      "kind",
      "fullEvery",
      "method",
      "every",
      "where",
      "retention",
      "throttle",
      "testInto",
    ]);
  });

  // @test-link [[rule_unavailable_actions_absent]]
  it("leaves out a setting that cannot apply, never disabling it", async () => {
    serve();
    const { w } = await openNew();
    // An image: always full, no kind control, no full-every, no method.
    await field(w, "what").find("select").setValue("image.db");
    expect(field(w, "kind").find('[role="radiogroup"]').exists()).toBe(false);
    expect(field(w, "kind").text()).toContain("Full: an image is always copied whole.");
    expect(field(w, "fullEvery").exists()).toBe(false);
    expect(field(w, "method").exists()).toBe(false);
    expect(w.find("[disabled]").exists()).toBe(false);
    // A data, continuous: no schedule, one destination, no add.
    await field(w, "what").find("select").setValue("data.ledger");
    await field(w, "kind").find('[data-kind="continuous"]').trigger("click");
    expect(field(w, "every").exists()).toBe(false);
    expect(field(w, "at").exists()).toBe(false);
    expect(w.findAll(".dest-row").length).toBe(1);
    expect(w.find('[data-part="add-dest"]').exists()).toBe(false);
    expect(field(w, "where").find("legend").text()).toBe("Destination");
    expect(field(w, "where").text()).toContain(
      "A continuous policy ships its log to one destination.",
    );
    expect(field(w, "fullEvery").exists()).toBe(false);
  });

  it("offers a lock only for an object storage destination, a carry only for removable disks", async () => {
    serve();
    const { w } = await openNew();
    // The first destination offered is object storage: the lock is there, the carry is not.
    expect(field(w, "lockDays").text()).toContain("Lock the copies on Backups");
    expect(field(w, "carry").exists()).toBe(false);
    const options = w
      .find(".dest-row select")
      .findAll("option")
      .map((o) => o.text());
    expect(options).toEqual([
      "Backups (object storage)",
      "Office NAS (object storage)",
      "Spare database (database)",
      "This box (a local copy)",
      "Removable disks of App server",
    ]);
    await w.find(".dest-row select").setValue("removable.app");
    expect(field(w, "lockDays").exists()).toBe(false);
    expect(field(w, "carry").exists()).toBe(true);
    expect(
      field(w, "carry")
        .findAll("option")
        .map((o) => o.text()),
    ).toEqual(["Not carried: they stay in their box, online", "The office", "The vault"]);
    expect(w.find(".dest-facts").text()).toBe("online in its box");
    await field(w, "carry").find("select").setValue("vault");
    expect(w.find(".dest-facts").text()).toBe("offline once carried");
  });

  it("adds, moves and removes destinations, a destination chosen once", async () => {
    serve();
    const { w } = await openNew();
    expect(w.findAll(".dest-row").length).toBe(1);
    expect(w.find(".dest-row [data-dest-remove]").exists()).toBe(false);
    await w.find('[data-part="add-dest"]').trigger("click");
    expect(w.findAll(".dest-row").length).toBe(2);
    const chosen = (i: number) =>
      (w.findAll(".dest-row select")[i]!.element as HTMLSelectElement).value;
    expect(chosen(0)).not.toBe(chosen(1));
    // The second row does not offer the first's choice.
    expect(
      w
        .findAll(".dest-row select")[1]!
        .findAll("option")
        .map((o) => o.attributes("value")),
    ).not.toContain(chosen(0));
    const first = chosen(0);
    const second = chosen(1);
    await w.findAll(".dest-row")[1]!.find("[data-dest-up]").trigger("click");
    expect([chosen(0), chosen(1)]).toEqual([second, first]);
    expect(w.findAll(".dest-row")[0]!.find("[data-dest-up]").exists()).toBe(false);
    expect(w.findAll(".dest-row")[1]!.find("[data-dest-down]").exists()).toBe(false);
    await w.findAll(".dest-row")[0]!.find("[data-dest-remove]").trigger("click");
    expect(w.findAll(".dest-row").length).toBe(1);
    expect(chosen(0)).toBe(first);
  });

  it("hides a continuous policy's second destination without discarding it", async () => {
    const { estimates } = serve();
    const { w } = await openNew();
    await w.find('[data-part="add-dest"]').trigger("click");
    await field(w, "kind").find('[data-kind="continuous"]').trigger("click");
    expect(w.findAll(".dest-row").length).toBe(1);
    await field(w, "kind").find('[data-kind="incremental"]').trigger("click");
    expect(w.findAll(".dest-row").length).toBe(2);
    expect(estimates.length).toBeGreaterThan(0);
  });
});

describe("the live estimate", () => {
  // @test-link [[rule_policy_estimate]]
  it("asks at once for the draft as preset, create included, nothing saved", async () => {
    // Fake timers: the 600 ms rest never elapses on a loaded machine, so any
    // second call would be a real second ask, not the debounce firing late.
    vi.useFakeTimers();
    const { estimates, actions } = serve();
    await openNew();
    expect(estimates.length).toBe(1);
    expect(estimates[0]!.path).toBe("/v1/games/ui-backups-1/policies/estimate");
    expect(estimates[0]!.body).toEqual({
      params: {
        what: "data.ledger",
        kind: "incremental",
        full_every: "7d",
        method: "image",
        every: "1d",
        at: "02:00",
        where: ["backups"],
        retention: "14d",
        create: true,
      },
    });
    expect(actions).toEqual([]);
  });

  // @test-link [[rule_policy_estimate]]
  // @test-link [[rule_estimate_reveals_nothing_hidden]]
  it("shows the lines, each labelled an estimate, with the tier verdicts from the two server durations", async () => {
    serve();
    const { w } = await openNew();
    const aside = w.find(".policy-estimate");
    expect(aside.attributes("data-pending")).toBeUndefined();
    expect(aside.findAll(".tier-check").map((t) => t.text())).toEqual([
      "Worst-case RPO 1 d · target 4 h · △ over the target",
      "Restore time 1 h 5 min · target 2 h · ✓ within the target",
    ]);
    expect(aside.find('[data-check="rpo"]').attributes("data-meets")).toBe("false");
    expect(aside.find('[data-check="rto"]').attributes("data-meets")).toBe("true");
    const dds = aside.findAll("dd").map((d) => d.text());
    expect(dds).toEqual([
      "14.2 GB · no limit estimate",
      "$0.33 a month estimate",
      "none estimate",
      "125 MB/s of 125 MB/s · a run takes about 2 min estimate",
      "125 MB/s · about 1 min estimate",
      "about 1 h 5 min from the latest copy estimate",
      "1 d estimate",
    ]);
    expect(aside.find(".estimate-status").text()).toBe(
      "Worst-case RPO 1 d, over the target 4 h. Restore time 1 h 5 min, within the target 2 h.",
    );
    expect(w.find(".estimate-strip").attributes("aria-hidden")).toBe("true");
    expect(w.find(".estimate-strip").text()).toBe(
      "RPO 1 d · △ over the target · Restore 1 h 5 min · ✓ within the target · $0.33 a month estimate",
    );
    // Nothing hidden: no write rate, no usability, no share of a line.
    expect(aside.text()).not.toMatch(/write|usable|share/i);
  });

  it("marks a destination over its free space", async () => {
    serve(() =>
      json(
        estimateOf({
          targets: [{ ...estimateOf().targets[0]!, gb: 61.6, free_gb: 40 }],
        }),
      ),
    );
    const { w } = await openNew();
    const dd = w.find('dd[data-line="space-backups"]');
    expect(dd.text()).toBe("61.6 GB · of 40 GB free estimate ◆ more than the free space");
  });

  it("says no tier for a data without one, and shows no verdict", async () => {
    serve();
    const { w } = await openNew();
    await field(w, "what").find("select").setValue("image.db");
    await vi.waitFor(() => expect(w.find(".estimate-status").text()).toBe("Estimate updated."));
    expect(w.find('[data-part="no-tier"]').text()).toBe("No tier set for this image");
    expect(w.find(".tier-verdict").exists()).toBe(false);
  });

  // @test-link [[specification_ui_v05_durability_slices]]
  it("waits for the settings to rest, and shows only the latest draft's answer", async () => {
    vi.useFakeTimers();
    const answers: ((r: Response) => void)[] = [];
    const { estimates } = serve(() => new Promise<Response>((done) => answers.push(done)));
    const { w } = await openNew();
    expect(estimates.length).toBe(1);
    expect(w.find(".policy-estimate").attributes("data-pending")).toBe("true");
    // Two changes in a burst: one request, once they rest.
    await field(w, "retention").find("input").setValue("20");
    await field(w, "retention").find("input").setValue("21");
    expect(estimates.length).toBe(1);
    await vi.advanceTimersByTimeAsync(700);
    expect(estimates.length).toBe(2);
    expect((estimates[1]!.body.params as Record<string, unknown>).retention).toBe("21d");
    // The newer draft answers first; the older one's late answer is dropped.
    answers[1]!(json(estimateOf({ worst_rpo_seconds: 3600 })));
    await flushPromises();
    answers[0]!(json(estimateOf({ worst_rpo_seconds: 172800 })));
    await flushPromises();
    expect(w.find('dd[data-line="rpo"]').text()).toBe("1 h estimate");
    expect(w.find(".policy-estimate").attributes("data-pending")).toBeUndefined();
  });

  it("keeps its last lines while a newer answer is awaited", async () => {
    vi.useFakeTimers();
    let n = 0;
    const answers: ((r: Response) => void)[] = [];
    serve(() => (n++ === 0 ? json(estimateOf()) : new Promise<Response>((d) => answers.push(d))));
    const { w } = await openNew();
    await flushPromises();
    await field(w, "retention").find("input").setValue("30");
    await settle();
    expect(w.find(".policy-estimate").attributes("data-pending")).toBe("true");
    expect(w.find('dd[data-line="rpo"]').text()).toBe("1 d estimate");
    await settle(500);
    expect(w.find(".estimate-status").text()).toBe("Estimating…");
  });

  it("says could not estimate with the targets alone, retries on Try again, and leaves Save usable", async () => {
    let fail = true;
    const { estimates } = serve(() =>
      fail ? json({ api: 1, code: "internal_error", message: "x" }, 500) : json(estimateOf()),
    );
    const { w } = await openNew();
    expect(w.find('[data-part="estimate-error"]').text()).toContain(
      "Could not estimate this policy.",
    );
    expect(w.findAll('[data-part="tier-checks"] .tier-check').map((t) => t.text())).toEqual([
      "RPO target 4 h",
      "RTO target 2 h",
    ]);
    expect(w.find('[data-part="save"]').attributes("aria-disabled")).toBeUndefined();
    fail = false;
    await w.find('[data-part="estimate-error"] button').trigger("click");
    await flushPromises();
    expect(estimates.length).toBe(2);
    expect(w.find('[data-part="estimate-error"]').exists()).toBe(false);
  });

  it("sends no request while a number field is invalid, and says so", async () => {
    vi.useFakeTimers();
    const { estimates } = serve();
    const { w } = await openNew();
    await flushPromises();
    await field(w, "retention").find("input").setValue("400");
    await settle();
    expect(estimates.length).toBe(1);
    expect(field(w, "retention").find("input").attributes("aria-invalid")).toBe("true");
    expect(field(w, "retention").find(".field-error").text()).toBe(
      "Enter a number of days from 1 to 365.",
    );
    expect(w.find(".estimate-status").text()).toBe("Fix the settings marked to see the estimate.");
    expect(w.find(".policy-estimate dl").exists()).toBe(false);
  });

  it("marks the field an estimate's refusal names, and asks no more until it changes", async () => {
    vi.useFakeTimers();
    const { estimates } = serve(() =>
      json(
        {
          api: 1,
          code: "invalid_params",
          message: "throttle is above the disk",
          path: "throttle_mb_s",
        },
        400,
      ),
    );
    const { w } = await openNew();
    await flushPromises();
    expect(field(w, "throttle").find("input").attributes("aria-invalid")).toBe("true");
    expect(field(w, "throttle").find(".field-error").text()).toBe(
      "The server did not accept these settings: throttle is above the disk",
    );
    expect(w.find(".estimate-status").text()).toBe("Fix the settings marked to see the estimate.");
    await settle();
    expect(estimates.length).toBe(1);
  });
});

describe("Save and Delete", () => {
  // @test-link [[rule_set_policy_action]]
  it("saves a new policy once, with create, then closes, re-reads and says so", async () => {
    const { actions } = serve();
    const { w, rereads } = await openNew();
    await w.find("input.input[type=text]").setValue("ledger-nightly");
    await field(w, "kind").find('[data-kind="full"]').trigger("click");
    expect((w.find("input.input[type=text]").element as HTMLInputElement).value).toBe(
      "ledger-nightly",
    );
    await w.find('[data-part="save"]').trigger("click");
    await flushPromises();
    expect(actions.length).toBe(1);
    expect(actions[0]!.body).toEqual({
      kind: "set_policy",
      target: "ledger-nightly",
      params: {
        what: "data.ledger",
        kind: "full",
        method: "image",
        every: "1d",
        at: "02:00",
        where: ["backups"],
        retention: "14d",
        create: true,
      },
    });
    expect(w.find("dialog").exists()).toBe(false);
    expect(rereads).toEqual(["state", "actions"]);
    expect(w.find('[data-part="backups-status"]').text()).toBe("Policy ledger-nightly saved.");
  });

  it("follows What and Kind with the name until the player types in it", async () => {
    serve();
    const { w } = await openNew();
    const name = () => (w.find("input.input[type=text]").element as HTMLInputElement).value;
    await field(w, "kind").find('[data-kind="full"]').trigger("click");
    expect(name()).toBe("ledger-full");
    await field(w, "what").find("select").setValue("image.db");
    expect(name()).toBe("db-image");
    await w.find("input.input[type=text]").setValue("mine");
    await field(w, "what").find("select").setValue("data.ledger");
    expect(name()).toBe("mine");
  });

  // @test-link [[rule_ui_shows_refusals_in_words]]
  it("words policy_exists under the name and keeps the dialog open, once sent", async () => {
    const { actions } = serve(undefined, () =>
      json({ api: 1, code: "policy_exists", message: "exists", path: "target" }, 409),
    );
    const { w } = await openNew();
    await w.find("input.input[type=text]").setValue("ledger-full");
    await w.find('[data-part="save"]').trigger("click");
    await flushPromises();
    expect(actions.length).toBe(1);
    expect(field(w, "name").find(".field-error").text()).toBe(
      "A policy called ledger-full already exists. Choose another name.",
    );
    expect(field(w, "name").find("input").attributes("aria-invalid")).toBe("true");
    expect(w.find("dialog").exists()).toBe(true);
    // The refusal stays until the field changes.
    await w.find("input.input[type=text]").setValue("ledger-full-2");
    expect(field(w, "name").find(".field-error").exists()).toBe(false);
  });

  it("words too_many_policies with the number the game holds", async () => {
    serve(undefined, () =>
      json({ api: 1, code: "too_many_policies", message: "limit", path: "target" }, 409),
    );
    const { w } = await openNew();
    await w.find('[data-part="save"]').trigger("click");
    await flushPromises();
    expect(field(w, "name").find(".field-error").text()).toBe(
      "This game already has 4 policies, the most it can hold. Delete one to set another.",
    );
  });

  // @test-link [[rule_ui_shows_refusals_in_words]]
  it("words a refusal naming a destination under the destinations, and one with no field above the foot", async () => {
    serve(undefined, () =>
      json({ api: 1, code: "invalid_params", message: "no such box", path: "where.1" }, 400),
    );
    const { w } = await openNew();
    await w.find('[data-part="save"]').trigger("click");
    await flushPromises();
    expect(field(w, "where").find(".field-error").text()).toBe(
      "The server did not accept these settings: no such box",
    );
    document.body.innerHTML = "";
    serve(undefined, () => json({ api: 1, code: "action_unavailable", message: "no" }, 409));
    const again = await openNew();
    await again.w.find('[data-part="save"]').trigger("click");
    await flushPromises();
    expect(again.w.find('[data-part="save-error"]').text()).toBe(
      "This action is not available now.",
    );
  });

  it("says so when no answer comes, above the foot, and keeps the dialog open", async () => {
    serve();
    const { w } = await openNew();
    vi.stubGlobal(
      "fetch",
      vi.fn(async () => {
        throw new TypeError("network down");
      }),
    );
    await w.find('[data-part="save"]').trigger("click");
    await flushPromises();
    expect(w.find('[data-part="save-error"]').text()).toBe(messages.home.unreachable);
    expect(w.find("dialog").exists()).toBe(true);
  });

  // @test-link [[rule_backup_policy]]
  it("edits a policy: its name fixed, no create, a save with nothing changed allowed", async () => {
    const { actions } = serve();
    const { w } = await openEdit("ledger-incr");
    expect(w.find(".dialog-head").text()).toBe("Edit policy ledger-incr");
    expect(field(w, "name").find("input").exists()).toBe(false);
    expect(field(w, "name").text()).toContain("A policy's name cannot change.");
    expect((field(w, "retention").find("input").element as HTMLInputElement).value).toBe("14");
    expect(
      w.findAll(".dest-row select").map((s) => (s.element as HTMLSelectElement).value),
    ).toEqual(["db", "backups"]);
    expect(w.find(".dest-facts").text()).toBe("lost with the box");
    await w.find('[data-part="save"]').trigger("click");
    await flushPromises();
    expect(actions[0]!.body.target).toBe("ledger-incr");
    expect(actions[0]!.body.params).toEqual({
      what: "data.ledger",
      kind: "incremental",
      full_every: "7d",
      method: "image",
      every: "1d",
      at: "01:00",
      where: ["db", "backups"],
      retention: "14d",
      throttle_mb_s: 20,
    });
  });

  // @test-link [[rule_set_policy_action]]
  it("deletes through an inline confirm that opens on Keep it, once", async () => {
    const { actions } = serve();
    const { w, rereads } = await openEdit("ledger-full");
    await w.find('[data-part="delete-policy"]').trigger("click");
    await flushPromises();
    expect(w.find('[data-part="delete-confirm"]').text()).toContain(
      "Delete policy ledger-full? Its runs stop. Its copies are kept until their retention, and any lock, ends, then deleted.",
    );
    expect(document.activeElement?.getAttribute("data-part")).toBe("delete-keep");
    await w.find('[data-part="delete-keep"]').trigger("click");
    await flushPromises();
    expect(w.find('[data-part="delete-confirm"]').exists()).toBe(false);
    expect(document.activeElement?.getAttribute("data-part")).toBe("delete-policy");
    expect(actions).toEqual([]);
    await w.find('[data-part="delete-policy"]').trigger("click");
    await w.find('[data-part="delete-confirmed"]').trigger("click");
    await flushPromises();
    expect(actions.length).toBe(1);
    expect(actions[0]!.body).toEqual({
      kind: "set_policy",
      target: "ledger-full",
      params: { delete: true },
    });
    expect(w.find("dialog").exists()).toBe(false);
    expect(rereads).toEqual(["state", "actions"]);
    expect(w.find('[data-part="backups-status"]').text()).toBe("Policy ledger-full deleted.");
  });

  it("words a continuous policy's delete as its log going", async () => {
    serve();
    const { w } = await openEdit("ledger-pitr");
    await w.find('[data-part="delete-policy"]').trigger("click");
    expect(w.find('[data-part="delete-confirm"]').text()).toContain(
      "Shipping stops and its log goes with it, shipped and waiting: its restorable window ends.",
    );
  });

  it("says the log is dropped when a continuous policy's what or destination changes", async () => {
    serve();
    const { w } = await openEdit("ledger-pitr");
    expect(w.find('[data-part="log-dropped"]').exists()).toBe(false);
    await w.find(".dest-row select").setValue("nas");
    expect(w.find('[data-part="log-dropped"]').text()).toContain(
      "Saved this way, its log is dropped: the restorable window starts again from the next full copy.",
    );
  });

  it("cancels without sending anything", async () => {
    const { actions } = serve();
    const { w } = await openNew();
    await w.find('[data-part="cancel"]').trigger("click");
    expect(w.find("dialog").exists()).toBe(false);
    expect(actions).toEqual([]);
  });

  it("does not send while reconnecting, and says why", async () => {
    const { actions } = serve();
    const { w, reconnecting } = await openNew();
    reconnecting.value = true;
    await flushPromises();
    const save = w.find('[data-part="save"]');
    expect(save.attributes("aria-disabled")).toBe("true");
    expect(w.find(".dialog-foot .field-hint").text()).toBe("Reconnecting…");
    await save.trigger("click");
    await flushPromises();
    expect(actions).toEqual([]);
  });
});

// The editor reads the listing's offer and holds no choice, bound or preset
// of its own (chunk 24; spec D542, D544; ux D529).
describe("the editor reads the offer", () => {
  const entryOf = (screen: GameScreen) =>
    screen.model.actions!.actions.find((a) => a.kind === "set_policy")!;
  const optionValues = (w: VueWrapper, sel: string) =>
    w.findAll(`${sel} option`).map((o) => o.attributes("value"));

  async function openWith(change: (entry: ReturnType<typeof entryOf>) => void, box = "db") {
    serve();
    const { screen } = screenFor();
    change(entryOf(screen));
    const w = mountPart(screen, box);
    await w.find('[data-part="new-policy"]').trigger("click");
    await flushPromises();
    return { w, screen };
  }

  // @test-link [[specification_ui_v05_durability_slices]]
  it("offers the listing's whats, kinds, destinations, test boxes and sites, in its states", async () => {
    // State one: the game holds one policy's worth of offer.
    const one = await openWith((e) => {
      const w = e.policy!.whats;
      e.policy!.whats = [w[0]!];
      w[0]!.kinds = ["full", "incremental"];
      w[0]!.where = ["nas", "removable.app"];
      w[0]!.test_into = [];
      e.policy!.sites = ["vault"];
    });
    expect(optionValues(one.w, '[data-field="what"]')).toEqual(["data.ledger"]);
    expect(one.w.findAll('[data-field="what"] optgroup')).toHaveLength(1);
    expect(one.w.findAll('[data-field="kind"] [role="radio"]').map((r) => r.text())).toEqual([
      "Full",
      "Incremental",
    ]);
    expect(optionValues(one.w, '[data-dest-row="0"]')).toEqual(["nas", "removable.app"]);
    expect(one.w.find('[data-part="no-test-box"]').exists()).toBe(true);
    expect(one.w.find('[data-field="testInto"] select').exists()).toBe(false);
    await one.w.find('[data-dest-select="0"]').setValue("removable.app");
    expect(optionValues(one.w, '[data-field="carry"]')).toEqual(["", "vault"]);
    one.w.unmount();

    // State two: the cap reached. New policy… opens nothing; Edit… still offers
    // the listing's whole offer, in its order.
    serve();
    const { screen } = screenFor();
    entryOf(screen).policy!.limit_reached = true;
    const w = mountPart(screen, "db");
    await w.find('[data-part="new-policy"]').trigger("click");
    expect(w.find("dialog").exists()).toBe(false);
    await w.find('[data-policy="ledger-incr"] [data-part="edit-policy"]').trigger("click");
    await flushPromises();
    expect(optionValues(w, '[data-field="what"]')).toEqual(
      entryOf(screen).policy!.whats.map((x) => x.what),
    );
    expect(optionValues(w, '[data-field="what"]')).toHaveLength(8);
  });

  // @test-link [[rule_ui_holds_no_rule]]
  it("reads the throttle's placeholder, the bounds and the presets from the listing", async () => {
    const { w } = await openWith((e) => {
      e.policy!.whats[0]!.source_mb_s = 80;
      e.params.retention!.min = "3d";
      e.params.retention!.max = "30d";
      e.params.throttle_mb_s!.max = "500";
      e.params.every!.presets = ["2h", "1d", "5d"];
      e.params.full_every!.presets = ["2d", "9d"];
    });
    const throttle = field(w, "throttle").find("input").element as HTMLInputElement;
    expect(throttle.placeholder).toBe("80");
    expect(throttle.min).toBe("1");
    expect(throttle.max).toBe("500");
    const retention = field(w, "retention").find("input");
    expect(retention.attributes("min")).toBe("3");
    expect(retention.attributes("max")).toBe("30");
    // The design's 14 days stays within the bounds; 1 day takes the first preset above it.
    expect((retention.element as HTMLInputElement).value).toBe("14");
    expect(optionValues(w, '[data-field="every"]')).toEqual(["2h", "1d", "5d"]);
    // 7 days is no preset of Full every: the first above it.
    expect((field(w, "fullEvery").find("select").element as HTMLSelectElement).value).toBe("9d");
    await retention.setValue("2");
    expect(field(w, "retention").find('[data-part="number-error"]').text()).toBe(
      "Enter a number of days from 3 to 30.",
    );
  });

  it("takes a prefill outside its bounds to the nearer bound", async () => {
    const { w } = await openWith((e) => {
      e.params.retention!.max = "10d";
    });
    expect((field(w, "retention").find("input").element as HTMLInputElement).value).toBe("10");
  });

  it("keeps a saved value off the presets as one more option, in its place, selected", async () => {
    serve();
    const { screen } = screenFor();
    screen.model.state!.durability!.policies.find((x) => x.id === "ledger-incr")!.settings.every =
      "5h";
    const w = mountPart(screen, "db");
    await w.find('[data-policy="ledger-incr"] [data-part="edit-policy"]').trigger("click");
    await flushPromises();
    expect(optionValues(w, '[data-field="every"]')).toEqual([
      "1h",
      "2h",
      "3h",
      "5h",
      "6h",
      "12h",
      "1d",
      "2d",
      "3d",
      "7d",
    ]);
    expect((field(w, "every").find("select").element as HTMLSelectElement).value).toBe("5h");
  });

  // @test-link [[specification_ui_v05_durability_slices]]
  it("shows the broken note on edit while the policy is marked, and describes Save by it", async () => {
    serve();
    const { screen } = screenFor();
    const policy = screen.model.state!.durability!.policies.find((x) => x.id === "ledger-incr")!;
    policy.broken = true;
    const w = mountPart(screen, "db");
    await w.find('[data-policy="ledger-incr"] [data-part="edit-policy"]').trigger("click");
    await flushPromises();
    const note = w.find("dialog .policy-broken");
    expect(note.text()).toContain("A copy of The ledger was found unusable.");
    expect(note.text()).toContain("save this policy again, even unchanged");
    expect(w.find('[data-part="save"]').attributes("aria-describedby")).toBe(note.attributes("id"));
    delete policy.broken;
    await flushPromises();
    expect(w.find("dialog .policy-broken").exists()).toBe(false);
    expect(w.find('[data-part="save"]').attributes("aria-describedby")).toBeUndefined();
  });
});
