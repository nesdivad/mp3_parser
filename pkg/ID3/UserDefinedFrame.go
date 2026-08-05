package id3

import (
	"fmt"
	"strings"
)

type UserDefinedFrame struct {
	Type string `json:"type"`
	Key  string `json:"key"`
	Data string `json:"data"`
}

var userDefinedFrames = []string{
	"ISRC",
	"LABEL",
}

func (tag UserDefinedFrame) Tag() string {
	return tag.Type
}

func (tag UserDefinedFrame) String() string {
	return fmt.Sprintf("Tag=%s,Key=%s,Data=%s", tag.Type, tag.Key, tag.Data)
}

func frameIsValid(data string) (key string, valid bool) {
	for _, v := range userDefinedFrames {
		if strings.HasPrefix(data, v) {
			return v, true
		}
	}

	return "", false
}

func NewUserDefinedFrame(header ID3Header, frame TagFrame, data []byte) BaseTag {
	str := decodeText(header, data)

	var key, value string
	key, valid := frameIsValid(str)
	if valid {
		value = strings.TrimPrefix(str, key)
	}

	return &UserDefinedFrame{Type: frame.FrameID, Key: key, Data: value}
}
