---
id: req_game_image
status: STABLE
type: REQUIREMENT
version: 0.4
priority: 2
human_name: The game image
dependents:
  - [[specification_game_image]]
  - [[specification_hardware_directory]]
  - [[specification_whole_game_ui_step]]
layer: BUSINESS
tags: [v0.1, release, container]
parents:
  - [[req_engine_api]]
---

# The game image

## INTENT
Each release can be run as the whole game, set up and ready inside one image, started with one command.

## THE RULE / LOGIC
- The release delivers a Dockerfile that builds the whole game into an image: the archgm binary, the scenarios, the hardware catalogue (hardware/, beside the scenarios), the generated references and schemas, and a /data volume for saves.
- The image is built locally and never published.
- One command starts it, docker run --rm -p 127.0.0.1:8765:8765 -v archgm-data:/data arch_gm, serving the game for the client on the host or inside the container, and the browser UI at the address it prints, on the host's loopback.
- Author mode is off by default; the agents and the playtest launcher stay outside.
- The image is linux/amd64 only.

## TECHNICAL INTERFACE
Dockerfile and .dockerignore at the repository root; docker build -t arch_gm .; docker run --rm -p 127.0.0.1:8765:8765 -v archgm-data:/data arch_gm.

## EXPECTATION
- The image builds from the Dockerfile and starts with the one command; a game is joined, played and left through the client against it.
- Its save is then on the volume, and a new container on the same volume reloads the unfinished games.
