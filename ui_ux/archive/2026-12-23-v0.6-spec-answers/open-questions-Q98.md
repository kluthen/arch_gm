# Too little cash for monitoring, as asked

- **Q98 — is monitoring refused when the cash does not cover it?** (found
  2026-12-24) Spec D694 has it "refused as for a hardware order", but a
  hardware order is never refused for cash: it is booked and the cash
  checks follow, down to bankruptcy (`order_part`; the master spec §7.1
  says "judged as for a hardware order"). **Recommended:** the same here,
  no refusal: "Too little cash" then leaves
  [flows/connection](../../flows/connection/handoff.md#refusals-in-words)
  (Monitoring not bought). Otherwise the refusal needs a name and §7.1 a
  correction. For the owner, before chunk 13.
