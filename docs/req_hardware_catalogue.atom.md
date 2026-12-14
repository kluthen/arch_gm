---
id: req_hardware_catalogue
status: STABLE
type: REQUIREMENT
layer: BUSINESS
human_name: The hardware catalogue
tags: [v0.4, hardware, catalogue, game-master]
dependents:
  - [[module_hardware_catalogue]]
  - [[req_starting_hardware_catalogue]]
  - [[rule_catalogue_change_event]]
  - [[rule_failure_rate_presets]]
  - [[rule_hardware_models_resolved_into_scenario]]
  - [[rule_kind_gives_resources_step_gives_costs]]
  - [[rule_published_model_never_changes_meaning]]
  - [[rule_scenario_hardware_models]]
  - [[rule_shop_lists_what_can_be_bought_now]]
  - [[rule_site_storage_prices]]
  - [[rule_unlock_models_offer_effect]]
  - [[specification_hardware_directory]]
  - [[specification_hardware_kind_registries]]
  - [[user_story_game_master_adds_a_hardware_model]]
version: 0.5
priority: 1
parents:
  - [[req_sites_and_hardware]]
---

# The hardware catalogue

## INTENT
Every part model the game knows, with its data, owned by the game master, so that a teacher-author's game master can grow the catalogue without engine work.

## THE RULE / LOGIC
- Models are data, kinds are code: adding a part model needs a file, a check and a regenerated reference, no engine change; a part kind (what a kind of part does) is a registry entry, engine work.
- One YAML file per model under hardware/ at the repository root, named by the model's id (lowercase kebab-case, at most 64 characters). The catalogue is read from disk at load, wherever scenarios are read (the validator, the server, the author path), so a new model is usable without rebuilding; the game image carries hardware/ beside scenarios/. At most 1,000 model files, each at most 64 KiB.
- A model's fields: id (its file name); kind (disk, psu, switch, isp_line, ups, support_contract, removable_disk, enclosure); label (what the player sees, at most 80 characters); price (money, at least 0: at order for a part, per month for an internet line or a support contract); lead_time (order to delivery for a part, or to installation for a line, 0 to 365 days; absent for contracts); life (service life, 1 month to 30 years; absent for lines and contracts); failure ({modern: bands, harsh: bands}, 1 to 8 bands, each band starting at an age, the first at 0, increasing: for a part, {from, afr}, afr a percent per year in [0, 100); for an internet line, {from, per_year}, the outages a year that need a ticket, 0 to 52, used directly as the hazard, a line failing each time it goes down until restored; absent for contracts); sources (the references for its numbers); assumption (text saying what was assumed, required when a number has no source); provider (for an internet line or a support contract: the supplier's name the player sees, default the label); notes (for the game master).
- Fields by kind: disk: capacity_gb (1 to 100,000), medium (hdd or ssd), ure_class (14 or 15), rebuild_mb_s (1 to 10,000), iops (1 to 1,000,000: the random operations a second one disk serves) and mb_s (1 to 10,000: its sustained throughput), the last two required; isp_line: class (consumer, pro or enterprise, for the text), repair {clock, hours} and mbps (1 to 100,000: the upload rate for bulk transfers), required; switch: mbps (the rate between two boxes of the site), 1,000 when absent; ups: runtime (1 minute to 24 hours); support_contract: response {clock, hours}; removable_disk: capacity_gb (1 to 100,000) and mb_s (1 to 10,000), a disk a box holds at most eight of, with no life and no failure; enclosure: bays (1 to 24), a NAS's housing, one per object storage box on a site, with a price at order and a lead time and no life and no failure.
- A model file is checked against its kind's fields, generated from the registry.

## TECHNICAL INTERFACE
hardware/<id>.yaml; archgm hardware check; the generated references of kinds and models.

## EXPECTATION
- A model file with an unknown kind, a band whose from does not increase, an afr of 100, a line's per_year of 53, or a number with neither source nor assumption, fails the check.
- A disk or internet line model without its rate fields fails the check; a switch without mbps has 1,000.
- A model added under hardware/ is usable by a scenario without rebuilding the engine.
