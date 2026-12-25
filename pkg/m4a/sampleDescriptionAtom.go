package m4a

import (
	"encoding/binary"
	"fmt"
)

type AudioSampleEntry struct {
	Size               uint32 // 4
	DataFormat         uint32 // 8
	Reserved           []byte // 14, 6 reserved bytes
	DataReferenceIndex uint16 // 16
	Version            uint16 // 18
	RevisionLevel      uint16 // 20
	Vendor             uint32 // 24
	NumberOfChannels   uint16 // 26
	SampleSize         uint16 // 28
	CompressionID      uint16 // 30
	PacketSize         uint16 // 32
	SampleRate         uint32 // 36
	Data               []byte // 36:size
}

type SampleDescriptionAtom struct {
	Version         int8
	Flags           []byte
	NumberOfEntries uint64
	Table           []byte
}

func NewSampleDescriptionAtom(data []byte) (SampleDescriptionAtom, error) {
	if len(data) < 8 {
		return SampleDescriptionAtom{}, fmt.Errorf("invalid length for data: %d", len(data))
	}

	return SampleDescriptionAtom{
		Version:         int8(data[0]),
		Flags:           data[1:4],
		NumberOfEntries: uint64(binary.BigEndian.Uint32(data[4:8])),
		Table:           data[8:],
	}, nil
}

func (s SampleDescriptionAtom) String() string {
	return fmt.Sprintf("version %d, number of entries %d", s.Version, s.NumberOfEntries)
}
