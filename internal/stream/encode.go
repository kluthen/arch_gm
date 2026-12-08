package stream

// @spec-link [[specification_state_stream]]
// @spec-link [[req_state_stream]]

import (
	"bytes"
	"encoding/json"
	"io"
)

// Marshal is message m's JSON, the same in every encoding: its fields in
// the type's order, HTML escaping off, no final newline.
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
func WriteNDJSON(w io.Writer, m Message) error {
	data, err := Marshal(m)
	if err != nil {
		return err
	}
	_, err = w.Write(append(data, '\n'))
	return err
}
