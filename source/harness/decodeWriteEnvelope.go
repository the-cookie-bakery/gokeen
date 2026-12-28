package harness

import "bytes"
import "encoding/json"

func decodeWriteEnvelope(args json.RawMessage) (writeEnvelope, *Rejection) {

	var envelope writeEnvelope
	decoder := json.NewDecoder(bytes.NewReader(args))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&envelope); err == nil {

		if decoder.More() == false {
			return envelope, nil
		} else {
			return envelope, reject("invalid_arguments", "arguments contain trailing data")

		}
	} else {
		return envelope, reject("invalid_arguments", err.Error())
	}

}
