---
id: rule_server_image
status: STABLE
layer: BUSINESS
version: 0.5
human_name: A box's image
parents:
  - [[req_data_durability]]
  - [[req_hardware_repairs]]
dependents: []
type: RULE
priority: 2
tags: [v0.5,durability,image]
---

# A box's image

## INTENT
A saved image makes a lost server come back in minutes instead of hours, which is why it pays.

## THE RULE / LOGIC
A server or database box has an image of image_gb (default 20 GB). A server's image moves at its system disk's rate (on a site its array's, in the cloud its size's, default 125 MB/s) with no queue, so it slows no request; a database's image goes through its I/O queue as its data does. Restoring an image takes the restore's fixed start plus the transfer, then the boot: well under the 4 hours of a reinstall. A cloud box has a reinstall time (default 4 hours) for the case with no usable image.

## TECHNICAL INTERFACE
Box fields image_gb, reinstall_time.

## EXPECTATION
- A 20 GB image over a 1 Gbit/s line moves in about 160 seconds.
