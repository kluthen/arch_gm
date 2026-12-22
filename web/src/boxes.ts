// The view's boxes: a box by its id, from a map built once per state, and a
// box's label. One lookup for every screen that names a box.

interface Identified {
  readonly id: string;
}
interface Index<B> {
  readonly length: number;
  readonly byId: ReadonlyMap<string, B>;
}

const indexes = new WeakMap<readonly Identified[], Index<never>>();

/** A box by its id; undefined when the view does not hold it. */
// @spec-link [[rule_ui_holds_no_rule]]
export function boxOf<B extends Identified>(
  view: { readonly boxes: readonly B[] } | null | undefined,
  id: string,
): B | undefined {
  if (view === null || view === undefined) return undefined;
  const boxes = view.boxes;
  let index = indexes.get(boxes) as Index<B> | undefined;
  if (index === undefined || index.length !== boxes.length) {
    index = { length: boxes.length, byId: new Map(boxes.map((b) => [b.id, b])) };
    indexes.set(boxes, index as Index<never>);
  }
  return index.byId.get(id);
}

/** A box's label in the view; its id when the view does not hold it. */
// @spec-link [[rule_ui_holds_no_rule]]
export function boxLabel(
  view: { readonly boxes: readonly (Identified & { readonly label: string })[] } | null | undefined,
  id: string,
): string {
  return boxOf(view, id)?.label ?? id;
}
