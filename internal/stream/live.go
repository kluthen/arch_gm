package stream

// @spec-link [[req_state_stream]]

import (
	"sync/atomic"
	"time"

	"github.com/kluthen/arch_gm/internal/live"
	"github.com/kluthen/arch_gm/internal/session"
	"github.com/kluthen/arch_gm/internal/view"
)

// LiveFrameInterval is how often a live stream with no cadence closes a
// frame, in the real time of the batches the driver reports.
// @spec-link [[rule_stream_cadence]]
const LiveFrameInterval = 100 * time.Millisecond

// Live is a live stream: an observer of a live game (live.Observer) that
// feeds the frame cutter after every tick and hands each message to its
// subscriber. With a cadence its frames are cut at the same game-time
// boundaries as the headless stream's; without, about every
// LiveFrameInterval of the real time the driver passes it. It adds the
// speed messages and the frames' speed field, and reads no clock: the
// real time is the driver's. The driver calls it on the game's goroutine;
// Close may be called from any.
// @spec-link [[specification_state_stream]]
type Live struct {
	game    string
	sub     *Subscriber
	c       *Cutter
	byTime  bool // no cadence: frames by real time
	target  string
	achieve float64

	lastFrame     time.Time // the real time of the last frame by time
	lastFrameTick int64

	done atomic.Bool
}

// NewLive is a live stream of game in view v for subscriber sub, at a
// cadence of game time (a whole number of seconds) or, with cadence 0,
// a frame about every LiveFrameInterval of real time.
func NewLive(game string, v view.View, cadence time.Duration, sub *Subscriber) *Live {
	l := &Live{game: game, sub: sub, byTime: cadence == 0}
	l.c = NewCutter(v, cadence, l.emit)
	return l
}

// emit adds what a live stream carries to message m (the game's id in the
// hello, the speed in a frame) and sends it to the subscriber, which is
// dropped if it fell behind.
// @spec-link [[specification_state_stream]]
// @spec-link [[rule_slow_subscriber_dropped]]
func (l *Live) emit(m Message) {
	switch m := m.(type) {
	case *Hello:
		id := l.game
		m.Game = &id
	case *Frame:
		m.Speed = &FrameSpeed{Target: l.target, Achieved: l.achieve}
	}
	if l.done.Load() {
		return
	}
	if !l.sub.Send(m) {
		l.done.Store(true)
		return
	}
	if _, end := m.(*End); end {
		l.sub.Close()
		l.done.Store(true)
	}
}

// Attach opens the stream at the tick the game is at: its hello.
func (l *Live) Attach(s *session.Session, st live.State) {
	l.target, l.achieve = st.Target, st.Achieved
	l.lastFrame, l.lastFrameTick = st.Real, s.Tick()
	l.c.Start(s)
}

// Tick feeds the cutter the tick just run.
func (l *Live) Tick(s *session.Session) { l.c.Feed(s) }

// Change sends a speed message: a change of status or speed, or the
// release of the speed's hold. A frame by time closes first the span run
// before the game stopped.
// @spec-link [[specification_state_stream]]
func (l *Live) Change(s *session.Session, ch live.Change) {
	if l.c.done {
		return
	}
	if l.byTime && ch.Status != live.Running && s.Tick() > l.lastFrameTick {
		l.frameAt(s, ch.Real)
	}
	l.target = ch.Target
	if ch.Status != live.Running {
		l.achieve = 0
	}
	held := ch.HeldBy
	if held == nil {
		held = []string{}
	}
	l.c.Send(&Speed{Header: Header{Tick: s.Tick()}, Status: string(ch.Status), Target: ch.Target,
		Until: ch.Until, HeldBy: held, Reason: string(ch.Reason)})
}

// Batch takes the achieved speed and, for frames by time, closes a frame
// once LiveFrameInterval has passed since the last one and ticks have run.
// @spec-link [[rule_stream_cadence]]
func (l *Live) Batch(s *session.Session, b live.Batch) {
	l.target, l.achieve = b.Target, b.Achieved
	if l.byTime && s.Tick() > l.lastFrameTick && b.End.Sub(l.lastFrame) >= LiveFrameInterval {
		l.frameAt(s, b.End)
	}
}

func (l *Live) frameAt(s *session.Session, real time.Time) {
	l.c.Close(s)
	l.lastFrame, l.lastFrameTick = real, s.Tick()
}

// Done reports that the stream has ended, or its subscriber has gone or
// fell behind: the driver calls it no more.
func (l *Live) Done() bool { return l.done.Load() }

// Close ends the stream from its reader's side: the subscriber is closed,
// and the driver drops the observer at its next call.
func (l *Live) Close() {
	l.done.Store(true)
	l.sub.Close()
}
