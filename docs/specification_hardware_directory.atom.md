---
id: specification_hardware_directory
status: DRAFT
type: SPECIFICATION
layer: ARCHITECTURE
version: 0.4
tags: [v0.4, architecture, hardware, catalogue, image]
dependents: []
priority: 2
human_name: Where the tools find the hardware catalogue
parents:
  - [[req_game_image]]
  - [[req_hardware_catalogue]]
---

# Where the tools find the hardware catalogue

## INTENT
Every tool that reads a scenario from its file finds the catalogue the same way, and nothing that replays a saved game needs it.

## THE RULE / LOGIC
- The commands that read a scenario file, archgm serve, archgm validate, archgm author new and archgm bench, take --hardware <dir>, the catalogue directory, default hardware (relative to the working directory, as --scenarios defaults to scenarios). The catalogue is read at load from that directory, so a model added there is usable without rebuilding; the live driver's scenario listing and every game the server creates from a scenario id read it through serve's option.
- The scenario loader and the validator take the catalogue as an argument (scenario.LoadFile, validate.File) rather than finding it themselves.
- The playtest launcher passes --hardware hardware (the repository's, from its root) to archgm serve, and reads the briefing's scenario with that catalogue, a faulty model file left out as the server leaves it out.
- A save, a snapshot or a game created from a canonical document never reads the catalogue: the document carries every model it uses resolved. archgm replay takes no --hardware.
- The game image carries the repository's hardware/ at /game/hardware/, beside /game/scenarios/, and its default command names it with --hardware /game/hardware as it names the scenarios root.

## TECHNICAL INTERFACE
archgm serve|validate|author new|bench --hardware <dir> (default hardware); internal/cli/serve.go, validate.go, author_new.go, bench.go; tools/playtest/launch.go, main.go; internal/scenario/decode.go (LoadFile's catalogue argument); internal/validate/validate.go (File's catalogue argument); internal/live/driver.go; Dockerfile (COPY hardware/ /game/hardware/); /game/hardware/.

## EXPECTATION
- A model file added under the --hardware directory is usable by a scenario on the next load, without a rebuild.
- A save whose scenario uses catalogue models loads and replays with the hardware directory absent.
- The game image holds /game/hardware/ with the repository's model files, and its server reads them.
