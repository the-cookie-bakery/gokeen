package netplay

import maths "gokeen/engine/mathematics"
import "gokeen/game/session"
import "bytes"
import "encoding/binary"
import "errors"
import "math"

func DecodeInput(data []byte) (token, seq uint32, cmd session.Command, err error) {

	if (len(data) != 56 || bytes.Equal(data[0:4], inputMagic[:]) == false) == false {

		token = binary.LittleEndian.Uint32(data[4:8])
		seq = binary.LittleEndian.Uint32(data[8:12])
		cmd.Forward = math.Float32frombits(binary.LittleEndian.Uint32(data[12:16]))
		cmd.Strafe = math.Float32frombits(binary.LittleEndian.Uint32(data[16:20]))
		cmd.Yaw = math.Float32frombits(binary.LittleEndian.Uint32(data[20:24]))
		cmd.Pitch = math.Float32frombits(binary.LittleEndian.Uint32(data[24:28]))
		flags := binary.LittleEndian.Uint32(data[28:32])
		cmd.Jump = flags&1 != 0
		cmd.Special = flags&64 != 0
		cmd.Dodge = flags&128 != 0
		cmd.Fire = flags&2 != 0
		cmd.Reload = flags&4 != 0
		if flags&8 != 0 {
			cmd.Climb = 1
		} else if flags&16 != 0 {
			cmd.Climb = -1
		}
		cmd.HasAimRay = flags&32 != 0
		cmd.AimOrigin = maths.V3(
			math.Float32frombits(binary.LittleEndian.Uint32(data[32:36])),
			math.Float32frombits(binary.LittleEndian.Uint32(data[36:40])),
			math.Float32frombits(binary.LittleEndian.Uint32(data[40:44])),
		)
		cmd.AimDirection = maths.V3(
			math.Float32frombits(binary.LittleEndian.Uint32(data[44:48])),
			math.Float32frombits(binary.LittleEndian.Uint32(data[48:52])),
			math.Float32frombits(binary.LittleEndian.Uint32(data[52:56])),
		)
		if (math.IsNaN(float64(cmd.Forward)) || math.IsNaN(float64(cmd.Strafe)) ||
			math.IsNaN(float64(cmd.Yaw)) || math.IsNaN(float64(cmd.Pitch)) ||
			cmd.AimOrigin.IsFinite() == false || cmd.AimDirection.IsFinite() == false) == false {
			return token, seq, cmd, nil
		} else {
			return 0, 0, cmd, errors.New("non-finite input")
		}

	} else {
		return 0, 0, cmd, errors.New("invalid input packet")
	}

}
