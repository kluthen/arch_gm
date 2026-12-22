// The game store's v0.5 slices on ui-more-boxes's view (lanes.ts): each
// selector looks the server's values up and fills nothing in; a null
// reading stays null, never zero; a view without lanes, third parties or
// data reads as in v0.4.
// @test-link [[specification_ui_v05_store_slices]]
import { describe, expect, it } from "vitest";
import type { State } from "../src/api/types.gen";
import {
  boxCapacityGb,
  boxData,
  boxDiskReading,
  dataByName,
  isMonitored,
  laneOf,
  lanes,
  lanesOfBox,
  lanesOfLine,
  lanesOfSource,
  markedSizes,
  resizeDiskInUse,
  resizeSizes,
  routeSteps,
  thirdPartyOf,
  thirdParties,
} from "../src/lanes";
import { uiMoreBoxes, uiMoreBoxesListing } from "./ui-more-boxes";

const state = uiMoreBoxes;
const listing = uiMoreBoxesListing;

describe("the lane selectors on ui-more-boxes", () => {
  // @test-link [[rule_lanes_exist_without_monitoring]]
  // @test-link [[rule_dots_decorative_until_monitored]]
  it("give every lane as sent, none monitored", () => {
    expect(lanes(state).length).toBe(8);
    expect(lanes(state).some(isMonitored)).toBe(false);
  });

  // @test-link [[rule_lanes_exist_without_monitoring]]
  it("find a segment's journey by source and journey id", () => {
    const lane = laneOf(state, { kind: "segment", id: "bakeries" }, { journey: "checkout" });
    expect(lane?.label).toBe("Checkout");
    expect(routeSteps(lane!).map((s) => s.box)).toEqual([
      "api-gateway-1",
      "service-a-1",
      "db-auth-1",
      "service-b-1",
      "db-main-1",
    ]);
  });

  it("find a workload's lane, internal or from a third party", () => {
    expect(
      laneOf(state, { kind: "internal", id: "nightly-batch" }, { workload: "nightly-batch" }),
    ).toBeDefined();
    const hook = laneOf(
      state,
      { kind: "third_party", id: "payment-provider" },
      {
        workload: "webhooks",
      },
    );
    expect(hook?.route[0]).toMatchObject({ box: "api-gateway-1", from: "payment-provider" });
  });

  it("give none for a lane the view does not hold", () => {
    expect(laneOf(state, { kind: "segment", id: "nobody" })).toBeUndefined();
    expect(laneOf(state, { kind: "segment", id: "bakeries" }, { journey: "nope" })).toBeUndefined();
  });

  it("give a source's lanes", () => {
    expect(lanesOfSource(state, { kind: "segment", id: "bakeries" }).length).toBe(3);
    expect(lanesOfSource(state, { kind: "third_party", id: "payment-provider" }).length).toBe(1);
  });

  it("give the lanes calling a box, and crossing a line in either direction", () => {
    expect(lanesOfBox(state, "assets-1").length).toBe(1);
    expect(lanesOfBox(state, "db-main-1").length).toBe(4);
    const ends = { from: "service-b-1", to: "db-main-1" };
    expect(lanesOfLine(state, ends).length).toBe(1);
    expect(lanesOfLine(state, { from: ends.to, to: ends.from })).toEqual(lanesOfLine(state, ends));
    expect(lanesOfLine(state, { from: "assets-1", to: "db-main-1" })).toEqual([]);
  });
});

describe("the third parties and data on ui-more-boxes", () => {
  it("give the third parties, each by its id", () => {
    expect(thirdParties(state)).toEqual([{ id: "payment-provider", label: "Payment provider" }]);
    expect(thirdPartyOf(state, "payment-provider")?.label).toBe("Payment provider");
    expect(thirdPartyOf(state, "other")).toBeUndefined();
  });

  it("give a box's data by name, and no size", () => {
    expect(boxData(state, "db-main-1")).toEqual([
      { id: "orders", name: "data.orders", label: "orders" },
    ]);
    expect(dataByName(state, "db-main-1", "data.orders")?.id).toBe("orders");
    expect(dataByName(state, "db-main-1", "data.accounts")).toBeUndefined();
    expect(boxData(state, "assets-1")).toEqual([]);
    expect(boxData(state, "nobody")).toEqual([]);
    expect(JSON.stringify(boxData(state, "db-main-1"))).not.toMatch(/gb|size/);
  });

  // @test-link [[rule_disk_gauge_host_metric]]
  it("give a box's capacity and disk reading as sent", () => {
    expect(boxCapacityGb(state, "db-main-1")).toBe(100);
    expect(boxCapacityGb(state, "nas-1")).toBe(4000);
    expect(boxDiskReading(state, "db-main-1")).toBe(50);
    expect(boxDiskReading(state, "nas-1")).toBe(0);
  });

  it("leave a box without a disk gauge undefined, and no data null, never zero", () => {
    expect(boxCapacityGb(state, "service-a-1")).toBeUndefined();
    expect(boxDiskReading(state, "service-a-1")).toBeUndefined();
    const down: Pick<State, "boxes"> = {
      boxes: state.boxes.map((b) =>
        b.id === "db-main-1" ? { ...b, metrics: { ...b.metrics, disk: null } } : b,
      ),
    };
    expect(boxDiskReading(down, "db-main-1")).toBeNull();
  });
});

describe("the resize offer on ui-more-boxes", () => {
  it("gives the disk in use as sent", () => {
    expect(resizeDiskInUse(listing, "db-main-1")).toEqual({
      percent: 50,
      used_gb: 50,
      disk_gb: 100,
    });
    expect(resizeDiskInUse(listing, "api-gateway-1")).toBeUndefined();
  });

  // @test-link [[rule_resize_offer_shows_disk_usage]]
  it("marks the sizes the server marked, and no other", () => {
    expect(resizeSizes(listing, "db-main-1").map((s) => s.id)).toEqual(["db-1", "db-3"]);
    expect(markedSizes(listing, "db-main-1").map((s) => s.id)).toEqual(["db-1"]);
    expect(markedSizes(listing, "db-auth-1")).toEqual([]);
    expect(markedSizes(listing, "api-gateway-1")).toEqual([]);
  });

  it("gives nothing for a box with no resize entry or no listing", () => {
    expect(resizeSizes(listing, "nobody")).toEqual([]);
    expect(resizeSizes(null, "db-main-1")).toEqual([]);
    expect(resizeDiskInUse(null, "db-main-1")).toBeUndefined();
  });

  // @test-link [[rule_resize_offer_shows_disk_usage]]
  it("marks nothing where the reading is no data", () => {
    const entry = listing.actions.find((a) => a.target === "db-auth-1")!;
    const noData = {
      ...listing,
      actions: [
        {
          ...entry,
          disk_in_use: { percent: null, used_gb: null, disk_gb: 100 },
        },
      ],
    };
    expect(resizeDiskInUse(noData, "db-auth-1")?.percent).toBeNull();
    expect(markedSizes(noData, "db-auth-1")).toEqual([]);
  });
});

describe("a view without v0.5's slices", () => {
  const old: Pick<State, "lanes" | "third_parties" | "boxes"> = { boxes: [] };

  it("holds none and reads as before", () => {
    expect(lanes(old)).toEqual([]);
    expect(lanes(null)).toEqual([]);
    expect(thirdParties(old)).toEqual([]);
    expect(thirdParties(null)).toEqual([]);
    expect(boxData(null, "b")).toEqual([]);
    expect(boxDiskReading(old, "b")).toBeUndefined();
  });
});
