package httpapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/view"
)

// The body caps (MS §14.6): 64 KiB, and 16 MiB for an author's game from a
// scenario or save document.
const (
	BodyCap       = 64 << 10
	AuthorBodyCap = 16 << 20
)

// bodyCap is the cap of a request's body on route.
// @spec-link [[rule_request_inputs_bounded]]
func bodyCap(route string, author bool) int64 {
	if route == routeCreate && author {
		return AuthorBodyCap
	}
	return BodyCap
}

// decodeBody reads r's JSON body into v: unknown fields and anything after
// the document are refused invalid_request, an unknown field named in the
// refusal's path; a body over its cap is the reader's
// *http.MaxBytesError, refused too_large.
// @spec-link [[rule_request_inputs_bounded]]
// @spec-link [[rule_api_errors_have_stable_codes]]
func decodeBody(r *http.Request, v any) error {
	data, err := io.ReadAll(r.Body)
	if err != nil {
		var mb *http.MaxBytesError
		if errors.As(err, &mb) {
			return err
		}
		return refuse(codeInvalidRequest, "", "reading the body: %v", err)
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return refuse(codeInvalidRequest, unknownField(err), "the body: %v", err)
	}
	if _, err := dec.Token(); err != io.EOF {
		return refuse(codeInvalidRequest, "", "the body has data after its document")
	}
	return nil
}

// unknownField is the field a decoding error refuses as unknown, empty
// for any other error: encoding/json names it in its message, its only
// report of it.
// @spec-link [[rule_api_errors_have_stable_codes]]
func unknownField(err error) string {
	name, unknown := strings.CutPrefix(err.Error(), `json: unknown field "`)
	if !unknown {
		return ""
	}
	return strings.TrimSuffix(name, `"`)
}

// queryView is ?view=: player by default, or omniscient (the guards have
// refused it to a server that does not serve it).
func queryView(r *http.Request) (view.View, error) {
	switch q := r.URL.Query().Get("view"); q {
	case "", "player":
		return view.Player, nil
	case "omniscient":
		return view.Omniscient, nil
	default:
		return 0, refuse(codeInvalidParams, "view", "view %q is neither player nor omniscient", q)
	}
}

// queryTick is a tick parameter, def when absent: a non-negative integer.
func queryTick(r *http.Request, name string, def int64) (int64, bool, error) {
	q := r.URL.Query()
	if !q.Has(name) {
		return def, false, nil
	}
	n, err := strconv.ParseInt(q.Get(name), 10, 64)
	if err != nil || n < 0 {
		return 0, false, refuse(codeInvalidParams, name, "%s %q is not a tick", name, q.Get(name))
	}
	return n, true, nil
}

// queryDuration is a duration parameter written as a scenario's are, 0
// when absent, at least least and at most most.
func queryDuration(r *http.Request, name string, least, most time.Duration) (time.Duration, error) {
	q := r.URL.Query()
	if !q.Has(name) {
		return 0, nil
	}
	d, err := registry.ParseDuration(q.Get(name))
	if err != nil {
		return 0, refuse(codeInvalidParams, name, "%s %q: %v", name, q.Get(name), err)
	}
	if d < least || d > most {
		return 0, refuse(codeInvalidParams, name, "%s %v is not between %v and %v", name, d, least, most)
	}
	return d, nil
}

// queryInstant is an RFC 3339 instant parameter, def when absent.
func queryInstant(r *http.Request, name string, def time.Time) (time.Time, error) {
	q := r.URL.Query()
	if !q.Has(name) {
		return def, nil
	}
	t, err := time.Parse(time.RFC3339, q.Get(name))
	if err != nil {
		return time.Time{}, refuse(codeInvalidParams, name, "%s %q is not an RFC 3339 instant", name, q.Get(name))
	}
	return t, nil
}

// extendDeadlines lets a response outlive the server's timeouts: until
// deadline, or with a zero deadline for as long as it runs. A long
// response must lift its read deadline too, or the server would cancel
// its request's context once the read timeout passes.
// @spec-link [[api_http_server]]
// @spec-link [[rule_request_inputs_bounded]]
func extendDeadlines(w http.ResponseWriter, deadline time.Time) error {
	rc := http.NewResponseController(w)
	if err := rc.SetWriteDeadline(deadline); err != nil {
		return err
	}
	return rc.SetReadDeadline(deadline)
}
