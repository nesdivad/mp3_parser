package id3

import (
	"encoding/binary"
	"fmt"
)

type PlayCounterTag struct {
	Type string `json:"type"`
	Data int    `json:"data"`
}

func (tag PlayCounterTag) Tag() string {
	return tag.Type
}

func (tag PlayCounterTag) Value() any {
	return tag.Data
}

func (tag PlayCounterTag) String() string {
	return fmt.Sprintf("Tag=%s,Data=%d", tag.Type, tag.Data)
}

func NewPlayCounterTag(header ID3Header, frame TagFrame, data []byte) BaseTag {
	var counter int

	switch len(data) {
	case 1:
		counter = int(data[0])
	case 2:
		counter = int(binary.BigEndian.Uint16(data))
	case 3:
		counter = int(data[0])<<16 | int(data[1])<<8 | int(data[2])
	case 4:
		counter = int(binary.BigEndian.Uint32(data))
	case 8:
		counter = int(binary.BigEndian.Uint64(data))
	}

	return &PlayCounterTag{Type: frame.FrameID, Data: counter}
}
