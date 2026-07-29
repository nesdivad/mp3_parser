package id3

import (
	"bytes"
	"fmt"
)

type APICTag struct {
	Type        string
	Encoding    byte
	MimeType    string
	PictureType PictureType
	Description string
	PictureData []byte
}

func (tag APICTag) Tag() string {
	return tag.Type
}

func (tag APICTag) String() string {
	return fmt.Sprintf(
		"Tag=%s,MimeType=%s,Description=%s,PictureType=%s,PictureDataLen=%d",
		tag.Type,
		tag.MimeType,
		tag.Description,
		tag.PictureType,
		len(tag.PictureData),
	)
}

func NewAPICTag(header ID3Header, frame TagFrame, data []byte) BaseTag {
	decoder := getDecoder(header)

	pos := 0
	if len(data) < 1 {
		return &APICTag{Type: frame.FrameID}
	}

	encoding := data[pos]
	pos++

	mimeEnd := bytes.IndexByte(data[pos:], 0)
	if mimeEnd < 0 {
		return &APICTag{Type: frame.FrameID}
	}

	mimeType := data[pos : pos+mimeEnd]

	pos += mimeEnd + 1
	if pos >= len(data) {
		return &APICTag{Type: frame.FrameID}
	}

	pictureType := data[pos]
	pos++

	description, n, err := decoder.DecodeString(data[pos:], encoding)
	if err != nil {
		return &APICTag{Type: frame.FrameID}
	}

	pos += n
	if pos >= len(data) {
		return &APICTag{Type: frame.FrameID}
	}

	pictureData := data[pos:]

	return &APICTag{
		Type:        frame.FrameID,
		Encoding:    encoding,
		MimeType:    string(mimeType),
		PictureType: PictureType(pictureType),
		Description: description,
		PictureData: pictureData,
	}
}
