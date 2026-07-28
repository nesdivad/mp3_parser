package id3

import "fmt"

type CommentsTag struct {
	Type        string `json:"type"`
	Data        string `json:"data"`
	Language    string `json:"lang"`
	Description string `json:"description"`
}

func (tag CommentsTag) Tag() string {
	return tag.Type
}

func (tag CommentsTag) Value() any {
	return tag.Data
}

func (tag CommentsTag) String() string {
	return fmt.Sprintf("Tag=%s,Data=%s,lang=%s", tag.Type, tag.Data, tag.Language)
}

func NewCommentsTag(header ID3Header, frame TagFrame, data []byte) BaseTag {
	if len(data) < 4 {
		return &CommentsTag{Type: frame.FrameID}
	}

	encoding := data[0]
	lang := data[1:4]
	commentData := data[4:]

	descriptionB, commentB := splitEncodedString(commentData, encoding)

	description := decodeText(header, append([]byte{encoding}, descriptionB...))
	comment := decodeText(header, append([]byte{encoding}, commentB...))

	return &CommentsTag{
		Type:        frame.FrameID,
		Language:    string(lang),
		Description: description,
		Data:        comment,
	}
}

func splitEncodedString(data []byte, encoding byte) (description, comment []byte) {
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
