package netplay

import "bytes"

func decodeSnapshotString(rd *bytes.Reader) (string, error) {

	length, err := rd.ReadByte()
	if err == nil {
		if length == 0 {
			return "", nil
		} else {

			data := make([]byte, int(length))
			if _, err := rd.Read(data); err == nil {
				return string(data), nil
			} else {
				return "", err
			}

		}
	} else {
		return "", err
	}

}
