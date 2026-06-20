package id3

import "fmt"

type BinaryTag struct {
	Tag string
	Data []byte
}

func (tag BinaryTag) Value() any {
	return tag.Data
}

func (tag BinaryTag) String() string {
	return fmt.Sprintf("Tag=%s,Data=%s", tag.Tag, string(tag.Data))
}

func NewBinaryTag(frame TagFrame, data []byte) BaseTag {
	return &BinaryTag{Tag: frame.FrameID, Data: data}
}
