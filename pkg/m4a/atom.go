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

// remainingBytes returns the number of bytes from the current position to the end of r.
func remainingBytes(r io.Seeker) (int64, error) {
	position, err := r.Seek(0, io.SeekCurrent)
	if err != nil {
		return 0, err
	}

	end, err := r.Seek(0, io.SeekEnd)
	if err != nil {
		return 0, err
	}

	if _, err := r.Seek(position, io.SeekStart); err != nil {
		return 0, err
	}

	remaining := end - position
	return remaining, nil
}

func readContent(r io.Reader, size int64) ([]byte, error) {
	if size < 0 {
		return nil, fmt.Errorf("invalid atom content size: %d", size)
	}

	content, err := io.ReadAll(io.LimitReader(r, size))
	if err != nil {
		return nil, err
	}

	if int64(len(content)) != size {
		return nil, io.ErrUnexpectedEOF
	}

	return content, nil
}
