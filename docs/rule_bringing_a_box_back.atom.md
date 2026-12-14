---
id: rule_bringing_a_box_back
status: STABLE
parents:
  - [[req_data_durability]]
  - [[req_hardware_repairs]]
priority: 2
tags: [v0.5,durability,restore,hardware]
dependents:
  - [[specification_sim_recovery_record]]
type: RULE
layer: BUSINESS
version: 0.5
human_name: Bringing a box back: image restore or reinstall
---

# Bringing a box back: image restore or reinstall

## INTENT
A lost or encrypted box comes back with the same button, faster with an image.

## THE RULE / LOGIC
An image restore on an image copy brings back a server or database box whose array is lost or which ransomware encrypted: restoring while it runs, then the boot as after a reinstall, then up (a database empty of its data). With no usable image the same button offers a reinstall as the source: the box's reinstall time, then the boot. An image restore or a reinstall is offered only on a server or database box down for a lost array or encryption. On a site box whose array is lost it needs no failed member left, as a reinstall does: failed disks are swapped first. The array-rebuild action stays as it was; the image restore is the faster way. At its end an image restore applies the reinstall's effects to a site box's array (every member in sync, its loss recomputed); if a member failed beyond the array's tolerance meanwhile, the array is lost again and the restore fails; otherwise the encryption is cleared and the box boots when it can run.

## TECHNICAL INTERFACE
Action restore on image.<box>, or reinstall as source.

## EXPECTATION
- An image restore on a lost array ends with the array in sync.
