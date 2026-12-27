package netplay

import "crypto/rand"
import "encoding/binary"

func newToken() uint32 {

	var b [4]byte
	if _, err := rand.Read(b[:]); err == nil {
		if v := binary.LittleEndian.Uint32(b[:]); v != 0 {
			return v
		}
	}
	return 0xA5A50001

}
