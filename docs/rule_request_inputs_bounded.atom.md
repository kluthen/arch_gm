---
id: rule_request_inputs_bounded
status: REVIEW
priority: 2
human_name: Every input is bounded before it is read
type: RULE
layer: BUSINESS
version: 0.1
tags: [v0.1, api, http, guards]
parents:
  - [[req_http_api]]
dependents:
  - [[api_http_server]]
---

# Every input is bounded before it is read

## INTENT
A malformed or hostile request cannot exhaust the server.

## THE RULE / LOGIC
Request bodies are capped: 64 KiB, and 16 MiB for an author's game created from a scenario or save document; a larger body is refused with too_large. JSON bodies and documents are decoded with unknown fields refused and anything after the document rejected (invalid_request). The server sets a read-header timeout (5 s), a read timeout (30 s), a write timeout (30 s), an idle timeout (120 s) and a header size limit (64 KiB); the wait lifts its write timeout to its own timeout plus 30 s, and the stream clears it while its subscriber reads.

## TECHNICAL INTERFACE
Errors too_large and invalid_request.

## EXPECTATION
A body over its cap is refused with too_large; unknown JSON fields or trailing data are refused with invalid_request; the timeouts are set.
