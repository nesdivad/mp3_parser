package m4a

import (
	"encoding/binary"
	"fmt"
	"io"
)

// containers are atoms whose content is a sequence of child atoms.
var containers = map[string]bool{
	"moov": true,
	"trak": true,
	"mdia": true,
	"minf": true,
	"stbl": true,
	"udta": true,
	"meta": true,
	"ilst": true,
}

type atomHeader struct {
	HeaderSize uint64
	Size       uint64
	Type       string
}

func (a atomHeader) String() string {
	return fmt.Sprintf("Size: %d, Type: %s", a.Size, a.Type)
}

type atomContent struct {
	DataType WellKnownType
	Locale   uint32
	Value    []byte
}

func readAtomHeader(r io.Reader) (atomHeader, error) {
	var buf [8]byte
	if _, err := io.ReadFull(r, buf[:]); err != nil {
		return atomHeader{}, err
	}

	header := atomHeader{
		Type:       string(buf[4:8]),
		Size:       uint64(binary.BigEndian.Uint32(buf[0:4])),
		HeaderSize: 8,
	}

	if header.Size == 1 {
		if _, err := io.ReadFull(r, buf[:]); err != nil {
			return atomHeader{}, fmt.Errorf("lese utvidet størrelse for %q: %w", header.Type, err)
		}
		header.Size = binary.BigEndian.Uint64(buf[:])
		header.HeaderSize = 16
	}

	if header.Size != 0 && header.Size < header.HeaderSize {
		return atomHeader{}, fmt.Errorf("ugyldig størrelse %d for atom %q", header.Size, header.Type)
	}

	return header, nil
}

func parseData(data []byte) (atomContent, error) {
	if len(data) < 8 {
		return atomContent{}, fmt.Errorf("invalid data, length: %d", len(data))
	}

	content := atomContent{
		DataType: WellKnownType(binary.BigEndian.Uint32(data[:4])),
		Locale:   binary.BigEndian.Uint32(data[4:8]),
		Value:    data[8:],
	}

	return content, nil
}

func readContent(r io.Reader, size int64) ([]byte, error) {
	content := make([]byte, size)
	if _, err := io.ReadFull(r, content); err != nil {
		return nil, err
	}

	return content, nil
}
