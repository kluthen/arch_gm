// Package leak is a fixture: beta's method reads alpha's private field, a free
// function of beta's file writes it, and alpha's own method reads it freely.
package leak

type alpha struct {
	secret int
	Open   int
}

type beta struct {
	a *alpha
}

func (a *alpha) own() int { return a.secret }

func (b *beta) peek() int { return b.a.secret }

func (b *beta) fine() int { return b.a.Open }

func poke(a *alpha) { a.secret = 1 }

func build() *alpha { return &alpha{secret: 2} }

// The split guard's planted fault: in second's file, a method on the
// coordinator's type and a struct holding a pointer to it.
func (g *game) step() int { return g.now() + 1 }

type gameHolder struct {
	g *game
}
