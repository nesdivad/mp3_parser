package id3

import (
	"bytes"
	"testing"
)

func TestNewAPICFrame_JPEG_v23(t *testing.T) {
	image := []byte{
		0xff, 0xd8, 0xff, 0xe0,
		0x00, 0x10, 0x4a, 0x46, 0x49, 0x46,
	}

	data := []byte{0x00} // ISO-8859-1

	data = append(data, []byte("image/jpeg")...)
	data = append(data, 0x00)
	data = append(data, 0x03) // front cover
	data = append(data, []byte("cover")...)
	data = append(data, 0x00)
	data = append(data, image...)

	tag := NewAPICFrame(
		ID3Header{Version: 3},
		TagFrame{FrameID: "APIC"},
		data,
	).(*APICFrame)

	if tag.MimeType != "image/jpeg" {
		t.Errorf("MimeType = %q, want image/jpeg", tag.MimeType)
	}

	if tag.PictureType != PictureType(0x03) {
		t.Errorf("PictureType = %v, want front cover", tag.PictureType)
	}

	if tag.Description != "cover" {
		t.Errorf("Description = %q, want cover", tag.Description)
	}

	if !bytes.HasPrefix(tag.PictureData, []byte{0xff, 0xd8}) {
		t.Errorf("PictureData does not start with JPEG header: %x", tag.PictureData[:4])
	}
}

func TestNewAPICTag_UTF16Description(t *testing.T) {
	image := []byte{
		0xff, 0xd8, 0xff, 0xe0,
	}

	description := []byte{
		0xff, 0xfe, // BOM UTF-16LE
		'c', 0x00,
		'o', 0x00,
		'v', 0x00,
		'e', 0x00,
		'r', 0x00,
		0x00, 0x00,
	}

	data := []byte{0x01} // UTF-16

	data = append(data, []byte("image/jpeg")...)
	data = append(data, 0x00)
	data = append(data, 0x03)
	data = append(data, description...)
	data = append(data, image...)

	tag := NewAPICFrame(
		ID3Header{Version: 3},
		TagFrame{FrameID: "APIC"},
		data,
	).(*APICFrame)

	if tag.Description != "cover" {
		t.Errorf("Description = %q, want cover", tag.Description)
	}

	if !bytes.Equal(tag.PictureData, image) {
		t.Errorf("PictureData mismatch:\n got %x\nwant %x", tag.PictureData, image)
	}
}
