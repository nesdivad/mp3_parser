// Package v3 contains code related to ID3 version 2.3 tags
package v3

import (
	"bytes"
	"fmt"
	"io"
	"strings"

	"golang.org/x/text/encoding/unicode"
)

type ID3v23Decoder struct{}

func (decoder ID3v23Decoder) DecodeText(data []byte) (string, error) {
	if len(data) == 0 {
		return "", nil
	}

	encodingByte := data[0]
	textBytes := data[1:]

	switch encodingByte {
	case 0x00:
		return string(bytes.TrimRight(textBytes, "\x00")), nil
	case 0x01:
		decoder := unicode.UTF16(unicode.BigEndian, unicode.UseBOM).NewDecoder()
		reader := decoder.Reader(bytes.NewReader(textBytes))

		b, err := io.ReadAll(reader)
		if err != nil {
			return "", err
		}

		return string(bytes.TrimRight(b, "\x00")), nil
	default:
		return string(textBytes), nil
	}
}

func (decoder ID3v23Decoder) SplitFrameValues(frameName string, data string) ([]string, error) {
	result := make([]string, 0)
	if len(frameName) == 0 {
		return result, fmt.Errorf("frame name cannot be empty")
	}

	if !strings.HasPrefix(frameName, "T") {
		return result, fmt.Errorf("invalid frame")
	}

	result = append(result, strings.Split(data, "/")...)
	return result, nil
}
