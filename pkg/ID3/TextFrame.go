package id3

import "fmt"

type TextFrame struct {
	Type string `json:"type"`
	Data string `json:"data"`
}

func (tag TextFrame) Tag() string {
	return tag.Type
}

func (tag TextFrame) String() string {
	return fmt.Sprintf("Tag=%s,Data=%s", tag.Type, tag.Data)
}

func NewTextFrame(header ID3Header, frame TagFrame, data []byte) BaseTag {
	return &TextFrame{Type: frame.FrameID, Data: decodeText(header, data)}
}
