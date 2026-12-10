---
id: domain_local_trust_limits
status: STABLE
priority: 2
human_name: Accepted limits of the local trust model
tags: [v0.1, access]
dependents: []
parents:
  - [[req_access_model]]
type: DOMAIN
layer: BUSINESS
version: 0.1
---

# Accepted limits of the local trust model

## INTENT
Why the access model does not try to be a security boundary, and which limits are accepted knowingly.

## THE RULE / LOGIC
Everything runs on the owner's machine, and anyone with a shell there can read every file. A person at the machine can read any scenario file or save and learn its events; the game does not protect a human player from spoiling their own game. The playtester's blindness rests on its own server, its settings and its instructions, not on cryptography: the playtest server's saves and snapshots, which embed the scenario, sit on the same machine outside its sandbox, and an agent that ignored its permissions could read them. With no accounts, any local process can join a game that has no player or leave one that has: "one player per game" holds between cooperating clients only. A join lease does not change this: its id is an identifier, not a credential, and a client that ignores the browser UI's read-only watching can still act on a game another client plays. The server binds to loopback, or inside the game image to the container's interface published on the host's loopback, and refuses Host and Origin headers other than its public address, so that another web page cannot drive or read it, and the browser UI's pages forbid being framed by another page. The game image seals nothing: whoever runs it can read its scenarios.

## TECHNICAL INTERFACE
Context for the access rules; no direct interface.

## EXPECTATION
No access rule claims protection beyond these limits.
