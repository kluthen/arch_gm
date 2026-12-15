package registry

// Route is what an action acts on: decided once, here, from the action's
// capabilities (MS v0.5.1 §8). The simulation, the listing and the
// scenario's checks switch on it.
type Route uint8

const (
	// RouteBox is an action on a box: its Available and Apply are called.
	RouteBox Route = iota
	// RouteOffer is an action answering an open offer (OfferAction).
	RouteOffer
	// RoutePolicy is an action on a backup policy (PolicyAction).
	RoutePolicy
	// RouteHardware is an action on a site, a part or a box through the
	// hardware (HardwareAction).
	RouteHardware
)

// RouteOf is the route of an action, in the precedence offer, policy,
// hardware, box.
func RouteOf(a Action) Route {
	if _, ok := a.(OfferAction); ok {
		return RouteOffer
	}
	if _, ok := a.(PolicyAction); ok {
		return RoutePolicy
	}
	if _, ok := a.(HardwareAction); ok {
		return RouteHardware
	}
	return RouteBox
}
