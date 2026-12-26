package m4a

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"

	"github.com/nesdivad/mp3_parser/pkg/mp3log"
)

type AudioSampleEntry struct {
	Size               uint32        // 4
	DataFormat         string        // 8
	Reserved           []byte        // 14, 6 reserved bytes
	DataReferenceIndex uint16        // 16
	Version            uint16        // 18
	RevisionLevel      uint16        // 20
	Vendor             uint32        // 24
	NumberOfChannels   uint16        // 26
	SampleSize         uint16        // 28
	CompressionID      uint16        // 30
	PacketSize         uint16        // 32
	SampleRate         uint32        // 36
	ESDescriptor       *ESDescriptor // from the 'esds' child atom, nil if missing
}

func NewAudioSampleEntry(size uint32, data []byte) (AudioSampleEntry, error) {
	if size < 36 || len(data) < int(size) {
		return AudioSampleEntry{}, fmt.Errorf("invalid data length: %d, size: %d", len(data), size)
	}

	entry := AudioSampleEntry{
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
	}

	if entry.Version != 0 {
		mp3log.LogWarning.Printf("audio sample entry version %d not supported, skipping child atoms", entry.Version)
		return entry, nil
	}

	if err := parseSampleEntryChildren(data[36:size], &entry); err != nil {
		return AudioSampleEntry{}, err
	}

	return entry, nil
}

// parseSampleEntryChildren reads the child atoms that follow a version 0 sound sample description.
func parseSampleEntryChildren(data []byte, entry *AudioSampleEntry) error {
	r := bytes.NewReader(data)
	for {
		header, err := readAtomHeader(r)
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}

		contentSize := int64(header.Size - header.HeaderSize)
		if header.Size == 0 {
			// Size 0 means the atom extends to the end of the sample entry.
			contentSize = int64(r.Len())
		}
		if contentSize > int64(r.Len()) {
			return fmt.Errorf("sample entry child atom %q: size %d exceeds remaining %d bytes", header.Type, contentSize, r.Len())
		}

		content, err := readContent(r, contentSize)
		if err != nil {
			return err
		}

		switch header.Type {
		case "esds":
			esds, err := parseESDS(content)
			if err != nil {
				return err
			}
			entry.ESDescriptor = esds
		default:
			mp3log.LogInfo.Printf("sample entry child atom %q not handled", header.Type)
		}
	}
}

func (a AudioSampleEntry) String() string {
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
	ESDescriptor       %v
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
		a.ESDescriptor)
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
		if len(tableData) < 4 {
			return SampleDescriptionAtom{}, fmt.Errorf("invalid length for tableData: %d", len(tableData))
		}
		entrySize := binary.BigEndian.Uint32(tableData[:4])
		if entrySize < 36 || uint64(entrySize) > uint64(len(tableData)) {
			return SampleDescriptionAtom{}, fmt.Errorf("invalid audio sample entry size: %d, remaining bytes: %d", entrySize, len(tableData))
		}

		entryData := tableData[:entrySize]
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
