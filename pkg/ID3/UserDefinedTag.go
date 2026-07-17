package id3

import (
	"fmt"
	"strings"
)

type UserDefinedTag struct {
	Type string `json:"type"`
	Key  string `json:"key"`
	Data string `json:"data"`
}

var userDefinedTags = []string{
	"ISRC",
	"LABEL",
}

func (tag UserDefinedTag) Tag() string {
	return tag.Type
}

func (tag UserDefinedTag) Value() any {
	return tag.Data
}

func (tag UserDefinedTag) String() string {
	return fmt.Sprintf("Tag=%s,Key=%s,Data=%s", tag.Type, tag.Key, tag.Data)
}

func tagIsValid(data string) (key string, valid bool) {
	for _, v := range userDefinedTags {
		if strings.HasPrefix(data, v) {
			return v, true
		}
	}

	return "", false
}

func NewUserDefinedTag(header ID3Header, frame TagFrame, data []byte) BaseTag {
	decoder := getDecoder(header)
	str, err := decoder.DecodeText(data)
	if err != nil {
		str = string(data)
	}

	var key, value string
	key, valid := tagIsValid(str)
	if valid {
		value = strings.TrimPrefix(str, key)
	}

	return &UserDefinedTag{Type: frame.FrameID, Key: key, Data: value}
}
