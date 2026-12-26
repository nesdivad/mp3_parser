package m4a

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"strings"
)

type AudioSampleEntry struct {
	Size               uint32 // 4
	DataFormat         string // 8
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

func NewAudioSampleEntry(size uint32, data []byte) (AudioSampleEntry, error) {
	if size < 36 {
		return AudioSampleEntry{}, fmt.Errorf("invalid data length: %d", len(data))
	}

	return AudioSampleEntry{
		Size:               size,
		DataFormat:         string(data[4:8]),
		Reserved:           data[8:14],
		DataReferenceIndex: binary.BigEndian.Uint16(data[14:16]),
		Version:            binary.BigEndian.Uint16(data[16:18]),
		RevisionLevel:      binary.BigEndian.Uint16(data[18:20]),
		Vendor:             binary.BigEndian.Uint32(data[20:24]),
		NumberOfChannels:   binary.BigEndian.Uint16(data[24:26]),
		SampleSize:         binary.BigEndian.Uint16(data[26:28]),
		CompressionID:      binary.BigEndian.Uint16(data[28:30]),
		PacketSize:         binary.BigEndian.Uint16(data[30:32]),
		// Stored as 16.16 fixed-point; shift out the fraction to get Hz.
		SampleRate: binary.BigEndian.Uint32(data[32:36]) >> 16,
		Data:       data[36:size],
	}, nil
}

func (a AudioSampleEntry) String() string {
	bef, _, _ := strings.Cut(hex.Dump(a.Data), "free")
	return fmt.Sprintf(`Audio sample entry:
	Size               %d
	DataFormat         %q
	DataReferenceIndex %d
	Version            %d
	RevisionLevel      %d
	Vendor             %d
	NumberOfChannels   %d
	SampleSize         %d
	CompressionID      %d
	PacketSize         %d
	SampleRate         %d
	Data               %v
	`,
		a.Size,
		a.DataFormat,
		a.DataReferenceIndex,
		a.Version,
		a.RevisionLevel,
		a.Vendor,
		a.NumberOfChannels,
		a.SampleSize,
		a.CompressionID,
		a.PacketSize,
		a.SampleRate,
		bef)
}

type SampleDescriptionAtom struct {
	Version          int8
	Flags            []byte
	NumberOfEntries  uint64
	AudioSampleEntry AudioSampleEntry
}

func NewSampleDescriptionAtom(data []byte) (SampleDescriptionAtom, error) {
	if len(data) < 8 {
		return SampleDescriptionAtom{}, fmt.Errorf("invalid length for data: %d", len(data))
	}

	numberOfEntries := uint64(binary.BigEndian.Uint32(data[4:8]))
	atom := SampleDescriptionAtom{
		Version:          int8(data[0]),
		Flags:            data[1:4],
		NumberOfEntries:  numberOfEntries,
		AudioSampleEntry: AudioSampleEntry{},
	}

	if numberOfEntries > 0 {
		tableData := data[8:]
		tableReader := bytes.NewReader(tableData)
		entrySize := binary.BigEndian.Uint32(tableData[:4])
		entryData := make([]byte, entrySize)

		if _, err := io.ReadFull(tableReader, entryData); err != nil {
			return SampleDescriptionAtom{}, err
		}

		audioSampleEntry, err := NewAudioSampleEntry(entrySize, entryData)
		if err != nil {
			return SampleDescriptionAtom{}, err
		}

		atom.AudioSampleEntry = audioSampleEntry
	}

	return atom, nil
}

func (s SampleDescriptionAtom) String() string {
	return fmt.Sprintf("version %d, number of entries %d, sample entry: %s", s.Version, s.NumberOfEntries, s.AudioSampleEntry)
}
