// A box's words for the kinds v0.5 adds (screens/game, Map: Kind tag; Size
// line; Box accessible name): object storage in the cloud, a NAS on a site,
// and the DISK gauge in a box's name.
// @test-link [[specification_ui_map_layout_inputs]]
// @test-link [[rule_disk_gauge_host_metric]]
import { describe, expect, it } from "vitest";
import {
  boxName,
  capacityText,
  kindWord,
  priceLine,
  sizeWords,
  type BoxAlerts,
  type MapBox,
} from "../src/components/map/Box.vue";
import { uiMoreBoxes } from "./ui-more-boxes";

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
