package id3

import (
	"fmt"
	"strconv"
	"strings"
)

type NumberTag struct {
	Type string `json:"type"`
	Data int    `json:"data"`
}

func (tag NumberTag) Tag() string {
	return tag.Type
}

func (tag NumberTag) Value() any {
	return tag.Data
}

func (tag NumberTag) String() string {
	return fmt.Sprintf("Tag=%s,Data=%d", tag.Type, tag.Data)
}

func NewNumberTag(header ID3Header, frame TagFrame, data []byte) BaseTag {
	number, _ := strconv.Atoi(strings.Trim(strings.TrimSpace(decodeText(header, data)), "\x00"))
	return &NumberTag{Type: frame.FrameID, Data: number}
}
