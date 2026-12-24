# Lanes: intent

> **Changes since v0.5**
> - *Changed:* the reading slot stays empty after v0.6 too ([Existence, Not Volume](#existence-not-volume))
> - *Removed:* nothing

## Whom It Serves

U1, the Learner, first: U1.G1 (see why a service fails) needs the
learner to see which traffic crosses which box, because at v0.5 a box
can be shared by journeys that have nothing else in common. The lanes
view answers "who uses this box?" and "what does this journey go
through?", the two questions behind the part's lessons: one API gateway
every lane crosses (a single point of failure at the entry), a quiet
auth database every journey needs, a nightly export sharing the main
database with the customers, a payment provider's events sharing the
gateway's capacity. U2, the Teacher-Author, projects it to point at
those routes in front of a class (U2.G3). U3, the Curious Player, gets
the map explained by its own routes (U3.G1).

## Existence, Not Volume

**[v0.6 changed]** Without monitoring the player knows a lane exists, where it comes from,
what it is called and the boxes it crosses in call order, and nothing
else: no rate, latency, error, weight or which journey requires which.
So nothing in the view can look like a measurement. Strands have one
width. Dots move at the map's fixed tempo whatever the traffic. Every
row's reading slot says "⊘ not monitored", the same words as an
unmonitored line, so the learner meets the gap where a number would be.
v0.6's monitoring gives figures of a journey and of a box, never of a
lane, so the slot still says so, and the journey's row leads to its
graphs instead. The slot is where an author's omniscient view would put
the figures, so it will not need a new place on screen.

## Colour Is Identity, Rationed

A lane's colour says whose traffic it is, never how it is doing. On
this console teal, amber, magenta and blue already mean healthy,
alerting, failed and informational, and a map puts any two strands side
by side, so few hues remain that stay apart from those four and from
each other, under colour blindness too: three. They go to customers,
because only what customers feel counts; the fourth customer group and
beyond share a neutral "Other customers", internal traffic and third
parties take a neutral ink and are told apart by their pattern, dashed
and dotted. A line therefore never carries more than six strands, so
the view scales by aggregation, with no ceiling on the number of lanes.
Any single lane, whatever its group, is found by showing its route,
drawn in the selection's white over the dimmed rest.

Colouring by segment is the default because segments are what the rest
of the game is organised by (the Customers tab, the notices). Colouring
by journey groups the same endpoint across segments, which is the view
a later load balancer's routing rules will need.

## Why a Panel, Not the Rail

The lanes list sits inside the map region, docked left and collapsible,
rather than in a rail tab or a drawer: showing a route only makes sense
with the map in sight, a drawer would cover it, and the rail's tabs
already fill its compact width. The panel takes width from the map,
which the compact form and scrolling can afford.

## A Box Filters

Selecting a box keeps its meaning (the Box tab opens) and adds one: the
lanes list narrows to the lanes through that box, and the other strands
dim. Selecting the gateway and seeing every lane stay is the single
point of failure made visible without a single number.

## What Was Left Out

- Per-lane widths or speeds: they would be numbers the player does not
  have.
- Choosing which groups get the three hues: it would add a setting for
  a problem showing a route already solves; logged for the owner.
- A third party as a button: it has no tab and no action at v0.5; its
  lanes are in the panel.
