// The game store's v0.5 slices, read from one place: the player view's
// lanes, third parties, each box's capacity and the data it holds by
// name, its disk gauge, and the resize offer's marks, held in the state
// and the listing as the server sent them. Every selector looks a value
// up and derives nothing: a lane's route, a data's label, a disk percent
// and a mark are the server's; a null reading stays null, shown as not
// known, never as zero; no size of a data is ever held (the lanes carry
// no number, and their dots are decorative while `monitored` is false).
// A third party, a box and a data are named by their labels in the view,
// looked up by id; nothing here copies a label.
// @spec-link [[specification_ui_v05_store_slices]]
// @spec-link [[rule_lanes_exist_without_monitoring]]
// @spec-link [[rule_resize_offer_shows_disk_usage]]
// @spec-link [[rule_disk_gauge_host_metric]]
// @spec-link [[rule_dots_decorative_until_monitored]]
// @spec-link [[rule_ui_holds_no_rule]]
import type { Actions, State } from "./api/types.gen";
import { actionsFor } from "./actions";
import type { ActionEntry } from "./stores/game";

type Listing = Actions | null;

export type Lane = NonNullable<State["lanes"]>[number];
export type LaneSource = Lane["source"];
export type RouteStep = Lane["route"][number];
export type ThirdParty = NonNullable<State["third_parties"]>[number];
type StateBox = State["boxes"][number];

/**
 * A data a box holds, by name and never by size. The label is the
 * server's where it sends one (the generated type carries id and name
 * only), and undefined where it does not: the screen then shows the name.
 */
export type BoxData = NonNullable<StateBox["data"]>[number] & { readonly label?: string };

/** The resize offer's disk in use, as the listing's entry sent it. */
export type DiskInUse = NonNullable<ActionEntry["disk_in_use"]>;

/** One size of the resize offer, with the server's mark. */
export type ResizeSize = NonNullable<NonNullable<ActionEntry["params"]["size"]>["values"]>[number];

/** The view's lanes, in the server's order; none on a view without any. */
export function lanes(state: Pick<State, "lanes"> | null): readonly Lane[] {
  return state?.lanes ?? [];
}

/**
 * The lane of a source kind and id: for a segment its journey's id (none
 * for its single journey), for a workload its id in `workload`. Looked up
 * by source kind and id, then by journey or workload.
 */
export function laneOf(
  state: Pick<State, "lanes"> | null,
  source: { readonly kind: LaneSource["kind"]; readonly id: string },
  member?: { readonly journey?: string; readonly workload?: string },
): Lane | undefined {
  return lanes(state).find(
    (lane) =>
      lane.source.kind === source.kind &&
      lane.source.id === source.id &&
      lane.journey === member?.journey &&
      lane.workload === member?.workload,
  );
}

/** The lanes of a traffic source (a segment's journeys, a third party's workloads). */
export function lanesOfSource(
  state: Pick<State, "lanes"> | null,
  source: { readonly kind: LaneSource["kind"]; readonly id: string },
): Lane[] {
  return lanes(state).filter((l) => l.source.kind === source.kind && l.source.id === source.id);
}

/** The lanes whose route calls a box. */
export function lanesOfBox(state: Pick<State, "lanes"> | null, box: string): Lane[] {
  return lanes(state).filter((lane) => lane.route.some((step) => step.box === box));
}

/**
 * The lanes crossing a line: a call whose box is one end and whose
 * `from` is the other, in either order.
 */
export function lanesOfLine(
  state: Pick<State, "lanes"> | null,
  line: { readonly from: string; readonly to: string },
): Lane[] {
  return lanes(state).filter((lane) =>
    lane.route.some(
      (step) =>
        (step.from === line.from && step.box === line.to) ||
        (step.from === line.to && step.box === line.from),
    ),
  );
}

/** A lane's route, in call order (the server's order: depth first, as sent). */
export function routeSteps(lane: Lane): readonly RouteStep[] {
  return lane.route;
}

/** Whether a sensor gives the lane's figures; false while its dots are decorative. */
export function isMonitored(lane: Lane): boolean {
  return lane.monitored;
}

/** The view's third parties, in file order; none on a map without any. */
export function thirdParties(state: Pick<State, "third_parties"> | null): readonly ThirdParty[] {
  return state?.third_parties ?? [];
}

/** A third party by its id; undefined when the view does not hold it. */
export function thirdPartyOf(
  state: Pick<State, "third_parties"> | null,
  id: string,
): ThirdParty | undefined {
  return thirdParties(state).find((t) => t.id === id);
}

function boxOf(state: Pick<State, "boxes"> | null, box: string): StateBox | undefined {
  return state?.boxes.find((b) => b.id === box);
}

/** The data a box holds, by name; none for a box that holds none or an unknown box. */
export function boxData(state: Pick<State, "boxes"> | null, box: string): readonly BoxData[] {
  return boxOf(state, box)?.data ?? [];
}

/** A box's data by its name (`data.<id>`); undefined when the box does not hold it. */
export function dataByName(
  state: Pick<State, "boxes"> | null,
  box: string,
  name: string,
): BoxData | undefined {
  return boxData(state, box).find((d) => d.name === name);
}

/** A box's disk capacity in GB; undefined where the box has no disk gauge. */
export function boxCapacityGb(state: Pick<State, "boxes"> | null, box: string): number | undefined {
  return boxOf(state, box)?.capacity_gb;
}

/**
 * A box's disk reading, a whole percent: null for no data (shown as not
 * known, never as zero), undefined where the box has no disk gauge.
 */
export function boxDiskReading(
  state: Pick<State, "boxes"> | null,
  box: string,
): number | null | undefined {
  const metrics = boxOf(state, box)?.metrics;
  return metrics === undefined || !Object.hasOwn(metrics, "disk") ? undefined : metrics["disk"];
}

/** A box's resize entry in the listing; undefined when none is offered. */
export function resizeEntry(listing: Listing, box: string): ActionEntry | undefined {
  return actionsFor(listing, box)?.find((e) => e.kind === "resize");
}

/**
 * The resize offer's disk in use for a box, as sent; undefined when the
 * box has no disk gauge. Its percent and used GB are null for no data.
 */
export function resizeDiskInUse(listing: Listing, box: string): DiskInUse | undefined {
  return resizeEntry(listing, box)?.disk_in_use;
}

/** The sizes of a box's resize offer, each with the server's `too_small` mark. */
export function resizeSizes(listing: Listing, box: string): readonly ResizeSize[] {
  return resizeEntry(listing, box)?.params["size"]?.values ?? [];
}

/** The sizes the server marked, whose disk cannot hold the box's disk in use. */
export function markedSizes(listing: Listing, box: string): readonly ResizeSize[] {
  return resizeSizes(listing, box).filter((s) => s.too_small === true);
}
