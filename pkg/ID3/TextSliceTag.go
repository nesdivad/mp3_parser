package id3

import (
	"fmt"
	"strings"
)

type TextSliceTag struct {
	Type string   `json:"type"`
	Data []string `json:"data"`
}

func (tag TextSliceTag) Tag() string {
	return tag.Type
}

func (tag TextSliceTag) Value() any {
	return tag.Data
}

func (tag TextSliceTag) String() string {
	return fmt.Sprintf("Tag=%s,Data=%s", tag.Type, strings.Join(tag.Data, ", "))
}

func NewTextSliceTag(header ID3Header, frame TagFrame, data []byte) BaseTag {
	decoder := getDecoder(header)
	str, err := decoder.DecodeText(data)
	if err != nil {
		str = string(data)
	}

	texts, err := decoder.SplitFrameValues(frame.FrameID, str)
	if err != nil {
		texts = append(texts, str)
	}

	return &TextSliceTag{Type: frame.FrameID, Data: texts}
}
