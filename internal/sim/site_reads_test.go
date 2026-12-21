package sim

// siteNow is site k's power as the hardware's reads give it, for the tests
// that compare several of its facts at once.
type siteNow struct {
	power                         string // "on", "battery" or "off"
	cutEnd, batteryEnd, outageEnd int64
}

func siteNowOf(g *Game, k int) siteNow {
	h := &g.hardware
	n := siteNow{cutEnd: h.Power().SiteCutEnd(k), batteryEnd: h.Power().SiteBatteryEnd(k), outageEnd: h.Power().SiteOutageEnd(k)}
	switch {
	case h.Power().SiteOnMains(k):
		n.power = "on"
	case h.Power().SiteOnBattery(k):
		n.power = "battery"
	case h.Power().SiteDark(k):
		n.power = "off"
	}
	return n
}
