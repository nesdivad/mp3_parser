// Package utf16 provides helper functions for decoding and encoding utf-16
package utf16

import (
	"bytes"
	"fmt"
	"io"

	"golang.org/x/text/encoding/unicode"
)

func DecodeUTF16(data []byte, encoding byte) (string, error) {
	var decoded string
	switch encoding {
	case 0x01:
		decoder := unicode.UTF16(unicode.BigEndian, unicode.UseBOM).NewDecoder()
		reader := decoder.Reader(bytes.NewReader(data))

		b, err := io.ReadAll(reader)
		if err != nil {
			return "", err
		}

		decoded = string(b)
	case 0x02:
		decoder := unicode.UTF16(unicode.BigEndian, unicode.IgnoreBOM).NewDecoder()
		reader := decoder.Reader(bytes.NewReader(data))

		b, err := io.ReadAll(reader)
		if err != nil {
			return "", err
		}

		decoded = string(b)
	default:
		return decoded, fmt.Errorf("unsupported encoding")
	}

	return decoded, nil
}
