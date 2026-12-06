// Package v4 contains code related to ID3 version 2.3 tags
package v4

import (
	"bytes"
	"fmt"
	utf16 "github.com/nesdivad/mp3_parser/pkg/id3/utf16"
	"strings"
)

type ID3v24Decoder struct{}

func (decoder ID3v24Decoder) DecodeText(data []byte) (string, error) {
	if len(data) == 0 {
		return "", nil
	}

	encodingByte := data[0]
	textBytes := data[1:]

	switch encodingByte {
	case 0x01, 0x02:
		return utf16.DecodeUTF16(textBytes, encodingByte)
	default:
		return string(textBytes), nil
	}
}

func (decoder ID3v24Decoder) DecodeString(data []byte, encoding byte) (string, int, error) {
	switch encoding {
	case 0x00, 0x03:
		for i, b := range data {
			if b == 0x00 {
				return string(data[:i]), i + 1, nil
			}
		}

		return string(data), len(data), nil

	case 0x01, 0x02:
		for i := 0; i+1 < len(data); i += 2 {
			if data[i] == 0x00 && data[i+1] == 0x00 {
				end := i
				decoded, err := utf16.DecodeUTF16(data[:end], encoding)
				return decoded, i + 2, err
			}
		}

		decoded, err := utf16.DecodeUTF16(data, encoding)
		return decoded, len(data), err
	}

	return "", 0, fmt.Errorf("unsupported encoding")
}

func (decoder ID3v24Decoder) SplitFrameValues(frameName string, data string) ([]string, error) {
	result := make([]string, 0)
	if len(frameName) == 0 {
		return result, fmt.Errorf("frame name cannot be empty")
	}

	if !strings.HasPrefix(frameName, "T") {
		return result, fmt.Errorf("invalid frame")
	}

	rawStrings := bytes.SplitSeq([]byte(data), []byte{0x00})
	for v := range rawStrings {
		clean := strings.TrimSpace(string(v))
		if clean != "" {
			result = append(result, string(v))
		}
	}

	return result, nil
}
