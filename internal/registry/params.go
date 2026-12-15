package registry

// @spec-link [[entity_parameter_specification]]
// @spec-link [[req_scenario_values]]

import (
	"errors"
	"fmt"
	"math"
	"math/big"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/kluthen/arch_gm/internal/money"
)

// Type is a parameter's value type (MS §10.3, plus enum and list).
type Type int

// The parameter types.
const (
	Integer         Type = iota + 1 // a YAML integer, held as int64
	Decimal                         // a number or string, read exactly from its text, held as float64
	Money                           // a string, at most six decimals, held as micro-units
	Duration                        // "90s", "1h30m"; whole seconds, or milliseconds for a latency
	Instant                         // RFC 3339 in UTC, whole seconds
	Identifier                      // [a-z][a-z0-9-]{0,39}
	Enum                            // one of a fixed list of words
	List                            // a list of scalars of one type, or of parameter blocks
	UTCOffset                       // "+01:00", "-05:30": whole minutes from -12:00 to +14:00
	Text                            // free text, as a label is (MS v0.3 §6.2)
	Period                          // {from, to}: two instants, an objective's during (MS v0.3 §10)
	Record                          // one block of named fields (Fields): an offer effect's account or expense line
	ObjectiveDef                    // an objective as the objectives list writes it, kind and params: an offer effect's
	EffectList                      // a list of offer effects, each its kind and its fields: an offer's (MS v0.3 §8.1)
	DurationOrRange                 // a duration, or {from, to} drawn per occurrence: a power cut's (MS v0.4 §8.4)
	Boolean                         // true or false: an action's flag, set_policy's create and delete (MS v0.5 §21.3)
	typeEnd                         // after the last type: a type is added above it
)

// Types lists every parameter type, in declaration order: what a test
// passes through each switch on a parameter type, so that a type added
// without a case is found.
func Types() []Type {
	out := make([]Type, 0, typeEnd-1)
	for t := Integer; t < typeEnd; t++ {
		out = append(out, t)
	}
	return out
}

var typeNames = map[Type]string{
	Integer: "integer", Decimal: "decimal", Money: "money", Duration: "duration", Instant: "instant",
	Identifier: "identifier", Enum: "enum", List: "list", UTCOffset: "utc_offset", Text: "text",
	Period: "period", Record: "block", ObjectiveDef: "objective", EffectList: "effects",
	DurationOrRange: "duration_range", Boolean: "boolean",
}

// DurationRange is a duration or the range one is drawn from
// (DurationOrRange): a fixed duration has both ends equal.
type DurationRange struct {
	From, To time.Duration
}

// Drawn tells whether the duration is drawn: from before to.
func (d DurationRange) Drawn() bool { return d.From < d.To }

// EffectValue is one offer effect (EffectList): its kind, an entry of the
// effects registry, and its fields checked against the entry's
// specification. The scenario loader reads it.
type EffectValue struct {
	Kind   string
	Params Block
}

// PeriodValue is a period's two instants, from included, to excluded. Either
// may be written as an offset (Param.Relative): FromRel or ToRel is then set,
// its offset in FromOffset or ToOffset, and its instant zero until resolved.
type PeriodValue struct {
	From, To             time.Time
	FromRel, ToRel       bool
	FromOffset, ToOffset time.Duration
}

// ObjectiveValue is an objective an offer effect carries (ObjectiveDef): its
// kind and its parameter block, on and during included, whose instants may
// be offsets from the acceptance. The scenario loader reads it, the
// registry knowing no objective kind.
type ObjectiveValue struct {
	Kind   string
	Params Block
}

func (t Type) String() string {
	if n, ok := typeNames[t]; ok {
		return n
	}
	return fmt.Sprintf("Type(%d)", int(t))
}

// Param declares one parameter of a registry entry. Min, Max and Default are
// written as a scenario writes the value ("5s", "0.5", "100000") and read by
// the same parser, so a bound or a default reads exactly as the file would.
type Param struct {
	Name string // snake_case, unique in its specification
	Type Type
	// Unit is what the value counts, for the catalogue ("MB", "requests per
	// second"). For a duration it is required and is its resolution: "s"
	// (whole seconds) or "ms" (a latency, which alone may use ms).
	Unit     string
	Min, Max string // inclusive bounds; empty for none. Integer, decimal, money and duration only.
	Default  string // filled in when the parameter is absent; empty for none
	Required bool   // absent is refused; a required parameter has no default
	Values   []string
	// Presets are the values a player's editor offers for a duration; the
	// server still takes any value within the bounds (MS v0.5 §21.3, D542).
	Presets []string
	// For a list: the number of items allowed (MaxItems 0: no maximum) and
	// what each item is, either a scalar (Elem, whose Name, Doc and Required
	// are unused) or a block of parameters (Fields).
	MinItems, MaxItems int
	Elem               *Param
	Fields             Spec // a list's item fields, or a record's fields
	// Relative: an instant, or a period's instants, may also be written as
	// an offset "+30d" from a reference the context gives, an offer's
	// acceptance (MS v0.3 §8.1).
	Relative bool
	// OmitDefault: a canonical form writes the value only when it departs
	// from Default, so that a field the format gained after files were
	// written without it leaves their canonical form and hash alone. The
	// checked block still holds the default.
	OmitDefault bool
	Doc         string // what the parameter means, for the catalogue
}

// Spec is a registry entry's parameter specification. An entry that takes no
// parameter declares NoParams; a nil Spec is a missing specification.
type Spec []Param

// NoParams is the specification of an entry that takes no parameter.
var NoParams = Spec{}

// RawKind is what a value looked like in the file, before its type is checked.
type RawKind int

// The raw kinds. A YAML plain scalar that is not a number, a boolean or null
// (a timestamp included) is a string; so is a quoted or block scalar.
const (
	RawString RawKind = iota + 1
	RawNumber
	RawBool
	RawNull
	RawList
	RawBlock
)

var rawKindNames = map[RawKind]string{
	RawString: "a string", RawNumber: "a number", RawBool: "a boolean", RawNull: "null",
	RawList: "a list", RawBlock: "a block",
}

// Raw is a parameter value as read from a scenario file (YAML or JSON), with
// the line it was on (0 when unknown).
type Raw struct {
	Kind   RawKind
	Text   string         // a scalar, exactly as written
	Items  []Raw          // a list
	Fields map[string]Raw // a block
	Line   int
}

// Value is a checked parameter value. The field its type gives is set.
type Value struct {
	Type      Type
	Int       int64         // integer
	Decimal   float64       // decimal
	Money     money.Amount  // money
	Duration  time.Duration // duration
	Instant   time.Time     // instant, in UTC
	Text      string        // identifier, enum, text
	Bool      bool          // boolean
	UTCOffset int           // utc_offset, in whole minutes east of UTC
	Period    PeriodValue   // period
	Range     DurationRange // duration_range
	Items     []Value       // list of scalars
	Blocks    []Block       // list of blocks
	Record    Block         // record
	Objective *ObjectiveValue
	Effects   []EffectValue
	// Relative is set for an instant written as an offset, Offset its
	// duration; Instant is zero until resolved.
	Relative bool
	Offset   time.Duration
}

// Resolved is the value with its offsets, if any, resolved against ref: an
// instant or a period's instants written as offsets become ref plus their
// offset.
func (v Value) Resolved(ref time.Time) Value {
	switch v.Type {
	case Instant:
		if v.Relative {
			v.Instant, v.Relative, v.Offset = ref.Add(v.Offset), false, 0
		}
	case Period:
		if v.Period.FromRel {
			v.Period.From, v.Period.FromRel, v.Period.FromOffset = ref.Add(v.Period.FromOffset), false, 0
		}
		if v.Period.ToRel {
			v.Period.To, v.Period.ToRel, v.Period.ToOffset = ref.Add(v.Period.ToOffset), false, 0
		}
	}
	return v
}

// Block is a checked parameter block: every parameter given, and every absent
// one that has a default.
type Block map[string]Value

// ErrorKind classifies a parameter error.
type ErrorKind int

// The parameter error kinds.
const (
	ErrType     ErrorKind = iota + 1 // the wrong kind of value (a number for a duration)
	ErrSyntax                        // not in the type's syntax
	ErrRange                         // outside the parameter's range, or too many or too few items
	ErrRequired                      // a required parameter is absent
	ErrUnknown                       // a parameter, or an enum value, this engine does not know
)

var errorKindNames = map[ErrorKind]string{
	ErrType: "type", ErrSyntax: "syntax", ErrRange: "range", ErrRequired: "required", ErrUnknown: "unknown",
}

func (k ErrorKind) String() string {
	if n, ok := errorKindNames[k]; ok {
		return n
	}
	return fmt.Sprintf("ErrorKind(%d)", int(k))
}

// ParamError is one refused value in a parameter block. Path is relative to
// the block ("steps[1].cpu_ms"); the caller prefixes the block's own path.
type ParamError struct {
	Path string
	Line int
	Kind ErrorKind
	Msg  string
	Err  error // the UnknownError behind an ErrUnknown, else nil
}

func (e *ParamError) Error() string { return e.Path + ": " + e.Msg }

func (e *ParamError) Unwrap() error { return e.Err }

// Check checks a parameter block against the specification: each value's
// type, syntax and range; an absent required parameter refused; an absent
// optional one given its default; an unknown one refused with the list of
// known ones. Errors come in specification order, unknown names last in name
// order.
func (s Spec) Check(block Raw) (Block, []*ParamError) {
	return s.check("", block)
}

func (s Spec) check(prefix string, block Raw) (Block, []*ParamError) {
	if block.Kind != RawBlock {
		return nil, []*ParamError{typeError(strings.TrimSuffix(prefix, "."), block, "a block of parameters")}
	}
	out := Block{}
	var errs []*ParamError
	for _, p := range s {
		path := prefix + p.Name
		r, given := block.Fields[p.Name]
		switch {
		case given:
			v, perrs := p.check(path, r)
			errs = append(errs, perrs...)
			if perrs == nil {
				out[p.Name] = v
			}
		case p.Required:
			errs = append(errs, &ParamError{Path: path, Line: block.Line, Kind: ErrRequired, Msg: "missing required parameter"})
		case p.Default != "":
			v, err := p.checkScalar(path, defaultRaw(p))
			if err != nil {
				// Validate refuses such a specification; reaching here is a
				// specification the completeness check was not run on.
				panic(fmt.Sprintf("registry: parameter %s: default %q: %v", path, p.Default, err))
			}
			out[p.Name] = v
		}
	}
	var unknown []string
	for name := range block.Fields {
		if s.index(name) < 0 {
			unknown = append(unknown, name)
		}
	}
	slices.Sort(unknown)
	for _, name := range unknown {
		u := &UnknownError{What: "parameter", Name: name, Known: s.names()}
		errs = append(errs, &ParamError{Path: prefix + name, Line: block.Fields[name].Line, Kind: ErrUnknown, Msg: u.Error(), Err: u})
	}
	return out, errs
}

func (s Spec) index(name string) int {
	return slices.IndexFunc(s, func(p Param) bool { return p.Name == name })
}

func (s Spec) names() []string {
	names := make([]string, len(s))
	for i, p := range s {
		names[i] = p.Name
	}
	slices.Sort(names)
	return names
}

// CheckValue checks one value against the parameter, as Check checks it in a
// block: its type, syntax and range, and for a list each item. Errors carry
// paths relative to the value (empty for the value itself, "[1].cpu_ms" for
// an item's field).
func (p Param) CheckValue(r Raw) (Value, []*ParamError) {
	return p.check("", r)
}

func (p Param) check(path string, r Raw) (Value, []*ParamError) {
	if p.Type == EffectList {
		if r.Kind != RawList {
			return Value{}, []*ParamError{typeError(path, r, "a list of effects")}
		}
		if n := len(r.Items); n < p.MinItems || (p.MaxItems > 0 && n > p.MaxItems) {
			return Value{}, []*ParamError{{Path: path, Line: r.Line, Kind: ErrRange,
				Msg: fmt.Sprintf("%d items, outside %s", n, p.itemRange())}}
		}
		return Value{Type: EffectList}, nil
	}
	if p.Type == Record {
		b, errs := p.Fields.check(path+".", r)
		if errs != nil {
			return Value{}, errs
		}
		return Value{Type: Record, Record: b}, nil
	}
	if p.Type != List {
		v, err := p.checkScalar(path, r)
		if err != nil {
			return Value{}, []*ParamError{err}
		}
		return v, nil
	}
	if r.Kind != RawList {
		return Value{}, []*ParamError{typeError(path, r, "a list")}
	}
	if n := len(r.Items); n < p.MinItems || (p.MaxItems > 0 && n > p.MaxItems) {
		return Value{}, []*ParamError{{Path: path, Line: r.Line, Kind: ErrRange,
			Msg: fmt.Sprintf("%d items, outside %s", n, p.itemRange())}}
	}
	v := Value{Type: List}
	var errs []*ParamError
	for i, item := range r.Items {
		itemPath := fmt.Sprintf("%s[%d]", path, i)
		if p.Fields != nil {
			b, berrs := p.Fields.check(itemPath+".", item)
			errs = append(errs, berrs...)
			v.Blocks = append(v.Blocks, b)
			continue
		}
		iv, err := p.Elem.checkScalar(itemPath, item)
		if err != nil {
			errs = append(errs, err)
		}
		v.Items = append(v.Items, iv)
	}
	if errs != nil {
		return Value{}, errs
	}
	return v, nil
}

func (p Param) itemRange() string {
	if p.MaxItems == 0 {
		return fmt.Sprintf("at least %d", p.MinItems)
	}
	if p.MinItems == p.MaxItems {
		return fmt.Sprintf("exactly %d", p.MinItems)
	}
	return fmt.Sprintf("%d to %d", p.MinItems, p.MaxItems)
}

// checkScalar checks a value of any type but list: its kind, its syntax,
// then its range.
func (p Param) checkScalar(path string, r Raw) (Value, *ParamError) {
	v, ord, err := p.parse(path, r)
	if err != nil {
		return Value{}, err
	}
	if ord == nil {
		return v, nil
	}
	if p.Min != "" && ord.Cmp(p.bound(p.Min)) < 0 {
		return Value{}, &ParamError{Path: path, Line: r.Line, Kind: ErrRange, Msg: fmt.Sprintf("%s is below the minimum %s", r.Text, p.Min)}
	}
	if p.Max != "" && ord.Cmp(p.bound(p.Max)) > 0 {
		return Value{}, &ParamError{Path: path, Line: r.Line, Kind: ErrRange, Msg: fmt.Sprintf("%s is above the maximum %s", r.Text, p.Max)}
	}
	return v, nil
}

// bound reads a bound Validate has accepted.
func (p Param) bound(text string) *big.Rat {
	_, ord, err := p.parse("", defaultRawOf(p.Type, text))
	if err != nil || ord == nil {
		panic(fmt.Sprintf("registry: parameter %s: bound %q: %v", p.Name, text, err))
	}
	return ord
}

// parse reads a scalar by the parameter's type. For a type with a range it
// also returns the value's exact order key, which the bounds are compared
// with.
func (p Param) parse(path string, r Raw) (Value, *big.Rat, *ParamError) {
	syntax := func(msg string) *ParamError {
		return &ParamError{Path: path, Line: r.Line, Kind: ErrSyntax, Msg: msg}
	}
	switch p.Type {
	case Integer:
		if r.Kind != RawNumber {
			return Value{}, nil, typeError(path, r, "an integer")
		}
		if !integerSyntax.MatchString(r.Text) {
			return Value{}, nil, syntax(fmt.Sprintf("%q is not an integer", r.Text))
		}
		n, err := strconv.ParseInt(r.Text, 10, 64)
		if err != nil {
			return Value{}, nil, &ParamError{Path: path, Line: r.Line, Kind: ErrRange, Msg: fmt.Sprintf("%s is too large", r.Text)}
		}
		return Value{Type: Integer, Int: n}, new(big.Rat).SetInt64(n), nil

	case Decimal:
		if r.Kind != RawNumber && r.Kind != RawString {
			return Value{}, nil, typeError(path, r, "a decimal number")
		}
		if !decimalSyntax.MatchString(r.Text) {
			return Value{}, nil, syntax(fmt.Sprintf("%q is not a decimal (digits, an optional point and digits; no exponent)", r.Text))
		}
		exact, ok := new(big.Rat).SetString(r.Text)
		if !ok {
			return Value{}, nil, syntax(fmt.Sprintf("%q is not a decimal", r.Text))
		}
		f, _ := exact.Float64()
		if math.IsInf(f, 0) {
			return Value{}, nil, &ParamError{Path: path, Line: r.Line, Kind: ErrRange, Msg: fmt.Sprintf("%s is too large", r.Text)}
		}
		return Value{Type: Decimal, Decimal: f}, exact, nil

	case Money:
		if r.Kind != RawString {
			return Value{}, nil, typeError(path, r, `an amount of money as a string such as "49.00"`)
		}
		// Read within the widest range of MS §9.1; the parameter's own
		// bounds are checked after.
		a, err := money.Parse(r.Text, -money.MaxAbsAmount, money.MaxAbsAmount)
		if errors.Is(err, money.ErrRange) {
			return Value{}, nil, &ParamError{Path: path, Line: r.Line, Kind: ErrRange,
				Msg: fmt.Sprintf("%s is outside the amounts the engine holds (at most %s in absolute value)", r.Text, money.MaxAbsAmount.Display())}
		}
		if err != nil {
			return Value{}, nil, syntax(fmt.Sprintf("%q is not an amount (digits, an optional point and at most six decimals; no exponent)", r.Text))
		}
		return Value{Type: Money, Money: a}, big.NewRat(int64(a), money.MicrosPerUnit), nil

	case Duration:
		if r.Kind != RawString {
			return Value{}, nil, typeError(path, r, `a duration string such as "90s"`)
		}
		d, err := parseDuration(r.Text, p.Unit == "ms")
		if err != nil {
			pe := syntax(err.Error())
			if err == errDurationTooLarge {
				pe.Kind = ErrRange
			}
			return Value{}, nil, pe
		}
		return Value{Type: Duration, Duration: d}, new(big.Rat).SetInt64(int64(d)), nil

	case Instant:
		if r.Kind != RawString {
			return Value{}, nil, typeError(path, r, `an instant such as "2027-01-20T10:30:00Z"`)
		}
		if p.Relative && strings.HasPrefix(r.Text, "+") {
			d, err := parseDuration(r.Text[1:], false)
			if err != nil {
				return Value{}, nil, syntax(fmt.Sprintf("%q is not an offset such as +30d: %v", r.Text, err))
			}
			return Value{Type: Instant, Relative: true, Offset: d}, nil, nil
		}
		t, err := time.Parse(instantLayout, r.Text)
		if err != nil || t.Format(instantLayout) != r.Text {
			return Value{}, nil, syntax(fmt.Sprintf("%q is not an instant in UTC to the second, such as 2027-01-20T10:30:00Z", r.Text))
		}
		return Value{Type: Instant, Instant: t.UTC()}, nil, nil

	case Identifier:
		if r.Kind != RawString {
			return Value{}, nil, typeError(path, r, "an identifier")
		}
		if !identifierSyntax.MatchString(r.Text) {
			return Value{}, nil, syntax(fmt.Sprintf("%q is not an identifier (a lowercase letter, then up to 39 lowercase letters, digits or hyphens)", r.Text))
		}
		return Value{Type: Identifier, Text: r.Text}, nil, nil

	case Enum:
		if r.Kind != RawString {
			return Value{}, nil, typeError(path, r, "one of "+strings.Join(sorted(p.Values), ", "))
		}
		if !slices.Contains(p.Values, r.Text) {
			u := &UnknownError{What: lastName(path, p.Name), Name: r.Text, Known: sorted(p.Values)}
			return Value{}, nil, &ParamError{Path: path, Line: r.Line, Kind: ErrUnknown, Msg: u.Error(), Err: u}
		}
		return Value{Type: Enum, Text: r.Text}, nil, nil

	case UTCOffset:
		if r.Kind != RawString {
			return Value{}, nil, typeError(path, r, `a UTC offset string such as "+01:00"`)
		}
		minutes, err := ParseUTCOffset(r.Text)
		if err != nil {
			pe := syntax(err.Error())
			if errors.Is(err, errUTCOffsetRange) {
				pe.Kind = ErrRange
			}
			return Value{}, nil, pe
		}
		return Value{Type: UTCOffset, UTCOffset: minutes}, nil, nil

	case Period:
		return parsePeriod(path, r, p.Relative)

	case DurationOrRange:
		return p.parseRange(path, r)

	case ObjectiveDef:
		if r.Kind != RawBlock {
			return Value{}, nil, typeError(path, r, "an objective, {kind, params}")
		}
		return Value{Type: ObjectiveDef}, nil, nil

	case Text:
		if r.Kind != RawString {
			return Value{}, nil, typeError(path, r, "text")
		}
		return Value{Type: Text, Text: r.Text}, nil, nil

	case Boolean:
		if r.Kind != RawBool {
			return Value{}, nil, typeError(path, r, "true or false")
		}
		return Value{Type: Boolean, Bool: r.Text == "true"}, nil, nil
	}
	panic(fmt.Sprintf("registry: parameter %s: type %v has no scalar parser", path, p.Type))
}

// lastName is the parameter's own name, the last element of its path, for an
// enum inside a list whose Elem has none.
func lastName(path, name string) string {
	if name != "" {
		return name
	}
	if i := strings.LastIndexByte(path, '['); i >= 0 {
		path = path[:i]
	}
	return path[strings.LastIndexByte(path, '.')+1:]
}

func typeError(path string, r Raw, want string) *ParamError {
	got := rawKindNames[r.Kind]
	if got == "" {
		got = "nothing"
	}
	return &ParamError{Path: path, Line: r.Line, Kind: ErrType, Msg: fmt.Sprintf("expected %s, found %s", want, got)}
}

func sorted(values []string) []string {
	s := slices.Clone(values)
	slices.Sort(s)
	return s
}

var (
	integerSyntax    = regexp.MustCompile(`^-?[0-9]+$`)
	decimalSyntax    = regexp.MustCompile(`^-?[0-9]+(\.[0-9]+)?$`)
	identifierSyntax = regexp.MustCompile(`^[a-z][a-z0-9-]{0,39}$`)
	paramNameSyntax  = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
	durationPart     = regexp.MustCompile(`^([0-9]+)(ms|s|m|h|d)`)
)

const instantLayout = "2006-01-02T15:04:05Z"

// The UTC offsets a scenario may write (MS §10.3), in minutes.
const (
	MinUTCOffset = -12 * 60
	MaxUTCOffset = 14 * 60
)

var (
	utcOffsetSyntax   = regexp.MustCompile(`^([+-])([0-9]{2}):([0-9]{2})$`)
	errUTCOffsetRange = errors.New("UTC offset out of range")
)

// ParseUTCOffset reads a UTC offset, "+01:00" or "-05:30", into whole minutes
// east of UTC: the sign always written, two digits of hours and two of
// minutes (00 to 59), from -12:00 to +14:00; "-00:00" is refused, "+00:00"
// being the one way to write zero. An offset past the bounds is an error
// wrapping a range error.
func ParseUTCOffset(text string) (int, error) {
	m := utcOffsetSyntax.FindStringSubmatch(text)
	if m == nil {
		return 0, fmt.Errorf("%q is not a UTC offset such as \"+01:00\" or \"-05:30\" (the sign always written)", text)
	}
	hours, _ := strconv.Atoi(m[2])
	mins, _ := strconv.Atoi(m[3])
	if mins > 59 {
		return 0, fmt.Errorf("%q: the minutes of a UTC offset go from 00 to 59", text)
	}
	if text == "-00:00" {
		return 0, fmt.Errorf(`"-00:00" is not a UTC offset: write "+00:00"`)
	}
	total := hours*60 + mins
	if m[1] == "-" {
		total = -total
	}
	if total < MinUTCOffset || total > MaxUTCOffset {
		return 0, fmt.Errorf("%w: %q is outside -12:00 to +14:00", errUTCOffsetRange, text)
	}
	return total, nil
}

// FormatUTCOffset writes whole minutes east of UTC as a UTC offset, "+05:30"
// or "-05:00", "+00:00" for zero: the text ParseUTCOffset reads back.
func FormatUTCOffset(minutes int) string {
	sign := '+'
	if minutes < 0 {
		sign, minutes = '-', -minutes
	}
	return fmt.Sprintf("%c%02d:%02d", sign, minutes/60, minutes%60)
}

type durationUnit struct {
	name string
	size time.Duration
}

// The duration units, largest first: a duration names each at most once, in
// this order ("1h30m", not "30m1h").
var durationUnits = []durationUnit{
	{"d", 24 * time.Hour}, {"h", time.Hour}, {"m", time.Minute}, {"s", time.Second}, {"ms", time.Millisecond},
}

var errDurationTooLarge = fmt.Errorf("duration too large")

// ParseDuration reads a duration as a scenario writes one (MS §10.3), in
// whole seconds: its d, h, m and s parts, largest first, each at most once
// ("90s", "1h30m"). The command line's durations read through it.
func ParseDuration(text string) (time.Duration, error) { return parseDuration(text, false) }

func parseDuration(text string, latency bool) (time.Duration, error) {
	if text == "" {
		return 0, fmt.Errorf(`"" is not a duration such as "90s" or "1h30m"`)
	}
	units := "d, h, m, s"
	if latency {
		units += ", ms"
	}
	var total time.Duration
	next := 0 // the first unit still allowed
	for rest := text; rest != ""; {
		m := durationPart.FindStringSubmatch(rest)
		if m == nil {
			return 0, fmt.Errorf("%q is not a duration such as \"90s\" or \"1h30m\" (units %s)", text, units)
		}
		rest = rest[len(m[0]):]
		u := slices.IndexFunc(durationUnits, func(x durationUnit) bool { return x.name == m[2] })
		if u < next {
			return 0, fmt.Errorf("%q: units go largest first, each once", text)
		}
		next = u + 1
		if m[2] == "ms" && !latency {
			return 0, fmt.Errorf("%q: ms only for a latency; this duration is in whole seconds", text)
		}
		n, err := strconv.ParseInt(m[1], 10, 64)
		size := durationUnits[u].size
		if err != nil || n > (math.MaxInt64-int64(total))/int64(size) {
			return 0, errDurationTooLarge
		}
		total += time.Duration(n) * size
	}
	return total, nil
}

// defaultRaw is the raw value a default reads as.
func defaultRaw(p Param) Raw { return defaultRawOf(p.Type, p.Default) }

// DefaultValue is the value an absent parameter is given: its default, read
// by its type; false for a parameter without a scalar default.
func (p Param) DefaultValue() (Value, bool) {
	if p.Default == "" || p.Type == List || p.Type == Record {
		return Value{}, false
	}
	v, err := p.checkScalar(p.Name, defaultRaw(p))
	if err != nil {
		return Value{}, false
	}
	return v, true
}

func defaultRawOf(t Type, text string) Raw {
	if t == Integer || t == Decimal {
		return Raw{Kind: RawNumber, Text: text}
	}
	return Raw{Kind: RawString, Text: text}
}

// Validate checks the specification itself: names, types, units, bounds and
// defaults that read by their own type, defaults within range, list items
// declared. The completeness check runs it on every entry.
func (s Spec) Validate() []error {
	var errs []error
	seen := map[string]bool{}
	for _, p := range s {
		if seen[p.Name] {
			errs = append(errs, fmt.Errorf("parameter %q declared twice", p.Name))
		}
		seen[p.Name] = true
		errs = append(errs, p.validate(false)...)
	}
	return errs
}

func (p Param) validate(elem bool) []error {
	name := p.Name
	if elem {
		name = "list item"
	}
	var errs []error
	fail := func(format string, args ...any) {
		errs = append(errs, fmt.Errorf("parameter %q: "+format, append([]any{name}, args...)...))
	}
	if !elem {
		if !paramNameSyntax.MatchString(p.Name) {
			fail("the name is not snake_case")
		}
		if strings.TrimSpace(p.Doc) == "" {
			fail("no documentation")
		}
	}
	if _, ok := typeNames[p.Type]; !ok {
		fail("no type")
		return errs
	}
	if _, ok := p.DefaultValue(); p.OmitDefault && !ok {
		fail("left out at its default, and it has no scalar default")
	}
	ranged := p.Type == Integer || p.Type == Decimal || p.Type == Money || p.Type == Duration || p.Type == DurationOrRange
	if !ranged && (p.Min != "" || p.Max != "") {
		fail("a %v has no range", p.Type)
	}
	if p.Type == Duration && p.Unit != "s" && p.Unit != "ms" {
		fail(`a duration's unit is "s" or "ms", not %q`, p.Unit)
	}
	if p.Type == DurationOrRange && p.Unit != "s" {
		fail(`a duration range's unit is "s", not %q`, p.Unit)
	}
	if p.Type != Enum && p.Values != nil {
		fail("only an enum has values")
	}
	if p.Type == Enum && len(p.Values) == 0 {
		fail("an enum without values")
	}
	if p.Type != List && (p.Elem != nil || ((p.MinItems != 0 || p.MaxItems != 0) && p.Type != EffectList)) {
		fail("only a list has items")
	}
	if p.Type != List && p.Type != Record && p.Fields != nil {
		fail("only a list or a record has fields")
	}
	if p.Relative && p.Type != Instant && p.Type != Period {
		fail("only an instant or a period may be relative")
	}
	if p.Type == Record {
		if p.Default != "" || p.Fields == nil {
			fail("a record declares its fields and has no default")
		}
		for _, err := range p.Fields.Validate() {
			fail("%v", err)
		}
		return errs
	}
	if p.Required && p.Default != "" {
		fail("required, yet with a default")
	}
	if len(errs) > 0 {
		return errs
	}
	if p.Type == List {
		p.validateList(fail)
		return errs
	}
	var lo, hi *big.Rat
	for _, b := range []struct {
		what string
		text string
		ord  **big.Rat
	}{{"minimum", p.Min, &lo}, {"maximum", p.Max, &hi}} {
		if b.text == "" {
			continue
		}
		_, ord, err := p.parse("", defaultRawOf(p.Type, b.text))
		if err != nil {
			fail("%s %q: %s", b.what, b.text, err.Msg)
			continue
		}
		*b.ord = ord
	}
	if lo != nil && hi != nil && lo.Cmp(hi) > 0 {
		fail("minimum %s above maximum %s", p.Min, p.Max)
	}
	if p.Default != "" && len(errs) == 0 {
		if _, err := p.checkScalar("", defaultRaw(p)); err != nil {
			fail("default %q: %s", p.Default, err.Msg)
		}
	}
	return errs
}

func (p Param) validateList(fail func(string, ...any)) {
	switch {
	case p.Default != "":
		fail("a list has no default")
	case (p.Elem == nil) == (p.Fields == nil):
		fail("a list declares either its item type or its item fields")
	case p.MinItems < 0 || p.MaxItems < 0 || (p.MaxItems > 0 && p.MinItems > p.MaxItems):
		fail("item bounds %d to %d", p.MinItems, p.MaxItems)
	case p.Elem != nil && p.Elem.Type == List:
		fail("a list of lists")
	case p.Elem != nil:
		for _, err := range p.Elem.validate(true) {
			fail("%v", err)
		}
	default:
		for _, err := range p.Fields.Validate() {
			fail("%v", err)
		}
	}
}

// periodFields are a period's two instants, in the order they are written.
var periodFields = []string{"from", "to"}

// parsePeriod reads a period: a block of exactly from and to, each an
// instant. Their order against each other and the game is stage 3's.
func parsePeriod(path string, r Raw, relative bool) (Value, *big.Rat, *ParamError) {
	if r.Kind != RawBlock {
		return Value{}, nil, typeError(path, r, "a period, {from, to}")
	}
	for name, f := range r.Fields {
		if !slices.Contains(periodFields, name) {
			u := &UnknownError{What: "period field", Name: name, Known: periodFields}
			return Value{}, nil, &ParamError{Path: path + "." + name, Line: f.Line, Kind: ErrUnknown, Msg: u.Error(), Err: u}
		}
	}
	var at [2]Value
	for i, name := range periodFields {
		f, ok := r.Fields[name]
		if !ok {
			return Value{}, nil, &ParamError{Path: path + "." + name, Line: r.Line, Kind: ErrRequired, Msg: "missing required parameter"}
		}
		v, _, err := Param{Name: name, Type: Instant, Relative: relative}.parse(path+"."+name, f)
		if err != nil {
			return Value{}, nil, err
		}
		at[i] = v
	}
	return Value{Type: Period, Period: PeriodValue{
		From: at[0].Instant, To: at[1].Instant, FromRel: at[0].Relative, ToRel: at[1].Relative,
		FromOffset: at[0].Offset, ToOffset: at[1].Offset,
	}}, nil, nil
}

// parseRange reads a duration range: a duration, both ends at once, ordered
// against the bounds; or a block of exactly from and to, each a duration
// within the bounds. Their order against each other is stage 3's.
func (p Param) parseRange(path string, r Raw) (Value, *big.Rat, *ParamError) {
	end := Param{Name: p.Name, Type: Duration, Unit: p.Unit, Min: p.Min, Max: p.Max}
	switch r.Kind {
	case RawString:
		v, ord, err := end.parse(path, r)
		if err != nil {
			return Value{}, nil, err
		}
		return Value{Type: DurationOrRange, Range: DurationRange{From: v.Duration, To: v.Duration}}, ord, nil
	case RawBlock:
	default:
		return Value{}, nil, typeError(path, r, `a duration such as "30m", or {from, to}`)
	}
	for name, f := range r.Fields {
		if !slices.Contains(periodFields, name) {
			u := &UnknownError{What: "duration range field", Name: name, Known: periodFields}
			return Value{}, nil, &ParamError{Path: path + "." + name, Line: f.Line, Kind: ErrUnknown, Msg: u.Error(), Err: u}
		}
	}
	var at [2]time.Duration
	for i, name := range periodFields {
		f, ok := r.Fields[name]
		if !ok {
			return Value{}, nil, &ParamError{Path: path + "." + name, Line: r.Line, Kind: ErrRequired, Msg: "missing required parameter"}
		}
		v, err := end.checkScalar(path+"."+name, f)
		if err != nil {
			return Value{}, nil, err
		}
		at[i] = v.Duration
	}
	return Value{Type: DurationOrRange, Range: DurationRange{From: at[0], To: at[1]}}, nil, nil
}
