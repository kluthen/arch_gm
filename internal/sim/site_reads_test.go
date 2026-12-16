package sim

// siteNow is site k's power as the hardware's reads give it, for the tests
// that compare several of its facts at once.
type siteNow struct {
	power                         string // "on", "battery" or "off"
	cutEnd, batteryEnd, outageEnd int64
}

func siteNowOf(g *Game, k int) siteNow {
	h := &g.hardware
	n := siteNow{cutEnd: h.Reads().SiteCutEnd(k), batteryEnd: h.Reads().SiteBatteryEnd(k), outageEnd: h.Reads().SiteOutageEnd(k)}
	switch {
	case h.Reads().SiteOnMains(k):
		n.power = "on"
	case h.Reads().SiteOnBattery(k):
		n.power = "battery"
	case h.Reads().SiteDark(k):
		n.power = "off"
	}
	return n
}
