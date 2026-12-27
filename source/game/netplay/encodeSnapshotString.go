package netplay

import "bytes"
import "errors"

func encodeSnapshotString(buf *bytes.Buffer, text string) error {

	if len(text) > maxSnapshotString {
		return errors.New("snapshot string too long")
	} else {
		if err := buf.WriteByte(byte(len(text))); err == nil {

			_, err := buf.WriteString(text)
			return err

		} else {
			return err
		}
	}

}
