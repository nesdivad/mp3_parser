package id3

import (
	v3 "github.com/nesdivad/mp3_parser/pkg/id3/v3"
	v4 "github.com/nesdivad/mp3_parser/pkg/id3/v4"
)

type ID3v2TextDecoder interface {
	DecodeText(data []byte) (string, error)
	DecodeString(data []byte, encoding byte) (string, int, error)
	SplitFrameValues(frameName string, data string) ([]string, error)
}

func getDecoder(header ID3Header) ID3v2TextDecoder {
	var decoder ID3v2TextDecoder
	switch header.Version {
	case V3:
		decoder = v3.ID3v23Decoder{}
	case V4:
		decoder = v4.ID3v24Decoder{}
	}

	return decoder
}

func decodeText(header ID3Header, data []byte) string {
	if len(data) == 0 {
		return ""
	}

	text, err := getDecoder(header).DecodeText(data)
	if err != nil {
		return string(data)
	}

	return text
}
