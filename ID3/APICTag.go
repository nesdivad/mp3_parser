package id3

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"strings"
)

type APICTag struct {
	Type         string
	TextEncoding byte
	MimeType     string
	PictureType  PictureType
	Description  string
	PictureData  []byte
}

func (tag APICTag) Tag() string {
	return tag.Type
}

func (tag APICTag) Value() any {
	return tag.PictureData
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
	r := bufio.NewReader(bytes.NewReader(data))

	textEncoding, _ := r.ReadByte()

	mimeType, _ := r.ReadString(0)
	mimeType = strings.TrimSuffix(mimeType, "\x00")

	pictureType, _ := r.ReadByte()

	description, _ := r.ReadString(0)
	description = strings.TrimSuffix(description, "\x00")

	binary, _ := io.ReadAll(r)

	return &APICTag{
		Type:         frame.FrameID,
		TextEncoding: textEncoding,
		MimeType:     mimeType,
		PictureType:  PictureType(pictureType),
		Description:  description,
		PictureData:  binary,
	}
}
