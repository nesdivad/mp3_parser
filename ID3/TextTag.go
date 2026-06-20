package id3

import "fmt"

type TextTag struct {
	Tag string
	Data string
}

func (tag TextTag) Value() any {
	return tag.Data
}

func (tag TextTag) String() string {
	return fmt.Sprintf("Tag=%s,Data=%s", tag.Tag, tag.Data)
}

func NewTextTag(frame TagFrame, data []byte) BaseTag {
	return &TextTag{Tag: frame.FrameID, Data: string(data)}
}
