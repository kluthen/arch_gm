// A box's words for the kinds v0.5 adds (screens/game, Map: Kind tag; Size
// line; Box accessible name): object storage in the cloud, a NAS on a site,
// and the DISK gauge in a box's name.
import { describe, expect, it } from "vitest";
import {
  boxName,
  capacityText,
  kindWord,
  priceLine,
  restoreRow,
  sizeWords,
  type BoxAlerts,
  type MapBox,
} from "../src/components/map/Box.vue";
import { uiMoreBoxes } from "./ui-more-boxes";

// @test-link [[specification_ui_map_layout_inputs]]
const none: BoxAlerts = { state: null, rules: [], metrics: {} };
const box = (id: string): MapBox => {
  const found = uiMoreBoxes.boxes.find((b) => b.id === id);
  expect(found).toBeDefined();
  return found as MapBox;
};

describe("a box's kind and size", () => {
  it("tags object storage by where it stands", () => {
    expect(kindWord("object_storage", false).toUpperCase()).toBe("OBJECT STORAGE");
    expect(kindWord("object_storage", true).toUpperCase()).toBe("NAS");
    expect(kindWord("server", false)).toBe("server");
  });

  it("gives cloud object storage its price, and a NAS its size and capacity", () => {
    const price = priceLine("$", "0.023");
    expect(price).toBe("$0.023 per GB-month");
    expect(sizeWords(box("assets-1"), { onSite: false, price })).toBe(price);
    expect(sizeWords(box("nas-1"), { onSite: true, price: null })).toBe("nas-1 · 4 TB");
    expect(capacityText(500)).toBe("500 GB");
  });
});

describe("a box's accessible name", () => {
  it("names a cloud object storage with its price, not monitored", () => {
    const assets = { ...box("assets-1"), metrics: {} };
    const site = { where: "in the cloud", onSite: false, array: undefined };
    expect(
      boxName(assets, {}, {}, none, "2027-01-04T00:00:00Z", false, site, null, {
        onSite: false,
        price: "$0.023 per GB-month",
      }),
    ).toBe(
      "Catalogue images, object storage, in the cloud, $0.023 per GB-month. Not monitored. No alert.",
    );
  });

  // @test-link [[rule_disk_gauge_host_metric]]
  it("names a NAS on its site, with its disk gauge", () => {
    const site = { where: "on The office", onSite: true, array: undefined };
    const name = boxName(
      box("nas-1"),
      { disk: { last: 40, min: 40, max: 40, samples: 1, nodata_minutes: 0 } },
      {},
      none,
      "2027-01-04T00:00:00Z",
      false,
      site,
      null,
      { onSite: true, price: null },
    );
    expect(name).toContain("Office NAS, NAS, on The office, size nas-1, 4 TB.");
    expect(name).toContain("DISK 40%, range 40 to 40%.");
  });
});

// A restore, a test or a partial restore writing into a box (screens/game,
// Map: Restore row): the backup tool's report, its end the server's
// projection marked "≈", no end while paused and never why, the bar its own
// progress and never a share of time.
describe("a box's restore row", () => {
  const clock = "2027-02-08T10:42:00Z";
  const end = "2027-02-08T14:20:00Z";

  it("words a restore, a partial restore and a test with their end, and the Projection forms", () => {
    const full = restoreRow({ kind: "restore", paused: false, progress: 0.45, end }, clock);
    expect(full.words).toBe("○ Restoring");
    expect(full.said).toBe("Restoring");
    expect(full.short).toBe("○ Restore");
    expect(full.end).toBe(" · ≈ ends 14:20");
    expect(full.joined).toBe(true);
    expect(full.bar).toEqual({ from: 0, to: 1, at: 0.45 });
    expect(full.sentence).toBe("Restoring, 45%, expected end about 14:20 UTC.");
    const partial = restoreRow({ kind: "partial", paused: false, progress: 0.1, end }, clock);
    expect([partial.words, partial.short]).toEqual(["○ Partial restore", "○ Partial"]);
    const test = restoreRow({ kind: "test", paused: false, progress: 0.1, end }, clock);
    expect([test.words, test.short]).toEqual(["○ Testing a copy", "○ Test"]);
    expect(restoreRow({ kind: "image", paused: false, progress: 0, end }, clock).words).toBe(
      "○ Restoring",
    );
  });

  it("says no end while paused, whatever the server's figure, and never why", () => {
    expect(restoreRow({ kind: "restore", paused: true, progress: 0.45, end }, clock)).toMatchObject(
      {
        words: "○ Restore paused",
        end: null,
        bar: { at: 0.45 },
      },
    );
    expect(restoreRow({ kind: "partial", paused: true, progress: 0.2, end }, clock).words).toBe(
      "○ Partial restore paused",
    );
    expect(restoreRow({ kind: "test", paused: true, progress: 0.2, end }, clock).words).toBe(
      "○ Test paused",
    );
    const said = (kind: "restore" | "partial" | "test", paused: boolean) =>
      restoreRow({ kind, paused, progress: 0.2, end }, clock).said;
    expect([
      said("restore", false),
      said("partial", false),
      said("test", false),
      said("restore", true),
      said("partial", true),
      said("test", true),
    ]).toEqual([
      "Restoring",
      "Partial restore",
      "Testing a copy",
      "Restore paused",
      "Partial restore paused",
      "Test paused",
    ]);
  });

  it("stops after the words when the server gives no end", () => {
    const row = restoreRow({ kind: "restore", paused: false, progress: 0.3, end: null }, clock);
    expect(row.end).toBeNull();
    expect(row.sentence).toBe("Restoring, 30%.");
  });
});
