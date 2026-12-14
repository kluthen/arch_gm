---
id: req_starting_hardware_catalogue
status: STABLE
type: REQUIREMENT
layer: BUSINESS
version: 0.5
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
Thirteen models; prices are game prices; failure rates are annual, by age band, for the modern and harsh presets; every disk gives its random operations a second and its sustained MB/s, every internet line its upload Mbit/s, each sourced or marked a tuning assumption:
- hdd-4tb-nas: disk, 4,000 GB, hdd, URE class 14, rebuild 150 MB/s, 60 operations a second, 180 MB/s; 110.00; lead 3 days; life 5 years; modern 1.3% to 8 years, 2.5% to 10 years, 4.25% after; harsh 3% in year 1, 6% to 3 years, 9% after; from fleet failure data and field studies, URE from a datasheet.
- hdd-4tb-pro: disk, 4,000 GB, hdd, URE class 15, rebuild 180 MB/s, 75 operations a second, 220 MB/s; 160.00; otherwise as hdd-4tb-nas.
- ssd-1tb: disk, 1,000 GB, ssd, URE class 15, rebuild 400 MB/s, 88,000 operations a second, 530 MB/s; 120.00; lead 3 days; life 5 years; modern 1%, harsh 2.5% (rates an assumption).
- psu-550w: psu; 80.00; lead 3 days; life 7 years; modern 1%, harsh 2% (an assumption).
- switch-8p: switch, 1,000 Mbit/s; 60.00; lead 2 days; life 8 years; modern 2%, harsh 5% (office rate an assumption).
- ups-1500va: ups, runtime 50 minutes; 450.00; lead 5 days; life 4 years; modern 2% to 3 years, 10% to 5 years, 30% after; harsh 5% to 2 years, 20% to 4 years, 40% after (curve an assumption).
- isp-consumer: internet line, 500 Mbit/s upload, best effort, repaired within 27 business hours; 35.00 a month; lead 10 days; 1 outage a year modern, 2 harsh (an assumption).
- isp-pro: internet line, 800 Mbit/s upload, next business day; 70.00 a month; lead 10 days; 1 a year modern, 2 harsh.
- isp-enterprise: internet line, 1,000 Mbit/s upload, 4 hours at any time; 400.00 a month; lead 30 days; 0.5 a year modern, 1 harsh.
- support-nbd: support contract, next business day; 25.00 a month (price an assumption).
- removable-hdd-2tb: removable disk, 2,000 GB, 120 MB/s; 75.00; lead 3 days; no life, no failure.
- nas-2bay: enclosure, 2 bays; 300.00; lead 5 days; no life, no failure; sold without disks.
- nas-4bay: enclosure, 4 bays; 600.00; lead 5 days; no life, no failure; sold without disks.

## TECHNICAL INTERFACE
hardware/*.yaml, the thirteen files.

## EXPECTATION
The thirteen starting models pass the catalogue check, and every rate without a source carries an assumption.
