package id3

import (
	"encoding/binary"
	"fmt"
)

type TagFrame struct {
	FrameID string
	Size    uint32
	Flags   TagFrameFlags
}

type TagFrameFlags struct {
	IsReadonly bool
}

func (frame TagFrame) String() string {
	return fmt.Sprintf("FrameID=%s,Size=%d", frame.FrameID, frame.Size)
}

func parseTagFrameFlags(statusFlags byte, _ byte) TagFrameFlags {
	return TagFrameFlags{
		IsReadonly: (statusFlags>>5)&1 == 1,
	}
}

func ParseTagFrame(b []byte, version ID3Version) (TagFrame, error) {
	if length := len(b); length != 10 {
		return TagFrame{}, fmt.Errorf("expected length '10', actual length '%d'", length)
	}

	bID := b[:4]
	ID := string(bID)
	for _, c := range ID {
		if (c < 'A' || c > 'Z') && (c < '0' || c > '9') {
			return TagFrame{}, fmt.Errorf("invalid frame ID: %q", ID)
		}
	}

	var size uint32
	switch version {
	case V3:
		size = binary.BigEndian.Uint32(b[4:8])
	case V4:
		var err error
		size, err = ParseSize(b[4:8])
		if err != nil {
			return TagFrame{}, err
		}
	default:
		return TagFrame{}, fmt.Errorf("unsupported ID3 version: %d", version)
	}

	statusFlags := b[8]
	formatFlags := b[9]

	return TagFrame{
		FrameID: ID,
		Size:    size,
		Flags:   parseTagFrameFlags(statusFlags, formatFlags),
	}, nil
}
