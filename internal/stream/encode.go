package stream

// @spec-link [[req_state_stream]]

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
)

// Marshal is message m's JSON, the same in every encoding: its fields in
// the type's order, HTML escaping off, no final newline.
// @spec-link [[specification_state_stream]]
func Marshal(m Message) ([]byte, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(m); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(b.Bytes(), []byte("\n")), nil
}

// WriteNDJSON writes message m as one NDJSON line: its JSON and a newline.
// @spec-link [[specification_state_stream]]
func WriteNDJSON(w io.Writer, m Message) error {
	data, err := Marshal(m)
	if err != nil {
		return err
	}
	_, err = w.Write(append(data, '\n'))
	return err
}

// WriteSSE writes message m as one server-sent event: its type as the
// event's name, its seq as the event's id, its JSON, the same as
// Marshal's, as the data, then the blank line that ends the event.
// @spec-link [[specification_state_stream]]
func WriteSSE(w io.Writer, m Message) error {
	data, err := Marshal(m)
	if err != nil {
		return err
	}
	h := m.header()
	var b bytes.Buffer
	fmt.Fprintf(&b, "event: %s\nid: %d\ndata: ", h.Type, h.Seq)
	b.Write(data)
	b.WriteString("\n\n")
	_, err = w.Write(b.Bytes())
	return err
}
