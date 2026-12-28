package netplay

import "gokeen/game/session"
import "encoding/binary"
import "math"

// EncodeInput packs one command into a fixed 56-byte UDP datagram.
func EncodeInput(token, seq uint32, cmd session.Command) []byte {

	buf := make([]byte, 56)
	copy(buf[0:4], inputMagic[:])
	binary.LittleEndian.PutUint32(buf[4:8], token)
	binary.LittleEndian.PutUint32(buf[8:12], seq)
	binary.LittleEndian.PutUint32(buf[12:16], math.Float32bits(cmd.Forward))
	binary.LittleEndian.PutUint32(buf[16:20], math.Float32bits(cmd.Strafe))
	binary.LittleEndian.PutUint32(buf[20:24], math.Float32bits(cmd.Yaw))
	binary.LittleEndian.PutUint32(buf[24:28], math.Float32bits(cmd.Pitch))
	var flags uint32
	if cmd.Dodge == true {
		flags |= 128
	}
	if cmd.Special == true {
		flags |= 64
	}
	if cmd.Jump == true {
		flags |= 1
	}
	if cmd.Fire == true {
		flags |= 2
	}
	if cmd.Reload == true {
		flags |= 4
	}
	if cmd.Climb > 0 {
		flags |= 8
	} else if cmd.Climb < 0 {
		flags |= 16
	}
	binary.LittleEndian.PutUint32(buf[28:32], flags)
	return buf

}
