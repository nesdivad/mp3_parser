package id3

import (
	"fmt"
)

type NumberTag struct {
	Type string
	Data string
}

func (tag NumberTag) Tag() string {
	return tag.Type
}

func (tag NumberTag) Value() any {
	return tag.Data
}

func (tag NumberTag) String() string {
	return fmt.Sprintf("Type=%s,Data=%s\n", tag.Type, tag.Data)
}

func NewNumberTag(frame TagFrame, data []byte) BaseTag {
	return &NumberTag{Type: frame.FrameID, Data: string(data)}
}
