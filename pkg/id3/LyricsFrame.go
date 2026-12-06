package id3

import "fmt"

type LyricsFrame struct {
	Type        string `json:"type"`
	Data        string `json:"data"`
	Language    string `json:"lang"`
	Description string `json:"description"`
}

func (tag LyricsFrame) Tag() string {
	return tag.Type
}

func (tag LyricsFrame) String() string {
	return fmt.Sprintf("Tag=%s,Data=%s,lang=%s", tag.Type, tag.Data, tag.Language)
}

func NewLyricsFrame(header ID3Header, frame TagFrame, data []byte) BaseTag {
	if len(data) < 4 {
		return &LyricsFrame{Type: frame.FrameID}
	}

	encoding := data[0]
	lang := data[1:4]
	lyricsData := data[4:]

	descriptionB, lyricsB := splitEncodedLyrics(lyricsData, encoding)

	description := decodeText(header, append([]byte{encoding}, descriptionB...))
	lyrics := decodeText(header, append([]byte{encoding}, lyricsB...))

	return &LyricsFrame{
		Type:        frame.FrameID,
		Language:    string(lang),
		Description: description,
		Data:        lyrics,
	}
}

func splitEncodedLyrics(data []byte, encoding byte) (description, lyrics []byte) {
	switch encoding {
	case 0x01, 0x02:
		for i := 0; i+1 < len(data); i += 2 {
			if data[i] == 0x00 && data[i+1] == 0x00 {
				return data[:i], data[i+2:]
			}
		}
	default:
		for i, b := range data {
			if b == 0x00 {
				return data[:i], data[i+1:]
			}
		}
	}

	return nil, data
}
