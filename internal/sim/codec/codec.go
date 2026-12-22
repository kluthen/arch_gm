// Package codec is the canonical encoding's encoder and decoder
// (specification_sim_codec): the bytes of a saved state are fixed here, and
// each subsystem writes and reads only its own values through these two
// types. It holds no game state and imports nothing of the engine.
package codec

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
)

// ErrDecode is why an encoding was refused; every decoding error wraps it.
var ErrDecode = errors.New("sim: decoding")

// Encoder writes the canonical encoding: an integer, a count or a length
// as an int64, little-endian; a float64 as its IEEE 754 bits, little-endian;
// a boolean or an enumeration as one byte; a string as its byte length then
// its UTF-8 bytes; a list as its length then its items. The zero value is
// an empty encoder.
type Encoder struct {
	buf []byte
}

// Int appends an integer, a count or a length.
// @spec-link [[specification_state_encoding]]
func (e *Encoder) Int(v int64) { e.buf = binary.LittleEndian.AppendUint64(e.buf, uint64(v)) }

// Float appends a float64 as its IEEE 754 bits.
// @spec-link [[specification_state_encoding]]
func (e *Encoder) Float(v float64) {
	e.buf = binary.LittleEndian.AppendUint64(e.buf, math.Float64bits(v))
}

// Byte appends one byte: an enumeration value.
func (e *Encoder) Byte(v uint8) { e.buf = append(e.buf, v) }

// Bool appends a boolean as one byte, 0 or 1.
func (e *Encoder) Bool(v bool) {
	if v {
		e.Byte(1)
	} else {
		e.Byte(0)
	}
}

// String appends a string's byte length, then its bytes.
// @spec-link [[specification_state_encoding]]
func (e *Encoder) String(s string) {
	e.Int(int64(len(s)))
	e.buf = append(e.buf, s...)
}

// Raw appends s's bytes alone: a header's magic.
func (e *Encoder) Raw(s string) { e.buf = append(e.buf, s...) }

// Reset empties the encoder, keeping its capacity.
func (e *Encoder) Reset() { e.buf = e.buf[:0] }

// Bytes is what has been written, not a copy: it is valid until the next
// write or Reset.
func (e *Encoder) Bytes() []byte { return e.buf }

// Decoder reads what Encoder writes. Its first failure sticks: every later
// read gives a zero value, and Err says where it failed.
type Decoder struct {
	buf []byte
	off int
	err error
}

// NewDecoder reads buf from its start.
func NewDecoder(buf []byte) *Decoder { return &Decoder{buf: buf} }

// Fail records the first failure, wrapping ErrDecode with the byte it was
// at; a later one is ignored.
// @spec-link [[specification_sim_codec]]
func (d *Decoder) Fail(format string, args ...any) {
	if d.err == nil {
		d.err = fmt.Errorf("%w: at byte %d: %s", ErrDecode, d.off, fmt.Sprintf(format, args...))
	}
}

// Err is the first failure, nil while there is none.
func (d *Decoder) Err() error { return d.err }

// Left is the number of bytes not yet read.
func (d *Decoder) Left() int { return len(d.buf) - d.off }

func (d *Decoder) take(n int) []byte {
	if d.err != nil {
		return nil
	}
	if n < 0 || n > len(d.buf)-d.off {
		d.Fail("%d bytes wanted, %d left", n, len(d.buf)-d.off)
		return nil
	}
	b := d.buf[d.off : d.off+n]
	d.off += n
	return b
}

// Int reads an integer, a count or a length.
func (d *Decoder) Int() int64 {
	b := d.take(8)
	if b == nil {
		return 0
	}
	return int64(binary.LittleEndian.Uint64(b))
}

// Float reads a float64.
func (d *Decoder) Float() float64 {
	b := d.take(8)
	if b == nil {
		return 0
	}
	return math.Float64frombits(binary.LittleEndian.Uint64(b))
}

// Byte reads one byte.
func (d *Decoder) Byte() uint8 {
	b := d.take(1)
	if b == nil {
		return 0
	}
	return b[0]
}

// Enum reads an enumeration of n values, numbered from 0.
func (d *Decoder) Enum(n uint8, what string) uint8 {
	v := d.Byte()
	if v >= n {
		d.Fail("%s %d is not one of its %d values", what, v, n)
		return 0
	}
	return v
}

// Bool reads a boolean: 0 or 1.
func (d *Decoder) Bool() bool { return d.Enum(2, "boolean") == 1 }

// Count reads a list's length; each item takes at least least bytes, so a
// length the rest cannot hold is refused before anything is allocated.
func (d *Decoder) Count(least int) int {
	n := d.Int()
	if n < 0 || n > int64((len(d.buf)-d.off)/max(least, 1)) {
		d.Fail("a length of %d does not fit in what is left", n)
		return 0
	}
	return int(n)
}

// String reads a string.
func (d *Decoder) String() string { return string(d.take(d.Count(1))) }

// Magic reads a header's bytes and fails when they are not m.
func (d *Decoder) Magic(m string) {
	if b := d.take(len(m)); d.err == nil && string(b) != m {
		d.Fail("the header is not %s", m)
	}
}

// Done fails when anything is left, and returns the first failure.
func (d *Decoder) Done() error {
	if d.err == nil && d.off != len(d.buf) {
		d.Fail("%d bytes left over", len(d.buf)-d.off)
	}
	return d.err
}
