// ui-backups's player view and actions listing at its start (testdata/scenarios/ui/ui-backups,
// as the server serves them, trimmed to what the backups part and the policy editor read).
import type { Actions, State } from "../src/api/types.gen";

export const uiBackupsState = {
  api: 1,
  view: "player",
  tick: 0,
  time: "2027-01-04T00:00:00Z",
  start: "2027-01-04T00:00:00Z",
  end: "2027-02-15T00:00:00Z",
  status: "running",
  until: null,
  held_by: [],
  scenario: {
    id: "ui-backups",
    title: "Ten customers, backed up",
    currency: "USD",
    briefing: "",
  },
  objectives: [
    {
      index: 0,
      kind: "survive",
      params: {},
      status: "pending",
      judged: "whole_game",
    },
    {
      index: 1,
      kind: "customer_count",
      params: {
        at_least: 8,
      },
      status: "pending",
      on: "2027-02-15T00:00:00Z",
      of: 10,
      floor: true,
    },
  ],
  boxes: [
    {
      id: "app",
      kind: "server",
      label: "App server",
      size: {
        id: "tower-1",
        vcpu: 4,
        ram_mb: 16384,
        disk_gb: 4000,
        price_per_month: "0.00",
      },
      action: null,
      metrics: {
        cpu: null,
        mem: null,
      },
    },
    {
      id: "db",
      kind: "database",
      label: "Database",
      size: {
        id: "db-1",
        vcpu: 1,
        ram_mb: 2048,
        disk_gb: 40,
        price_per_month: "25.00",
      },
      action: null,
      metrics: {
        cpu: null,
        disk: null,
        mem: null,
      },
      capacity_gb: 40,
      data: [
        {
          id: "ledger",
          name: "data.ledger",
          label: "The ledger",
          targets: {
            rpo_seconds: 14400,
            rto_seconds: 7200,
          },
        },
      ],
    },
    {
      id: "db-spare",
      kind: "database",
      label: "Spare database",
      size: {
        id: "db-1",
        vcpu: 1,
        ram_mb: 2048,
        disk_gb: 40,
        price_per_month: "25.00",
      },
      action: null,
      metrics: {
        cpu: null,
        disk: null,
        mem: null,
      },
      capacity_gb: 40,
    },
    {
      id: "backups",
      kind: "object_storage",
      label: "Backups",
      size: {
        id: "s3",
        vcpu: 0,
        ram_mb: 0,
        disk_gb: 0,
        price_per_month: "0.00",
      },
      action: null,
      metrics: {},
    },
    {
      id: "nas",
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
        disk: null,
      },
      capacity_gb: 4000,
    },
  ],
  durability: {
    policies: [
      {
        id: "ledger-full",
        settings: {
          what: "data.ledger",
          kind: "full",
          method: "image",
          every: "1d",
          at: "01:00",
          where: ["backups", "nas"],
          retention: "14d",
          test_every: "7d",
          test_into: "db-spare",
        },
        estimate: {
          projection: true,
          run_gb: 10,
          source_mb_s: 125,
          asked_mb_s: 125,
          disk_seconds: 82,
          restore_seconds: 2823,
          worst_rpo_seconds: 86400,
          targets: [
            {
              target: "backups",
              copies: 14,
              gb: 140,
              free_gb: null,
              storage_monthly: "3.22",
              egress_gb: 0,
              egress_per_run: "0.00",
              line_mb_s: 125,
              line_seconds: 82,
            },
            {
              target: "nas",
              copies: 14,
              gb: 140,
              free_gb: 3990,
              storage_monthly: "0.00",
              egress_gb: 10,
              egress_per_run: "0.90",
              line_mb_s: 100,
              line_seconds: 103,
            },
          ],
        },
        next_run: "2027-01-04T01:00:00Z",
        reports: [],
      },
      {
        id: "ledger-incr",
        settings: {
          what: "data.ledger",
          kind: "incremental",
          method: "image",
          full_every: "7d",
          every: "1d",
          at: "01:00",
          where: ["db", "backups"],
          retention: "14d",
          throttle_mb_s: 20,
        },
        estimate: {
          projection: true,
          run_gb: 0.5,
          source_mb_s: 125,
          asked_mb_s: 20,
          disk_seconds: 26,
          restore_seconds: 2860,
          worst_rpo_seconds: 86400,
          targets: [
            {
              target: "db",
              copies: 14,
              gb: 26,
              free_gb: 30,
              storage_monthly: "0.00",
              egress_gb: 0,
              egress_per_run: "0.00",
              line_mb_s: null,
              line_seconds: 26,
            },
            {
              target: "backups",
              copies: 14,
              gb: 26,
              free_gb: null,
              storage_monthly: "0.60",
              egress_gb: 0,
              egress_per_run: "0.00",
              line_mb_s: 125,
              line_seconds: 5,
            },
          ],
        },
        next_run: "2027-01-04T01:00:00Z",
        reports: [],
      },
      {
        id: "ledger-pitr",
        settings: {
          what: "data.ledger",
          kind: "continuous",
          method: "image",
          where: ["backups"],
          retention: "7d",
        },
        estimate: {
          projection: true,
          run_gb: 0,
          source_mb_s: 125,
          asked_mb_s: 125,
          disk_seconds: 0,
          restore_seconds: 2831,
          worst_rpo_seconds: 60,
          targets: [
            {
              target: "backups",
              copies: 0,
              gb: 3.5,
              free_gb: null,
              storage_monthly: "0.08",
              egress_gb: 0,
              egress_per_run: "0.00",
              line_mb_s: 125,
              line_seconds: 0,
            },
          ],
        },
        window: {
          from: "2027-01-03T01:00:00Z",
          to: "2027-01-04T00:00:00Z",
        },
        reports: [],
      },
      {
        id: "app-img",
        settings: {
          what: "image.app",
          kind: "full",
          method: "image",
          every: "1d",
          at: "01:00",
          where: ["removable.app"],
          retention: "14d",
          carry_to: "vault",
        },
        estimate: {
          projection: true,
          run_gb: 20,
          source_mb_s: 360,
          asked_mb_s: 360,
          disk_seconds: 57,
          restore_seconds: 2956,
          worst_rpo_seconds: 86400,
          targets: [
            {
              target: "removable.app",
              copies: 3,
              gb: 60,
              free_gb: 6000,
              storage_monthly: "0.00",
              egress_gb: 0,
              egress_per_run: "0.00",
              line_mb_s: null,
              line_seconds: 171,
            },
          ],
        },
        next_run: "2027-01-04T01:00:00Z",
        reports: [],
      },
    ],
    copies: [
      {
        policy: "ledger-full",
        what: "data.ledger",
        target: "backups",
        at: "2027-01-03T01:00:00Z",
        gb: 10,
        test: "untested",
      },
      {
        policy: "ledger-full",
        what: "data.ledger",
        target: "nas",
        at: "2027-01-03T01:00:00Z",
        gb: 10,
        test: "untested",
      },
    ],
    restores: [],
    restore_outcomes: [],
    disks: [
      {
        part: "r1",
        box: "app",
        offline: false,
      },
      {
        part: "r2",
        box: "app",
        offline: false,
      },
      {
        part: "r3",
        box: "app",
        offline: false,
      },
    ],
    egress: {
      used_gb: 0,
      free_gb: 100,
      per_gb: "0.09",
      charged: false,
    },
  },
  inventory: [
    {
      site: "office",
      arrays: [
        {
          box: "app",
        },
        {
          box: "nas",
        },
      ],
      parts: [
        {
          id: "d1",
          box: "app",
        },
        {
          id: "d2",
          box: "app",
        },
        {
          id: "p1",
          box: "app",
        },
        {
          id: "r1",
          box: "app",
        },
        {
          id: "r2",
          box: "app",
        },
        {
          id: "r3",
          box: "app",
        },
        {
          id: "n1",
          box: "nas",
        },
        {
          id: "n2",
          box: "nas",
        },
        {
          id: "np1",
          box: "nas",
        },
        {
          id: "e1",
          box: "nas",
        },
      ],
    },
    {
      site: "vault",
      arrays: [],
      parts: [],
    },
  ],
  sites: [
    {
      id: "office",
      label: "The office",
      kind: "office",
    },
    {
      id: "vault",
      label: "The vault",
      kind: "office",
    },
  ],
  lines: [],
  segments: [],
  costs: {
    boxes: [
      {
        id: "app",
        price_per_month: "0.00",
      },
      {
        id: "db",
        price_per_month: "25.00",
      },
      {
        id: "db-spare",
        price_per_month: "25.00",
      },
      {
        id: "backups",
        price_per_month: "0.00",
      },
      {
        id: "nas",
        price_per_month: "0.00",
      },
    ],
    hosting_per_month: "0.00",
    expenses_per_month: "40.00",
    total_per_month: "40.00",
  },
} as unknown as State;

export const uiBackupsActions = {
  api: 1,
  tick: 0,
  actions: [
    {
      kind: "restart",
      target: "app",
      target_kind: "box",
      label: "Restart App server",
      params: {},
    },
    {
      kind: "restart",
      target: "db",
      target_kind: "box",
      label: "Restart Database",
      params: {},
    },
    {
      kind: "restart",
      target: "db-spare",
      target_kind: "box",
      label: "Restart Spare database",
      params: {},
    },
    {
      kind: "restart",
      target: "backups",
      target_kind: "box",
      label: "Restart Backups",
      params: {},
    },
    {
      kind: "restart",
      target: "nas",
      target_kind: "box",
      label: "Restart Office NAS",
      params: {},
    },
    {
      kind: "backup",
      target: "",
      target_kind: "policy",
      label: "Back up now",
      params: {},
    },
    {
      kind: "set_policy",
      target: "",
      target_kind: "policy",
      label: "Set backup policy",
      params: {
        at: {
          type: "text",
          optional: true,
        },
        carry_to: {
          type: "identifier",
          optional: true,
        },
        create: {
          type: "boolean",
          optional: true,
        },
        delete: {
          type: "boolean",
          optional: true,
        },
        every: {
          type: "duration",
          optional: true,
        },
        full_every: {
          type: "duration",
          optional: true,
        },
        kind: {
          type: "enum",
          values: [
            {
              id: "full",
            },
            {
              id: "incremental",
            },
            {
              id: "continuous",
            },
          ],
          optional: true,
        },
        method: {
          type: "enum",
          values: [
            {
              id: "image",
            },
            {
              id: "dump",
            },
          ],
          optional: true,
        },
        object_lock: {
          type: "duration",
          optional: true,
        },
        retention: {
          type: "duration",
          optional: true,
        },
        test_every: {
          type: "duration",
          optional: true,
        },
        test_into: {
          type: "identifier",
          optional: true,
        },
        throttle_mb_s: {
          type: "decimal",
          optional: true,
        },
        what: {
          type: "text",
          optional: true,
        },
        where: {
          type: "list",
          optional: true,
        },
      },
    },
  ],
  more_locked: true,
} as unknown as Actions;
