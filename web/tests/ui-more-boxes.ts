// ui-more-boxes's player view an hour in (testdata/scenarios/ui/ui-more-boxes,
// as archgm author state --json and author actions --json print it after
// author advance 1h): its lanes (all decorative, none monitored), its third
// party, the boxes with their capacity, data names and disk readings, and
// the resize entries of the listing with their disk in use and marks. The
// lanes-store tests read the v0.5 slices from it. A box's data carries no
// label here: the server sends none yet.
import type { Actions, State } from "../src/api/types.gen";

/** The view's v0.5 slices. */
export const uiMoreBoxes: Required<Pick<State, "lanes" | "third_parties" | "boxes">> = {
  lanes: [
    {
      source: {
        kind: "segment",
        id: "bakeries",
        label: "Bakeries",
      },
      journey: "login",
      label: "Log in",
      route: [
        {
          step: "api-gateway-1",
          box: "api-gateway-1",
          from: "bakeries",
          depth: 0,
        },
        {
          step: "db-auth-1",
          box: "db-auth-1",
          from: "api-gateway-1",
          depth: 1,
        },
      ],
      monitored: false,
    },
    {
      source: {
        kind: "segment",
        id: "bakeries",
        label: "Bakeries",
      },
      journey: "checkout",
      label: "Checkout",
      route: [
        {
          step: "api-gateway-1",
          box: "api-gateway-1",
          from: "bakeries",
          depth: 0,
        },
        {
          step: "service-a-1",
          box: "service-a-1",
          from: "api-gateway-1",
          depth: 1,
        },
        {
          step: "db-auth-1",
          box: "db-auth-1",
          from: "service-a-1",
          depth: 2,
        },
        {
          step: "service-b-1",
          box: "service-b-1",
          from: "api-gateway-1",
          depth: 1,
        },
        {
          step: "db-main-1",
          box: "db-main-1",
          from: "service-b-1",
          depth: 2,
        },
      ],
      monitored: false,
    },
    {
      source: {
        kind: "segment",
        id: "bakeries",
        label: "Bakeries",
      },
      journey: "images",
      label: "Catalogue images",
      route: [
        {
          step: "assets-1",
          box: "assets-1",
          from: "bakeries",
          depth: 0,
        },
      ],
      monitored: false,
    },
    {
      source: {
        kind: "segment",
        id: "firms",
        label: "Accounting firms",
      },
      journey: "login",
      label: "Log in",
      route: [
        {
          step: "api-gateway-1",
          box: "api-gateway-1",
          from: "firms",
          depth: 0,
        },
        {
          step: "db-auth-1",
          box: "db-auth-1",
          from: "api-gateway-1",
          depth: 1,
        },
      ],
      monitored: false,
    },
    {
      source: {
        kind: "segment",
        id: "firms",
        label: "Accounting firms",
      },
      journey: "reports",
      label: "Reports",
      route: [
        {
          step: "api-gateway-1",
          box: "api-gateway-1",
          from: "firms",
          depth: 0,
        },
        {
          step: "service-c-1",
          box: "service-c-1",
          from: "api-gateway-1",
          depth: 1,
        },
        {
          step: "db-main-1",
          box: "db-main-1",
          from: "service-c-1",
          depth: 2,
        },
      ],
      monitored: false,
    },
    {
      source: {
        kind: "internal",
        id: "nightly-batch",
        label: "Nightly invoice run",
      },
      workload: "nightly-batch",
      label: "Nightly invoice run",
      route: [
        {
          step: "db-main-1",
          box: "db-main-1",
          depth: 0,
        },
      ],
      monitored: false,
    },
    {
      source: {
        kind: "internal",
        id: "nightly-export",
        label: "Nightly export",
      },
      workload: "nightly-export",
      label: "Nightly export",
      route: [
        {
          step: "service-b-1",
          box: "service-b-1",
          depth: 0,
        },
        {
          step: "nas-1",
          box: "nas-1",
          from: "service-b-1",
          depth: 1,
        },
      ],
      monitored: false,
    },
    {
      source: {
        kind: "third_party",
        id: "payment-provider",
        label: "Payment provider",
      },
      workload: "webhooks",
      label: "Inbound events",
      route: [
        {
          step: "api-gateway-1",
          box: "api-gateway-1",
          from: "payment-provider",
          depth: 0,
        },
        {
          step: "service-c-1",
          box: "service-c-1",
          from: "api-gateway-1",
          depth: 1,
        },
        {
          step: "db-main-1",
          box: "db-main-1",
          from: "service-c-1",
          depth: 2,
        },
      ],
      monitored: false,
    },
  ],
  third_parties: [
    {
      id: "payment-provider",
      label: "Payment provider",
    },
  ],
  boxes: [
    {
      id: "api-gateway-1",
      kind: "server",
      label: "API gateway",
      size: {
        id: "vm-1",
        vcpu: 1,
        ram_mb: 2048,
        disk_gb: 40,
        price_per_month: "15.00",
      },
      action: null,
      metrics: {
        cpu: 0,
        mem: 25,
      },
    },
    {
      id: "service-a-1",
      kind: "server",
      label: "Auth service",
      size: {
        id: "vm-1",
        vcpu: 1,
        ram_mb: 2048,
        disk_gb: 40,
        price_per_month: "15.00",
      },
      action: null,
      metrics: {
        cpu: 0,
        mem: 25,
      },
    },
    {
      id: "service-b-1",
      kind: "server",
      label: "Invoices",
      size: {
        id: "vm-1",
        vcpu: 1,
        ram_mb: 2048,
        disk_gb: 40,
        price_per_month: "15.00",
      },
      action: null,
      metrics: {
        cpu: 1,
        mem: 25,
      },
    },
    {
      id: "service-c-1",
      kind: "server",
      label: "Payments",
      size: {
        id: "vm-1",
        vcpu: 1,
        ram_mb: 2048,
        disk_gb: 40,
        price_per_month: "15.00",
      },
      action: null,
      metrics: {
        cpu: 0,
        mem: 25,
      },
    },
    {
      id: "db-main-1",
      kind: "database",
      label: "Main database",
      size: {
        id: "db-2",
        vcpu: 2,
        ram_mb: 4096,
        disk_gb: 100,
        price_per_month: "50.00",
      },
      action: null,
      metrics: {
        cpu: 0,
        disk: 50,
        mem: 13,
      },
      capacity_gb: 100,
      data: [
        {
          id: "orders",
          name: "data.orders",
        },
      ],
    },
    {
      id: "db-auth-1",
      kind: "database",
      label: "Auth database",
      size: {
        id: "db-2",
        vcpu: 2,
        ram_mb: 4096,
        disk_gb: 100,
        price_per_month: "50.00",
      },
      action: null,
      metrics: {
        cpu: 0,
        disk: 2,
        mem: 13,
      },
      capacity_gb: 100,
      data: [
        {
          id: "accounts",
          name: "data.accounts",
        },
      ],
    },
    {
      id: "assets-1",
      kind: "object_storage",
      label: "Catalogue images",
      size: {
        id: "s3-std",
        vcpu: 0,
        ram_mb: 0,
        disk_gb: 0,
        price_per_month: "0.00",
      },
      action: null,
      metrics: {
        cpu: 0,
        mem: 0,
      },
    },
    {
      id: "nas-1",
      kind: "object_storage",
      label: "Office NAS",
      size: {
        id: "nas-1",
        vcpu: 0,
        ram_mb: 0,
        disk_gb: 0,
        price_per_month: "0.00",
      },
      action: null,
      metrics: {
        cpu: 0,
        disk: 0,
        mem: 0,
      },
      capacity_gb: 4000,
    },
  ],
};

/** The listing's resize entries of three boxes: a server, and the two databases. */
export const uiMoreBoxesListing: Actions = {
  api: 1,
  tick: 3600,
  more_locked: false,
  actions: [
    {
      kind: "resize",
      target: "api-gateway-1",
      target_kind: "box",
      label: "Resize API gateway",
      params: {
        size: {
          type: "enum",
          values: [
            {
              id: "vm-2",
              vcpu: 2,
              ram_mb: 4096,
              disk_gb: 80,
              price_per_month: "30.00",
            },
          ],
        },
      },
    },
    {
      kind: "resize",
      target: "db-main-1",
      target_kind: "box",
      label: "Resize Main database",
      params: {
        size: {
          type: "enum",
          values: [
            {
              id: "db-1",
              vcpu: 1,
              ram_mb: 2048,
              disk_gb: 40,
              price_per_month: "25.00",
              too_small: true,
            },
            {
              id: "db-3",
              vcpu: 4,
              ram_mb: 8192,
              disk_gb: 200,
              price_per_month: "100.00",
            },
          ],
        },
      },
      disk_in_use: {
        percent: 50,
        used_gb: 50,
        disk_gb: 100,
      },
    },
    {
      kind: "resize",
      target: "db-auth-1",
      target_kind: "box",
      label: "Resize Auth database",
      params: {
        size: {
          type: "enum",
          values: [
            {
              id: "db-1",
              vcpu: 1,
              ram_mb: 2048,
              disk_gb: 40,
              price_per_month: "25.00",
            },
          ],
        },
      },
      disk_in_use: {
        percent: 2,
        used_gb: 2,
        disk_gb: 100,
      },
    },
  ],
};
