// The condition composer's table (screens/alert-rules, Composing the
// Condition), shared by its unit test (tests/condition.test.ts) and by
// the E2E spec that sends every row to a real server's parser
// (tests/e2e/alerts.spec.ts): each form of v0.1's syntax (MS §14.3), every
// operator, the value as typed and trimmed. The names are the ui-alert
// test scenario's.
import type { GameNames, Op } from "../src/condition";

export const names: GameNames = {
  boxes: [
    { id: "app", label: "App server" },
    { id: "db", label: "Database" },
  ],
  segments: [{ id: "bakeries", label: "Bakeries" }],
  currency: "USD",
};

export interface ConditionCase {
  readonly observable: string;
  readonly op: Op;
  /** The Value field as typed. */
  readonly value: string;
  /** The raw condition sent. */
  readonly condition: string;
  /** The proposed rule id. */
  readonly rule: string;
  /** The condition in words. */
  readonly words: string;
}

export const conditionCases: readonly ConditionCase[] = [
  {
    observable: "app.cpu",
    op: ">",
    value: "80",
    condition: "app.cpu>80",
    rule: "app-cpu-above-80",
    words: "App server CPU is above 80%",
  },
  {
    observable: "db.mem",
    op: ">=",
    value: "90",
    condition: "db.mem>=90",
    rule: "db-mem-at-or-above-90",
    words: "Database memory is at or above 90%",
  },
  {
    observable: "app.cpu",
    op: "<",
    value: " 5 ",
    condition: "app.cpu<5",
    rule: "app-cpu-below-5",
    words: "App server CPU is below 5%",
  },
  {
    observable: "app.mem",
    op: "<=",
    value: "50",
    condition: "app.mem<=50",
    rule: "app-mem-at-or-below-50",
    words: "App server memory is at or below 50%",
  },
  {
    observable: "app.cpu",
    op: "=nodata",
    value: "",
    condition: "app.cpu=nodata",
    rule: "app-cpu-nodata",
    words: "App server CPU has no data",
  },
  {
    observable: "db.mem",
    op: "=nodata",
    value: "80",
    condition: "db.mem=nodata",
    rule: "db-mem-nodata",
    words: "Database memory has no data",
  },
  {
    observable: "customers",
    op: "<",
    value: "9",
    condition: "customers<9",
    rule: "customers-below-9",
    words: "there are fewer than 9 customers",
  },
  {
    observable: "customers",
    op: ">=",
    value: "12",
    condition: "customers>=12",
    rule: "customers-at-or-above-12",
    words: "there are at least 12 customers",
  },
  {
    observable: "bakeries.customers",
    op: "<=",
    value: "8",
    condition: "bakeries.customers<=8",
    rule: "bakeries-customers-at-or-below-8",
    words: "there are at most 8 customers in Bakeries",
  },
  {
    observable: "bakeries.customers",
    op: ">",
    value: "3",
    condition: "bakeries.customers>3",
    rule: "bakeries-customers-above-3",
    words: "there are more than 3 customers in Bakeries",
  },
  {
    observable: "cash",
    op: "<",
    value: "100.00",
    condition: "cash<100.00",
    rule: "cash-below-100",
    words: "cash is below $100.00",
  },
  {
    observable: "mrr",
    op: "<",
    value: "99.50",
    condition: "mrr<99.50",
    rule: "mrr-below-99-50",
    words: "MRR is below $99.50",
  },
  {
    observable: "unbilled",
    op: ">",
    value: "20",
    condition: "unbilled>20",
    rule: "unbilled-above-20",
    words: "unbilled hosting is above $20.00",
  },
  {
    observable: "cash",
    op: "<=",
    value: "1000.5",
    condition: "cash<=1000.5",
    rule: "cash-at-or-below-1000-5",
    words: "cash is at or below $1,000.50",
  },
];
