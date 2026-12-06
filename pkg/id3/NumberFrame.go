package id3

import (
	"fmt"
	"strconv"
	"strings"
)

type NumberFrame struct {
	Type string `json:"type"`
	Data int    `json:"data"`
}

func (tag NumberFrame) Tag() string {
	return tag.Type
}

func (tag NumberFrame) String() string {
	return fmt.Sprintf("Tag=%s,Data=%d", tag.Type, tag.Data)
}

func NewNumberFrame(header ID3Header, frame TagFrame, data []byte) BaseTag {
	number, _ := strconv.Atoi(strings.Trim(strings.TrimSpace(decodeText(header, data)), "\x00"))
	return &NumberFrame{Type: frame.FrameID, Data: number}
}
