package netplay

import "bytes"
import "encoding/binary"

func decodeSnapshotBytes(rd *bytes.Reader) ([]byte, error) {

	var length uint16
	if err := binary.Read(rd, binary.LittleEndian, &length); err == nil {
		if length == 0 {
			return nil, nil
		} else {

			data := make([]byte, int(length))
			if _, err := rd.Read(data); err == nil {
				return data, nil
			} else {
				return nil, err
			}

		}
	} else {
		return nil, err
	}

}
