package id3

import (
	"encoding/binary"
	"fmt"
)

type SYLTFrame struct {
	Text      string
	Timestamp uint32
}

type SYLTTag struct {
	Type            string      `json:"type"`
	Data            string      `json:"data"`
	Language        string      `json:"lang"`
	Description     string      `json:"description"`
	TimestampFormat byte        `json:"timestampFormat"`
	ContentType     byte        `json:"contentType"`
	Lyrics          []SYLTFrame `json:"lyrics"`
}

func (tag SYLTTag) Tag() string {
	return tag.Type
}

func (tag SYLTTag) String() string {
	return fmt.Sprintf("Tag=%s,Data=%s,lang=%s", tag.Type, tag.Data, tag.Language)
}

func NewSYLTTag(header ID3Header, frame TagFrame, data []byte) BaseTag {
	if len(data) < 6 {
		return &SYLTTag{Type: frame.FrameID}
	}

	decoder := getDecoder(header)
	pos := 0

	encoding := data[pos]
	pos++

	language := string(data[pos : pos+3])
	pos += 3

	timestampFormat := data[pos]
	pos++

	contentType := data[pos]
	pos++

	contentB := data[pos:]
	contentDescriptor, bytesRead, err := decoder.DecodeString(contentB, encoding)
	if err != nil {
		return &SYLTTag{Type: frame.FrameID}
	}

	pos += bytesRead
	content := data[pos:]
	pos = 0

	lyrics := make([]SYLTFrame, 0)
	for pos < len(content) {
		text, n, err := decoder.DecodeString(content[pos:], encoding)
		if err != nil {
			break
		}

		pos += n

		if pos+4 > len(content) {
			break
		}

		timestamp := binary.BigEndian.Uint32(content[pos:])
		pos += 4

		lyrics = append(lyrics, SYLTFrame{Text: text, Timestamp: timestamp})
	}

	return &SYLTTag{
		Type:            frame.FrameID,
		Language:        language,
		Description:     contentDescriptor,
		TimestampFormat: timestampFormat,
		ContentType:     contentType,
		Lyrics:          lyrics,
	}
}
