// Sites on the map, in words (screens/game, Map: Frame head; Head
// accessible name; Location chip; Site box accessible name; Array row), on
// ui-hardware's player view an hour in: the office known and attended, the
// colo whose power and statuses nobody knows. A null status or power is
// never said as working or on.
// @test-link [[req_ui_sites_and_hardware]]
import { describe, expect, it } from "vitest";
import { arrayRow, boxName, type MapBox } from "../src/components/map/Box.vue";
import { chipWords } from "../src/components/map/LocationChip.vue";
import { gearChips, siteHeadName, siteKindTag } from "../src/components/map/SiteFrame.vue";
import type { HardwarePart, SiteInventory } from "../src/hardware";
import { uiHardware } from "./ui-hardware";

const clock = "2027-01-04T01:00:00Z";
const [office, colo] = uiHardware.sites;
const [officeInv, coloInv] = uiHardware.inventory;
if (
  office === undefined ||
  colo === undefined ||
  officeInv === undefined ||
  coloInv === undefined
) {
  throw new Error("ui-hardware's two sites");
}

describe("a frame head", () => {
  it("shows a site's switch, line and UPS as gear, never its boxes' parts", () => {
    expect(gearChips(officeInv.parts).map((c) => [c.word, c.status])).toEqual([
      ["Switch", "working"],
      ["Line", "working"],
      ["UPS", "working"],
    ]);
    expect(gearChips(coloInv.parts).map((c) => [c.word, c.status, c.name])).toEqual([
      ["Line", "unknown", "line not known"],
    ]);
  });

  it("names a part by its id when the site has two of its kind, in kind order", () => {
    const line = officeInv.parts.find((p) => p.id === "line1") as HardwarePart;
    const parts = [...officeInv.parts, { ...line, id: "line9", status: "failed" }];
    expect(gearChips(parts).map((c) => c.word)).toEqual([
      "Switch",
      "Line line1",
      "Line line9",
      "UPS",
    ]);
    expect(gearChips(parts)[2]?.name).toBe("line line9 failed");
  });

  it("tags the site's kind, any other kind by its id", () => {
    expect(siteKindTag("office")).toBe("OFFICE");
    expect(siteKindTag("shared")).toBe("SHARED PREMISES");
    expect(siteKindTag("datacentre")).toBe("DATACENTRE");
  });

  it("names the site, its local time, its power when known, where the player is and its gear", () => {
    expect(siteHeadName(office, officeInv, true, clock, false)).toBe(
      "The office, office, 02:00 local, power on, you are here, switch working, line working, UPS working. Opens the Site tab.",
    );
    expect(siteHeadName(colo, coloInv, false, clock, false)).toBe(
      "The colo, shared premises, 02:00 local, line not known. Opens the Site tab.",
    );
  });

  // @test-link [[rule_battery_ends_shown]]
  it("says a battery's end, the server's instant, and opens with Last known when not current", () => {
    const battery: SiteInventory = {
      ...officeInv,
      power: "battery",
      battery_ends: "2027-01-04T01:50:00Z",
    };
    expect(siteHeadName(office, battery, false, clock, true)).toBe(
      "Last known: The office, office, 02:00 local, on battery, runs out at 01:50 UTC, switch working, line working, UPS working. Opens the Site tab.",
    );
  });
});

describe("the location chip", () => {
  const player = uiHardware.player;

  // @test-link [[rule_player_location]]
  it("says elsewhere before the first trip, and opens no site", () => {
    expect(chipWords(player, uiHardware.sites, clock, false)).toEqual({
      where: "elsewhere",
      text: "You: elsewhere",
      name: "You: elsewhere",
      site: null,
    });
  });

  // @test-link [[rule_player_location]]
  it("says a trip and its arrival, the server's instant", () => {
    const trip = { ...player, travelling: "office", arriving: "2027-01-04T01:40:00Z" };
    expect(chipWords(trip, uiHardware.sites, clock, false)).toEqual({
      where: "travelling",
      text: "You: travelling to The office · arrives 01:40",
      name: "You: travelling to The office · arrives 01:40 UTC. Opens the Site tab.",
      site: "office",
    });
    expect(chipWords(trip, uiHardware.sites, clock, true).name).toBe(
      "You: travelling to The office · arrives 01:40 UTC, last known. Opens the Site tab.",
    );
  });

  // @test-link [[rule_player_location]]
  it("says the site the player is on, Last known while not current", () => {
    const on = { ...player, site: "office" };
    const words = chipWords(on, uiHardware.sites, clock, true);
    expect(words.text).toBe("You: at The office");
    expect(words.name).toBe("You: at The office, last known. Opens the Site tab.");
    expect(words.where).toBe("site");
    expect(chipWords(on, uiHardware.sites, clock, false).name).toBe(
      "You: at The office. Opens the Site tab.",
    );
  });

  it("gives the elsewhere span no name of its own, current or not", () => {
    expect(chipWords(player, uiHardware.sites, clock, true).name).toBe("You: elsewhere");
  });
});

describe("a site box", () => {
  const box: MapBox = {
    id: "app",
    kind: "server",
    label: "App server",
    size: { id: "tower-1", vcpu: 4, ram_mb: 16384, disk_gb: 4000, price_per_month: "0.00" },
    action: null,
    metrics: { cpu: null },
  };
  const none = { state: null, rules: [], metrics: {} } as const;
  const array = officeInv.arrays[0];
  const rebuild = {
    kind: "rebuild",
    up_at: "2027-01-04T09:20:00Z",
    started_tick: 60,
    done_tick: 560,
  };

  it("says where it stands", () => {
    const where = { where: "on The office", onSite: true, array };
    expect(boxName(box, { cpu: null }, {}, none, clock, false, where)).toBe(
      "App server, server, on The office, size tower-1, 4 vCPU, 16 GB. CPU no data. No alert.",
    );
    const cloud = { where: "in the cloud", onSite: false, array: undefined };
    expect(boxName(box, { cpu: null }, {}, none, clock, false, cloud)).toMatch(
      /^App server, server, in the cloud, size/,
    );
  });

  it("shows only a known array trouble", () => {
    expect(arrayRow(null, array, clock, 60)).toBeNull();
    expect(arrayRow(null, coloInv.arrays[0], clock, 60)).toBeNull();
    expect(
      arrayRow(null, { box: "app", level: "raid1", state: "degraded", rebuild: null }, clock, 60),
    ).toMatchObject({ words: "△ Array degraded", end: null, sentence: "Array degraded." });
  });

  it("shows the player's rebuild to its end, a known loss outranking it", () => {
    expect(arrayRow(rebuild, array, clock, 100)).toEqual({
      words: "○ Rebuilding",
      short: "○ Rebuild",
      end: "ends 09:20",
      bar: { from: 60, to: 560, at: 100 },
      sentence: "Array rebuilding, ends 09:20 UTC.",
    });
    const lost = { box: "app", level: "raid1", state: "lost", rebuild: null };
    expect(arrayRow(rebuild, lost, clock, 100)?.words).toBe("◆ Array lost");
    expect(arrayRow({ ...rebuild, kind: "boot" }, lost, clock, 100)).toBeNull();
  });

  it("says a rebuild the inventory knows without its end as not known", () => {
    const rebuilding = { box: "app", level: "raid1", state: "rebuilding", rebuild: null };
    expect(arrayRow(null, rebuilding, clock, 100)?.sentence).toBe(
      "Array rebuilding, end not known.",
    );
  });

  it("puts the array's sentence before the alert, Last known while not current", () => {
    const where = { where: "on The office", onSite: true, array };
    const row = arrayRow({ ...rebuild, kind: "reinstall" }, array, clock, 100);
    expect(
      boxName(
        { ...box, action: { ...rebuild, kind: "reinstall" } },
        {},
        {},
        none,
        clock,
        true,
        where,
        row,
      ),
    ).toBe(
      "App server, server, on The office, size tower-1, 4 vCPU, 16 GB. Last known CPU no data. Last known reinstalling, ends 09:20 UTC. No alert.",
    );
  });
});
