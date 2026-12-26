package m4a

import (
	"encoding/binary"
	"fmt"
)

// MovieHeaderAtom holds the fields from 'mvhd' needed to compute the duration.
type MovieHeaderAtom struct {
	Version uint8
	// CreationTime is seconds since 1904-01-01 UTC.
	CreationTime uint64
	// ModificationTime is seconds since 1904-01-01 UTC.
	ModificationTime uint64
	// TimeScale is the number of time units per second.
	TimeScale uint32
	// Duration is the length of the longest track, in TimeScale units.
	Duration uint64
}

func NewMovieHeaderAtom(data []byte) (MovieHeaderAtom, error) {
	if len(data) < 4 {
		return MovieHeaderAtom{}, fmt.Errorf("mvhd: invalid length: %d", len(data))
	}

	atom := MovieHeaderAtom{Version: data[0]}
	b := data[4:] // skip version and flags

	switch atom.Version {
	case 0:
		if len(b) < 16 {
			return MovieHeaderAtom{}, fmt.Errorf("mvhd: invalid length for version 0: %d", len(data))
		}
		atom.CreationTime = uint64(binary.BigEndian.Uint32(b[0:4]))
		atom.ModificationTime = uint64(binary.BigEndian.Uint32(b[4:8]))
		atom.TimeScale = binary.BigEndian.Uint32(b[8:12])
		atom.Duration = uint64(binary.BigEndian.Uint32(b[12:16]))
	case 1:
		if len(b) < 28 {
			return MovieHeaderAtom{}, fmt.Errorf("mvhd: invalid length for version 1: %d", len(data))
		}
		atom.CreationTime = binary.BigEndian.Uint64(b[0:8])
		atom.ModificationTime = binary.BigEndian.Uint64(b[8:16])
		atom.TimeScale = binary.BigEndian.Uint32(b[16:20])
		atom.Duration = binary.BigEndian.Uint64(b[20:28])
	default:
		return MovieHeaderAtom{}, fmt.Errorf("mvhd: unsupported version %d", atom.Version)
	}

	return atom, nil
}

// DurationMilliseconds returns the duration in milliseconds, or 0 if TimeScale is 0.
func (m MovieHeaderAtom) DurationMilliseconds() uint64 {
	if m.TimeScale == 0 {
		return 0
	}

	milliseconds := m.Duration * 1000 / uint64(m.TimeScale)
	return milliseconds
}

func (m MovieHeaderAtom) String() string {
	return fmt.Sprintf("version %d, timescale %d, duration %d (%d ms)", m.Version, m.TimeScale, m.Duration, m.DurationMilliseconds())
}
