package assets

import "crypto/sha256"
import "encoding/binary"
import "sort"

func hashSections(sections []section) [sha256.Size]byte {

	h := sha256.New()
	ordered := append([]section(nil), sections...)
	sort.Slice(ordered, func(i, j int) bool { return ordered[i].id < ordered[j].id })
	for _, s := range ordered {

		var idbuf [4]byte
		binary.LittleEndian.PutUint32(idbuf[:], uint32(s.id))
		h.Write(idbuf[:])
		h.Write(s.payload)

	}
	var out [sha256.Size]byte
	copy(out[:], h.Sum(nil))
	return out

}
