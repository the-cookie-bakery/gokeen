package netplay

import "bytes"
import "encoding/binary"
import "errors"

func encodeSnapshotBytes(buf *bytes.Buffer, data []byte) error {

	if len(data) > 4096 {
		return errors.New("snapshot data too large")
	} else {
		if err := binary.Write(buf, binary.LittleEndian, uint16(len(data))); err == nil {

			_, err := buf.Write(data)
			return err

		} else {
			return err
		}
	}

}
