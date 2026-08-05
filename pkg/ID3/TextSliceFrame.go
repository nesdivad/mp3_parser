package id3

import (
	"fmt"
	"strings"
)

type TextSliceFrame struct {
	Type string   `json:"type"`
	Data []string `json:"data"`
}

func (tag TextSliceFrame) Tag() string {
	return tag.Type
}

func (tag TextSliceFrame) String() string {
	return fmt.Sprintf("Tag=%s,Data=%s", tag.Type, strings.Join(tag.Data, ", "))
}

func NewTextSliceFrame(header ID3Header, frame TagFrame, data []byte) BaseTag {
	decoder := getDecoder(header)
	str := decodeText(header, data)

	texts, err := decoder.SplitFrameValues(frame.FrameID, str)
	if err != nil {
		texts = append(texts, str)
	}

	return &TextSliceFrame{Type: frame.FrameID, Data: texts}
}
