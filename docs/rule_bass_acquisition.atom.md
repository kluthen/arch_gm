---
id: rule_bass_acquisition
status: REVIEW
version: 0.3
parents:
  - [[req_full_customer_model]]
dependents: []
type: RULE
layer: BUSINESS
priority: 2
human_name: Acquisition model bass
tags: [v0.3, customer-model, acquisition]
---

# Acquisition model bass

## INTENT
Growth runs on word of mouth and reputation: happy customers bring others, unhappy ones turn prospects away, and a public spike of complaints dents the company's standing for weeks.

## THE RULE / LOGIC
The acquisition model bass, for a self_serve segment, runs Bass diffusion each minute. Net word of mouth is clamp(2R - 1, -1, 1) from the remembered satisfaction R. The prospects not yet reached are max(0, market_size - N - Lost), N being the customers and Lost the prospects turned away. Per minute (a year counted as 365 x 1440 minutes), the acquisition accumulator grows by (innovation + imitation x max(0, net word of mouth) x N / market_size) x prospects not yet reached x reputation / (365 x 1440); its whole part joins the segment. Lost grows by imitation x max(0, -net word of mouth) x N / market_size x prospects not yet reached / (365 x 1440). Lost (a real number, starting at 0) is the segment's customers not won under this model. Customers who leave return to the market. Defaults and ranges: market_size required, at least initial_customers and at most 10,000,000; innovation 0.03 per year (0 to 1); imitation 0.38 per year (0 to 5). The accumulator starts at one half.

## TECHNICAL INTERFACE
Acquisition trait model bass, parameters market_size, innovation, imitation; the customers_won notice; the result's customers not won.

## EXPECTATION
- With remembered satisfaction at one half, word of mouth is neutral: only innovation brings customers, and no prospect is turned away.
- With remembered satisfaction below one half, prospects are turned away, the customers not won grow, and the prospects not yet reached shrink.
- A bass segment without market_size is refused.
