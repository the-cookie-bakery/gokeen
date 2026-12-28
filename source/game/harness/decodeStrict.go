package gameharness

import "bytes"
import "encoding/json"
import "fmt"

func decodeStrict(data []byte, target any) error {

	if len(bytes.TrimSpace(data)) != 0 {

		decoder := json.NewDecoder(bytes.NewReader(data))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(target); err == nil {
			return nil
		} else {
			return err
		}

	} else {
		return fmt.Errorf("gameharness.World.SyncBase: Empty payload")
	}

}
