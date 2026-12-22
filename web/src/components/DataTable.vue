<script lang="ts">
// The data table (ui_common.css 4.10): the games list, the ledger, the
// cost rows, the alert log, the result's customers, the resize
// comparison. Columns with their heads (a number column right-aligned in
// the data face, a head visually hidden where the design says so), rows
// in the order given, total rows, a selected row marked as a selected box
// is. A cell's value is text the Formats already wrote; null is "⊘ no
// data", never a zero. A cell slot takes what text cannot (a chip, a
// term, buttons). Its accessible name is its caption, or its label.

export interface DataColumn {
  readonly key: string;
  /** The column's head; empty for the row labels' column of a row-headed table. */
  readonly label: string;
  /** A figure: right-aligned, in the data face (td.num). */
  readonly num?: boolean;
  /** The head is read, not shown ("Actions"). */
  readonly hiddenLabel?: boolean;
  /** Classes for the column's cells (".data", ".nowrap", ".ink-1"). */
  readonly cellClass?: string;
}

export interface DataRow {
  readonly key: string;
  readonly cells: Readonly<Record<string, string | number | null>>;
  /** The selected box's row (data-selected). */
  readonly selected?: boolean;
  /** A total row (tr.row-total). */
  readonly total?: boolean;
}
</script>

<script setup lang="ts">
import { messages } from "../messages";

defineOptions({ name: "DataTable" });

defineProps<{
  columns: readonly DataColumn[];
  rows: readonly DataRow[];
  /** The visible caption's words; the caption slot replaces them (a term). */
  caption?: string;
  /** The accessible name of a table with no caption. */
  label?: string;
  /** The column whose cells label their rows (th scope="row"). */
  rowHeader?: string;
}>();

// @spec-link [[rule_no_data_never_looks_like_zero]]
const text = (value: string | number | null | undefined) =>
  value === null ? messages.data.noData : (value ?? "");
</script>

<!-- @spec-link [[rule_no_data_never_looks_like_zero]] -->
<!-- @spec-link [[rule_ui_accessibility]] -->
<template>
  <table class="data-table" :aria-label="caption || $slots.caption ? undefined : label">
    <caption v-if="caption || $slots.caption">
      <slot name="caption">{{ caption }}</slot>
    </caption>
    <thead>
      <tr>
        <template v-for="col in columns" :key="col.key">
          <td v-if="col.key === rowHeader && col.label === ''"></td>
          <th v-else scope="col" :class="{ num: col.num }">
            <span v-if="col.hiddenLabel" class="visually-hidden">{{ col.label }}</span>
            <slot v-else :name="`head-${col.key}`" :column="col">{{ col.label }}</slot>
          </th>
        </template>
      </tr>
    </thead>
    <tbody>
      <tr
        v-for="row in rows"
        :key="row.key"
        :class="{ 'row-total': row.total }"
        :data-selected="row.selected ? 'true' : undefined"
      >
        <template v-for="col in columns" :key="col.key">
          <th v-if="col.key === rowHeader" scope="row" :class="col.cellClass">
            <slot :name="`cell-${col.key}`" :row="row" :value="row.cells[col.key]">{{
              text(row.cells[col.key])
            }}</slot>
          </th>
          <td
            v-else
            :class="[col.cellClass, { num: col.num }]"
            :data-state="row.cells[col.key] === null ? 'nodata' : undefined"
          >
            <slot :name="`cell-${col.key}`" :row="row" :value="row.cells[col.key]">{{
              text(row.cells[col.key])
            }}</slot>
          </td>
        </template>
      </tr>
    </tbody>
  </table>
</template>
