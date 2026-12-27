package assets

import "bytes"
import "encoding/binary"
import "errors"

func WritePack(p *Pack) ([]byte, error) {

	if p != nil {

		pack := p.Clone()
		if err := pack.Validate(); err == nil {

			sections, err := encodeSections(pack)
			if err == nil {

				hash := hashSections(sections)
				table_size := headerSize + len(sections)*entrySize
				offset := uint64(table_size)
				var out bytes.Buffer
				out.Grow(table_size + totalPayload(sections))
				out.WriteString(PackMagic)
				var tmp [8]byte
				binary.LittleEndian.PutUint32(tmp[:4], PackVersion)
				out.Write(tmp[:4])
				binary.LittleEndian.PutUint32(tmp[:4], 0)
				out.Write(tmp[:4])
				out.Write(hash[:])
				binary.LittleEndian.PutUint32(tmp[:4], uint32(len(sections)))
				out.Write(tmp[:4])
				for _, s := range sections {

					binary.LittleEndian.PutUint32(tmp[:4], uint32(s.id))
					out.Write(tmp[:4])
					binary.LittleEndian.PutUint64(tmp[:8], offset)
					out.Write(tmp[:8])
					binary.LittleEndian.PutUint64(tmp[:8], uint64(len(s.payload)))
					out.Write(tmp[:8])
					offset += uint64(len(s.payload))

				}
				for _, s := range sections {
					out.Write(s.payload)
				}
				return out.Bytes(), nil

			} else {
				return nil, err
			}

		} else {
			return nil, err
		}

	} else {
		return nil, errors.New("nil asset pack")
	}

}
