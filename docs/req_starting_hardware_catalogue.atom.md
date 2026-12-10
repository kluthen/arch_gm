---
id: req_starting_hardware_catalogue
status: DRAFT
type: REQUIREMENT
layer: BUSINESS
version: 0.4
parents:
  - [[req_hardware_catalogue]]
dependents: []
priority: 2
human_name: The starting hardware catalogue
tags: [v0.4, hardware, catalogue]
---

# The starting hardware catalogue

## INTENT
The game ships with enough hardware for the first sites, its numbers grounded in research and every unsourced rate marked as a tuning assumption.

## THE RULE / LOGIC
Ten models; prices are game prices; failure rates are annual, by age band, for the modern and harsh presets:
- hdd-4tb-nas: disk, 4,000 GB, hdd, URE class 14, 150 MB/s; 110.00; lead 3 days; life 5 years; modern 1.3% to 8 years, 2.5% to 10 years, 4.25% after; harsh 3% in year 1, 6% to 3 years, 9% after; from fleet failure data and field studies, URE from a datasheet.
- hdd-4tb-pro: disk, 4,000 GB, hdd, URE class 15, 180 MB/s; 160.00; otherwise as hdd-4tb-nas.
- ssd-1tb: disk, 1,000 GB, ssd, URE class 15, 400 MB/s; 120.00; lead 3 days; life 5 years; modern 1%, harsh 2.5% (rates an assumption).
- psu-550w: psu; 80.00; lead 3 days; life 7 years; modern 1%, harsh 2% (an assumption).
- switch-8p: switch; 60.00; lead 2 days; life 8 years; modern 2%, harsh 5% (office rate an assumption).
- ups-1500va: ups, runtime 50 minutes; 450.00; lead 5 days; life 4 years; modern 2% to 3 years, 10% to 5 years, 30% after; harsh 5% to 2 years, 20% to 4 years, 40% after (curve an assumption).
- isp-consumer: internet line, best effort, repaired within 27 business hours; 35.00 a month; lead 10 days; 1 outage a year modern, 2 harsh (an assumption).
- isp-pro: internet line, next business day; 70.00 a month; lead 10 days; 1 a year modern, 2 harsh.
- isp-enterprise: internet line, 4 hours at any time; 400.00 a month; lead 30 days; 0.5 a year modern, 1 harsh.
- support-nbd: support contract, next business day; 25.00 a month (price an assumption).

## TECHNICAL INTERFACE
hardware/*.yaml, the ten files.

## EXPECTATION
The ten starting models pass the catalogue check, and every rate without a source carries an assumption.
