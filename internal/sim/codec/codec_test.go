package codec

import (
	"bytes"
	"errors"
	"math"
	"testing"
)

// @test-link [[specification_sim_codec]]
func TestEncoderWritesTheCanonicalBytes(t *testing.T) {
	var e Encoder
	e.Raw("hd")
	e.Int(-2)
	e.Float(1.5)
	e.Byte(7)
	e.Bool(true)
	e.Bool(false)
	e.String("ab")
	want := []byte("hd")
	want = append(want, 0xfe, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff)
	want = append(want, 0, 0, 0, 0, 0, 0, 0xf8, 0x3f)
	want = append(want, 7, 1, 0)
	want = append(want, 2, 0, 0, 0, 0, 0, 0, 0, 'a', 'b')
	if !bytes.Equal(e.Bytes(), want) {
		t.Errorf("got % x, want % x", e.Bytes(), want)
	}
	e.Reset()
	if len(e.Bytes()) != 0 {
		t.Error("Reset left bytes")
	}
}

// @test-link [[specification_sim_codec]]
func TestDecoderReadsWhatTheEncoderWrote(t *testing.T) {
	var e Encoder
	e.Raw("hd")
	e.Int(-9)
	e.Float(math.Pi)
	e.Bool(true)
	e.Byte(2)
	e.String("héllo")
	e.Int(0)
	d := NewDecoder(e.Bytes())
	d.Magic("hd")
	if d.Int() != -9 || d.Float() != math.Pi || !d.Bool() || d.Enum(3, "e") != 2 || d.String() != "héllo" || d.Count(8) != 0 {
		t.Error("a value changed")
	}
	if err := d.Done(); err != nil {
		t.Error(err)
	}
}

// @test-link [[specification_sim_codec]]
func TestDecoderRefusesAndKeepsTheFirstError(t *testing.T) {
	cases := map[string]func(d *Decoder){
		"short read":     func(d *Decoder) { d.Int() },
		"bad boolean":    func(d *Decoder) { d.Bool() },
		"bad enum":       func(d *Decoder) { d.Enum(1, "kind") },
		"big count":      func(d *Decoder) { d.Count(1) },
		"wrong magic":    func(d *Decoder) { d.Magic("zz") },
		"trailing bytes": func(d *Decoder) {},
	}
	inputs := map[string][]byte{
		"short read":     {1, 2},
		"bad boolean":    {2},
		"bad enum":       {1},
		"big count":      {9, 0, 0, 0, 0, 0, 0, 0},
		"wrong magic":    {'a', 'b'},
		"trailing bytes": {0},
	}
	for name, read := range cases {
		d := NewDecoder(inputs[name])
		read(d)
		err := d.Done()
		if !errors.Is(err, ErrDecode) {
			t.Errorf("%s: err %v", name, err)
			continue
		}
		first := err.Error()
		d.Int()
		d.Fail("another")
		if d.Int() != 0 || d.Err().Error() != first {
			t.Errorf("%s: the first error was not kept", name)
		}
	}
}
