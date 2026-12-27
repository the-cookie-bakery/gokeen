package levels

import "bytes"
import "encoding/json"

func decodeStrict(raw json.RawMessage, out any) error {

	if len(bytes.TrimSpace(raw)) == 0 {
		raw = []byte("{}")
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(out); err == nil {
		return nil
	} else {
		return err
	}

}
