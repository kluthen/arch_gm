package leak

// game is the fixture's coordinator type, in a file no owner holds.
type game struct {
	tick int
}

func (g *game) now() int { return g.tick }
