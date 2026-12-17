---
id: specification_sim_disks_api
status: DRAFT
type: SPECIFICATION
layer: ARCHITECTURE
version: 0.5
human_name: disks package: exported API and Holder
parents:
  - [[req_data_durability]]
dependents: []
priority: 2
tags: [v0.5.2]
---

# disks package: exported API and Holder

## INTENT
What each box's disk holds, how fast it is and how full it is are kept by one package that holds no pointer to the game, so the subsystems above read a disk through named methods and write it only through its commands.

## THE RULE / LOGIC
- A disks package under internal/sim holds the disks type (Disks), exported: the data's sizes and the KB written to each in the minute, the I/O queue backlogs, the stored total per box beside its own data, and the cloud object storage boxes' GB-days of the month. It imports the leaves, the registry, scenario, flow, ledger, boxes, books and site, never sim, boxlife or anything above them.
- Commands, exported, in the order today's code writes: KeepIO and DropIO; AddWritten (the KB one writing class of the flow wrote at a box, called by traffic per writing class) and AddWrites; GrowData; CloseStorageDay; SetDataGB. The stored totals keep the order in which they are summed, so the last digit of a sum keeps.
- Reads, exported, one for each read the other subsystems and the tests make: the data (DataCount, DataID, DataBox, DataGB, DataIndex, DataIndexOn, DataOn, WritesKB), the stored total (StoredOn), the I/O queue (IOBacklog, IOBox), the cloud object storage boxes (CloudCount), BackupsCanRun, Input(b, writes, fb *flow.Box), which sets the box's disk figures for the flow in the entry traffic hands it for that one call and keeps no pointer to it, the index of the flow's writing classes being traffic's, not the package's, IoRates, CapacityGB, UsedGB, Full and StorageBills, and the month's GB-days of an object storage box (GBDaysOf). No field is read from outside. The package also exports KBPerGB, the conversion of the writes in KB to the data's size in GB.
- The disks' own observable, the box's disk gauge: Observable(i) says whether box i has one and Gauge(i) gives its reading as a percent and a flag saying whether there is one; sim builds the Value from it, and the DiskMetric name stays reachable in sim.
- Holder is the one interface the package declares, defined by it as its consumer (specification_sim_disk_holder): one method, Hold(Stored), by which a holder adds what it keeps on each box into the totals. Stored is the handle a holder is given for the one call, with Add(box, gb); the free function AskHolders(d, holders...) clears every total, then asks each holder in the order given. The stored totals have no command on Disks: only AskHolders writes them.
- The saved io_backlog and data parts are encoded and decoded by disks through the codec, as free functions of the package in codec.go, not methods: EncodeIO, DecodeIO, EncodeData, DecodeData and AnyData (the data part's presence condition); sim registers the two optional sections around them.
- Test-only forces, in force.go, that no game code calls: ForceIOBacklog, ForceStored and ForceWritesKB.

## TECHNICAL INTERFACE
internal/sim/disks/: disks.go (Disks, its commands and reads, Build, KBPerGB), codec.go (EncodeIO, DecodeIO, EncodeData, DecodeData and AnyData) and force.go (the forces) and holder.go (Holder, Stored and AskHolders). Called by sim (the coordinator, tick, segments, hardware joins), boxlife (DropIO, downward), traffic and durability. deps_test.go allows disks to import the leaves, calendar, detmath, money, registry, scenario, flow, ledger, boxes, books and site.

## EXPECTATION
- A game's determinism holds and a save resumes to the same run; the golden replays and reports move only by the golden procedure, each difference with its cause, no outcome, loss or charge changed.
- No package outside disks touches its fields; the ownership check passes with disks marked split and done.
- disks imports nothing above it; deps_test.go passes.
