package id3

import "fmt"

type BinaryTag struct {
	Type string `json:"type"`
	Data []byte `json:"data"`
}

func (tag BinaryTag) Tag() string {
	return tag.Type
}

func (tag BinaryTag) Value() any {
	return tag.Data
}

func (tag BinaryTag) String() string {
	return fmt.Sprintf("Tag=%s,Data=%s", tag.Type, string(tag.Data))
}

func NewBinaryTag(frame TagFrame, data []byte) BaseTag {
	return &BinaryTag{Type: frame.FrameID, Data: data}
}
