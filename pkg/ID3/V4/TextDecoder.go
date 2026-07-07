// Package v4 contains code related to ID3 version 2.3 tags
package v4

import (
	"bytes"
	"fmt"
	"io"
	"strings"

	"golang.org/x/text/encoding/unicode"
)

type ID3v24Decoder struct{}

func (decoder ID3v24Decoder) DecodeText(data []byte) (string, error) {
	if len(data) == 0 {
		return "", nil
	}

	encodingByte := data[0]
	textBytes := data[1:]

	var decoded string
	switch encodingByte {
	case 0x00:
		decoded = string(textBytes)
	case 0x01:
		decoder := unicode.UTF16(unicode.BigEndian, unicode.UseBOM).NewDecoder()
		reader := decoder.Reader(bytes.NewReader(textBytes))

		b, err := io.ReadAll(reader)
		if err != nil {
			return "", err
		}

		decoded = string(b)
	case 0x02:
		decoder := unicode.UTF16(unicode.BigEndian, unicode.IgnoreBOM).NewDecoder()
		reader := decoder.Reader(bytes.NewReader(textBytes))

		b, err := io.ReadAll(reader)
		if err != nil {
			return "", err
		}

		decoded = string(b)
	case 0x03:
		decoded = string(textBytes)
	default:
		decoded = string(textBytes)
	}

	return decoded, nil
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
