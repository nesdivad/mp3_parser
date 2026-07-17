package id3

import "fmt"

type TextTag struct {
	Type string `json:"type"`
	Data string `json:"data"`
}

func (tag TextTag) Tag() string {
	return tag.Type
}

func (tag TextTag) Value() any {
	return tag.Data
}

func (tag TextTag) String() string {
	return fmt.Sprintf("Tag=%s,Data=%s", tag.Type, tag.Data)
}

func NewTextTag(header ID3Header, frame TagFrame, data []byte) BaseTag {
	decoder := getDecoder(header)
	str, err := decoder.DecodeText(data)
	if err != nil {
		str = string(data)
	}
	return &TextTag{Type: frame.FrameID, Data: str}
}
