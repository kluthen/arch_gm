package boxlife

// @spec-link [[specification_sim_package_views]]

// View is the boxes' life's read-only view: it holds no state and changes
// none.
type View struct{ l *Boxlife }

// ViewOf gives the boxes' life's view.
func ViewOf(l *Boxlife) View { return View{l} }

// Encrypted tells whether box i is encrypted by ransomware, from the tick the
// ransom note is given until an image restore or a reinstall clears it
// (boxlife's record).
func (v View) Encrypted(i int) bool { return v.l.Encrypted(i) }

// PlayerReaches tells whether the player reaches box i, its metrics and a
// remote action.
func (v View) PlayerReaches(i int) bool { return v.l.PlayerReaches(i) }
