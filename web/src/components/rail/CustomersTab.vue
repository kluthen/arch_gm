<script setup lang="ts">
// The Customers tab (screens/customers-and-cash): customers in total and
// per segment (its kind, price, MRR, local time and customers won from
// pushes; a contract segment's accounts, active and lost, with their
// outlook), each segment's tickets and the social mentions, MRR, cash and
// the overdraft, each with its history, the bankruptcy sentence, the next
// 30 days and the receivables. Every figure, label, outlook and estimate
// is the state's or the latest frame's, written by the Formats; the panel
// only orders what it shows (accounts by renewal, lost ones by loss,
// invoices by due date) and adds nothing up. Satisfaction is hidden and
// never shown. Opened for a segment activated on the map, the panel
// scrolls that segment to the top at once; a click moves focus to its
// heading, the map's keys leave focus on the map.
// @spec-link [[rule_business_observables_history]]
// @spec-link [[rule_hardware_ledger_entry_kinds]]
// @spec-link [[req_ui_game_screen]]
import { computed, nextTick, onMounted, useId, useTemplateRef, watch } from "vue";
import {
  amount,
  count,
  countOf,
  gameDate,
  invoicingParts,
  localTime,
  signedAmount,
  estimateMark,
  utcOffset,
  wholeNumber,
} from "../../format";
import { useGameScreen, type TabRequest } from "../../gameScreen";
import { fill, messages } from "../../messages";
import { accountOf, segmentMrr, signalValue, type Account } from "../../stores/game";
import { tokenNumber } from "../../tokens";
import HistoryChart from "../HistoryChart.vue";
import TermTip from "../TermTip.vue";
import { historyRead, listsShownInFull, thresholdsFor } from "./business";

const props = defineProps<{ request: TabRequest & { tab: "customers" } }>();

defineOptions({ name: "CustomersTab" });

const m = messages.customers;
const screen = useGameScreen();
const { model, wait, stale } = screen;
const id = useId();
const shown = listsShownInFull(model);

const state = computed(() => model.state);
const currency = computed(() => state.value?.scenario.currency ?? "USD");
const money = (decimal: string) => amount(decimal, currency.value);

/** A list's first rows before "Show all": the design's count; every row when unset. */
function initialOf(token: string): number {
  const n = tokenNumber(token);
  return n > 0 ? n : Number.POSITIVE_INFINITY;
}

/** A chart's read and the player's rules on its observable. */
// @spec-link [[rule_ui_reads_player_view_only]]
function chart(observable: string) {
  return {
    read: historyRead(model.id, observable),
    thresholds: thresholdsFor(model.alerts, observable),
  };
}

const charts = computed(() => ({
  customers: chart("customers"),
  mrr: chart("mrr"),
  cash: chart("cash"),
  social: chart("social"),
}));

/** The observables hello listed: a signal's parts show only for those. */
const listed = computed(() => new Set((model.hello?.observables ?? []).map((o) => o.name)));

/** A signal's latest value in words, or not yet known before a frame carries it. */
// @spec-link [[specification_ui_v03_store_slices]]
function signal(observable: string, named: (n: number) => string, unknown: string) {
  const value = signalValue(model, observable);
  return value === null
    ? { known: false, text: m.notYetKnown, name: unknown }
    : { known: true, text: wholeNumber(value), name: named(value) };
}

// @spec-link [[rule_signals_are_business_observables]]
const social = computed(() =>
  listed.value.has("social")
    ? signal(
        "social",
        (n) => fill(m.socialName, { mentions: countOf(n, "mention") }),
        m.socialUnknown,
      )
    : null,
);

const byInstant = (a: string | undefined, b: string | undefined) =>
  (a === undefined ? Infinity : Date.parse(a)) - (b === undefined ? Infinity : Date.parse(b));

interface AccountLine {
  readonly account: Account;
  readonly users: string;
  readonly value: string;
  readonly term: string;
  readonly invoicing: ReturnType<typeof invoicingParts>;
  readonly outlook: string | null;
}

// @spec-link [[rule_renewal_outlook]]
function accountLine(a: Account): AccountLine {
  const outlook = a.outlook === undefined ? null : (m.outlooks[a.outlook] ?? a.outlook);
  return {
    account: a,
    users: wholeNumber(a.users),
    value: fill(m.contractValueYear, { amount: money(a.contract_value) }),
    term: fill(m.termValue, {
      months: count(a.term_months, m.month, m.months),
      date: a.renewal === undefined ? "" : gameDate(a.renewal),
    }),
    invoicing: invoicingParts(a.invoicing, a.payment_terms_days),
    outlook,
  };
}

function lostLine(a: Account) {
  const cause = a.cause === undefined ? undefined : m.causes[a.cause];
  return {
    account: a,
    lead: fill(m.lostLine, { date: a.lost_at === undefined ? "" : gameDate(a.lost_at) }),
    cause: cause ?? a.cause ?? "",
    known: cause !== undefined,
  };
}

// The segments as the state holds them: its customers follow the frames'
// segments, so a segment agrees with the map and the total.
const segments = computed(() => {
  const s = state.value;
  if (s === null) return [];
  const initial = initialOf("--account-list-initial");
  return s.segments.map((seg) => {
    const contract = seg.kind === "contract";
    const accounts = seg.accounts ?? [];
    const active = accounts
      .filter((a) => a.status !== "lost")
      .sort((a, b) => byInstant(a.renewal, b.renewal))
      .map(accountLine);
    const lost = accounts
      .filter((a) => a.status === "lost")
      .sort((a, b) => byInstant(b.lost_at, a.lost_at))
      .map(lostLine);
    const allActive = shown.has(`accounts-${seg.id}`);
    const allLost = shown.has(`lost-${seg.id}`);
    const tickets = `${seg.id}.tickets`;
    const mrr = segmentMrr(model, seg.id);
    return {
      id: seg.id,
      label: seg.label,
      contract,
      kind: messages.map.segmentKinds[seg.kind] ?? seg.kind,
      customers: contract ? countOf(seg.customers, "account") : wholeNumber(seg.customers),
      customersName: contract
        ? countOf(seg.customers, "account")
        : count(seg.customers, m.customer, m.customersWord),
      price:
        seg.billing_period === "year" && seg.annual_price !== undefined
          ? fill(m.priceYearValue, { amount: money(seg.annual_price) })
          : fill(m.priceValue, { amount: money(seg.price_per_month) }),
      mrr: mrr === null ? messages.data.noData : money(mrr),
      local: fill(m.localValue, {
        time: localTime(s.time, seg.utc_offset),
        offset: utcOffset(seg.utc_offset),
      }),
      wonPush: wholeNumber(seg.won_push),
      active: allActive ? active : active.slice(0, initial),
      activeCount: active.length,
      activeMore: active.length > initial,
      allActive,
      lost: allLost ? lost : lost.slice(0, initial),
      lostCount: lost.length,
      lostMore: lost.length > initial,
      allLost,
      tickets: listed.value.has(tickets)
        ? {
            ...signal(
              tickets,
              (n) => fill(m.ticketsName, { tickets: countOf(n, "ticket") }),
              m.ticketsUnknown,
            ),
            caption: fill(m.ticketsCaption, { segment: seg.label }),
            subject: fill(m.ticketsSubject, { segment: seg.label }),
            ...chart(tickets),
          }
        : null,
      caption: fill(contract ? m.contractCaption : m.segmentCaption, { segment: seg.label }),
      subject: fill(contract ? m.contractSubject : m.segmentSubject, { segment: seg.label }),
      ...chart(`${seg.id}.customers`),
    };
  });
});

/** The panel's first contract segment marks "outlook"; its first account, the account terms. */
const firstContract = computed(() => segments.value.find((s) => s.contract)?.id ?? null);
const firstAccount = computed(() => {
  for (const seg of segments.value) {
    const first = seg.active[0];
    if (first !== undefined) return `${seg.id}/${first.account.id}`;
  }
  return null;
});

function toggle(key: string): void {
  if (shown.has(key)) shown.delete(key);
  else shown.add(key);
}

/** The bound below which cash is bankruptcy: the overdraft as sent, with a minus sign. */
const bankruptcyBound = computed(() => {
  const s = state.value;
  if (s === null) return "";
  const overdraft = s.costs.overdraft;
  return /^0+(?:\.0+)?$/.test(overdraft) ? money(overdraft) : money(`-${overdraft}`);
});

// --- The next 30 days and the receivables ---------------------------------------------

// Each movement's kind in the ledger's words, a service fee's included.
// @spec-link [[rule_cash_timing_in_view]]
const upcoming = computed(() => {
  const rows = state.value?.upcoming ?? [];
  const kinds = messages.costs.kinds;
  return rows.map((u, i) => ({
    key: `${u.date}-${u.kind}-${u.subject}-${i}`,
    date: gameDate(u.date),
    kind: kinds[u.kind] ?? u.kind,
    known: kinds[u.kind] !== undefined,
    label: u.label,
    amount: signedAmount(u.amount, currency.value),
    estimate: estimateMark(u.estimate),
  }));
});
const upcomingInitial = computed(() => initialOf("--upcoming-initial"));
const allUpcoming = computed(() => shown.has("upcoming"));
const upcomingShown = computed(() =>
  allUpcoming.value ? upcoming.value : upcoming.value.slice(0, upcomingInitial.value),
);

// @spec-link [[rule_ui_holds_no_rule]]
// @spec-link [[rule_cash_timing_in_view]]
const receivables = computed(() => {
  const s = state.value;
  if (s === null) return null;
  const invoices = s.receivables.invoices;
  const contracts = s.segments.filter((seg) => seg.kind === "contract");
  if (contracts.length === 0 && invoices.length === 0) return null;
  const several = contracts.length > 1;
  return {
    total: money(s.receivables.total),
    rows: invoices
      .map((inv, i) => ({ inv, i }))
      .sort((a, b) => byInstant(a.inv.due, b.inv.due) || a.i - b.i)
      .map(({ inv, i }) => {
        const account = accountOf(s, inv.segment, inv.account);
        const segment = s.segments.find((seg) => seg.id === inv.segment);
        return {
          key: `${inv.segment}/${inv.account}/${inv.issued}/${i}`,
          account: account?.label ?? inv.account,
          known: account !== undefined,
          segment:
            several && segment !== undefined ? fill(m.inSegment, { segment: segment.label }) : null,
          amount: money(inv.amount),
          issued: gameDate(inv.issued),
          due: gameDate(inv.due),
        };
      }),
  };
});

// --- Opening at a segment -----------------------------------------------------------

const root = useTemplateRef<HTMLElement>("root");

// @spec-link [[ui_game_screen_regions]]
async function open(): Promise<void> {
  await nextTick();
  const scroller = root.value?.closest<HTMLElement>(".layout-rail-scroll") ?? null;
  const wanted = props.request.segment;
  const section =
    wanted === undefined
      ? null
      : (root.value?.querySelector<HTMLElement>(`#${CSS.escape(`segment-${wanted}`)}`) ?? null);
  if (section === null) {
    if (scroller !== null) scroller.scrollTop = 0;
    return;
  }
  if (scroller !== null) {
    scroller.scrollTop +=
      section.getBoundingClientRect().top - scroller.getBoundingClientRect().top;
  }
  if (props.request.activation === "click") {
    section.querySelector<HTMLElement>("h3")?.focus({ preventScroll: true });
  }
}

onMounted(() => void open());
watch(
  () => props.request,
  () => void open(),
);
</script>

<template>
  <div ref="root">
    <section class="panel stack" :aria-labelledby="`${id}-customers`">
      <h2 :id="`${id}-customers`" class="panel-head">
        <span
          ><TermTip term="customer">{{ m.customers }}</TermTip
          ><template v-if="stale">{{ messages.data.lastKnown }}</template></span
        >
        <span
          class="panel-figure"
          data-figure="customers"
          :data-stale="stale ? 'true' : undefined"
          >{{ state ? wholeNumber(state.customers) : messages.data.noData }}</span
        >
      </h2>
      <HistoryChart
        v-if="state"
        :caption="m.customers"
        :subject="m.customersSubject"
        kind="count"
        :read="charts.customers.read"
        :clock="state.time"
        :start="state.start"
        :thresholds="charts.customers.thresholds"
        :stale="stale"
        :wait="wait"
      />
    </section>

    <section class="panel stack-lg" :aria-labelledby="`${id}-segments`">
      <h2 :id="`${id}-segments`" class="panel-head">
        <TermTip term="segment">{{ m.segments }}</TermTip>
      </h2>
      <section
        v-for="seg in segments"
        :id="`segment-${seg.id}`"
        :key="seg.id"
        class="stack"
        :aria-labelledby="`${id}-segment-${seg.id}`"
      >
        <div class="spread">
          <div>
            <h3 :id="`${id}-segment-${seg.id}`" class="section-title" tabindex="-1">
              {{ seg.label }}
            </h3>
            <span class="kind-tag" data-part="kind">{{ seg.kind }}</span>
          </div>
          <span
            class="panel-figure"
            :data-figure="`segment-${seg.id}`"
            :data-stale="stale ? 'true' : undefined"
            :aria-label="seg.customersName"
            >{{ seg.customers }}</span
          >
        </div>
        <dl class="facts data">
          <template v-if="!seg.contract">
            <dt>{{ m.price }}</dt>
            <dd data-fact="price">{{ seg.price }}</dd>
          </template>
          <dt>{{ m.segmentMrr }}</dt>
          <dd data-fact="mrr">
            {{ seg.mrr }}<template v-if="stale">{{ messages.data.lastKnown }}</template>
          </dd>
          <dt>{{ m.localTime }}</dt>
          <dd data-fact="local-time">{{ seg.local }}</dd>
          <template v-if="!seg.contract">
            <dt>{{ m.wonPush }}</dt>
            <dd data-fact="won-push">{{ seg.wonPush }}</dd>
          </template>
        </dl>

        <div v-if="seg.contract" class="stack" data-part="accounts">
          <h4 class="bold">
            <TermTip term="account">{{ m.accounts }}</TermTip>
          </h4>
          <p class="field-hint">
            {{ m.accountsHintBefore
            }}<TermTip v-if="firstContract === seg.id" term="outlook">{{
              m.accountsHintTerm
            }}</TermTip
            ><template v-else>{{ m.accountsHintTerm }}</template
            >{{ m.accountsHintAfter }}
          </p>
          <p v-if="seg.activeCount === 0" class="ink-2" data-part="no-account">
            {{ seg.lostCount === 0 ? m.noAccounts : m.noActiveAccount }}
          </p>
          <ul v-else :id="`accounts-${seg.id}`" class="account-list">
            <li
              v-for="a in seg.active"
              :key="a.account.id"
              class="account-item"
              :data-account="a.account.id"
            >
              <div class="spread">
                <span class="account-name">{{ a.account.label }}</span>
                <span
                  v-if="a.outlook !== null"
                  class="chip"
                  :class="a.account.outlook === 'at_risk' ? 'chip-warn' : 'chip-info'"
                  data-part="outlook"
                  ><span class="visually-hidden">{{ m.outlookName }}</span
                  >{{ a.outlook }}</span
                >
              </div>
              <dl class="facts data">
                <template v-if="firstAccount === `${seg.id}/${a.account.id}`">
                  <dt>
                    <TermTip term="user">{{ m.users }}</TermTip>
                  </dt>
                  <dd data-fact="users">{{ a.users }}</dd>
                  <dt>
                    <TermTip term="contract value">{{ m.contractValue }}</TermTip>
                  </dt>
                  <dd data-fact="contract-value">{{ a.value }}</dd>
                  <dt>
                    <TermTip term="term">{{ m.term }}</TermTip>
                  </dt>
                  <dd data-fact="term">{{ a.term }}</dd>
                  <dt>
                    <TermTip term="invoice">{{ m.invoicing }}</TermTip>
                  </dt>
                  <dd data-fact="invoicing">
                    {{ a.invoicing.lead
                    }}<span v-if="!a.invoicing.known" class="data">{{ a.invoicing.invoicing }}</span
                    ><template v-else>{{ a.invoicing.invoicing }}</template
                    >{{ a.invoicing.between
                    }}<TermTip term="payment terms">{{ a.invoicing.terms }}</TermTip
                    >{{ a.invoicing.tail }}
                  </dd>
                </template>
                <template v-else>
                  <dt>{{ m.users }}</dt>
                  <dd data-fact="users">{{ a.users }}</dd>
                  <dt>{{ m.contractValue }}</dt>
                  <dd data-fact="contract-value">{{ a.value }}</dd>
                  <dt>{{ m.term }}</dt>
                  <dd data-fact="term">{{ a.term }}</dd>
                  <dt>{{ m.invoicing }}</dt>
                  <dd data-fact="invoicing">
                    {{ a.invoicing.lead
                    }}<span v-if="!a.invoicing.known" class="data">{{ a.invoicing.invoicing }}</span
                    ><template v-else>{{ a.invoicing.invoicing }}</template
                    >{{ a.invoicing.between }}{{ a.invoicing.terms }}{{ a.invoicing.tail }}
                  </dd>
                </template>
              </dl>
            </li>
          </ul>
          <button
            v-if="seg.activeMore"
            type="button"
            class="btn btn-quiet btn-sm"
            data-part="show-all"
            :aria-expanded="seg.allActive ? 'true' : 'false'"
            :aria-controls="`accounts-${seg.id}`"
            @click="toggle(`accounts-${seg.id}`)"
          >
            {{ seg.allActive ? m.showFewer : fill(m.showAllAccounts, { n: seg.activeCount }) }}
          </button>
          <div v-if="seg.lostCount > 0" class="stack" data-part="lost-accounts">
            <h5 class="caps ink-3">{{ m.lost }}</h5>
            <ul :id="`lost-accounts-${seg.id}`" class="account-list">
              <li
                v-for="l in seg.lost"
                :key="l.account.id"
                class="account-item account-lost"
                :data-account="l.account.id"
              >
                <span class="account-name">{{ l.account.label }}</span>
                <p class="account-loss">
                  {{ l.lead }}<span v-if="!l.known" class="data">{{ l.cause }}</span
                  ><template v-else>{{ l.cause }}</template>
                </p>
              </li>
            </ul>
            <button
              v-if="seg.lostMore"
              type="button"
              class="btn btn-quiet btn-sm"
              data-part="show-all-lost"
              :aria-expanded="seg.allLost ? 'true' : 'false'"
              :aria-controls="`lost-accounts-${seg.id}`"
              @click="toggle(`lost-${seg.id}`)"
            >
              {{ seg.allLost ? m.showFewer : fill(m.showAllLost, { n: seg.lostCount }) }}
            </button>
          </div>
        </div>

        <div v-if="seg.tickets" class="stack" data-part="tickets">
          <div class="spread">
            <span class="text-sm"
              ><TermTip term="support ticket">{{ m.tickets }}</TermTip
              >{{ m.ticketsRest
              }}<template v-if="stale && seg.tickets.known">{{
                messages.data.lastKnown
              }}</template></span
            >
            <span
              class="panel-figure"
              :data-figure="`tickets-${seg.id}`"
              :data-unknown="seg.tickets.known ? undefined : 'true'"
              :data-stale="stale && seg.tickets.known ? 'true' : undefined"
              :aria-label="seg.tickets.name"
              >{{ seg.tickets.text }}</span
            >
          </div>
          <HistoryChart
            v-if="state"
            :caption="seg.tickets.caption"
            :subject="seg.tickets.subject"
            kind="count"
            :read="seg.tickets.read"
            :clock="state.time"
            :start="state.start"
            :thresholds="seg.tickets.thresholds"
            :stale="stale"
            :wait="wait"
          />
        </div>

        <HistoryChart
          v-if="state"
          :caption="seg.caption"
          :subject="seg.subject"
          kind="count"
          :read="seg.read"
          :clock="state.time"
          :start="state.start"
          :thresholds="seg.thresholds"
          :stale="stale"
          :wait="wait"
        />
      </section>
    </section>

    <section v-if="social" class="panel stack" :aria-labelledby="`${id}-social`">
      <h2 :id="`${id}-social`" class="panel-head">
        <span
          ><TermTip term="social mentions, social spike">{{ m.social }}</TermTip
          ><template v-if="stale && social.known">{{ messages.data.lastKnown }}</template></span
        >
        <span
          class="panel-figure"
          data-figure="social"
          :data-unknown="social.known ? undefined : 'true'"
          :data-stale="stale && social.known ? 'true' : undefined"
          :aria-label="social.name"
          >{{ social.text }}</span
        >
      </h2>
      <p class="field-hint">{{ m.socialHint }}</p>
      <HistoryChart
        v-if="state"
        :caption="m.socialCaption"
        :subject="m.socialSubject"
        kind="count"
        :read="charts.social.read"
        :clock="state.time"
        :start="state.start"
        :thresholds="charts.social.thresholds"
        :stale="stale"
        :wait="wait"
      />
    </section>

    <section class="panel stack" :aria-labelledby="`${id}-mrr`">
      <h2 :id="`${id}-mrr`" class="panel-head">
        <span
          ><TermTip term="MRR">{{ m.mrr }}</TermTip
          ><template v-if="stale">{{ messages.data.lastKnown }}</template></span
        >
        <span class="panel-figure" data-figure="mrr" :data-stale="stale ? 'true' : undefined">{{
          state ? money(state.mrr) : messages.data.noData
        }}</span>
      </h2>
      <HistoryChart
        v-if="state"
        :caption="m.mrr"
        :subject="m.mrr"
        kind="money"
        :currency="currency"
        :read="charts.mrr.read"
        :clock="state.time"
        :start="state.start"
        :thresholds="charts.mrr.thresholds"
        :stale="stale"
        :wait="wait"
      />
    </section>

    <section class="panel stack" :aria-labelledby="`${id}-cash`">
      <h2 :id="`${id}-cash`" class="panel-head">
        <span
          ><TermTip term="cash">{{ m.cash }}</TermTip
          ><template v-if="stale">{{ messages.data.lastKnown }}</template></span
        >
        <span class="panel-figure" data-figure="cash" :data-stale="stale ? 'true' : undefined">{{
          state ? money(state.cash) : messages.data.noData
        }}</span>
      </h2>
      <dl class="facts data">
        <dt>
          <TermTip term="overdraft">{{ m.overdraft }}</TermTip>
        </dt>
        <dd data-fact="overdraft">
          {{ state ? money(state.costs.overdraft) : messages.data.noData }}
        </dd>
      </dl>
      <p v-if="state" class="field-hint" data-part="bankruptcy">
        <TermTip term="bankruptcy">{{ m.bankruptcy }}</TermTip>{{
          fill(m.bankruptcyRest, { bound: bankruptcyBound })
        }}
      </p>
      <HistoryChart
        v-if="state"
        :caption="m.cash"
        :subject="m.cashSubject"
        kind="money"
        :currency="currency"
        :read="charts.cash.read"
        :clock="state.time"
        :start="state.start"
        :thresholds="charts.cash.thresholds"
        :stale="stale"
        :wait="wait"
      />
    </section>

    <section v-if="state" class="panel stack" :aria-labelledby="`${id}-upcoming`">
      <h2 :id="`${id}-upcoming`" class="panel-head">{{ m.upcoming }}</h2>
      <p class="field-hint">
        {{ m.upcomingHintBefore }}<TermTip term="estimate">{{ m.upcomingHintTerm }}</TermTip
        >{{ m.upcomingHintAfter }}
      </p>
      <p v-if="upcoming.length === 0" class="empty-state">{{ m.upcomingEmpty }}</p>
      <template v-else>
        <table
          :id="`${id}-upcoming-table`"
          class="data-table"
          data-table="upcoming"
          :aria-labelledby="`${id}-upcoming`"
        >
          <thead>
            <tr>
              <th scope="col">{{ m.date }}</th>
              <th scope="col">{{ m.movement }}</th>
              <th scope="col" class="num">{{ m.amount }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="u in upcomingShown" :key="u.key">
              <td class="nowrap">{{ u.date }}</td>
              <td>
                <span v-if="!u.known" class="data">{{ u.kind }}</span><template v-else>{{
                  u.kind
                }}</template
                >{{ m.movementSep }}{{ u.label }}
              </td>
              <td class="num nowrap">
                {{ u.amount }}{{ u.estimate === null ? "" : " "
                }}<span v-if="u.estimate !== null" class="estimate">{{ u.estimate }}</span>
              </td>
            </tr>
          </tbody>
        </table>
        <button
          v-if="upcoming.length > upcomingInitial"
          type="button"
          class="btn btn-quiet btn-sm"
          data-part="show-all-upcoming"
          :aria-expanded="allUpcoming ? 'true' : 'false'"
          :aria-controls="`${id}-upcoming-table`"
          @click="toggle('upcoming')"
        >
          {{ allUpcoming ? m.showFewer : fill(m.showAllMovements, { n: upcoming.length }) }}
        </button>
      </template>
    </section>

    <section v-if="receivables" class="panel stack" :aria-labelledby="`${id}-receivables`">
      <h2 :id="`${id}-receivables`" class="panel-head">
        <span
          ><TermTip term="receivable">{{ m.receivables }}</TermTip
          ><template v-if="stale">{{ messages.data.lastKnown }}</template></span
        >
        <span
          class="panel-figure"
          data-figure="receivables"
          :data-stale="stale ? 'true' : undefined"
          >{{ receivables.total }}</span
        >
      </h2>
      <p v-if="receivables.rows.length === 0" class="empty-state">{{ m.receivablesEmpty }}</p>
      <table
        v-else
        class="data-table"
        data-table="receivables"
        :aria-labelledby="`${id}-receivables`"
      >
        <thead>
          <tr>
            <th scope="col">{{ m.account }}</th>
            <th scope="col" class="num">{{ m.amount }}</th>
            <th scope="col">{{ m.issued }}</th>
            <th scope="col">{{ m.due }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="r in receivables.rows" :key="r.key">
            <td>
              <span v-if="!r.known" class="data">{{ r.account }}</span><template v-else>{{
                r.account
              }}</template
              ><span v-if="r.segment !== null" class="ink-2">{{ r.segment }}</span>
            </td>
            <td class="num">{{ r.amount }}</td>
            <td class="nowrap">{{ r.issued }}</td>
            <td class="nowrap">{{ r.due }}</td>
          </tr>
        </tbody>
      </table>
    </section>
  </div>
</template>
